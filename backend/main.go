// luegsch serves a local, read-only dashboard of GitLab merge requests.
package main

//go:generate go tool ogen --package oas --target oas --clean --config ogen.yml ../api/openapi.yaml

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"luegsch/config"
	"luegsch/gitlab"
	"luegsch/poller"
	"luegsch/server"
	"luegsch/web"
)

const (
	fetchTimeout = 5 * time.Minute
	callGap      = 2 * time.Second // POLL-7
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	configPath := flag.String("config", "config.toml", "path to config.toml (CFG-1)")
	flag.Parse()
	cfg, err := config.Load(*configPath)
	if err != nil {
		return err
	}
	glab := gitlab.Client{Gate: &gitlab.Gate{Gap: callGap}}
	var s *server.Server
	fetch := func(ctx context.Context, repo string) ([]gitlab.MergeRequest, error) {
		if err := s.CheckRepoHost(repo); err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
		defer cancel()
		return glab.Fetch(ctx, repo)
	}
	discover := func(ctx context.Context) ([]string, error) {
		me, err := s.Me()
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
		defer cancel()
		return glab.Discover(ctx, me)
	}
	p := poller.New(fetch, discover, func() { s.Changed() }, cfg.RepoPaths(), cfg.PollingInterval())
	s = server.New(*configPath, cfg, p, glab, version)
	s.CheckGlab(context.Background()) // know "me" before the first request (ARCH-6)
	handler, err := server.Handler(s, cfg.Port, web.Handler())
	if err != nil {
		return err
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", cfg.Port))
	if err != nil {
		return err
	}
	fmt.Printf("luegsch running at http://127.0.0.1:%d\n", cfg.Port)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go p.Run(ctx)
	go s.Run(ctx)

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		// Requests end with ctx, so an open event stream (REF-2) does not hold up the shutdown.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
