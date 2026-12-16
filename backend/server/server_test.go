package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"luegsch/config"
	"luegsch/gitlab"
	"luegsch/oas"
	"luegsch/poller"
)

type fakePoller struct {
	mrs   []gitlab.MergeRequest
	repos []string
}

func (f *fakePoller) Status() (*poller.Event, error) {
	return &poller.Event{Kind: "polled", Repo: "g/p", At: time.Now()}, errors.New("discovery boom")
}

type fakeGlab struct {
	user    string
	userErr error
	host    string
}

func (f fakeGlab) User(context.Context) (string, error) { return f.user, f.userErr }
func (f fakeGlab) Host(context.Context) (string, error) { return f.host, nil }

func (f *fakePoller) Snapshot() ([]gitlab.MergeRequest, []poller.RepoStatus) {
	return f.mrs, []poller.RepoStatus{{Name: "g/p", Source: poller.Discovered, LastUpdated: time.Now()}}
}

func (f *fakePoller) Reconfigure(repos []string, _ time.Duration) { f.repos = repos }

func newHandler(t *testing.T, path string, cfg config.Config, p Poller, user string, userErr error) http.Handler {
	t.Helper()
	s := New(path, cfg, p, fakeGlab{user, userErr, "gitlab.com"}, "1.2.3-abc")
	s.CheckGlab(context.Background())
	h, err := Handler(s, cfg.Port, http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func do(h http.Handler, method, host, target, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Host = host
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestHostCheck_SEC1(t *testing.T) {
	h := newHandler(t, "", config.Default(), &fakePoller{}, "me", nil)
	for host, want := range map[string]int{
		"127.0.0.1:8484":    200,
		"localhost:8484":    200,
		"localhost":         403,
		"127.0.0.1:9999":    403,
		"evil.example":      403,
		"evil.example:8484": 403,
	} {
		if got := do(h, "GET", host, "/api/config", "").Code; got != want {
			t.Errorf("host %q: status %d, want %d", host, got, want)
		}
	}
}

func TestPutConfigInvalid_API5(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	h := newHandler(t, path, config.Default(), &fakePoller{}, "me", nil)
	for name, body := range map[string]string{
		"config.Validate": `{"username":"","pollingIntervalSeconds":60,"repos":["https://gitlab.com/no-project"],"lists":[]}`,
		"schema":          `{"username":"","pollingIntervalSeconds":0,"repos":[],"lists":[]}`,
		"malformed":       `{`,
	} {
		w := do(h, "PUT", "localhost:8484", "/api/config", body)
		if w.Code != 400 || w.Header().Get("Content-Type") != "application/problem+json" {
			t.Errorf("%s: status %d %s, want 400 problem", name, w.Code, w.Header().Get("Content-Type"))
		}
	}
	w := do(h, "PUT", "localhost:8484", "/api/config", `{"username":"","pollingIntervalSeconds":60,"repos":["https://gitlab.com/no-project"],"lists":[]}`)
	if !strings.Contains(w.Body.String(), "repo") {
		t.Errorf("detail does not name the problem: %s", w.Body)
	}
}

func TestMR17_PutConfigRejectsOtherHost(t *testing.T) {
	h := newHandler(t, filepath.Join(t.TempDir(), "config.toml"), config.Default(), &fakePoller{}, "me", nil)
	w := do(h, "PUT", "localhost:8484", "/api/config", `{"username":"","pollingIntervalSeconds":60,"repos":["https://other.example/g/p"],"lists":[]}`)
	if w.Code != 400 || !strings.Contains(w.Body.String(), "gitlab.com") {
		t.Errorf("status %d: %s", w.Code, w.Body)
	}
}

func TestPutConfigInternalError_API5(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing-dir", "config.toml")
	h := newHandler(t, path, config.Default(), &fakePoller{}, "me", nil)
	w := do(h, "PUT", "localhost:8484", "/api/config", `{"username":"","pollingIntervalSeconds":60,"repos":[],"lists":[]}`)
	var p oas.Problem
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if w.Code != 500 || p.Detail.Set || strings.Contains(w.Body.String(), "missing-dir") {
		t.Errorf("status %d, body %s: want 500 without details", w.Code, w.Body)
	}
}

func TestPutConfig_CFG4_CFG6(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	cfg := config.Default()
	cfg.Port = 9000
	fp := &fakePoller{}
	h := newHandler(t, path, cfg, fp, "me", nil)
	w := do(h, "PUT", "localhost:9000", "/api/config", `{"username":"bob","pollingIntervalSeconds":30,"repos":["https://gitlab.com/g/p"],"lists":[]}`)
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	saved, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Port != 9000 || saved.Username != "bob" || len(saved.Repos) != 1 {
		t.Errorf("saved %+v", saved)
	}
	if len(fp.repos) != 1 || fp.repos[0] != "g/p" {
		t.Errorf("poller not reconfigured: %v", fp.repos)
	}
}

func TestDashboard_MR2_ARCH6_ERR1(t *testing.T) {
	fp := &fakePoller{mrs: []gitlab.MergeRequest{
		{Repo: "g/p", IID: 1, Reviewers: []string{"alice"}},
		{Repo: "g/p", IID: 2, Reviewers: []string{"bob"}},
	}}
	cfg := config.Default()
	cfg.Lists = []config.List{{Name: "mine", Conditions: []config.Condition{{Fact: config.Reviewer, User: "me"}}}}

	for _, tc := range []struct {
		username, glabUser string
		glabErr            error
		wantIID            int
		wantGlabErr        bool
	}{
		{"", "alice", nil, 1, false},
		{"bob", "alice", nil, 2, false},
		{"bob", "", fmt.Errorf("%w: 401", gitlab.ErrNotAuthenticated), 2, true},
		{"bob", "", errors.New("glab: boom"), 2, true}, // any failure, not just auth (ERR-1)
	} {
		cfg.Username = tc.username
		h := newHandler(t, "", cfg, fp, tc.glabUser, tc.glabErr)
		w := do(h, "GET", "127.0.0.1:8484", "/api/dashboard", "")
		var d oas.Dashboard
		if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
			t.Fatalf("%d: %v: %s", w.Code, err, w.Body)
		}
		mrs := d.Lists[0].MergeRequests
		if len(mrs) != 1 || mrs[0].Iid != tc.wantIID {
			t.Errorf("%+v: got %+v, want MR %d", tc, mrs, tc.wantIID)
		}
		if d.GlabError.Null == tc.wantGlabErr {
			t.Errorf("%+v: glabError %+v", tc, d.GlabError)
		}
		if len(d.Repos) != 1 || d.Repos[0].LastUpdated.Null || d.Repos[0].Source != oas.RepoStatusSourceDiscovered {
			t.Errorf("repos %+v", d.Repos)
		}
		// MR-8, DISC-4, VER-3
		if d.Status.Null || d.Status.Value.Kind != oas.StatusEventKindPolled || d.Status.Value.Repo.Value != "g/p" ||
			d.DiscoveryError.Null || d.Version != "1.2.3-abc" {
			t.Errorf("status %+v, discoveryError %+v, version %q", d.Status, d.DiscoveryError, d.Version)
		}
	}
}

func TestUnknownAPIRoute(t *testing.T) {
	h := newHandler(t, "", config.Default(), &fakePoller{}, "me", nil)
	for _, w := range []*httptest.ResponseRecorder{
		do(h, "GET", "localhost:8484", "/api/nope", ""),
		do(h, "DELETE", "localhost:8484", "/api/config", ""),
	} {
		if w.Header().Get("Content-Type") != "application/problem+json" {
			t.Errorf("status %d: content type %q", w.Code, w.Header().Get("Content-Type"))
		}
	}
}
