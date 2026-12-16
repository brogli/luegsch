// Package server implements the API (api/openapi.yaml) and guards all routes.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/ogen-go/ogen/ogenerrors"

	"luegsch/config"
	"luegsch/gitlab"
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
	Snapshot() ([]gitlab.MergeRequest, []poller.RepoStatus)
	Reconfigure(repos []string, interval time.Duration)
}

type Server struct {
	path   string
	poller Poller
	user   func(ctx context.Context) (string, error)

	mu       sync.Mutex
	cfg      config.Config
	glabUser string
	glabErr  error
}

// New serves cfg, which was loaded from path. user returns glab's authenticated user.
func New(path string, cfg config.Config, p Poller, user func(context.Context) (string, error)) *Server {
	return &Server{path: path, cfg: cfg, poller: p, user: user}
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
	mrs, statuses := s.poller.Snapshot()
	cfg := s.config()
	me, glabErr := s.glab()
	if cfg.Username != "" {
		me = cfg.Username
	}

	d := &oas.Dashboard{GlabError: oas.NilString{Null: true}}
	if errors.Is(glabErr, gitlab.ErrGlabMissing) || errors.Is(glabErr, gitlab.ErrNotAuthenticated) {
		d.GlabError = oas.NewNilString(glabErr.Error())
	}
	for _, st := range statuses {
		d.Repos = append(d.Repos, repoStatus(st))
	}
	for _, l := range cfg.Lists {
		d.Lists = append(d.Lists, oas.ListResult{Name: l.Name, MergeRequests: mergeRequests(lists.Evaluate(l, mrs, me))})
	}
	return d, nil
}

func (s *Server) GetConfig(context.Context) (*oas.Config, error) {
	c := apiConfig(s.config())
	return &c, nil
}

func (s *Server) PutConfig(_ context.Context, req *oas.Config) (*oas.Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := withEditable(s.cfg, req)
	if err := cfg.Validate(); err != nil {
		return nil, invalidError{err}
	}
	if err := config.Save(s.path, cfg); err != nil {
		return nil, err
	}
	s.cfg = cfg
	s.poller.Reconfigure(cfg.Repos, cfg.PollingInterval())
	c := apiConfig(cfg)
	return &c, nil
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

// Run checks glab's authenticated user until ctx ends.
func (s *Server) Run(ctx context.Context) {
	for {
		delay := glabOKInterval
		if s.checkGlab(ctx) != nil {
			delay = glabRetryInterval
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}

// checkGlab refreshes the cached user and error. A failed check keeps the last known user.
func (s *Server) checkGlab(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	user, err := s.user(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err == nil {
		s.glabUser = user
	}
	s.glabErr = err
	return err
}

// glab returns the cached result of the last check.
func (s *Server) glab() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.glabUser, s.glabErr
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
