package gitlab

import (
	"reflect"
	"testing"
)

// COND-2: only @username mentions count, not emails.
func TestMentions(t *testing.T) {
	tests := map[string][]string{
		"@alice please look":                      {"alice"},
		"cc @a.b-c_d, @eve. thanks @alice @alice": {"a.b-c_d", "eve", "alice"},
		"mail me: x@example.com":                  nil,
		"(@bob)":                                  {"bob"},
		"":                                        nil,
	}
	for body, want := range tests {
		if got := mentions(body); !reflect.DeepEqual(got, want) {
			t.Errorf("mentions(%q) = %v, want %v", body, got, want)
		}
	}
}
