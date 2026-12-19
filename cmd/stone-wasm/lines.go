package main

import (
	"bytes"
	"sync"
)

type lineQueue struct {
	mu      sync.Mutex
	arrived sync.Cond
	pending []byte
}

func newLineQueue() *lineQueue {
	q := &lineQueue{}
	q.arrived.L = &q.mu
	return q
}

func (q *lineQueue) push(line string) {
	q.mu.Lock()
	q.pending = append(append(q.pending, line...), '\n')
	q.mu.Unlock()
	q.arrived.Signal()
}

func (q *lineQueue) Read(p []byte) (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.pending) == 0 {
		q.arrived.Wait()
	}
	n := copy(p, q.pending)
	q.pending = q.pending[:copy(q.pending, q.pending[n:])]
	return n, nil
}

type lineWriter struct {
	post    func(string)
	partial []byte
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.partial = append(w.partial, p...)
	rest := w.partial
	for end := bytes.IndexByte(rest, '\n'); end >= 0; end = bytes.IndexByte(rest, '\n') {
		w.post(string(rest[:end]))
		rest = rest[end+1:]
	}
	w.partial = w.partial[:copy(w.partial, rest)]
	return len(p), nil
}
