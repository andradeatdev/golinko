package tracker

import "sync"

type VisitStateTracker struct {
	visited map[string]bool
	mu      *sync.Mutex
}

type VisitedTracker interface {
	Has(url string) bool
	Add(url string) bool
}

func NewVisitedTracker() *VisitStateTracker {
	return &VisitStateTracker{
		visited: make(map[string]bool),
		mu:      &sync.Mutex{},
	}
}

func (v *VisitStateTracker) Has(url string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.visited[url]
}

func (v *VisitStateTracker) Add(url string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.visited[url] {
		return false
	}
	v.visited[url] = true
	return true
}
