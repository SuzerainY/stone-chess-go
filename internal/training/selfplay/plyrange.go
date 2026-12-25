package selfplay

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const rangeSeparator = "-"

var errPlyRange = errors.New(`want a count of plies, such as "8", or a range, such as "6-9"`)

type PlyRange struct {
	Min, Max int
}

func (p PlyRange) String() string {
	if p.Min == p.Max {
		return strconv.Itoa(p.Min)
	}
	return strconv.Itoa(p.Min) + rangeSeparator + strconv.Itoa(p.Max)
}

func (p *PlyRange) Set(text string) error {
	low, high, ranged := strings.Cut(text, rangeSeparator)
	if !ranged {
		high = low
	}
	least, lowErr := strconv.Atoi(low)
	most, highErr := strconv.Atoi(high)
	if lowErr != nil || highErr != nil {
		return fmt.Errorf("%q: %w", text, errPlyRange)
	}
	*p = PlyRange{Min: least, Max: most}
	return nil
}

func (p *PlyRange) Scan(state fmt.ScanState, _ rune) error {
	token, err := state.Token(true, nil)
	if err != nil {
		return fmt.Errorf("read random plies: %w", err)
	}
	return p.Set(string(token))
}
