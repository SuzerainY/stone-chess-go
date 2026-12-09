package notation

import (
	"errors"
	"fmt"
	"strings"
)

type tokenKind uint8

const (
	symbolToken tokenKind = iota
	commentToken
	openToken
	closeToken
	tagToken
)

type token struct {
	kind  tokenKind
	name  string
	value string
}

const (
	symbolDelimiters = " \t\r\n{}()[];"
	spaces           = " \t\r\n"
	escapeMark       = '%'
)

var (
	ErrUnterminatedComment = errors.New("unterminated comment")
	ErrMalformedTag        = errors.New("malformed tag pair")
	ErrStrayCharacter      = errors.New("closing bracket without an opening one")
)

type lexer struct {
	text   string
	at     int
	tokens []token
}

func tokenize(text string) ([]token, error) {
	l := lexer{text: text}
	for l.at < len(l.text) {
		if err := l.next(); err != nil {
			return nil, fmt.Errorf("offset %d: %w", l.at, err)
		}
	}
	return l.tokens, nil
}

func (l *lexer) next() error {
	c := l.text[l.at]
	switch {
	case strings.IndexByte(spaces, c) >= 0:
		l.at++
	case c == escapeMark && l.atLineStart():
		l.skipLine()
	case c == '{':
		return l.braceComment()
	case c == ';':
		l.lineComment()
	default:
		return l.movetext(c)
	}
	return nil
}

func (l *lexer) movetext(c byte) error {
	switch c {
	case '(', ')':
		l.emit(token{kind: bracketKind(c)}, 1)
	case '[':
		return l.tag()
	case '}', ']':
		return fmt.Errorf("%q: %w", c, ErrStrayCharacter)
	case '$':
		l.at += 1 + digitRun(l.text[l.at+1:])
	default:
		l.symbol()
	}
	return nil
}

func bracketKind(c byte) tokenKind {
	if c == '(' {
		return openToken
	}
	return closeToken
}

func (l *lexer) emit(t token, width int) {
	l.tokens = append(l.tokens, t)
	l.at += width
}

func (l *lexer) atLineStart() bool {
	return l.at == 0 || l.text[l.at-1] == '\n'
}

func (l *lexer) skipLine() {
	end := strings.IndexByte(l.text[l.at:], '\n')
	if end < 0 {
		l.at = len(l.text)
		return
	}
	l.at += end + 1
}

func (l *lexer) braceComment() error {
	end := strings.IndexByte(l.text[l.at:], '}')
	if end < 0 {
		return ErrUnterminatedComment
	}
	l.emit(token{kind: commentToken, value: strings.TrimSpace(l.text[l.at+1 : l.at+end])}, end+1)
	return nil
}

func (l *lexer) lineComment() {
	start := l.at
	l.skipLine()
	l.tokens = append(l.tokens, token{kind: commentToken, value: strings.TrimSpace(l.text[start+1 : l.at])})
}

func (l *lexer) symbol() {
	width := strings.IndexAny(l.text[l.at:], symbolDelimiters)
	if width < 0 {
		width = len(l.text) - l.at
	}
	l.emit(token{kind: symbolToken, value: l.text[l.at : l.at+width]}, width)
}

func (l *lexer) tag() error {
	end, ok := tagEnd(l.text[l.at:])
	if !ok {
		return ErrMalformedTag
	}
	name, value, ok := parseTag(l.text[l.at+1 : l.at+end])
	if !ok {
		return ErrMalformedTag
	}
	l.emit(token{kind: tagToken, name: name, value: value}, end+1)
	return nil
}

func tagEnd(s string) (int, bool) {
	quoted := false
	for i := 1; i < len(s); i += 1 + escapedWidth(s[i], quoted) {
		switch {
		case s[i] == '"':
			quoted = !quoted
		case s[i] == ']' && !quoted:
			return i, true
		}
	}
	return 0, false
}

func escapedWidth(c byte, quoted bool) int {
	if quoted && c == '\\' {
		return 1
	}
	return 0
}

func parseTag(inner string) (string, string, bool) {
	inner = strings.TrimSpace(inner)
	split := strings.IndexAny(inner, spaces)
	if split <= 0 {
		return "", "", false
	}
	quoted := strings.TrimSpace(inner[split:])
	if len(quoted) < 2 || quoted[0] != '"' || quoted[len(quoted)-1] != '"' {
		return "", "", false
	}
	return inner[:split], unescapeTagValue(quoted[1 : len(quoted)-1]), true
}

func unescapeTagValue(s string) string {
	return strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(s)
}

func digitRun(s string) int {
	n := 0
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	return n
}
