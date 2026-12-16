package gitlab

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// fakeGlab returns a client whose glab is a shell script running body.
func fakeGlab(t *testing.T, body string) Client {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "glab")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	return Client{Bin: bin}
}

// Two GraphQL pages; !2 has more discussions than fetched, so its threads come from REST.
const fetchScript = `case "$*" in
*graphql*--paginate*) cat <<'EOF'
{"data":{"project":{"mergeRequests":{"pageInfo":{"hasNextPage":true,"endCursor":"x"},"nodes":[
 {"iid":"1","title":"One","webUrl":"https://gitlab.example/g/p/-/merge_requests/1","draft":true,"detailedMergeStatus":"MERGEABLE","updatedAt":"2026-12-16T10:00:00Z",
  "author":{"username":"alice"},"reviewers":{"nodes":[{"username":"bob","mergeRequestInteraction":{"reviewState":"REQUESTED_CHANGES"}},{"username":"eve","mergeRequestInteraction":{"reviewState":"UNREVIEWED"}}]},"approvedBy":{"nodes":[{"username":"carol"}]},
  "headPipeline":{"status":"SUCCESS"},
  "discussions":{"pageInfo":{"hasNextPage":false},"nodes":[
   {"resolvable":true,"resolved":false,"notes":{"pageInfo":{"hasNextPage":false},"nodes":[
    {"system":false,"body":"ping @carol, mail a@b.de","author":{"username":"bob"}},{"system":true,"body":"requested review from @eve","author":{"username":"alice"}}]}},
   {"resolvable":false,"resolved":false,"notes":{"pageInfo":{"hasNextPage":false},"nodes":[
    {"system":true,"body":"mentioned in issue #2, cc @eve","author":{"username":"alice"}}]}}]}}]}}}}
{"data":{"project":{"mergeRequests":{"pageInfo":{"hasNextPage":false,"endCursor":"y"},"nodes":[
 {"iid":"2","title":"Two","webUrl":"u2","draft":false,"updatedAt":"2026-12-15T10:00:00Z",
  "author":null,"reviewers":{"nodes":[]},"approvedBy":{"nodes":[]},"headPipeline":null,
  "discussions":{"pageInfo":{"hasNextPage":true},"nodes":[]}}]}}}}
EOF
;;
*"--paginate --output ndjson projects/g%2Fp/merge_requests/2/discussions") cat <<'EOF'
{"individual_note":false,"resolvable":true,"resolved":true,"notes":[{"system":false,"author":{"username":"bob"}},{"system":false,"author":{"username":"alice"}}]}
{"individual_note":true,"resolvable":false,"notes":[{"system":true,"author":{"username":"alice"}}]}
EOF
;;
*) echo "unexpected args: $*" >&2; exit 2 ;;
esac`

// ARCH-8, COND-4, requested_changes_by and mergeable facts (COND-2)
func TestFetch(t *testing.T) {
	got, err := fakeGlab(t, fetchScript).Fetch(t.Context(), "g/p")
	if err != nil {
		t.Fatal(err)
	}
	want := []MergeRequest{{
		Repo: "g/p", IID: 1, Title: "One", WebURL: "https://gitlab.example/g/p/-/merge_requests/1", Draft: true,
		Author: "alice", Reviewers: []string{"bob", "eve"}, ApprovedBy: []string{"carol"}, RequestedChangesBy: []string{"bob"}, Mergeable: true, PipelineStatus: "success",
		UpdatedAt: time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC),
		Threads:   []Thread{{Resolvable: true, Comments: []Comment{{Author: "bob", Mentions: []string{"carol"}}}}},
	}, {
		Repo: "g/p", IID: 2, Title: "Two", WebURL: "u2",
		UpdatedAt: time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC),
		Threads:   []Thread{{Resolvable: true, Resolved: true, Comments: []Comment{{Author: "bob"}, {Author: "alice"}}}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// ERR-1, ERR-2
func TestFetchErrors(t *testing.T) {
	tests := []struct {
		name    string
		script  string
		wantIs  error
		wantMsg string
	}{
		{"GraphQL errors with exit 0", `echo '{"errors":[{"message":"Timeout on MergeRequest.iid"}]}'`, nil, "Timeout on MergeRequest.iid"},
		{"unknown project", `echo '{"data":{"project":null}}'`, nil, "project g/p not found"},
		{"not authenticated", `echo '{"message":"401 Unauthorized"}'; echo 'glab: 401 Unauthorized (HTTP 401)' >&2; exit 1`, ErrNotAuthenticated, "HTTP 401"},
		{"other failure", `echo '  glab: connection refused  ' >&2; exit 1`, nil, "glab: connection refused"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := fakeGlab(t, tt.script).Fetch(t.Context(), "g/p")
			if err == nil || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Fatalf("err = %v, want containing %q", err, tt.wantMsg)
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Errorf("err = %v, want errors.Is %v", err, tt.wantIs)
			}
		})
	}
}

