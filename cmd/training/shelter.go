package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/SuzerainY/stone-chess-go/v2/internal/bench"
	"github.com/SuzerainY/stone-chess-go/v2/internal/search"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/shelter"
	"github.com/SuzerainY/stone-chess-go/v2/internal/version"
)

var (
	errShelterUsage = errors.New(
		"usage: training shelter-residuals -k <k> -decide <positions file> [-inform <positions file>]")
	errShelterK = errors.New("want a positive k")
)

type shelterRequest struct {
	k              float64
	decide, inform string
}

func checkShelter(args []string, stdout, stderr io.Writer) error {
	r, err := parseShelterRequest(args, stderr)
	if err != nil {
		return err
	}
	var out strings.Builder
	if err := writeShelterHeader(&out, r.k); err != nil {
		return err
	}
	out.WriteString("\n== Deciding report: the stop rule ==\n")
	deciding, err := writeShelterReport(&out, r.decide, r.k)
	if err != nil {
		return err
	}
	out.WriteString("\n" + deciding.Verdict())
	if r.inform != "" {
		out.WriteString("\n== Information only, never part of the stop rule ==\n")
		if _, err := writeShelterReport(&out, r.inform, r.k); err != nil {
			return err
		}
	}
	_, err = io.WriteString(stdout, out.String())
	return err
}

func parseShelterRequest(args []string, stderr io.Writer) (shelterRequest, error) {
	fs := flag.NewFlagSet("shelter-residuals", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var r shelterRequest
	fs.Float64Var(&r.k, "k", 0, "the sigmoid's scale K")
	fs.StringVar(&r.decide, "decide", "", "the positions file the stop rule is judged on")
	fs.StringVar(&r.inform, "inform", "", "a positions file reported for information only")
	if err := fs.Parse(args); err != nil {
		return shelterRequest{}, fmt.Errorf("%w: %w", errShelterUsage, err)
	}
	if fs.NArg() != 0 || r.decide == "" {
		return shelterRequest{}, errShelterUsage
	}
	if !(r.k > 0) {
		return shelterRequest{}, errShelterK
	}
	return r, nil
}

func writeShelterHeader(out *strings.Builder, k float64) error {
	result, err := bench.Run(search.DefaultHashMB)
	if err != nil {
		return fmt.Errorf("run the bench: %w", err)
	}
	fmt.Fprintf(out, "engine       %s\nbench        %d\nevaluation   %s\nK            %g\n",
		version.Full(), result.Nodes, selfplay.EvaluationFingerprint(), k)
	fmt.Fprintf(out, "bootstrap    blocks of %d lines, %d resamples with replacement, SplitMix seeded %d, "+
		"nearest-rank percentiles\n", shelter.BlockLines, shelter.Resamples, shelter.Seed)
	return nil
}

func writeShelterReport(out *strings.Builder, path string, k float64) (shelter.Report, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return shelter.Report{}, fmt.Errorf("read the positions: %w", err)
	}
	blocks, err := shelter.ReadBlocks(bytes.NewReader(content), k)
	if err != nil {
		return shelter.Report{}, fmt.Errorf("%s: %w", path, err)
	}
	report, err := shelter.NewReport(blocks)
	if err != nil {
		return shelter.Report{}, fmt.Errorf("%s: %w", path, err)
	}
	fmt.Fprintf(out, "file         %s\nsha256       %s\nlines        %d in %d blocks\n\n",
		path, sha256Text(content), report.Total.Lines, len(blocks))
	out.WriteString(report.Table())
	return report, nil
}
