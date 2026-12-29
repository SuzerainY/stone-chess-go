package depthgain

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/SuzerainY/stone-chess-go/v2/internal/training/netdata"
)

var (
	ErrUnpaired  = errors.New("a shallow label pairs with no selected position")
	ErrLengths   = errors.New("the label files hold different numbers of records")
	ErrDeepBoard = errors.New("a deep label's board differs from its shallow label's")
)

type Aligner struct {
	shallow, deep  io.Reader
	next, deepNext [netdata.BulletSize]byte
	written        []byte
	more           bool
	Kept, LeftOut  int
}

func NewAligner(shallow, deep io.Reader) (*Aligner, error) {
	a := &Aligner{shallow: shallow, deep: deep}
	if err := a.advance(); err != nil {
		return nil, err
	}
	return a, nil
}

func readRecord(r io.Reader, dst []byte) (bool, error) {
	_, err := io.ReadFull(r, dst)
	if errors.Is(err, io.EOF) {
		return false, nil
	}
	return err == nil, err
}

func (a *Aligner) advance() error {
	more, err := readRecord(a.shallow, a.next[:])
	if err != nil {
		return fmt.Errorf("read the shallow labels after %d records: %w", a.Kept, err)
	}
	deeper, err := readRecord(a.deep, a.deepNext[:])
	if err != nil {
		return fmt.Errorf("read the deep labels after %d records: %w", a.Kept, err)
	}
	if more != deeper {
		return fmt.Errorf("%w: one ends after %d", ErrLengths, a.Kept)
	}
	a.more = more
	return nil
}

func (a *Aligner) Pair(b *netdata.BulletBoard) (Labels, bool, error) {
	a.written = b.Append(a.written[:0])
	if !a.more || !bytes.Equal(a.written, a.next[:]) {
		a.LeftOut++
		return Labels{}, false, nil
	}
	deep, err := netdata.ParseBullet(a.deepNext[:])
	if err != nil {
		return Labels{}, false, fmt.Errorf("deep record %d: %w", a.Kept, err)
	}
	labels := Labels{Shallow: int(b.Score), Deep: int(deep.Score), Outcome: b.Outcome}
	deep.Score = b.Score
	if deep != *b {
		return Labels{}, false, fmt.Errorf("%w: record %d", ErrDeepBoard, a.Kept)
	}
	a.Kept++
	return labels, true, a.advance()
}

func (a *Aligner) Done() error {
	if a.more {
		return fmt.Errorf("%w: record %d", ErrUnpaired, a.Kept)
	}
	return nil
}
