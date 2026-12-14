package snippets

import (
	"time"
)

// result is one server's outcome in a broadcast.
type result struct {
	serverID string
	name     string
	running  bool
	exitCode int
	output   string
	err      error
	took     time.Duration
}
