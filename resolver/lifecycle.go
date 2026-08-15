package resolver

import (
	"time"
	"example.com/go63/cache"
)

func Expire(store *cache.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
