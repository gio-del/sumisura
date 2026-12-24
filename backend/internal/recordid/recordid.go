// Package recordid holds the one rule every id that names a record file must
// pass before it is joined into a path, since ids arrive from URLs where an
// encoded slash can smuggle in "../".
package recordid

import (
	"fmt"
	"os"
	"strings"
)

// Check accepts id only if it is a single file name: not empty, "." or "..",
// and free of "/", "\" and NUL. The error matches os.ErrNotExist, so an
// invalid id answers as a record that is not there.
func Check(id string) error {
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, "/\\\x00") {
		return fmt.Errorf("invalid record id %q: %w", id, os.ErrNotExist)
	}
	return nil
}