// ARCH-6
func TestUser(t *testing.T) {
	c := fakeGlab(t, `[ "$*" = "api user" ] && echo '{"id":1,"username":"alice"}'`)
	got, err := c.User(t.Context())
	if err != nil || got != "alice" {
		t.Errorf("User() = %q, %v; want alice", got, err)
	}
}

// ERR-1
func TestGlabMissing(t *testing.T) {
	c := Client{Bin: filepath.Join(t.TempDir(), "glab")}
	if _, err := c.User(t.Context()); !errors.Is(err, ErrGlabMissing) {
		t.Errorf("User() err = %v, want ErrGlabMissing", err)
	}
	if _, err := c.Fetch(t.Context(), "g/p"); !errors.Is(err, ErrGlabMissing) {
		t.Errorf("Fetch() err = %v, want ErrGlabMissing", err)
	}
}

// DISC-1: authored, assigned, review-requested and to-do repos are merged, sorted and deduplicated.
func TestDiscover(t *testing.T) {
	c := fakeGlab(t, `case "$*" in
*authoredMergeRequests*) echo '{"data":{"user":{"authoredMergeRequests":{"nodes":[{"project":{"fullPath":"g/b"}},{"project":{"fullPath":"g/a"}}]}}}}' ;;
*assignedMergeRequests*) echo '{"data":{"user":{"assignedMergeRequests":{"nodes":[{"project":{"fullPath":"g/a"}}]}}}}' ;;
*reviewRequestedMergeRequests*) echo '{"data":{"user":{"reviewRequestedMergeRequests":{"nodes":[{"project":{"fullPath":"h/s/c"}}]}}}}' ;;
*currentUser*) echo '{"data":{"currentUser":{"username":"alice","todos":{"nodes":[{"targetEntity":{"state":"opened","project":{"fullPath":"g/todo"}}},{"targetEntity":{"state":"merged","project":{"fullPath":"g/merged"}}}]}}}}' ;;
*) echo "unexpected args: $*" >&2; exit 2 ;;
esac`)
	got, err := c.Discover(t.Context(), "alice")
	if want := []string{"g/a", "g/b", "g/todo", "h/s/c"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Discover() = %v, %v; want %v", got, err, want)
	}
}

// DISC-1: to-dos of another user than glab's are skipped silently.
func TestDiscoverTodosOfOtherUser(t *testing.T) {
	c := fakeGlab(t, `case "$*" in
*currentUser*) echo '{"data":{"currentUser":{"username":"alice","todos":{"nodes":[{"targetEntity":{"state":"opened","project":{"fullPath":"g/todo"}}}]}}}}' ;;
*) echo '{"data":{"user":{}}}' ;;
esac`)
	got, err := c.Discover(t.Context(), "bob")
	if err != nil || len(got) != 0 {
		t.Errorf("Discover() = %v, %v; want none", got, err)
	}
}

// DISC-1: to-dos count for glab's user whatever the case of the configured username.
func TestDiscoverTodosCaseInsensitive(t *testing.T) {
	c := fakeGlab(t, `case "$*" in
*currentUser*) echo '{"data":{"currentUser":{"username":"alice","todos":{"nodes":[{"targetEntity":{"state":"opened","project":{"fullPath":"g/todo"}}}]}}}}' ;;
*) echo '{"data":{"user":{}}}' ;;
esac`)
	got, err := c.Discover(t.Context(), "Alice")
	if want := []string{"g/todo"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Discover() = %v, %v; want %v", got, err, want)
	}
}

// DISC-1: a failing to-do query keeps the other discovered repos.
func TestDiscoverTodoFailureKeepsRest(t *testing.T) {
	c := fakeGlab(t, `case "$*" in
*currentUser*) echo "field targetEntity does not exist" >&2; exit 1 ;;
*authoredMergeRequests*) echo '{"data":{"user":{"authoredMergeRequests":{"nodes":[{"project":{"fullPath":"g/a"}}]}}}}' ;;
*) echo '{"data":{"user":{}}}' ;;
esac`)
	got, err := c.Discover(t.Context(), "alice")
	if want := []string{"g/a"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Discover() = %v, %v; want %v", got, err, want)
	}
}

func TestHost(t *testing.T) {
	c := fakeGlab(t, `[ "$*" = "config get host" ] && echo gitlab.example`)
	got, err := c.Host(t.Context())
	if err != nil || got != "gitlab.example" {
		t.Errorf("Host() = %q, %v; want gitlab.example", got, err)
	}
}

// POLL-7: API calls pass the gate; reading glab's local config does not.
func TestGateOnlySpacesAPICalls(t *testing.T) {
	c := fakeGlab(t, `echo '{"username":"alice"}'`)
	c.Gate = &Gate{Gap: time.Hour}
	if _, err := c.User(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Host(t.Context()); err != nil {
		t.Errorf("Host() err = %v, want no wait", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if _, err := c.User(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("second User() err = %v, want context.DeadlineExceeded", err)
	}
}
