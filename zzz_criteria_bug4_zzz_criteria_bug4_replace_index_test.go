package csvcut_test

import (
	"testing"

	"github.com/Bz-Lxt/csvcut"
)

func TestReplaceThenSelect(t *testing.T) {
	c, err := csvcut.New([]string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Replace([]string{"x", "y"}); err != nil {
		t.Fatal(err)
	}
	if err := c.Select([]string{"y"}); err != nil {
		t.Fatal(err)
	}
	got, err := c.Apply([]string{"1", "2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "2" {
		t.Fatalf("got %v", got)
	}
}
