package docsdrift

import (
	"regexp"
	"testing"
)

var nodeImage = regexp.MustCompile(`(?m)^FROM\s+(?:--platform=\S+\s+)?node:(\d+)`)

// TestNodeMajorMatches keeps the release image building the frontend on the
// same Node major as the development image.
func TestNodeMajorMatches(t *testing.T) {
	major := func(dockerfile string) string {
		m := nodeImage.FindStringSubmatch(read(t, dockerfile))
		if m == nil {
			t.Fatalf("%s: no `FROM node:<major>` line", dockerfile)
		}
		return m[1]
	}
	release, dev := major("Dockerfile"), major("frontend/Dockerfile")
	if release != dev {
		t.Errorf("Node major differs: Dockerfile has %s, frontend/Dockerfile has %s", release, dev)
	}
}
