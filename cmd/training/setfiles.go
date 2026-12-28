package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type setFiles struct {
	paths   []string
	files   []*os.File
	writers []*bufio.Writer
}

func createSetFiles(dir string, names []string) (*setFiles, error) {
	if err := os.Mkdir(dir, directoryMode); err != nil {
		return nil, fmt.Errorf("make a new directory: %w", err)
	}
	s := &setFiles{}
	for _, name := range names {
		path := filepath.Join(dir, name)
		f, err := os.Create(path + partialSuffix)
		if err != nil {
			return nil, errors.Join(fmt.Errorf("create %s: %w", name, err), s.close())
		}
		s.paths, s.files, s.writers = append(s.paths, path), append(s.files, f), append(s.writers, bufio.NewWriter(f))
	}
	return s, nil
}

func (s *setFiles) finish() error {
	for i, w := range s.writers {
		if err := w.Flush(); err != nil {
			return errors.Join(fmt.Errorf("write %s: %w", filepath.Base(s.paths[i]), err), s.close())
		}
	}
	if err := s.close(); err != nil {
		return err
	}
	for _, path := range s.paths {
		if err := os.Rename(path+partialSuffix, path); err != nil {
			return fmt.Errorf("finish %s: %w", filepath.Base(path), err)
		}
	}
	return nil
}

func (s *setFiles) close() error {
	errs := make([]error, 0, len(s.files))
	for _, f := range s.files {
		errs = append(errs, f.Close())
	}
	return errors.Join(errs...)
}

func writeNewFile(path, text string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return fmt.Errorf("create a new file: %w", err)
	}
	if _, err := f.WriteString(text); err != nil {
		return errors.Join(fmt.Errorf("write %s: %w", filepath.Base(path), err), f.Close())
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("write %s: %w", filepath.Base(path), err)
	}
	return nil
}
