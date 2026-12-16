package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCFG3_MissingFileCreatedWithDefaults(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.toml")
	c, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c, Default()) {
		t.Errorf("got %+v", c)
	}
	if _, err := os.Stat(p); err != nil {
		t.Errorf("file not created: %v", err)
	}
}

func TestCFG4_SaveLoadRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.toml")
	c := Default()
	c.Username = "alice"
	c.Repos = []string{"https://gitlab.com/grp/sub/proj"}
	c.Lists = append(c.Lists, List{Name: "x", Groups: []Group{{Conditions: []Condition{
		{Fact: ApprovalsAtLeast, Count: 2}, {Fact: Reviewer, User: "anybody", Negated: true},
	}}, {Conditions: []Condition{{Fact: Mentioned, User: "me"}}}}})
	if err := Save(p, c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, c) {
		t.Errorf("got %+v want %+v", got, c)
	}
}

func TestCFG7_InvalidFileRefusedAndUntouched(t *testing.T) {
	cases := map[string]struct{ content, want string }{
		"syntax":  {"port = ", "config.toml"},
		"unknown": {"bogus = 1\n", "bogus"},
		"port":    {"polling_interval_seconds = 1\nport = 0\n", "port"},
		"fact":    {"polling_interval_seconds = 1\nport = 1\n[[lists]]\nname='a'\n[[lists.groups]]\n[[lists.groups.conditions]]\nfact='nope'\n", "unknown fact"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "config.toml")
			os.WriteFile(p, []byte(tc.content), 0o644)
			if _, err := Load(p); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want containing %q", err, tc.want)
			}
			if b, _ := os.ReadFile(p); string(b) != tc.content {
				t.Error("file changed")
			}
		})
	}
}

func TestMR17_ParseRepoURL(t *testing.T) {
	host, path, err := ParseRepoURL("https://gitlab.example.com/grp/sub/proj/")
	if err != nil || host != "gitlab.example.com" || path != "grp/sub/proj" {
		t.Errorf("got %q %q %v", host, path, err)
	}
	c := Default()
	c.Repos = []string{"http://h/a/b", "https://h/c/d/e"}
	if got := c.RepoPaths(); !reflect.DeepEqual(got, []string{"a/b", "c/d/e"}) {
		t.Errorf("RepoPaths = %v", got)
	}
}

func TestCFG7_Validate(t *testing.T) {
	ok := Default()
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	mut := map[string]func(*Config){
		"interval":          func(c *Config) { c.PollingIntervalSeconds = 0 },
		"port high":         func(c *Config) { c.Port = 65536 },
		"repo":              func(c *Config) { c.Repos = []string{"proj"} },
		"old group/project": func(c *Config) { c.Repos = []string{"a/b"} },
		"ftp":               func(c *Config) { c.Repos = []string{"ftp://gitlab.com/a/b"} },
		"no project":        func(c *Config) { c.Repos = []string{"https://gitlab.com/a"} },
		"page inside repo":  func(c *Config) { c.Repos = []string{"https://gitlab.com/a/b/-/merge_requests/1"} },
		"dup repo":          func(c *Config) { c.Repos = []string{"https://gitlab.com/a/b", "https://gitlab.com/a/b/"} },
		"empty name":        func(c *Config) { c.Lists = []List{{}} },
		"list w/o groups":   func(c *Config) { c.Lists = []List{{Name: "a"}} }, // COND-1
		"mentioned w/o user": func(c *Config) {
			c.Lists = []List{{Name: "a", Groups: []Group{{Conditions: []Condition{{Fact: Mentioned}}}}}}
		},
		"user fact w/o user": func(c *Config) {
			c.Lists = []List{{Name: "a", Groups: []Group{{Conditions: []Condition{{Fact: Author}}}}}}
		},
		"count w/ user": func(c *Config) {
			c.Lists = []List{{Name: "a", Groups: []Group{{Conditions: []Condition{{Fact: ApprovalsAtLeast, User: "x"}}}}}}
		},
		"negative count": func(c *Config) {
			c.Lists = []List{{Name: "a", Groups: []Group{{Conditions: []Condition{{Fact: ApprovalsAtLeast, Count: -1}}}}}}
		},
		"none w/ user": func(c *Config) {
			c.Lists = []List{{Name: "a", Groups: []Group{{Conditions: []Condition{{Fact: Draft, User: "x"}}}}}}
		},
	}
	for name, f := range mut {
		t.Run(name, func(t *testing.T) {
			c := Default()
			f(&c)
			if c.Validate() == nil {
				t.Error("want error")
			}
		})
	}
}

func TestCFG3_CFG7_OmittedKeysTakeDefaults(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.toml")
	os.WriteFile(p, []byte("port = 9000\n"), 0o644)
	got, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	want := Default()
	want.Port = 9000
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v want %+v", got, want)
	}

	os.WriteFile(p, []byte("lists = []\n"), 0o644)
	if got, err = Load(p); err != nil || len(got.Lists) != 0 {
		t.Errorf("explicit empty lists: %+v, %v", got.Lists, err)
	}
}
