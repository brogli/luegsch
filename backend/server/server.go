// Package server implements the API (api/openapi.yaml) and guards all routes.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/ogen-go/ogen/ogenerrors"

	"luegsch/config"
	"luegsch/lists"
	"luegsch/oas"
	"luegsch/poller"
)

// Run rechecks glab's authenticated user often while failing, so a fixed glab
// clears the error banner without a restart (ERR-1), and rarely once it works.
const (
	glabRetryInterval = 15 * time.Second
	glabOKInterval    = 5 * time.Minute
)

type Poller interface {
	Snapshot() poller.Snapshot
	Reconfigure(repos []string, interval time.Duration)
	Rediscover()
}

// Glab is what the server needs from the glab CLI.
type Glab interface {
	User(ctx context.Context) (string, error)
	Host(ctx context.Context) (string, error)
}

type Server struct {
	path   string
	poller Poller
	cli    Glab
	ver    string

	mu       sync.Mutex
	cfg      config.Config
	glabUser string
	glabHost string // "": unknown
	glabErr  error
}

// New serves cfg, which was loaded from path. version is shown in the dashboard (VER-3).
func New(path string, cfg config.Config, p Poller, glab Glab, version string) *Server {
	return &Server{path: path, cfg: cfg, poller: p, cli: glab, ver: version}
}

// Handler routes /api to the API and everything else to static.
// Only requests addressed to the server's own local address get through (SEC-1).
func Handler(s *Server, port int, static http.Handler) (http.Handler, error) {
	api, err := oas.NewServer(s,
		oas.WithNotFound(func(w http.ResponseWriter, _ *http.Request) { writeProblem(w, http.StatusNotFound) }),
		oas.WithMethodNotAllowed(func(w http.ResponseWriter, _ *http.Request, allowed string) {
			w.Header().Set("Allow", allowed)
			writeProblem(w, http.StatusMethodNotAllowed)
		}),
	)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	mux.Handle("/", static)

	p := strconv.Itoa(port)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1:"+p && r.Host != "localhost:"+p {
			writeProblem(w, http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	}), nil
}

func (s *Server) GetDashboard(ctx context.Context) (*oas.Dashboard, error) {
	snap := s.poller.Snapshot()
	cfg := s.config()
	me, glabErr := s.meAndGlabErr()

	d := &oas.Dashboard{Version: s.ver, GlabError: oas.NilString{Null: true}, DiscoveryError: oas.NilString{Null: true}, Status: oas.NilStatusEvent{Null: true}}
	if glabErr != nil {
		d.GlabError = oas.NewNilString(glabErr.Error())
	}
	if snap.DiscoveryErr != nil {
		d.DiscoveryError = oas.NewNilString(snap.DiscoveryErr.Error())
	}
	if snap.Event != nil {
		d.Status = oas.NewNilStatusEvent(statusEvent(*snap.Event))
	}
	for _, st := range snap.Statuses {
		d.Repos = append(d.Repos, repoStatus(st))
	}
	for _, l := range cfg.Lists {
		d.Lists = append(d.Lists, oas.ListResult{Name: l.Name, MergeRequests: mergeRequests(lists.Evaluate(l, snap.MRs, me))})
	}
	return d, nil
}

func (s *Server) GetConfig(context.Context) (*oas.Config, error) {
	c := apiConfig(s.config())
	return &c, nil
}

func (s *Server) PutConfig(ctx context.Context, req *oas.Config) (*oas.Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := withEditable(s.cfg, req)
	if err := cfg.Validate(); err != nil {
		return nil, invalidError{err}
	}
	if err := s.checkHost(cfg.Repos); err != nil {
		return nil, err
	}
	if err := config.Save(s.path, cfg); err != nil {
		return nil, err
	}
	usernameChanged := cfg.Username != s.cfg.Username
	s.cfg = cfg
	if usernameChanged {
		s.poller.Rediscover() // "me" changed (ARCH-6)
	}
	s.poller.Reconfigure(cfg.RepoPaths(), cfg.PollingInterval())
	c := apiConfig(cfg)
	return &c, nil
}

// checkHost rejects repos outside glab's default host (ARCH-7, MR-17). Caller holds mu.
func (s *Server) checkHost(repos []string) error {
	if s.glabHost == "" {
		return nil // CheckRepoHost keeps such repos from being polled until the host is known
	}
	for _, r := range repos {
		if host, _, _ := config.ParseRepoURL(r); host != s.glabHost {
			return invalidError{fmt.Errorf("repo %q is not on glab's host %s", r, s.glabHost)}
		}
	}
	return nil
}

// CheckRepoHost fails for a manually added repo whose URL is not on glab's host (ARCH-7, MR-17).
// Discovered repos are not in the config and always live on glab's host.
func (s *Server) CheckRepoHost(repo string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.cfg.Repos {
		host, path, _ := config.ParseRepoURL(r)
		if path != repo {
			continue
		}
		if s.glabHost == "" {
			return errors.New("glab's host is unknown")
		}
		if host != s.glabHost {
			return fmt.Errorf("repo is not on glab's host %s", s.glabHost)
		}
	}
	return nil
}

// NewError maps every error to a problem. Internal details are logged, not sent (API-5).
func (s *Server) NewError(_ context.Context, err error) *oas.ProblemStatusCode {
	code := ogenerrors.ErrorCode(err)
	if errors.As(err, new(invalidError)) {
		code = http.StatusBadRequest
	}
	p := problem(code)
	if code >= http.StatusInternalServerError {
		slog.Error("request failed", "err", err)
	} else {
		p.Detail = oas.NewOptString(err.Error())
	}
	return &oas.ProblemStatusCode{StatusCode: code, Response: p}
}

// invalidError marks input the client must fix.
type invalidError struct{ error }

func (s *Server) config() config.Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

// Me returns "me": the configured username, else glab's authenticated user (ARCH-6).
func (s *Server) Me() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg.Username != "" {
		return s.cfg.Username, nil
	}
	return s.glabUser, s.glabErr
}

// meAndGlabErr returns "me" and glab's last check error in one read.
func (s *Server) meAndGlabErr() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg.Username != "" {
		return s.cfg.Username, s.glabErr
	}
	return s.glabUser, s.glabErr
}

// Run rechecks glab's authenticated user until ctx ends. Call CheckGlab first so the user is known before serving.
func (s *Server) Run(ctx context.Context) {
	for {
		delay := glabOKInterval
		if _, err := s.meAndGlabErr(); err != nil {
			delay = glabRetryInterval
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		s.CheckGlab(ctx)
	}
}

// CheckGlab refreshes the cached user, host and error. A failed check keeps the last known user and host.
func (s *Server) CheckGlab(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	user, err := s.cli.User(ctx)
	var host string
	if err == nil {
		host, _ = s.cli.Host(ctx) // on failure the host stays unknown
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err == nil {
		s.glabUser = user
		if host != "" {
			s.glabHost = host
		}
	}
	recovered := err == nil && s.glabErr != nil
	s.glabErr = err
	if recovered {
		s.poller.Rediscover() // the failed discovery would otherwise wait for the next interval (DISC-2)
	}
}

func problem(code int) oas.Problem {
	return oas.Problem{Title: http.StatusText(code), Status: code}
}

func writeProblem(w http.ResponseWriter, code int) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(code)
	p := problem(code)
	_ = json.NewEncoder(w).Encode(&p)
}
