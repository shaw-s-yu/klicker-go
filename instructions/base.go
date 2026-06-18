package instructions

// Goal represents a single user-supplied instruction.
// Text is the raw natural-language instruction.
// Sequence is the order in which it was provided within a session, used for tracing.
type Goal struct {
	Text     string
	Sequence int
}

// InstructionSource is a stream of Goals.
// Next returns the next Goal, or nil to signal end-of-stream
// (user typed quit, EOF, etc.)
type InstructionSource interface {
	Next() *Goal
}
