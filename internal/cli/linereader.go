package cli

import (
	"bufio"
	"context"
	"io"
)

// lineReader reads answers to prompts without blocking cancellation: the sign-in catches the
// interrupt signal, so a read that ignored ctx would keep ctrl+c from ending a prompt.
type lineReader struct {
	lines <-chan string
}

// newLineReader starts reading in. The reading goroutine ends at the end of in; a cancelled
// prompt leaves it blocked until then, which only matters until the process exits.
func newLineReader(in io.Reader) lineReader {
	lines := make(chan string)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(in)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()
	return lineReader{lines: lines}
}

// next returns the next line, false at the end of the input, or ctx's error once it is cancelled.
func (r lineReader) next(ctx context.Context) (string, bool, error) {
	select {
	case line, ok := <-r.lines:
		return line, ok, nil
	case <-ctx.Done():
		return "", false, ctx.Err()
	}
}
