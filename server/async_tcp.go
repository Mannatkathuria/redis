package server

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/mannatkathuria/redis/config"
	"github.com/mannatkathuria/redis/core"
	"log"
	"net"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Client struct {
	fd      int
	in, out []byte
}

func createListener() (int, error) {
	ip := net.ParseIP(config.Host).To4()
	if ip == nil {
		return -1, errors.New("epoll server supports IPv4 addresses only")
	}
	fd, e := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM|syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC, 0)
	if e != nil {
		return -1, e
	}
	fail := func(err error) (int, error) { syscall.Close(fd); return -1, err }
	if e = syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1); e != nil {
		return fail(e)
	}
	a := &syscall.SockaddrInet4{Port: config.Port}
	copy(a.Addr[:], ip)
	if e = syscall.Bind(fd, a); e != nil {
		return fail(e)
	}
	if e = syscall.Listen(fd, 256); e != nil {
		return fail(e)
	}
	return fd, nil
}
func ctl(epfd, op, fd int, events uint32) error {
	if op == syscall.EPOLL_CTL_DEL {
		return syscall.EpollCtl(epfd, op, fd, nil)
	}
	return syscall.EpollCtl(epfd, op, fd, &syscall.EpollEvent{Events: events, Fd: int32(fd)})
}
func updateClient(epfd int, c *Client) error {
	ev := uint32(syscall.EPOLLIN | syscall.EPOLLRDHUP)
	if len(c.out) > 0 {
		ev |= syscall.EPOLLOUT
	}
	return ctl(epfd, syscall.EPOLL_CTL_MOD, c.fd, ev)
}
func acceptClients(epfd, listener int, clients map[int]*Client) error {
	for {
		fd, _, e := syscall.Accept4(listener, syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC)
		if e == syscall.EINTR {
			continue
		}
		if e == syscall.EAGAIN || e == syscall.EWOULDBLOCK {
			return nil
		}
		if e != nil {
			return e
		}
		c := &Client{fd: fd}
		if e = ctl(epfd, syscall.EPOLL_CTL_ADD, fd, syscall.EPOLLIN|syscall.EPOLLRDHUP); e != nil {
			syscall.Close(fd)
			continue
		}
		clients[fd] = c
		log.Printf("client connected fd=%d", fd)
	}
}
func processCommands(c *Client) error {
	for len(c.in) > 0 {
		v, n, e := core.DecodeOne(c.in)
		if errors.Is(e, core.ErrNeedMoreData) {
			return nil
		}
		if e != nil {
			return e
		}
		if n <= 0 || n > len(c.in) {
			return errors.New("invalid RESP decoder offset")
		}
		arr, ok := v.([]interface{})
		if !ok {
			return errors.New("expected RESP array command")
		}
		tokens := make([]string, len(arr))
		for i, x := range arr {
			s, ok := x.(string)
			if !ok {
				return fmt.Errorf("command argument %d must be a bulk string", i)
			}
			tokens[i] = s
		}
		if len(tokens) == 0 {
			return errors.New("empty command")
		}
		cmd := &core.RedisCmd{Cmd: strings.ToUpper(tokens[0]), Args: tokens[1:]}
		var out bytes.Buffer
		if e = core.EvalAndRespond(cmd, &out); e != nil {
			msg := strings.ReplaceAll(strings.ReplaceAll(e.Error(), "\r", " "), "\n", " ")
			fmt.Fprintf(&out, "-ERR %s\r\n", msg)
		}
		c.out = append(c.out, out.Bytes()...)
		c.in = c.in[n:]
	}
	return nil
}
func readClient(c *Client) error {
	buf := make([]byte, 16*1024)
	for {
		n, e := syscall.Read(c.fd, buf)
		if n > 0 {
			c.in = append(c.in, buf[:n]...)
		}
		if e == syscall.EINTR {
			continue
		}
		if e == syscall.EAGAIN || e == syscall.EWOULDBLOCK {
			break
		}
		if e != nil {
			return e
		}
		if n == 0 {
			return errors.New("client disconnected")
		}
	}
	if len(c.in) > 4<<20 {
		return errors.New("client input exceeds 4 MB")
	}
	return processCommands(c)
}
func writeClient(c *Client) error {
	for len(c.out) > 0 {
		n, e := syscall.Write(c.fd, c.out)
		if e == syscall.EINTR {
			continue
		}
		if e == syscall.EAGAIN || e == syscall.EWOULDBLOCK {
			return nil
		}
		if e != nil {
			return e
		}
		if n == 0 {
			return errors.New("socket write returned zero")
		}
		c.out = c.out[n:]
	}
	return nil
}
func closeClient(epfd int, c *Client, clients map[int]*Client) {
	_ = ctl(epfd, syscall.EPOLL_CTL_DEL, c.fd, 0)
	_ = syscall.Close(c.fd)
	delete(clients, c.fd)
}
func RunAsyncTCPServer() error {
	if e := core.DB.SetMaxMemory(config.MaxMemory); e != nil {
		return e
	}
	stop := core.StartCleanup(time.Second)
	defer stop()
	listener, e := createListener()
	if e != nil {
		return fmt.Errorf("listen: %w", e)
	}
	defer syscall.Close(listener)
	epfd, e := syscall.EpollCreate1(syscall.EPOLL_CLOEXEC)
	if e != nil {
		return e
	}
	defer syscall.Close(epfd)
	if e = ctl(epfd, syscall.EPOLL_CTL_ADD, listener, syscall.EPOLLIN); e != nil {
		return e
	}
	clients := map[int]*Client{}
	log.Printf("listening on %s:%s", config.Host, strconv.Itoa(config.Port))
	events := make([]syscall.EpollEvent, 128)
	for {
		n, e := syscall.EpollWait(epfd, events, -1)
		if e == syscall.EINTR {
			continue
		}
		if e != nil {
			return e
		}
		for i := 0; i < n; i++ {
			fd, flags := int(events[i].Fd), events[i].Events
			if fd == listener {
				if e = acceptClients(epfd, listener, clients); e != nil {
					log.Printf("accept: %v", e)
				}
				continue
			}
			c := clients[fd]
			if c == nil {
				continue
			}
			failed := false
			if flags&syscall.EPOLLIN != 0 {
				if e = readClient(c); e != nil {
					failed = true
				}
			}
			if !failed && flags&syscall.EPOLLOUT != 0 {
				if e = writeClient(c); e != nil {
					failed = true
				}
			}
			if flags&(syscall.EPOLLERR|syscall.EPOLLHUP|syscall.EPOLLRDHUP) != 0 {
				if len(c.out) > 0 {
					_ = writeClient(c)
				}
				failed = true
			}
			if failed {
				closeClient(epfd, c, clients)
				continue
			}
			if e = updateClient(epfd, c); e != nil {
				closeClient(epfd, c, clients)
			}
		}
	}
}
