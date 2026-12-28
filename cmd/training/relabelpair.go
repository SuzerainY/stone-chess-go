package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/training/netdata"
)

const relabelReadBuffer = 1 << 20

var (
	errNotAPair      = errors.New("the relabel's two files differ in more than the score")
	errNotWholePairs = errors.New("the relabel's two files are not the same whole number of records")
	errRelabelCounts = errors.New("the relabel's summary does not count its training records")
)

type relabelPair struct {
	files    [2]*os.File
	readers  [2]*bufio.Reader
	records  int
	searched int
	index    int
	pending  [2]netdata.BulletBoard
}

func openRelabelPair(dir string) (*relabelPair, error) {
	r := &relabelPair{}
	train := netdata.Train.String()
	names := [2]string{train + netDataSuffix, train + relabelledSuffix + netDataSuffix}
	var sizes [2]int64
	for i, name := range names {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return nil, errors.Join(fmt.Errorf("open the relabel: %w", err), r.close())
		}
		r.files[i], r.readers[i] = f, bufio.NewReaderSize(f, relabelReadBuffer)
		info, err := f.Stat()
		if err != nil {
			return nil, errors.Join(fmt.Errorf("read the size of %s: %w", name, err), r.close())
		}
		sizes[i] = info.Size()
	}
	if sizes[0] != sizes[1] || sizes[0]%netdata.BulletSize != 0 {
		return nil, errors.Join(fmt.Errorf("%w: %d and %d bytes", errNotWholePairs, sizes[0], sizes[1]), r.close())
	}
	r.records, r.index = int(sizes[0]/netdata.BulletSize), -1
	if err := errors.Join(r.readCounts(dir), r.advance()); err != nil {
		return nil, errors.Join(err, r.close())
	}
	return r, nil
}

func (r *relabelPair) readCounts(dir string) error {
	content, err := os.ReadFile(filepath.Join(dir, netDataSummaryName))
	if err != nil {
		return fmt.Errorf("read the relabel's summary: %w", err)
	}
	_, train, _ := strings.Cut(string(content), "set "+netdata.Train.String()+"\n")
	_, counts, _ := strings.Cut(train, "\nsearched ")
	kept := 0
	if _, err := fmt.Sscanf(counts, "%d, kept %d", &r.searched, &kept); err != nil || kept != r.records {
		return fmt.Errorf("%w: %d records, and %q", errRelabelCounts, r.records, strings.SplitN(counts, "\n", 2)[0])
	}
	return nil
}

func (r *relabelPair) advance() error {
	r.index++
	if r.index == r.records {
		return nil
	}
	var record [netdata.BulletSize]byte
	for i, reader := range r.readers {
		if _, err := io.ReadFull(reader, record[:]); err != nil {
			return fmt.Errorf("read record %d of the relabel: %w", r.index, err)
		}
		b, err := netdata.ParseBullet(record[:])
		if err != nil {
			return fmt.Errorf("record %d of the relabel: %w", r.index, err)
		}
		r.pending[i] = b
	}
	same := r.pending[1]
	same.Score = r.pending[0].Score
	if same != r.pending[0] {
		return fmt.Errorf("%w: record %d", errNotAPair, r.index)
	}
	return nil
}

func (r *relabelPair) match(b *netdata.BulletBoard) (int, netdata.BulletBoard, bool, error) {
	if r.index == r.records || r.pending[0] != *b {
		return 0, netdata.BulletBoard{}, false, nil
	}
	index, deep := r.index, r.pending[1]
	return index, deep, true, r.advance()
}

func (r *relabelPair) close() error {
	errs := make([]error, 0, len(r.files))
	for _, f := range r.files {
		if f != nil {
			errs = append(errs, f.Close())
		}
	}
	return errors.Join(errs...)
}
