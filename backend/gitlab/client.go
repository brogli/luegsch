package gitlab

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

var (
	ErrGlabMissing      = errors.New("glab is not installed")
	ErrNotAuthenticated = errors.New("glab is not authenticated")
)

// Client reads GitLab through the glab CLI. It only reads (ARCH-3).
type Client struct {
	Bin  string // glab binary, "glab" if empty
	Gate *Gate  // spaces the GitLab calls (POLL-7); nil: no spacing
}

// User returns glab's authenticated username (ARCH-6).
func (c Client) User(ctx context.Context) (string, error) {
	out, err := c.api(ctx, "user")
	if err != nil {
		return "", err
	}
	var u user
	if err := json.Unmarshal(out, &u); err != nil {
		return "", fmt.Errorf("parse glab api user: %w", err)
	}
	return u.Username, nil
}

// Fetch returns all open MRs of repo ("group/project") with all their threads (ARCH-8).
func (c Client) Fetch(ctx context.Context, repo string) ([]MergeRequest, error) {
	out, err := c.api(ctx, "graphql", "--paginate", "--output", "ndjson",
		"-f", "query="+mrQuery, "-f", "path="+repo)
	if err != nil {
		return nil, err
	}
	pages, err := decodeAll[mrPage](out)
	if err != nil {
		return nil, fmt.Errorf("parse GraphQL response: %w", err)
	}
	var mrs []MergeRequest
	for _, p := range pages {
		if len(p.Errors) > 0 {
			return nil, p.err()
		}
		if p.Data.Project == nil {
			return nil, fmt.Errorf("project %s not found", repo)
		}
		for _, n := range p.Data.Project.MergeRequests.Nodes {
			mr, err := c.mergeRequest(ctx, repo, n)
			if err != nil {
				return nil, err
			}
			mrs = append(mrs, mr)
		}
	}
	return mrs, nil
}

func (c Client) mergeRequest(ctx context.Context, repo string, n mrNode) (MergeRequest, error) {
	iid, err := strconv.Atoi(n.IID)
	if err != nil {
		return MergeRequest{}, fmt.Errorf("parse MR iid %q: %w", n.IID, err)
	}
	discussions, ok := n.Discussions.complete()
	if !ok {
		if discussions, err = c.allDiscussions(ctx, repo, iid); err != nil {
			return MergeRequest{}, err
		}
	}
	return MergeRequest{
		Repo:               repo,
		IID:                iid,
		Title:              n.Title,
		WebURL:             n.WebURL,
		Draft:              n.Draft,
		Author:             n.Author.Username,
		Reviewers:          n.Reviewers.usernames(),
		ApprovedBy:         n.ApprovedBy.usernames(),
		RequestedChangesBy: n.Reviewers.requestingChanges(),
		Mergeable:          n.DetailedMergeStatus == "MERGEABLE",
		PipelineStatus:     strings.ToLower(n.HeadPipeline.Status), // GraphQL enum is uppercase
		UpdatedAt:          n.UpdatedAt,
		Threads:            threads(discussions),
	}, nil
}

// allDiscussions uses REST because it returns every note of a discussion; GraphQL cannot page nested notes.
func (c Client) allDiscussions(ctx context.Context, repo string, iid int) ([]discussion, error) {
	path := fmt.Sprintf("projects/%s/merge_requests/%d/discussions", url.PathEscape(repo), iid)
	out, err := c.api(ctx, "--paginate", "--output", "ndjson", path)
	if err != nil {
		return nil, err
	}
	ds, err := decodeAll[discussion](out)
	if err != nil {
		return nil, fmt.Errorf("parse discussions of !%d: %w", iid, err)
	}
	return ds, nil
}

// threads drops system notes and discussions left without comments (COND-4).
func threads(ds []discussion) []Thread {
	var ts []Thread
	for _, d := range ds {
		t := Thread{Resolvable: d.Resolvable, Resolved: d.Resolved}
		for _, n := range d.Notes {
			if !n.System {
				t.Comments = append(t.Comments, Comment{Author: n.Author.Username, At: n.CreatedAt, Mentions: mentions(n.Body)})
			}
		}
		if len(t.Comments) > 0 {
			ts = append(ts, t)
		}
	}
	return ts
}

// api runs "glab api", the only glab command that calls GitLab.
func (c Client) api(ctx context.Context, args ...string) ([]byte, error) {
	if err := c.Gate.wait(ctx); err != nil {
		return nil, err
	}
	return c.glab(ctx, append([]string{"api"}, args...)...)
}

func (c Client) glab(ctx context.Context, args ...string) ([]byte, error) {
	bin, err := exec.LookPath(cmp.Or(c.Bin, "glab"))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrGlabMissing, err)
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = os.TempDir() // outside any git repo, so glab uses its default host (ARCH-7)
	out, err := cmd.Output()
	if err == nil {
		return out, nil
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return nil, fmt.Errorf("run glab: %w", err)
	}
	msg := strings.TrimSpace(string(exitErr.Stderr))
	if strings.Contains(msg, "401 Unauthorized") {
		return nil, fmt.Errorf("%w: %s", ErrNotAuthenticated, msg)
	}
	if msg == "" {
		return nil, fmt.Errorf("glab: %w", err)
	}
	return nil, errors.New(msg)
}

func decodeAll[T any](data []byte) ([]T, error) {
	var all []T
	dec := json.NewDecoder(bytes.NewReader(data))
	for {
		var v T
		if err := dec.Decode(&v); err == io.EOF {
			return all, nil
		} else if err != nil {
			return nil, err
		}
		all = append(all, v)
	}
}
