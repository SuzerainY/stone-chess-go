package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/SuzerainY/stone-chess-go/internal/bench"
	"github.com/SuzerainY/stone-chess-go/internal/search"
	"github.com/SuzerainY/stone-chess-go/internal/training/pawnresiduals"
	"github.com/SuzerainY/stone-chess-go/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/internal/version"
)

const sha256Label = "sha256       "

var (
	errPawnUsage = errors.New(
		"usage: training pawn-residuals -k <k> -decide <positions file> [-before <report file>]")
	errPawnK       = errors.New("want a positive k")
	errOtherDecide = errors.New("the report before the fit was made on another positions file")
)

type pawnRequest struct {
	k              float64
	decide, before string
}

func checkPawns(args []string, stdout, stderr io.Writer) error {
	r, err := parsePawnRequest(args, stderr)
	if err != nil {
		return err
	}
	var out strings.Builder
	if err := writePawnHeader(&out, r.k); err != nil {
		return err
	}
	report, digest, err := writePawnReport(&out, r.decide, r.k)
	if err != nil {
		return err
	}
	if r.before != "" {
		if err := writePawnGate(&out, r.before, digest, &report); err != nil {
			return err
		}
	}
	_, err = io.WriteString(stdout, out.String())
	return err
}

func parsePawnRequest(args []string, stderr io.Writer) (pawnRequest, error) {
	fs := flag.NewFlagSet("pawn-residuals", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var r pawnRequest
	fs.Float64Var(&r.k, "k", 0, "the sigmoid's scale K")
	fs.StringVar(&r.decide, "decide", "", "the positions file the residuals are measured on")
	fs.StringVar(&r.before, "before", "", "this command's report from before the fit, to apply the after-fit gate")
	if err := fs.Parse(args); err != nil {
		return pawnRequest{}, fmt.Errorf("%w: %w", errPawnUsage, err)
	}
	if fs.NArg() != 0 || r.decide == "" {
		return pawnRequest{}, errPawnUsage
	}
	if !(r.k > 0) {
		return pawnRequest{}, errPawnK
	}
	return r, nil
}

func writePawnHeader(out *strings.Builder, k float64) error {
	result, err := bench.Run(search.DefaultHashMB)
	if err != nil {
		return fmt.Errorf("run the bench: %w", err)
	}
	fmt.Fprintf(out, "engine       %s\nbench        %d\nevaluation   %s\nK            %g\n",
		version.Full(), result.Nodes, selfplay.EvaluationFingerprint(), k)
	fmt.Fprintf(out, "bootstrap    blocks of %d lines, %d resamples with replacement, SplitMix seeded %d, "+
		"nearest-rank percentiles; residuals weighted by P(1-P)\n",
		pawnresiduals.BlockLines, pawnresiduals.Resamples, pawnresiduals.Seed)
	return nil
}

func writePawnReport(out *strings.Builder, path string, k float64) (pawnresiduals.Report, string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return pawnresiduals.Report{}, "", fmt.Errorf("read the positions: %w", err)
	}
	blocks, err := pawnresiduals.ReadBlocks(bytes.NewReader(content), k)
	if err != nil {
		return pawnresiduals.Report{}, "", fmt.Errorf("%s: %w", path, err)
	}
	report, err := pawnresiduals.NewReport(blocks)
	if err != nil {
		return pawnresiduals.Report{}, "", fmt.Errorf("%s: %w", path, err)
	}
	digest := sha256Text(content)
	fmt.Fprintf(out, "file         %s\n%s%s\nlines        %d in %d blocks\n\n",
		path, sha256Label, digest, report.Total.Lines, len(blocks))
	out.WriteString(report.Table() + "\n" + report.GateLines())
	return report, digest, nil
}

func writePawnGate(out *strings.Builder, path, digest string, after *pawnresiduals.Report) error {
	text, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read the report before the fit: %w", err)
	}
	if !strings.Contains(string(text), "\n"+sha256Label+digest+"\n") {
		return fmt.Errorf("%s: %w", path, errOtherDecide)
	}
	before, err := pawnresiduals.ParseGateLines(string(text))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	verdict, _ := pawnresiduals.Gate(&before, &after.Measures)
	out.WriteString("\n== After-fit gate against " + path + " ==\n" + verdict)
	return nil
}
