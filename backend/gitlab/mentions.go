package gitlab

import "regexp"

// A mention starts the text or follows a non-word char, so emails do not count.
// Usernames: letters, digits, "_", "-", "."; a trailing "." belongs to the sentence.
var mentionRe = regexp.MustCompile(`(?:^|\W)@(\w[\w.-]*\w|\w)`)

// mentions returns the distinct usernames @-mentioned in body.
func mentions(body string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range mentionRe.FindAllStringSubmatch(body, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}
