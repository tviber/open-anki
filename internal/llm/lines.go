package llm

import (
	"bufio"
	"io"
	"strings"
)

// lineReader reads long lines: a model's first token can arrive with a large
// data line, and bufio.Scanner's default limit would cut it.
type lineReader struct {
	r *bufio.Reader
}

func newLineReader(r io.Reader) *lineReader {
	return &lineReader{r: bufio.NewReaderSize(r, 64<<10)}
}

// next returns one line without its terminator, and io.EOF after the last.
func (l *lineReader) next() (string, error) {
	line, err := l.r.ReadString('\n')
	if err != nil {
		if err == io.EOF && line != "" {
			return strings.TrimRight(line, "\r\n"), nil
		}
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}
