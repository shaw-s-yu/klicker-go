package instructions

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

var quitTokens = map[string]bool{
	"quit": true,
	"exit": true,
	":q":   true,
}

// CLIPromptSource is an InstructionSource backed by an interactive stdin prompt.
// Accepts an optional reader (defaulting to os.Stdin) so tests can drive it
// with a fake stdin without touching the real terminal.
type CLIPromptSource struct {
	prompt string
	reader io.Reader
	scanner *bufio.Scanner
	seq    int
}

// NewCLIPromptSource creates a prompt source reading from stdin
func NewCLIPromptSource(prompt string) *CLIPromptSource {
	return NewCLIPromptSourceWithReader(prompt, os.Stdin)
}

// NewCLIPromptSourceWithReader creates a prompt source with custom reader
func NewCLIPromptSourceWithReader(prompt string, reader io.Reader) *CLIPromptSource {
	return &CLIPromptSource{
		prompt:  prompt,
		reader:  reader,
		scanner: bufio.NewScanner(reader),
		seq:     0,
	}
}

// Next implements InstructionSource
func (c *CLIPromptSource) Next() *Goal {
	fmt.Print(c.prompt)

	if !c.scanner.Scan() {
		// EOF or error
		return nil
	}

	text := strings.TrimSpace(c.scanner.Text())

	if text == "" || quitTokens[strings.ToLower(text)] {
		return nil
	}

	goal := &Goal{
		Text:     text,
		Sequence: c.seq,
	}
	c.seq++

	return goal
}
