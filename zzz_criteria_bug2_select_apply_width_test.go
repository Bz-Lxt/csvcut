package csvcut_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/csvcut"
)

func TestCutWidthMatchesSelection(t *testing.T) {
	c, err := csvcut.New([]string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Select([]string{"a"}); err != nil {
		t.Fatal(err)
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	errCh := make(chan string, 8)

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 40; i++ {
			_ = c.Select([]string{"b", "a"})
			_ = c.Select([]string{"a"})
		}
	}()

	const workers = 8
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			deadline := time.Now().Add(250 * time.Millisecond)
			for time.Now().Before(deadline) {
				out, err := c.Apply([]string{"1", "2"})
				if err != nil {
					errCh <- err.Error()
					return
				}
				if !validCut(out) {
					errCh <- fmt.Sprintf("cut produced a torn row: out=%v", out)
					return
				}
				sel := c.Selected()
				if !validSelected(sel) {
					errCh <- fmt.Sprintf("selected names are torn: selected=%v", sel)
					return
				}
			}
		}()
	}

	close(start)
	wg.Wait()
	close(errCh)
	if msg, ok := <-errCh; ok {
		t.Fatal(msg)
	}
}

func validCut(out []string) bool {
	if len(out) == 1 {
		return out[0] == "1"
	}
	if len(out) == 2 {
		return out[0] == "2" && out[1] == "1"
	}
	return false
}

func validSelected(sel []string) bool {
	if len(sel) == 1 {
		return sel[0] == "a"
	}
	if len(sel) == 2 {
		return sel[0] == "b" && sel[1] == "a"
	}
	return false
}
