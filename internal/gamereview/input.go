package gamereview

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/notation"
)

const (
	pgnExtension  = ".pgn"
	gameIDMarker  = " - "
	gameTagPrefix = "game "
)

var (
	ErrNoGames     = errors.New("no game selected")
	ErrGameMissing = errors.New("no game has this ID")
	ErrDuplicate   = errors.New("game appears twice")
)

type Selection struct {
	Paths []string
	Since time.Time
	Game  string
}

type source struct {
	label string
	game  notation.Game
}

func load(paths []string) ([]source, error) {
	files, err := pgnFiles(paths)
	if err != nil {
		return nil, err
	}
	var sources []source
	for i, path := range files {
		label := fileLabel(path, i)
		games, err := readGames(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}
		for _, g := range games {
			sources = append(sources, source{label: label, game: g})
		}
	}
	return sources, nil
}

func pgnFiles(paths []string) ([]string, error) {
	var files []string
	for i, path := range paths {
		found, err := expand(path)
		if err != nil {
			return nil, fmt.Errorf("argument %d: %w", i+1, withoutPath(err))
		}
		files = append(files, found...)
	}
	return files, nil
}

func expand(path string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return []string{path}, nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), pgnExtension) {
			files = append(files, filepath.Join(path, entry.Name()))
		}
	}
	slices.Sort(files)
	return files, nil
}

func readGames(path string) ([]notation.Game, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, withoutPath(err)
	}
	return notation.ParseGames(string(text))
}

func withoutPath(err error) error {
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		return fmt.Errorf("%s: %w", pathErr.Op, pathErr.Err)
	}
	return err
}

func fileLabel(path string, index int) string {
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if _, id, found := strings.CutLast(name, gameIDMarker); found {
		return gameTagPrefix + id
	}
	return fmt.Sprintf("file %d", index+1)
}

func (s Selection) chosen(id string, start time.Time) bool {
	return !start.Before(s.Since) && (s.Game == "" || id == s.Game)
}
