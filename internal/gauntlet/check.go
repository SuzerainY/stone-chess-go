package gauntlet

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/uciclient"
)

const engineTimeout = 10 * time.Second

var (
	errSHA256Mismatch = errors.New("SHA-256 differs from the engine list")
	errProtocolOption = errors.New("the gauntlet protocol requires")
	errAnchorHash     = errors.New("every anchor plays with a 128 MB hash, and the engine list sets none")
)

var (
	protocolHash    = Option{Name: "Hash", Value: "128"}
	protocolOptions = [...]Option{protocolHash, {Name: "Threads", Value: "1"}}
)

func Check(ctx context.Context, r Roster, stoneExe string) error {
	errs := []error{checkStone(ctx, r.Stone, stoneExe)}
	for i := range r.Anchors {
		errs = append(errs, checkAnchor(ctx, &r.Anchors[i]))
	}
	return errors.Join(errs...)
}

func checkStone(ctx context.Context, s Stone, exe string) error {
	if err := checkPath(exe); err != nil {
		return fmt.Errorf("%s: %w", s.Name, err)
	}
	if err := probe(ctx, exe, s.Options); err != nil {
		return fmt.Errorf("%s: %w", s.Name, err)
	}
	return nil
}

func checkAnchor(ctx context.Context, a *Anchor) error {
	if err := checkSHA256(a.Path, a.SHA256); err != nil {
		return fmt.Errorf("%s: %w", a.Name, err)
	}
	if optionValue(a.Options, protocolHash.Name) == "" {
		return fmt.Errorf("%s: %w", a.Name, errAnchorHash)
	}
	if err := probe(ctx, a.Path, a.Options); err != nil {
		return fmt.Errorf("%s: %w", a.Name, err)
	}
	return nil
}

func checkSHA256(path string, want [sha256.Size]byte) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if got := sha256.Sum256(data); got != want {
		return fmt.Errorf("%w: %s has %x", errSHA256Mismatch, path, got)
	}
	return nil
}

func probe(ctx context.Context, path string, options []Option) error {
	ctx, cancel := context.WithTimeout(ctx, engineTimeout)
	defer cancel()
	e, err := uciclient.Start(ctx, path)
	if err != nil {
		return err
	}
	return errors.Join(checkProtocolOptions(e, options), setOptions(ctx, e, options), e.Close(ctx))
}

func setOptions(ctx context.Context, e *uciclient.Engine, options []Option) error {
	errs := make([]error, 0, len(options))
	for _, o := range options {
		errs = append(errs, e.SetOption(ctx, o.Name, o.Value))
	}
	return errors.Join(errs...)
}

func checkProtocolOptions(e *uciclient.Engine, options []Option) error {
	var errs []error
	for _, want := range protocolOptions {
		if e.HasOption(want.Name) && optionValue(options, want.Name) != want.Value {
			errs = append(errs, fmt.Errorf("%w %s=%s", errProtocolOption, want.Name, want.Value))
		}
	}
	return errors.Join(errs...)
}

func optionValue(options []Option, name string) string {
	for _, o := range options {
		if strings.EqualFold(o.Name, name) {
			return o.Value
		}
	}
	return ""
}
