package core_test

import (
	"reflect"
	"testing"

	"github.com/mannatkathuria/redis/core"
)

func TestSimpleStringDecode(t *testing.T) {

	cases := map[string]string{
		"+OK\r\n":          "OK",
		"+PONG\r\n":        "PONG",
		"+Hello World\r\n": "Hello World",
	}

	for input, expected := range cases {
		t.Run(input, func(t *testing.T) {
			value, err := core.Decode([]byte(input))

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if value != expected {
				t.Errorf("expected %q, got %q", expected, value)
			}
		})
	}
}

func TestErrorDecode(t *testing.T) {

	cases := map[string]string{
		"-ERR unknown command\r\n":                      "ERR unknown command",
		"-WRONGTYPE Operation against a wrong type\r\n": "WRONGTYPE Operation against a wrong type",
	}

	for input, expected := range cases {
		t.Run(input, func(t *testing.T) {
			value, err := core.Decode([]byte(input))

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if value != expected {
				t.Errorf("expected %q, got %q", expected, value)
			}
		})
	}
}

func TestIntegerDecode(t *testing.T) {

	cases := map[string]int64{
		":0\r\n":      0,
		":100\r\n":    100,
		":-10\r\n":    -10,
		":123456\r\n": 123456,
	}

	for input, expected := range cases {
		t.Run(input, func(t *testing.T) {
			value, err := core.Decode([]byte(input))

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if value != expected {
				t.Errorf("expected %d, got %v", expected, value)
			}
		})
	}
}

func TestBulkStringDecode(t *testing.T) {

	cases := map[string]string{
		"$5\r\nhello\r\n":        "hello",
		"$5\r\nworld\r\n":        "world",
		"$0\r\n\r\n":             "",
		"$11\r\nhello world\r\n": "hello world",
	}

	for input, expected := range cases {
		t.Run(input, func(t *testing.T) {
			value, err := core.Decode([]byte(input))

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if value != expected {
				t.Errorf("expected %q, got %q", expected, value)
			}
		})
	}
}

func TestArrayDecode(t *testing.T) {

	cases := []struct {
		input    string
		expected []interface{}
	}{
		{
			input: "*2\r\n+OK\r\n+PONG\r\n",
			expected: []interface{}{
				"OK",
				"PONG",
			},
		},
		{
			input: "*3\r\n:1\r\n:2\r\n:3\r\n",
			expected: []interface{}{
				int64(1),
				int64(2),
				int64(3),
			},
		},
		{
			input: "*2\r\n$5\r\nhello\r\n$5\r\nworld\r\n",
			expected: []interface{}{
				"hello",
				"world",
			},
		},
		{
			input:    "*0\r\n",
			expected: []interface{}{},
		},
		{
			input: "*2\r\n+OK\r\n*2\r\n:1\r\n:2\r\n",
			expected: []interface{}{
				"OK",
				[]interface{}{
					int64(1),
					int64(2),
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			value, err := core.Decode([]byte(tc.input))

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(value, tc.expected) {
				t.Errorf("expected %#v, got %#v", tc.expected, value)
			}
		})
	}
}

func TestEmptyInput(t *testing.T) {

	_, err := core.Decode([]byte{})

	if err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestUnknownDataType(t *testing.T) {

	_, err := core.Decode([]byte("?hello\r\n"))

	if err == nil {
		t.Fatal("expected error for unknown RESP type")
	}
}
