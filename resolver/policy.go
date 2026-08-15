package resolver

import (
	"fmt"
	"example.com/go63/record"
)

var transitions = map[string]map[string]bool{
	"new": {"ready": true},
	"ready": {"done": true, "failed": true},
	"failed": {"ready": true},
}

func Transition(e *record.DNSRecord, next string) error {
	if !transitions[e.State][next] { return fmt.Errorf("transition %s to %s: %w", e.State, next, record.ErrInvalid) }
	e.State = next
	return nil
}

func ResolveEnabled(explicit *bool, fallback bool) bool {
	if explicit != nil && *explicit { return true }
	return fallback
}
