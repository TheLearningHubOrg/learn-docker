// Command server is the small HTTP service that the learn-docker guide
// packages into an image. It is written to behave well inside a container:
//
//   - it reads its port from $PORT and binds every interface (":8080"),
//   - it logs JSON lines to stdout and lets Docker collect them,
//   - it shuts down cleanly on SIGTERM (what `docker stop` sends),
//   - it can probe itself with -healthcheck, because the distroless runtime
//     image has no curl or wget for a HEALTHCHECK to call.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// version is overwritten at build time:
//
//	go build -ldflags "-X main.version=1.6.0"
var version = "dev"

// Config holds everything the service reads from the environment.
type Config struct {
	Port      string // PORT, default 8080
	RedisAddr string // REDIS_ADDR, e.g. "cache:6379"; empty disables the counter
}

func configFromEnv() Config {
	cfg := Config{Port: os.Getenv("PORT"), RedisAddr: os.Getenv("REDIS_ADDR")}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	return cfg
}

func main() {
	healthcheck := flag.Bool("healthcheck", false, "probe /health on $PORT and exit 0 (healthy) or 1")
	flag.Parse()

	cfg := configFromEnv()
	if *healthcheck {
		os.Exit(probe("http://127.0.0.1:" + cfg.Port + "/health"))
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(cfg, logger); err != nil {
		logger.Error("server stopped with an error", "err", err)
		os.Exit(1)
	}
}

// run serves HTTP until SIGTERM or SIGINT arrives, then drains in-flight
// requests for up to five seconds. Docker waits ten seconds by default before
// it sends SIGKILL, so the drain finishes well inside that window.
func run(cfg Config, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           NewHandler(cfg, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", srv.Addr, "version", version, "pid", os.Getpid())
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down", "reason", "signal received")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	logger.Info("stopped cleanly")
	return nil
}

// NewHandler wires the three routes. It is exported for the tests.
func NewHandler(cfg Config, logger *slog.Logger) http.Handler {
	var counter *Counter
	if cfg.RedisAddr != "" {
		counter = &Counter{Addr: cfg.RedisAddr, Timeout: 2 * time.Second}
	}
	hostname, _ := os.Hostname() // the container ID prefix unless --hostname is set

	mux := http.NewServeMux()

	// Liveness: answers as long as the process can serve HTTP. It never
	// checks dependencies, so a Redis outage does not get the container
	// restarted in a loop.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Readiness: also checks the dependency. Compose and Kubernetes use this
	// kind of endpoint to decide whether to send traffic.
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		if counter == nil {
			writeJSON(w, http.StatusOK, map[string]string{"status": "ready", "redis": "disabled"})
			return
		}
		if err := counter.Ping(r.Context()); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not ready", "redis": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready", "redis": "up"})
	})

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		body := map[string]any{
			"message":  "Hello from a container",
			"version":  version,
			"hostname": hostname,
			"pid":      os.Getpid(),
			"visits":   nil,
		}
		if counter != nil {
			n, err := counter.Incr(r.Context(), "visits")
			if err != nil {
				logger.Warn("counter unavailable", "err", err)
				body["visits_error"] = err.Error()
			} else {
				body["visits"] = n
			}
		}
		writeJSON(w, http.StatusOK, body)
	})

	return logRequests(logger, mux)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if r.URL.Path != "/health" { // keep healthcheck noise out of the logs
			logger.Info("request", "method", r.Method, "path", r.URL.Path, "duration", time.Since(start).String())
		}
	})
}

// probe is the HEALTHCHECK command. It returns the process exit code.
func probe(url string) int {
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck:", err)
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "healthcheck: status", resp.StatusCode)
		return 1
	}
	return 0
}
