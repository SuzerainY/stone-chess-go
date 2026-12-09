package gauntlet

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/SuzerainY/stone-chess-go/internal/uciclient"
)

const engineTimeout = 10 * time.Second

var (
	errSHA256Mismatch = errors.New("SHA-256 differs from the engine list")
	errIDName         = errors.New("id name differs from the engine list")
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
	if _, err := probe(ctx, exe, s.Options); err != nil {
		return fmt.Errorf("%s: %w", s.Name, err)
	}
	return nil
}

func checkAnchor(ctx context.Context, a *Anchor) error {
	if err := checkSHA256(a.Path, a.SHA256); err != nil {
		return fmt.Errorf("%s: %w", a.Name, err)
	}
	name, err := probe(ctx, a.Path, a.Options)
	if err != nil {
		return fmt.Errorf("%s: %w", a.Name, err)
	}
	if name != a.Name {
		return fmt.Errorf("%s: %w: the engine says %q", a.Name, errIDName, name)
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

func probe(ctx context.Context, path string, options []Option) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, engineTimeout)
	defer cancel()
	e, err := uciclient.Start(ctx, path)
	if err != nil {
		return "", err
	}
	setErr := setOptions(ctx, e, options)
	return e.Name(), errors.Join(setErr, e.Close(ctx))
}

func setOptions(ctx context.Context, e *uciclient.Engine, options []Option) error {
	errs := make([]error, 0, len(options))
	for _, o := range options {
		errs = append(errs, e.SetOption(ctx, o.Name, o.Value))
	}
	return errors.Join(errs...)
}
