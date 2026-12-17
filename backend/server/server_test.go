package server

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"luegsch/config"
	"luegsch/gitlab"
	"luegsch/oas"
	"luegsch/poller"
)

type fakePoller struct {
	mrs          []gitlab.MergeRequest
	repos        []string
	rediscovered int
	revision     int
}

type fakeGlab struct {
	user    string
	userErr error
	host    string
}

func (f fakeGlab) User(context.Context) (string, error) { return f.user, f.userErr }
func (f fakeGlab) Host(context.Context) (string, error) { return f.host, nil }

func (f *fakePoller) Snapshot() poller.Snapshot {
	return poller.Snapshot{
		MRs:          f.mrs,
		Statuses:     []poller.RepoStatus{{Name: "g/p", Source: poller.Discovered, LastUpdated: time.Now()}},
		Event:        &poller.Event{Kind: poller.Polled, Repo: "g/p", At: time.Now()},
		DiscoveryErr: errors.New("discovery boom"),
		Revision:     f.revision,
	}
}

func (f *fakePoller) Rediscover() { f.rediscovered++ }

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
	cfg.Lists = []config.List{{Name: "mine", Groups: []config.Group{{Conditions: []config.Condition{{Fact: config.Reviewer, User: "me"}}}}}}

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

func TestDISC2_ARCH6_RediscoverOnGlabRecoveryAndUsernameChange(t *testing.T) {
	p := &fakePoller{}
	cli := &flakyGlab{err: errors.New("down")}
	s := New(filepath.Join(t.TempDir(), "config.toml"), config.Default(), p, cli, "v")
	s.CheckGlab(context.Background())
	if p.rediscovered != 0 {
		t.Fatalf("rediscovered while failing: %d", p.rediscovered)
	}
	cli.err = nil
	s.CheckGlab(context.Background())
	if p.rediscovered != 1 {
		t.Errorf("after recovery: %d, want 1", p.rediscovered)
	}
	s.CheckGlab(context.Background())
	if p.rediscovered != 1 {
		t.Errorf("rediscovered without a recovery: %d", p.rediscovered)
	}
	if _, err := s.PutConfig(context.Background(), &oas.Config{Username: "bob", PollingIntervalSeconds: 60}); err != nil {
		t.Fatal(err)
	}
	if p.rediscovered != 2 {
		t.Errorf("after username change: %d, want 2", p.rediscovered)
	}
}

type flakyGlab struct {
	err  error
	user string // "me" if empty
}

func (f *flakyGlab) User(context.Context) (string, error) { return cmp.Or(f.user, "me"), f.err }
func (f *flakyGlab) Host(context.Context) (string, error) { return "gitlab.com", nil }

func TestMR17_ARCH7_RepoHostBlocksPolling(t *testing.T) {
	cfg := config.Default()
	cfg.Repos = []string{"https://other.example/g/p", "https://gitlab.com/g/q"}
	s := New(filepath.Join(t.TempDir(), "config.toml"), cfg, &fakePoller{}, fakeGlab{user: "me"}, "v") // host unknown
	s.CheckGlab(context.Background())
	if err := s.CheckRepoHost("g/p"); err == nil {
		t.Error("polling allowed while the host is unknown")
	}
	s.cli = fakeGlab{user: "me", host: "gitlab.com"}
	s.CheckGlab(context.Background())
	if err := s.CheckRepoHost("g/p"); err == nil || !strings.Contains(err.Error(), "gitlab.com") {
		t.Errorf("other-host repo: %v", err)
	}
	if err := s.CheckRepoHost("g/q"); err != nil {
		t.Errorf("same-host repo: %v", err)
	}
	if err := s.CheckRepoHost("discovered/repo"); err != nil {
		t.Errorf("discovered repo: %v", err)
	}
}

func TestMR17_PutConfigAcceptsReposWhileHostUnknown(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "config.toml"), config.Default(), &fakePoller{}, fakeGlab{user: "me"}, "v")
	s.CheckGlab(context.Background())
	if _, err := s.PutConfig(context.Background(), &oas.Config{PollingIntervalSeconds: 60, Repos: []string{"https://gitlab.com/g/p"}}); err != nil {
		t.Fatalf("settings must stay editable while glab fails: %v", err)
	}
	if err := s.CheckRepoHost("g/p"); err == nil {
		t.Error("polling allowed while the host is unknown")
	}
}

