package now

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Cache remembers each repo's last scan keyed by its git metadata mtime, so
// a repo whose metadata has not moved avoids a full scan. Editing files does
// not touch git metadata, and removing or moving a worktree may not move the
// newest mtime, so warm repos still read worktree state live. Cool repos are
// served entirely from the cache (ADR-0002). Hot repos bypass it.
type Cache struct {
	mu         sync.Mutex
	Entries    map[string]cacheEntry  `json:"repos"` // not "entries": older versions used it for another format
	Branches   map[string]branchEntry `json:"branches"`
	Hits       int                    `json:"-"`
	BranchHits int                    `json:"-"`
}

// branchEntry caches the expensive per-branch reads (rev-list, log
// --shortstat), valid while the branch head and the base commit are unchanged.
type branchEntry struct {
	Head        string         `json:"head"`
	BaseSha     string         `json:"base_sha"`
	Ahead       int            `json:"ahead"`
	Behind      int            `json:"behind"`
	Merged      bool           `json:"merged"`
	Significant []Commit       `json:"significant"`
	Scopes      map[string]int `json:"scopes"`
}

func (c *Cache) getBranch(key, head, baseSha string) (branchEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.Branches[key]
	if !ok || e.Head != head || e.BaseSha != baseSha || baseSha == "" {
		return branchEntry{}, false
	}
	c.BranchHits++
	return e, true
}

func (c *Cache) putBranch(key string, e branchEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Branches[key] = e
}

type cacheEntry struct {
	Mtime time.Time `json:"mtime"`
	// Scanned is when the repo was scanned. Mtimes compare at 1s resolution, so
	// an entry scanned within a second of its mtime may predate a change that
	// left the mtime unchanged; such an entry is not reusable.
	Scanned time.Time `json:"scanned"`
	Repo    *Repo     `json:"repo,omitempty"`
	Keep    bool      `json:"keep"`
	// Settled means that every worktree existed and git status succeeded. Other
	// states are read live again rather than served from the cache.
	Settled bool `json:"settled"`
}

// reusable reports whether e still describes a repo with this metadata mtime.
func (e cacheEntry) reusable(mtime time.Time) bool {
	return e.Repo != nil && e.Mtime.Equal(mtime) && !e.Scanned.Before(e.Mtime.Add(time.Second))
}

func NewCache() *Cache {
	return &Cache{Entries: map[string]cacheEntry{}, Branches: map[string]branchEntry{}}
}

func (c *Cache) get(path string) (cacheEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.Entries[path]
	return e, ok
}

func (c *Cache) put(path string, e cacheEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Entries[path] = e
}

func (c *Cache) hit() {
	c.mu.Lock()
	c.Hits++
	c.mu.Unlock()
}

// LoadCache reads a cache file; a missing file is an empty cache.
func LoadCache(path string) (*Cache, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return NewCache(), nil
	}
	if err != nil {
		return nil, err
	}
	c := NewCache()
	if err := json.Unmarshal(raw, c); err != nil {
		return NewCache(), nil // a corrupt cache only costs a full scan
	}
	if c.Entries == nil {
		c.Entries = map[string]cacheEntry{}
	}
	if c.Branches == nil {
		c.Branches = map[string]branchEntry{}
	}
	return c, nil
}

// Save writes the cache atomically.
func (c *Cache) Save(path string) error {
	c.mu.Lock()
	raw, err := json.Marshal(c)
	c.mu.Unlock()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// A unique temp file in the same directory, so concurrent runs never
	// interleave writes and the rename stays atomic.
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, werr := f.Write(raw)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Chmod(tmp, 0o644)
	}
	if werr == nil {
		werr = os.Rename(tmp, path)
	}
	if werr != nil {
		os.Remove(tmp)
	}
	return werr
}

// branch and storeBranch are nil-safe wrappers used by Scan.
func (c *Cache) branch(key, head, baseSha string) (branchEntry, bool) {
	if c == nil {
		return branchEntry{}, false
	}
	return c.getBranch(key, head, baseSha)
}

func (c *Cache) storeBranch(key string, e branchEntry) {
	if c != nil {
		c.putBranch(key, e)
	}
}
