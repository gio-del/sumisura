package outbound_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/gio-del/sumisura/backend/internal/outbound"
)

func TestLimitReader(t *testing.T) {
	got, err := io.ReadAll(outbound.LimitReader(strings.NewReader("12345"), 5))
	if err != nil || string(got) != "12345" {
		t.Errorf("at the limit: got %q, %v", got, err)
	}
	got, err = io.ReadAll(outbound.LimitReader(strings.NewReader("123456"), 5))
	if !errors.Is(err, outbound.ErrTooLarge) || string(got) != "12345" {
		t.Errorf("over the limit: got %q, %v; want ErrTooLarge", got, err)
	}
}