// The stream sends the status on connect and after every change; its revision moves only
// when the lists may have changed, and matches the dashboard's.
func TestEvents_REF2_REF3(t *testing.T) {
	p := &fakePoller{revision: 5}
	cli := &flakyGlab{}
	s := New(filepath.Join(t.TempDir(), "config.toml"), config.Default(), p, cli, "v")
	s.CheckGlab(context.Background())
	h, err := Handler(s, 8484, http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/events", nil)
	req.Host = "127.0.0.1:8484" // SEC-1
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("status %d, content type %q", res.StatusCode, ct)
	}
	lines := bufio.NewScanner(res.Body)
	next := func() oas.DashboardStatus {
		t.Helper()
		for lines.Scan() {
			data, ok := strings.CutPrefix(lines.Text(), "data:")
			if !ok {
				continue // blank lines and keep-alive comments
			}
			var st oas.DashboardStatus
			if err := json.Unmarshal([]byte(data), &st); err != nil {
				t.Fatalf("%v: %s", err, data)
			}
			return st
		}
		t.Fatalf("stream ended: %v", lines.Err())
		return oas.DashboardStatus{}
	}

	first := next()
	if first.Status.Null || first.Status.Value.Repo.Value != "g/p" || first.DiscoveryError.Null || !first.GlabError.Null || len(first.Repos) != 1 {
		t.Errorf("status on connect: %+v", first)
	}

	cli.err = errors.New("glab: boom") // a banner appears (ERR-1): pushed, lists untouched
	s.CheckGlab(context.Background())
	if got := next(); got.GlabError.Null || got.Revision != first.Revision || got.ConfigRevision != first.ConfigRevision {
		t.Errorf("after a glab error: %+v, want the error and the revisions of %+v", got, first)
	}

	p.revision++ // the poller saw MRs change
	s.Changed()
	polled := next()
	if polled.Revision <= first.Revision || polled.ConfigRevision != first.ConfigRevision {
		t.Errorf("after the MRs changed: %+v, want a revision above %d and config revision %d", polled, first.Revision, first.ConfigRevision)
	}

	if _, err := s.PutConfig(context.Background(), &oas.Config{PollingIntervalSeconds: 60, Lists: []oas.List{}}); err != nil {
		t.Fatal(err)
	}
	saved := next()
	if saved.Revision <= polled.Revision || saved.ConfigRevision <= polled.ConfigRevision {
		t.Errorf("after the lists were edited: %+v, want both revisions above those of %+v", saved, polled)
	}

	if _, err := s.PutConfig(context.Background(), &oas.Config{PollingIntervalSeconds: 30, Lists: []oas.List{}}); err != nil {
		t.Fatal(err)
	}
	interval := next()
	if interval.Revision != saved.Revision || interval.ConfigRevision <= saved.ConfigRevision {
		t.Errorf("after a save that left the lists alone: %+v, want revision %d and a config revision above %d", interval, saved.Revision, saved.ConfigRevision)
	}

	if _, err := s.PutConfig(context.Background(), &oas.Config{PollingIntervalSeconds: 30, Lists: []oas.List{}}); err != nil {
		t.Fatal(err)
	}
	if got := next(); got.ConfigRevision != interval.ConfigRevision {
		t.Errorf("config revision %d -> %d after a save that changed nothing", interval.ConfigRevision, got.ConfigRevision)
	}

	cli.err, cli.user = nil, "someone-else" // "me" changed (ARCH-6)
	s.CheckGlab(context.Background())
	me := next()
	if me.Revision <= saved.Revision || !me.GlabError.Null {
		t.Errorf("after \"me\" changed: %+v, want a revision above %d", me, saved.Revision)
	}

	var d oas.Dashboard
	if err := json.Unmarshal(do(h, "GET", "127.0.0.1:8484", "/api/dashboard", "").Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if d.Revision != me.Revision || d.ConfigRevision != me.ConfigRevision {
		t.Errorf("dashboard revisions %d and %d, stream revisions %d and %d", d.Revision, d.ConfigRevision, me.Revision, me.ConfigRevision)
	}
	var c oas.Config
	if err := json.Unmarshal(do(h, "GET", "127.0.0.1:8484", "/api/config", "").Body.Bytes(), &c); err != nil {
		t.Fatal(err)
	}
	if c.Revision.Value != me.ConfigRevision {
		t.Errorf("config revision %d, stream config revision %d", c.Revision.Value, me.ConfigRevision)
	}
}

// A dashboard that outlives a restart must not take the new run's lists for the ones it already shows.
func TestREF3_RevisionDoesNotRepeatAfterRestart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		revision := func() int {
			s := New("", config.Default(), &fakePoller{revision: 5}, fakeGlab{user: "me"}, "v")
			d, err := s.GetDashboard(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			return d.Revision
		}
		before := revision()
		time.Sleep(time.Second)
		if after := revision(); after <= before {
			t.Errorf("revision %d before the restart, %d after", before, after)
		}
	})
}
