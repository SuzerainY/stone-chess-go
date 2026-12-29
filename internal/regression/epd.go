package regression

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/board"
	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
)

const (
	boardFields   = 4
	fieldSep      = " "
	operationEnd  = ';'
	quoteMark     = '"'
	bareEnd       = " ;\""
	commentOpcode = "c"
	commentSlots  = 10
)

var (
	errSuite         = errors.New("malformed suite")
	errEmpty         = fmt.Errorf("%w: no entries", errSuite)
	errBoardFields   = fmt.Errorf("%w: want 4 board fields before the operations", errSuite)
	errUnterminated  = fmt.Errorf("%w: operation not ended by ;", errSuite)
	errOpenQuote     = fmt.Errorf("%w: string without its closing quote", errSuite)
	errOpcode        = fmt.Errorf("%w: unknown opcode", errSuite)
	errNoOpcode      = fmt.Errorf("%w: operation without an opcode", errSuite)
	errRepeated      = fmt.Errorf("%w: opcode given twice, or both bm and am", errSuite)
	errMissing       = fmt.Errorf("%w: want bm or am, id, tag, hmvc and fmvn", errSuite)
	errOperands      = fmt.Errorf("%w: wrong operands", errSuite)
	errID            = fmt.Errorf("%w: id must be non-empty and hold no tab", errSuite)
	errDuplicateID   = fmt.Errorf("%w: id used twice", errSuite)
	errTag           = fmt.Errorf("%w: unknown tag", errSuite)
	errDuplicateMove = fmt.Errorf("%w: move listed twice", errSuite)
)

type fieldSet uint16

const (
	kindField fieldSet = 1 << iota
	idField
	tagField
	halfmoveField
	fullmoveField
	firstCommentField
	requiredFields = kindField | idField | tagField | halfmoveField | fullmoveField
)

type token struct {
	text   string
	quoted bool
	end    bool
}

type operation struct {
	opcode   string
	operands []token
}

type opcode struct {
	field fieldSet
	apply func(f *entryFields, operands []token) error
}

type entryFields struct {
	seen     fieldSet
	kind     kind
	moves    []string
	id       string
	tag      tag
	halfmove string
	fullmove string
}

var opcodes = opcodeTable()

func opcodeTable() map[string]opcode {
	table := map[string]opcode{
		kindOpcodes[bestMove]:  {kindField, setMoves(bestMove)},
		kindOpcodes[avoidMove]: {kindField, setMoves(avoidMove)},
		"id":                   {idField, setID},
		"tag":                  {tagField, setTag},
		"hmvc":                 {halfmoveField, setHalfmove},
		"fmvn":                 {fullmoveField, setFullmove},
	}
	for slot := range commentSlots {
		table[commentOpcode+strconv.Itoa(slot)] = opcode{firstCommentField << slot, checkComment}
	}
	return table
}

func ParseSuite(text string) ([]Entry, error) {
	var suite []Entry
	ids := map[string]bool{}
	number := 0
	for line := range strings.Lines(text) {
		number++
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		e, err := parseEntry(line)
		if err == nil && ids[e.id] {
			err = fmt.Errorf("id %q: %w", e.id, errDuplicateID)
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", number, err)
		}
		ids[e.id] = true
		suite = append(suite, e)
	}
	if len(suite) == 0 {
		return nil, errEmpty
	}
	return suite, nil
}

func parseEntry(line string) (Entry, error) {
	fields, rest, err := cutBoardFields(line)
	if err != nil {
		return Entry{}, err
	}
	operations, err := parseOperations(rest)
	if err != nil {
		return Entry{}, err
	}
	var f entryFields
	for _, op := range operations {
		if err := f.apply(op); err != nil {
			return Entry{}, fmt.Errorf("%s: %w", op.opcode, err)
		}
	}
	return f.entry(fields)
}

func cutBoardFields(line string) ([]string, string, error) {
	fields := make([]string, 0, boardFields+2)
	rest := line
	for range boardFields {
		field, after, _ := strings.Cut(strings.TrimLeft(rest, fieldSep), fieldSep)
		if field == "" {
			return nil, "", errBoardFields
		}
		fields = append(fields, field)
		rest = after
	}
	return fields, rest, nil
}

