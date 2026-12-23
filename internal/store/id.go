package store

import (
	"crypto/rand"
	"encoding/hex"
)

// newID returns a random, URL-safe identifier.
//
// Random bytes are used rather than a counter so IDs stay stable across
// restarts and never collide between concurrently written files.
func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// rand.Read only fails if the OS entropy source is unavailable,
		// which should never happen on a supported platform.
		panic("store: generate ID: " + err.Error())
	}
	return hex.EncodeToString(b[:])
}
