package dns

import "time"

type Entry struct {
	Value    string
	Negative bool
	At       time.Time
}
type Cache struct {
	TTL, NegativeTTL time.Duration
	entries          map[string]Entry
}

func New(ttl, neg time.Duration) *Cache {
	return &Cache{TTL: ttl, NegativeTTL: neg, entries: map[string]Entry{}}
}
func (c *Cache) Put(k string, e Entry) { c.entries[k] = e }
func (c *Cache) Get(k string, now time.Time) (Entry, bool) {
	e, ok := c.entries[k]
	ttl := c.TTL
	if e.Negative {
		ttl = c.NegativeTTL
	}
	if !ok || now.Sub(e.At) >= ttl {
		return Entry{}, false
	}
	return e, true
}
