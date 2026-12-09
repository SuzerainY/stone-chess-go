package gamereview

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	cellSeparator = "\t"
	rowEnd        = "\n"
	filePerm      = 0o644
)

type table struct {
	name   string
	header []string
	rows   [][]string
}

func (t *table) add(cells ...string) {
	t.rows = append(t.rows, cells)
}

func (t *table) text() string {
	var b strings.Builder
	writeRow(&b, t.header)
	for _, row := range t.rows {
		writeRow(&b, row)
	}
	return b.String()
}

func writeRow(b *strings.Builder, cells []string) {
	clean := make([]string, len(cells))
	for i, c := range cells {
		clean[i] = strings.Map(flatten, c)
	}
	b.WriteString(strings.Join(clean, cellSeparator) + rowEnd)
}

func flatten(r rune) rune {
	if r == '\t' || r == '\n' || r == '\r' {
		return ' '
	}
	return r
}

func (t *table) write(dir string) error {
	if err := os.WriteFile(filepath.Join(dir, t.name), []byte(t.text()), filePerm); err != nil {
		return fmt.Errorf("write %s: %w", t.name, withoutPath(err))
	}
	return nil
}
