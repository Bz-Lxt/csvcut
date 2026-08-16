package csvcut

import (
	"errors"
	"sync"
	"testing"
)

func TestSelectReorder(t *testing.T) {
	c, err := New([]string{"a", "b", "c"})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Select([]string{"b", "a"}); err != nil {
		t.Fatal(err)
	}
	got, err := c.Apply([]string{"1", "2", "3"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "2" || got[1] != "1" {
		t.Fatalf("want [2 1], got %v", got)
	}
}

func TestUnknownColumn(t *testing.T) {
	c, err := New([]string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	err = c.Select([]string{"z"})
	if !errors.Is(err, ErrUnknownColumn) {
		t.Fatalf("want ErrUnknownColumn, got %v", err)
	}
}

func TestApplyCopyIndependent(t *testing.T) {
	c, err := New([]string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Select([]string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	got, err := c.Apply([]string{"1", "2"})
	if err != nil {
		t.Fatal(err)
	}
	got[0] = "x"
	again, err := c.Apply([]string{"1", "2"})
	if err != nil {
		t.Fatal(err)
	}
	if again[0] != "1" || again[1] != "2" {
		t.Fatalf("mutated apply result leaked, got %v", again)
	}
}

func TestWidth(t *testing.T) {
	c, err := New([]string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Select([]string{"a"}); err != nil {
		t.Fatal(err)
	}
	_, err = c.Apply([]string{"1"})
	if !errors.Is(err, ErrWidth) {
		t.Fatalf("want ErrWidth, got %v", err)
	}
	_, err = c.Apply([]string{"1", "2", "3"})
	if !errors.Is(err, ErrWidth) {
		t.Fatalf("want ErrWidth, got %v", err)
	}
}

func TestInvalidHeader(t *testing.T) {
	if _, err := New(nil); !errors.Is(err, ErrInvalidHeader) {
		t.Fatalf("want ErrInvalidHeader, got %v", err)
	}
	if _, err := New([]string{}); !errors.Is(err, ErrInvalidHeader) {
		t.Fatalf("want ErrInvalidHeader, got %v", err)
	}
	if _, err := New([]string{"a", ""}); !errors.Is(err, ErrInvalidHeader) {
		t.Fatalf("want ErrInvalidHeader, got %v", err)
	}
}

func TestHeadersCopied(t *testing.T) {
	headers := []string{"a", "b"}
	c, err := New(headers)
	if err != nil {
		t.Fatal(err)
	}
	headers[0] = "z"
	if err := c.Select([]string{"a"}); err != nil {
		t.Fatal(err)
	}
	got, err := c.Apply([]string{"1", "2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "1" {
		t.Fatalf("want [1], got %v", got)
	}
}

func TestSelectedCopy(t *testing.T) {
	c, err := New([]string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Select([]string{"b", "a"}); err != nil {
		t.Fatal(err)
	}
	got := c.Selected()
	if len(got) != 2 || got[0] != "b" || got[1] != "a" {
		t.Fatalf("want [b a], got %v", got)
	}
	got[0] = "z"
	again := c.Selected()
	if again[0] != "b" || again[1] != "a" {
		t.Fatalf("copy mutated internal, got %v", again)
	}
}

func TestSelectFailureKeepsPrevious(t *testing.T) {
	c, err := New([]string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Select([]string{"a"}); err != nil {
		t.Fatal(err)
	}
	if err := c.Select([]string{"missing"}); !errors.Is(err, ErrUnknownColumn) {
		t.Fatalf("want ErrUnknownColumn, got %v", err)
	}
	got := c.Selected()
	if len(got) != 1 || got[0] != "a" {
		t.Fatalf("failed select should not change state, got %v", got)
	}
}

func TestConcurrentSelectApply(t *testing.T) {
	c, err := New([]string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Select([]string{"a"}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = c.Select([]string{"b", "a"})
			_, _ = c.Apply([]string{"1", "2"})
			_ = c.Selected()
		}()
	}
	wg.Wait()
}
