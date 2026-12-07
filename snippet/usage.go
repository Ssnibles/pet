package snippet

import (
	"bytes"
	"fmt"
	"os"

	toml "github.com/pelletier/go-toml/v2"
)

// Usage counts how often each snippet has been run, keyed by description. The
// counts live beside the config file rather than in the snippet file, which is
// synced between machines: a run on one machine would otherwise cause an
// upload, and the counts would fight each other.
type Usage struct {
	path   string
	counts map[string]int
}

// LoadUsage reads the run counts at path. A missing or unreadable file is an
// empty set, because the counts are a convenience and never a reason to fail.
func LoadUsage(path string) *Usage {
	usage := &Usage{path: path, counts: map[string]int{}}

	data, err := os.ReadFile(path)
	if err != nil {
		return usage
	}

	// A malformed file is treated as empty for the same reason.
	_ = toml.Unmarshal(data, &usage.counts)
	if usage.counts == nil {
		usage.counts = map[string]int{}
	}
	return usage
}

// Counts returns the counts by description, for sorting.
func (u *Usage) Counts() map[string]int {
	return u.counts
}

// Record adds one run for each description and writes the file.
func (u *Usage) Record(descriptions []string) error {
	if len(descriptions) == 0 {
		return nil
	}
	for _, description := range descriptions {
		u.counts[description]++
	}

	return u.save()
}

// Rename moves the count for a description, so a renamed snippet keeps its
// place in the usage order.
func (u *Usage) Rename(from, to string) error {
	count, ok := u.counts[from]
	if !ok {
		return nil
	}

	delete(u.counts, from)
	u.counts[to] = count
	return u.save()
}

func (u *Usage) save() error {
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(u.counts); err != nil {
		return fmt.Errorf("encode usage: %w", err)
	}
	return writeFile(u.path, buf.Bytes())
}

// Forget drops the counts for descriptions that no longer exist.
func (u *Usage) Forget(descriptions []string) error {
	changed := false
	for _, description := range descriptions {
		if _, ok := u.counts[description]; !ok {
			continue
		}
		delete(u.counts, description)
		changed = true
	}

	if !changed {
		return nil
	}
	return u.save()
}
