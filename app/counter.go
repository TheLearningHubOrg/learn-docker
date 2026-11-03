package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// Counter talks to Redis over its wire protocol (RESP) with nothing but the
// standard library, so the module has no third-party dependencies and the
// build stage needs no network access after the base image is pulled.
// It opens one short-lived connection per call, which is fine for a demo.
type Counter struct {
	Addr    string
	Timeout time.Duration
}

// Ping returns nil when Redis answers PONG.
func (c *Counter) Ping(ctx context.Context) error {
	reply, err := c.do(ctx, "PING")
	if err != nil {
		return err
	}
	if reply != "PONG" {
		return fmt.Errorf("unexpected PING reply %q", reply)
	}
	return nil
}

// Incr increments key and returns the new value.
func (c *Counter) Incr(ctx context.Context, key string) (int64, error) {
	reply, err := c.do(ctx, "INCR", key)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(reply, 10, 64)
}

// do sends one command as a RESP array of bulk strings and reads one reply.
// Only simple strings (+), errors (-) and integers (:) are handled, which is
// all PING and INCR return.
func (c *Counter) do(ctx context.Context, args ...string) (string, error) {
	d := net.Dialer{Timeout: c.Timeout}
	conn, err := d.DialContext(ctx, "tcp", c.Addr)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(c.Timeout))

	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(a), a)
	}
	if _, err := conn.Write([]byte(b.String())); err != nil {
		return "", err
	}

	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return "", err
	}
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return "", fmt.Errorf("empty reply")
	}
	switch line[0] {
	case '+', ':':
		return line[1:], nil
	case '-':
		return "", fmt.Errorf("redis: %s", line[1:])
	default:
		return "", fmt.Errorf("unsupported reply type %q", line[0])
	}
}
