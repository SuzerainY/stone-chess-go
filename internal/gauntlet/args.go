package gauntlet

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	StoneArgsFile    = "stone.args"
	anchorArgsPrefix = "anchor-"
	argsSuffix       = ".args"
	argsDirMode      = 0o755
	argsFileMode     = 0o644
)

func AnchorArgsFile(slug string) string {
	return anchorArgsPrefix + slug + argsSuffix
}

func Prepare(ctx context.Context, enginesPath, stoneExe, argsDir string) ([]string, error) {
	roster, err := readRoster(enginesPath)
	if err != nil {
		return nil, err
	}
	if err := Check(ctx, roster, stoneExe); err != nil {
		return nil, err
	}
	return writeArgs(argsDir, roster, stoneExe)
}

func readRoster(path string) (Roster, error) {
	f, err := os.Open(path)
	if err != nil {
		return Roster{}, err
	}
	roster, parseErr := ParseRoster(f)
	if err := f.Close(); err != nil {
		return Roster{}, fmt.Errorf("close %s: %w", path, err)
	}
	if parseErr != nil {
		return Roster{}, fmt.Errorf("%s: %w", path, parseErr)
	}
	return roster, nil
}

func writeArgs(dir string, r Roster, stoneExe string) ([]string, error) {
	if err := os.MkdirAll(dir, argsDirMode); err != nil {
		return nil, err
	}
	if err := writeArgsFile(dir, StoneArgsFile, engineArgs(stoneExe, r.Stone.Name, r.Stone.Options)); err != nil {
		return nil, err
	}
	slugs := make([]string, 0, len(r.Anchors))
	for _, a := range r.Anchors {
		if err := writeArgsFile(dir, AnchorArgsFile(Slug(a.Name)), engineArgs(a.Path, a.Name, a.Options)); err != nil {
			return nil, err
		}
		slugs = append(slugs, Slug(a.Name))
	}
	return slugs, nil
}

func engineArgs(path, name string, options []Option) []string {
	args := []string{"-engine", "cmd=" + path, "name=" + name}
	for _, o := range options {
		args = append(args, "option."+o.Name+optionAssign+o.Value)
	}
	return args
}

func writeArgsFile(dir, name string, args []string) error {
	text := strings.Join(args, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), argsFileMode); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	return nil
}
