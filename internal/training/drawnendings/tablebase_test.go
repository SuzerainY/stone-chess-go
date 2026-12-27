package drawnendings

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

type answer struct {
	status int
	body   string
}

type fakeTablebase struct {
	answers  []answer
	requests []*http.Request
}

func (f *fakeTablebase) start(t *testing.T) *Tablebase {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.requests = append(f.requests, r)
		a := f.answers[0]
		f.answers = f.answers[1:]
		w.WriteHeader(a.status)
		if _, err := w.Write([]byte(a.body)); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	return &Tablebase{URL: server.URL + "/standard", Client: server.Client(), Wait: f.wait}
}

func (f *fakeTablebase) wait(context.Context, time.Duration) error {
	return nil
}

func recordingWait(waits *[]time.Duration) func(context.Context, time.Duration) error {
	return func(_ context.Context, d time.Duration) error {
		*waits = append(*waits, d)
		return nil
	}
}

func TestTheTablebaseIsAskedWithTheFENAloneAndItsUserAgent(t *testing.T) {
	f := &fakeTablebase{answers: []answer{{http.StatusOK, `{"category":"draw","dtz":0,"moves":[]}`}}}
	tb := f.start(t)
	got, err := tb.Category(context.Background(), rookPawnFEN)
	if err != nil || got != Draw {
		t.Fatalf("got %v, %v, want draw", got, err)
	}
	r := f.requests[0]
	query := r.URL.Query()
	if r.Method != http.MethodGet || r.URL.Path != "/standard" || len(query) != 1 || query.Get("fen") != rookPawnFEN {
		t.Errorf("asked %s %s", r.Method, r.URL)
	}
	if r.UserAgent() != UserAgent || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
		t.Errorf("sent headers %v", r.Header)
	}
}

func TestEveryCategoryIsReadByItsName(t *testing.T) {
	for c := range NumCategories {
		f := &fakeTablebase{answers: []answer{{http.StatusOK, `{"category":"` + c.String() + `"}`}}}
		got, err := f.start(t).Category(context.Background(), rookPawnFEN)
		if err != nil || got != c {
			t.Errorf("%v read as %v, %v", c, got, err)
		}
	}
}

func TestQueriesWaitTheGapAndARetryWaitsAMinute(t *testing.T) {
	f := &fakeTablebase{answers: []answer{
		{http.StatusOK, `{"category":"win"}`},
		{http.StatusTooManyRequests, ""},
		{http.StatusServiceUnavailable, ""},
		{http.StatusOK, `{"category":"loss"}`},
	}}
	tb := f.start(t)
	var waits []time.Duration
	tb.Wait = recordingWait(&waits)
	for _, want := range []Category{Win, Loss} {
		if got, err := tb.Category(context.Background(), rookPawnFEN); err != nil || got != want {
			t.Fatalf("got %v, %v, want %v", got, err, want)
		}
	}
	if want := []time.Duration{QueryGap, RetryWait, RetryWait}; !slices.Equal(waits, want) {
		t.Errorf("waited %v, want %v", waits, want)
	}
}

func TestTheTablebaseGivesUpAfterItsAttempts(t *testing.T) {
	f := &fakeTablebase{}
	for range Attempts {
		f.answers = append(f.answers, answer{http.StatusTooManyRequests, ""})
	}
	if _, err := f.start(t).Category(context.Background(), rookPawnFEN); !errors.Is(err, ErrAttempts) {
		t.Fatalf("got %v, want %v", err, ErrAttempts)
	}
	if len(f.requests) != Attempts {
		t.Errorf("asked %d times, want %d", len(f.requests), Attempts)
	}
}

func TestABadAnswerFailsAtOnce(t *testing.T) {
	for _, c := range []struct {
		a    answer
		want error
	}{
		{answer{http.StatusBadRequest, `{"error":"bad fen"}`}, ErrStatus},
		{answer{http.StatusNotFound, ""}, ErrStatus},
		{answer{http.StatusOK, `{"category":`}, ErrAnswer},
		{answer{http.StatusOK, `{"category":"sure-draw"}`}, ErrAnswer},
		{answer{http.StatusOK, `{}`}, ErrAnswer},
	} {
		f := &fakeTablebase{answers: []answer{c.a}}
		if _, err := f.start(t).Category(context.Background(), rookPawnFEN); !errors.Is(err, c.want) {
			t.Errorf("%+v: %v, want %v", c.a, err, c.want)
		}
		if len(f.requests) != 1 {
			t.Errorf("%+v: asked %d times, want once", c.a, len(f.requests))
		}
	}
}

func TestAWaitEndsWhenTheContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sleep(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want %v", err, context.Canceled)
	}
	if err := sleep(context.Background(), time.Nanosecond); err != nil {
		t.Fatal(err)
	}
}

func TestTheDefaultTablebaseIsLichesss(t *testing.T) {
	tb := NewTablebase()
	if tb.URL != LichessTablebase || tb.Client.Timeout == 0 || tb.Wait == nil {
		t.Fatalf("got %+v", tb)
	}
}
