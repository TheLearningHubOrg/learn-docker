package main

import (
	"bufio"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func quietLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func get(t *testing.T, h http.Handler, path string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("GET %s: body is not JSON: %v (%q)", path, err, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("GET %s: Content-Type = %q", path, ct)
	}
	return rec.Code, body
}

// fakeRedis answers PING with +PONG and INCR with an increasing integer.
func fakeRedis(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	var n atomic.Int64
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				r := bufio.NewReader(c)
				header, _ := r.ReadString('\n') // *N
				parts := 0
				if len(header) > 1 {
					parts = int(header[1] - '0')
				}
				var args []string
				for i := 0; i < parts; i++ {
					_, _ = r.ReadString('\n') // $len
					v, _ := r.ReadString('\n')
					args = append(args, strings.TrimRight(v, "\r\n"))
				}
				switch {
				case len(args) > 0 && args[0] == "PING":
					io.WriteString(c, "+PONG\r\n")
				case len(args) > 1 && args[0] == "INCR":
					io.WriteString(c, ":"+strconv.FormatInt(n.Add(1), 10)+"\r\n")
				default:
					io.WriteString(c, "-ERR unknown command\r\n")
				}
			}(conn)
		}
	}()
	return ln.Addr().String()
}

func TestHealthIsAlwaysOK(t *testing.T) {
	h := NewHandler(Config{Port: "0", RedisAddr: "127.0.0.1:1"}, quietLogger())
	code, body := get(t, h, "/health")
	if code != http.StatusOK || body["status"] != "ok" {
		t.Fatalf("/health = %d %v, want 200 ok even when Redis is down", code, body)
	}
}

func TestRootWithoutRedis(t *testing.T) {
	h := NewHandler(Config{Port: "0"}, quietLogger())
	code, body := get(t, h, "/")
	if code != http.StatusOK {
		t.Fatalf("/ = %d", code)
	}
	if body["version"] != version || body["visits"] != nil {
		t.Fatalf("unexpected body %v", body)
	}
}

func TestReadyWithoutRedis(t *testing.T) {
	h := NewHandler(Config{Port: "0"}, quietLogger())
	code, body := get(t, h, "/ready")
	if code != http.StatusOK || body["redis"] != "disabled" {
		t.Fatalf("/ready = %d %v", code, body)
	}
}

func TestReadyFailsWhenRedisIsDown(t *testing.T) {
	h := NewHandler(Config{Port: "0", RedisAddr: "127.0.0.1:1"}, quietLogger())
	code, _ := get(t, h, "/ready")
	if code != http.StatusServiceUnavailable {
		t.Fatalf("/ready = %d, want 503", code)
	}
}

func TestVisitsCountWithRedis(t *testing.T) {
	h := NewHandler(Config{Port: "0", RedisAddr: fakeRedis(t)}, quietLogger())
	if code, body := get(t, h, "/ready"); code != http.StatusOK || body["redis"] != "up" {
		t.Fatalf("/ready = %d %v", code, body)
	}
	_, first := get(t, h, "/")
	_, second := get(t, h, "/")
	if first["visits"] != float64(1) || second["visits"] != float64(2) {
		t.Fatalf("visits = %v then %v, want 1 then 2", first["visits"], second["visits"])
	}
}

func TestUnknownPathIs404(t *testing.T) {
	h := NewHandler(Config{Port: "0"}, quietLogger())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("/nope = %d, want 404", rec.Code)
	}
}

func TestProbe(t *testing.T) {
	srv := httptest.NewServer(NewHandler(Config{Port: "0"}, quietLogger()))
	defer srv.Close()
	if code := probe(srv.URL + "/health"); code != 0 {
		t.Fatalf("probe(healthy) = %d, want 0", code)
	}
	if code := probe(srv.URL + "/missing"); code != 1 {
		t.Fatalf("probe(404) = %d, want 1", code)
	}
	if code := probe("http://127.0.0.1:1/health"); code != 1 {
		t.Fatalf("probe(refused) = %d, want 1", code)
	}
}

func TestConfigDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("REDIS_ADDR", "")
	if cfg := configFromEnv(); cfg.Port != "8080" || cfg.RedisAddr != "" {
		t.Fatalf("configFromEnv() = %+v", cfg)
	}
}
