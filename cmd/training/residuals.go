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
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/residuals"
	"github.com/SuzerainY/stone-chess-go/v2/internal/training/selfplay"
	"github.com/SuzerainY/stone-chess-go/v2/internal/version"
)

const sha256Label = "sha256       "

var (
	errResidualsUsage = errors.New("usage: training residuals -k <k> -patterns <pattern,...> " +
		"-decide <positions file> [-before <report file>]")
	errResidualsK  = errors.New("want a positive k")
	errOtherDecide = errors.New("the report before the fit was made on another positions file")
	errOtherGated  = errors.New("the report before the fit has gate lines for other patterns")
)

type residualsRequest struct {
	k              float64
	patterns       residuals.PatternSet
	decide, before string
}

func checkResiduals(args []string, stdout, stderr io.Writer) error {
	r, err := parseResidualsRequest(args, stderr)
	if err != nil {
		return err
	}
	var out strings.Builder
	if err := writeResidualsHeader(&out, r.k, r.patterns); err != nil {
		return err
	}
	report, digest, err := writeResidualsReport(&out, r.decide, r.k, r.patterns)
	if err != nil {
		return err
	}
	if r.before != "" {
		if err := writeResidualsGate(&out, r.before, digest, &report); err != nil {
			return err
		}
	}
	_, err = io.WriteString(stdout, out.String())
	return err
}

func parseResidualsRequest(args []string, stderr io.Writer) (residualsRequest, error) {
	fs := flag.NewFlagSet("residuals", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var r residualsRequest
	var patterns string
	fs.Float64Var(&r.k, "k", 0, "the sigmoid's scale K")
	fs.StringVar(&patterns, "patterns", "", "the patterns to measure, separated by commas")
	fs.StringVar(&r.decide, "decide", "", "the positions file the residuals are measured on")
	fs.StringVar(&r.before, "before", "", "this command's report from before the fit, to apply the after-fit gate")
	if err := fs.Parse(args); err != nil {
		return residualsRequest{}, fmt.Errorf("%w: %w", errResidualsUsage, err)
	}
	if fs.NArg() != 0 || r.decide == "" {
		return residualsRequest{}, errResidualsUsage
	}
	if !(r.k > 0) {
		return residualsRequest{}, errResidualsK
	}
	var err error
	if r.patterns, err = residuals.ParsePatternSet(patterns); err != nil {
		return residualsRequest{}, fmt.Errorf("%w: -patterns: %w", errResidualsUsage, err)
	}
	return r, nil
}

func writeResidualsHeader(out *strings.Builder, k float64, patterns residuals.PatternSet) error {
	result, err := bench.Run(search.DefaultHashMB)
	if err != nil {
		return fmt.Errorf("run the bench: %w", err)
	}
	fmt.Fprintf(out, "engine       %s\nbench        %d\nevaluation   %s\nK            %g\n",
		version.Full(), result.Nodes, selfplay.EvaluationFingerprint(), k)
	fmt.Fprintf(out, "patterns     %v\n", patterns)
	fmt.Fprintf(out, "bootstrap    blocks of %d lines, %d resamples with replacement, SplitMix seeded %d, "+
		"nearest-rank percentiles; residuals weighted by P(1-P)\n",
		residuals.BlockLines, residuals.Resamples, residuals.Seed)
	return nil
}

func writeResidualsReport(
	out *strings.Builder, path string, k float64, patterns residuals.PatternSet,
) (residuals.Report, string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return residuals.Report{}, "", fmt.Errorf("read the positions: %w", err)
	}
	blocks, err := residuals.ReadBlocks(bytes.NewReader(content), k)
	if err != nil {
		return residuals.Report{}, "", fmt.Errorf("%s: %w", path, err)
	}
	report, err := residuals.NewReport(blocks, patterns)
	if err != nil {
		return residuals.Report{}, "", fmt.Errorf("%s: %w", path, err)
	}
	digest := sha256Text(content)
	fmt.Fprintf(out, "file         %s\n%s%s\nlines        %d in %d blocks\n\n",
		path, sha256Label, digest, report.Total.Lines, len(blocks))
	out.WriteString(report.Table() + "\n" + report.Overlaps() + "\n" + report.Populations() + "\n" +
		report.GateLines())
	return report, digest, nil
}

func writeResidualsGate(out *strings.Builder, path, digest string, after *residuals.Report) error {
	text, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read the report before the fit: %w", err)
	}
	if !strings.Contains(string(text), "\n"+sha256Label+digest+"\n") {
		return fmt.Errorf("%s: %w", path, errOtherDecide)
	}
	before, gated, err := residuals.ParseGateLines(string(text))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if gated != after.Patterns {
		return fmt.Errorf("%s: %v, not %v: %w", path, gated, after.Patterns, errOtherGated)
	}
	verdict, _ := residuals.Gate(&before, &after.Measures, after.Patterns)
	out.WriteString("\n== After-fit gate against " + path + " ==\n" + verdict)
	return nil
}
