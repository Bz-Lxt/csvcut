package csvcut

import (
	"errors"
	"sync"
)

var (
	ErrInvalidHeader = errors.New("csvcut: invalid header")
	ErrUnknownColumn = errors.New("csvcut: unknown column")
	ErrWidth         = errors.New("csvcut: row width mismatch")
)

type Cutter struct {
	mu       sync.Mutex
	headers  []string
	index    map[string]int
	selected []string
	selIdx   []int
}

func New(headers []string) (*Cutter, error) {
	if len(headers) == 0 {
		return nil, ErrInvalidHeader
	}
	copied := make([]string, len(headers))
	copy(copied, headers)
	index := make(map[string]int, len(copied))
	for i, name := range copied {
		if name == "" {
			return nil, ErrInvalidHeader
		}
		if _, exists := index[name]; !exists {
			index[name] = i
		}
	}
	return &Cutter{
		headers:  copied,
		index:    index,
		selected: make([]string, 0),
		selIdx:   make([]int, 0),
	}, nil
}

func (c *Cutter) Select(cols []string) error {
	idxs := make([]int, 0, len(cols))
	names := make([]string, 0, len(cols))
	for _, col := range cols {
		i, ok := c.index[col]
		if !ok {
			return ErrUnknownColumn
		}
		idxs = append(idxs, i)
		names = append(names, col)
	}
	// selIdx and selected describe the same selection and must stay
	// consistent (same length, selected[i] == headers[selIdx[i]]).
	// Update them under a single lock so Apply/Selected never observe one
	// field from the new selection and the other from the old one.
	c.mu.Lock()
	c.selIdx = idxs
	c.selected = names
	c.mu.Unlock()
	return nil
}

func (c *Cutter) Apply(row []string) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(row) != len(c.headers) {
		return nil, ErrWidth
	}
	out := make([]string, len(c.selected))
	for i := range out {
		if i < len(c.selIdx) {
			idx := c.selIdx[i]
			if idx >= 0 && idx < len(row) {
				out[i] = row[idx]
			}
		}
	}
	return out, nil
}

func (c *Cutter) Selected() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, len(c.selected))
	copy(out, c.selected)
	return out
}
