package core_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/mannatkathuria/redis/core"
)

func execute(cmd string, args ...string) (string, error) {

	var buf bytes.Buffer

	err := core.EvalAndRespond(&core.RedisCmd{
		Cmd:  cmd,
		Args: args,
	}, &buf)

	return buf.String(), err
}

func TestSetGet(t *testing.T) {

	res, err := execute("SET", "name", "Mannat")

	if err != nil || res != "+OK\r\n" {
		t.Fatalf("SET failed: %q, %v", res, err)
	}

	res, err = execute("GET", "name")

	if err != nil || res != "$6\r\nMannat\r\n" {
		t.Fatalf("GET failed: %q, %v", res, err)
	}
}

func TestGetMissingKey(t *testing.T) {

	res, err := execute("GET", "missing-key")

	if err != nil {
		t.Fatal(err)
	}

	if res != "$-1\r\n" {
		t.Fatalf("expected null bulk string, got %q", res)
	}
}

func TestSetEX(t *testing.T) {

	res, err := execute("SET", "session", "abc123", "EX", "10")

	if err != nil || res != "+OK\r\n" {
		t.Fatalf("SET EX failed: %q, %v", res, err)
	}

	res, err = execute("TTL", "session")

	if err != nil {
		t.Fatal(err)
	}

	if res == ":-2\r\n" || res == ":-1\r\n" {
		t.Fatalf("expected expiring key, got %q", res)
	}
}

func TestTTL(t *testing.T) {

	execute("SET", "permanent", "value")

	res, err := execute("TTL", "permanent")

	if err != nil || res != ":-1\r\n" {
		t.Fatalf("expected -1, got %q", res)
	}

	res, err = execute("TTL", "nonexistent")

	if err != nil || res != ":-2\r\n" {
		t.Fatalf("expected -2, got %q", res)
	}
}

func TestDEL(t *testing.T) {

	execute("SET", "key1", "value1")
	execute("SET", "key2", "value2")

	res, err := execute("DEL", "key1", "key2", "missing")

	if err != nil || res != ":2\r\n" {
		t.Fatalf("expected 2 deleted keys, got %q", res)
	}

	res, _ = execute("GET", "key1")

	if res != "$-1\r\n" {
		t.Fatalf("key1 should not exist: %q", res)
	}
}

func TestExpirationAndCleanup(t *testing.T) {

	store := core.NewStore()

	store.Set("temporary", "value", 20*time.Millisecond)
	store.Set("permanent", "value", 0)

	time.Sleep(30 * time.Millisecond)

	if _, exists := store.Get("temporary"); exists {
		t.Fatal("expired key should not exist")
	}

	if removed := store.Cleanup(); removed != 0 {
		t.Fatalf("expected 0 remaining expired keys, got %d", removed)
	}

	if _, exists := store.Get("permanent"); !exists {
		t.Fatal("permanent key should still exist")
	}
}

func TestInvalidCommands(t *testing.T) {

	cases := []struct {
		cmd  string
		args []string
	}{
		{"SET", []string{"key"}},
		{"SET", []string{"key", "value", "PX", "1000"}},
		{"SET", []string{"key", "value", "EX", "invalid"}},
		{"GET", []string{}},
		{"TTL", []string{}},
		{"DEL", []string{}},
		{"UNKNOWN", []string{}},
	}

	for _, tc := range cases {

		_, err := execute(tc.cmd, tc.args...)

		if err == nil {
			t.Errorf("%s should have returned an error", tc.cmd)
		}
	}
}
