package server

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/mannatkathuria/redis/config"
	"github.com/mannatkathuria/redis/core"
)

type Client struct {
	fd  int
	in  []byte
	out []byte
}

func createListener() (int, error) {

	ip := net.ParseIP(config.Host).To4()
	if ip == nil {
		return -1, fmt.Errorf("epoll server currently supports IPv4 only")
	}

	fd, err := syscall.Socket(
		syscall.AF_INET,
		syscall.SOCK_STREAM|syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC,
		0,
	)
	if err != nil {
		return -1, err
	}

	addr := &syscall.SockaddrInet4{
		Port: config.Port,
	}

	copy(addr.Addr[:], ip)

	if err := syscall.SetsockoptInt(
		fd,
		syscall.SOL_SOCKET,
		syscall.SO_REUSEADDR,
		1,
	); err != nil {
		syscall.Close(fd)
		return -1, err
	}

	if err := syscall.Bind(fd, addr); err != nil {
		syscall.Close(fd)
		return -1, err
	}

	if err := syscall.Listen(fd, 128); err != nil {
		syscall.Close(fd)
		return -1, err
	}

	return fd, nil
}

func addEpoll(epfd, fd int, events uint32) error {

	event := &syscall.EpollEvent{
		Events: events,
		Fd:     int32(fd),
	}

	return syscall.EpollCtl(epfd, syscall.EPOLL_CTL_ADD, fd, event)
}

func modifyEpoll(epfd int, c *Client) error {

	events := uint32(syscall.EPOLLIN | syscall.EPOLLRDHUP)

	if len(c.out) > 0 {
		events |= syscall.EPOLLOUT
	}

	event := &syscall.EpollEvent{
		Events: events,
		Fd:     int32(c.fd),
	}

	return syscall.EpollCtl(epfd, syscall.EPOLL_CTL_MOD, c.fd, event)
}

func acceptClients(epfd, listener int, clients map[int]*Client) error {

	for {

		fd, _, err := syscall.Accept4(
			listener,
			syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC,
		)

		if err == syscall.EAGAIN || err == syscall.EWOULDBLOCK {
			return nil
		}

		if err == syscall.EINTR {
			continue
		}

		if err != nil {
			return err
		}

		client := &Client{
			fd: fd,
		}

		if err := addEpoll(
			epfd,
			fd,
			syscall.EPOLLIN|syscall.EPOLLRDHUP,
		); err != nil {
			syscall.Close(fd)
			continue
		}

		clients[fd] = client

		log.Printf("client connected: fd=%d", fd)
	}
}

// Process all complete RESP commands currently in the input buffer.
func processCommands(c *Client) error {

	for len(c.in) > 0 {

		value, consumed, err := core.DecodeOne(c.in)

		if err != nil {

			if errors.Is(err, core.ErrNeedMoreData) {
				return nil
			}

			return err
		}

		if consumed <= 0 || consumed > len(c.in) {
			return fmt.Errorf("invalid RESP decoder offset")
		}

		elements, ok := value.([]interface{})
		if !ok {
			return fmt.Errorf("expected RESP array")
		}

		tokens := make([]string, len(elements))

		for i, element := range elements {

			s, ok := element.(string)
			if !ok {
				return fmt.Errorf("command argument %d is not a string", i)
			}

			tokens[i] = s
		}

		if len(tokens) == 0 {
			return fmt.Errorf("empty command")
		}

		cmd := &core.RedisCmd{
			Cmd:  strings.ToUpper(tokens[0]),
			Args: tokens[1:],
		}

		// The evaluator writes into the client's output buffer.
		var response bytes.Buffer

		if err := core.AsyncEvalAndRespond(cmd, &response); err != nil {
			fmt.Fprintf(&response, "-ERR %s\r\n", err.Error())
		}

		c.out = append(c.out, response.Bytes()...)

		c.in = c.in[consumed:]
	}

	return nil
}

func readClient(c *Client) error {

	buf := make([]byte, 4096)

	for {

		n, err := syscall.Read(c.fd, buf)

		if n > 0 {
			c.in = append(c.in, buf[:n]...)
		}

		if err == syscall.EINTR {
			continue
		}

		if err == syscall.EAGAIN || err == syscall.EWOULDBLOCK {
			break
		}

		if err != nil {
			return err
		}

		if n == 0 {
			return fmt.Errorf("client disconnected")
		}
	}

	if len(c.in) > 1024*1024 {
		return fmt.Errorf("client input exceeds 1 MB")
	}

	return processCommands(c)
}

func writeClient(c *Client) error {

	for len(c.out) > 0 {

		n, err := syscall.Write(c.fd, c.out)

		if err == syscall.EINTR {
			continue
		}

		if err == syscall.EAGAIN || err == syscall.EWOULDBLOCK {
			return nil
		}

		if err != nil {
			return err
		}

		if n == 0 {
			return fmt.Errorf("socket write returned zero")
		}

		c.out = c.out[n:]
	}

	return nil
}

func closeClient(epfd int, c *Client, clients map[int]*Client) {

	log.Printf("client disconnected: fd=%d", c.fd)

	syscall.EpollCtl(epfd, syscall.EPOLL_CTL_DEL, c.fd, nil)
	syscall.Close(c.fd)

	delete(clients, c.fd)
}

func RunAsyncTCPServer() {

	stopCleanup := core.StartCleanup(time.Second)
	defer stopCleanup()

	listener, err := createListener()
	if err != nil {
		log.Fatalf("failed to create listener: %v", err)
	}
	defer syscall.Close(listener)

	epfd, err := syscall.EpollCreate1(syscall.EPOLL_CLOEXEC)
	if err != nil {
		log.Fatalf("failed to create epoll: %v", err)
	}
	defer syscall.Close(epfd)

	if err := addEpoll(epfd, listener, syscall.EPOLLIN); err != nil {
		log.Fatalf("failed to register listener: %v", err)
	}

	clients := make(map[int]*Client)

	log.Printf(
		"epoll server listening on %s",
		net.JoinHostPort(config.Host, strconv.Itoa(config.Port)),
	)

	events := make([]syscall.EpollEvent, 128)

	for {

		n, err := syscall.EpollWait(epfd, events, -1)

		if err == syscall.EINTR {
			continue
		}

		if err != nil {
			log.Printf("epoll wait error: %v", err)
			continue
		}

		for i := 0; i < n; i++ {

			fd := int(events[i].Fd)
			flags := events[i].Events

			// New connection available.
			if fd == listener {

				if err := acceptClients(epfd, listener, clients); err != nil {
					log.Printf("accept error: %v", err)
				}

				continue
			}

			c, exists := clients[fd]
			if !exists {
				continue
			}

			failed := false

			if flags&syscall.EPOLLIN != 0 {

				if err := readClient(c); err != nil {
					log.Printf("read error: %v", err)
					failed = true
				}
			}

			if !failed && flags&syscall.EPOLLOUT != 0 {

				if err := writeClient(c); err != nil {
					log.Printf("write error: %v", err)
					failed = true
				}
			}

			if !failed && flags&(syscall.EPOLLERR|syscall.EPOLLHUP|syscall.EPOLLRDHUP) != 0 {
				failed = true
			}

			if failed {
				closeClient(epfd, c, clients)
				continue
			}

			if err := modifyEpoll(epfd, c); err != nil {
				log.Printf("epoll modification error: %v", err)
				closeClient(epfd, c, clients)
			}
		}
	}
}
