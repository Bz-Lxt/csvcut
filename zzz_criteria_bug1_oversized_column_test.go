package csvcut_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Bz-Lxt/csvcut"
)

func TestOversizedColumnMatchesSentinel(t *testing.T) {
	long := strings.Repeat("c", 65)
	cut, err := csvcut.New([]string{"id", long})
	if err != nil {
		t.Fatal(err)
	}
	if err := cut.Select([]string{"id"}); err != nil {
		t.Fatalf("short column should still select: %v", err)
	}
	err = cut.Select([]string{long})
	if !errors.Is(err, csvcut.ErrTooLong) {
		t.Fatalf("want ErrTooLong, got %v", err)
	}
	got := cut.Selected()
	if len(got) != 1 || got[0] != "id" {
		t.Fatalf("failed select should keep previous selection, got %v", got)
	}
}
