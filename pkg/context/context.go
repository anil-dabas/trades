package context

// Key is a type for context keys to avoid collisions
type Key string

const (
	RequestTimestampKey Key = "request_timestamp"
)