func parseOperations(text string) ([]operation, error) {
	tokens, err := tokenize(text)
	if err != nil {
		return nil, err
	}
	var operations []operation
	for len(tokens) > 0 {
		end := slices.IndexFunc(tokens, func(t token) bool { return t.end })
		if end < 0 {
			return nil, errUnterminated
		}
		if end == 0 || tokens[0].quoted {
			return nil, errNoOpcode
		}
		operations = append(operations, operation{opcode: tokens[0].text, operands: tokens[1:end]})
		tokens = tokens[end+1:]
	}
	return operations, nil
}

func tokenize(text string) ([]token, error) {
	var tokens []token
	for text = strings.TrimLeft(text, fieldSep); text != ""; text = strings.TrimLeft(text, fieldSep) {
		t, rest, err := nextToken(text)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, t)
		text = rest
	}
	return tokens, nil
}

func nextToken(text string) (token, string, error) {
	switch text[0] {
	case operationEnd:
		return token{end: true}, text[1:], nil
	case quoteMark:
		body, rest, closed := strings.Cut(text[1:], string(quoteMark))
		if !closed {
			return token{}, "", errOpenQuote
		}
		return token{text: body, quoted: true}, rest, nil
	default:
		end := strings.IndexAny(text, bareEnd)
		if end < 0 {
			end = len(text)
		}
		return token{text: text[:end]}, text[end:], nil
	}
}

func (f *entryFields) apply(op operation) error {
	code, ok := opcodes[op.opcode]
	if !ok {
		return errOpcode
	}
	if f.seen&code.field != 0 {
		return errRepeated
	}
	f.seen |= code.field
	return code.apply(f, op.operands)
}

func setMoves(k kind) func(f *entryFields, operands []token) error {
	return func(f *entryFields, operands []token) error {
		if len(operands) == 0 || slices.ContainsFunc(operands, isQuoted) {
			return errOperands
		}
		f.kind = k
		for _, o := range operands {
			f.moves = append(f.moves, o.text)
		}
		return nil
	}
}

func setID(f *entryFields, operands []token) error {
	id, err := oneOperand(operands, true)
	if err != nil {
		return err
	}
	if id == "" || strings.ContainsRune(id, '\t') {
		return errID
	}
	f.id = id
	return nil
}

func setTag(f *entryFields, operands []token) error {
	name, err := oneOperand(operands, false)
	if err != nil {
		return err
	}
	i := slices.Index(tagNames[:], name)
	if i < 0 {
		return fmt.Errorf("%q: %w", name, errTag)
	}
	f.tag = tag(i)
	return nil
}

func setHalfmove(f *entryFields, operands []token) error {
	var err error
	f.halfmove, err = oneOperand(operands, false)
	return err
}

func setFullmove(f *entryFields, operands []token) error {
	var err error
	f.fullmove, err = oneOperand(operands, false)
	return err
}

func checkComment(_ *entryFields, operands []token) error {
	_, err := oneOperand(operands, true)
	return err
}

func oneOperand(operands []token, quoted bool) (string, error) {
	if len(operands) != 1 || operands[0].quoted != quoted {
		return "", errOperands
	}
	return operands[0].text, nil
}

func isQuoted(t token) bool {
	return t.quoted
}

func (f *entryFields) entry(fields []string) (Entry, error) {
	if f.seen&requiredFields != requiredFields {
		return Entry{}, errMissing
	}
	p, err := board.ParseFEN(strings.Join(append(fields, f.halfmove, f.fullmove), fieldSep))
	if err != nil {
		return Entry{}, err
	}
	moves, err := parseMoves(&p, f.moves)
	if err != nil {
		return Entry{}, fmt.Errorf("%s: %w", f.kind, err)
	}
	return Entry{id: f.id, tag: f.tag, kind: f.kind, moves: moves, position: p}, nil
}

func parseMoves(p *board.Position, texts []string) ([]chess.Move, error) {
	moves := make([]chess.Move, 0, len(texts))
	for _, text := range texts {
		m, err := notation.ParseSAN(p, text)
		if err != nil {
			return nil, err
		}
		if slices.Contains(moves, m) {
			return nil, fmt.Errorf("%q: %w", text, errDuplicateMove)
		}
		moves = append(moves, m)
	}
	return moves, nil
}
