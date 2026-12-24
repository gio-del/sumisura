package recordid_test

import (
	"errors"
	"os"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/recordid"
)

func TestCheck(t *testing.T) {
	for _, id := range []string{"acme", "Acme_Corp 2", ".hidden", "a..b", "v2."} {
		if err := recordid.Check(id); err != nil {
			t.Errorf("Check(%q) = %v, want nil", id, err)
		}
	}
	for _, id := range []string{"", ".", "..", "../a", "a/b", `a\b`, "/a", "a\x00"} {
		if err := recordid.Check(id); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Check(%q) = %v, want os.ErrNotExist", id, err)
		}
	}
}
