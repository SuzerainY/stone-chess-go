package drawnendings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	LichessTablebase = "https://tablebase.lichess.ovh/standard"
	UserAgent        = "stone-chess-go drawn-endings (github.com/SuzerainY/stone-chess-go)"
	QueryGap         = time.Second
	RetryWait        = time.Minute
	Attempts         = 5
	requestTimeout   = 30 * time.Second
	maxAnswerBytes   = 1 << 20
	fenParameter     = "fen"
)

var (
	ErrAnswer   = errors.New("the tablebase gave no category")
	ErrStatus   = errors.New("the tablebase refused the request")
	ErrAttempts = fmt.Errorf("the tablebase failed %d attempts", Attempts)
	retried     = [...]bool{
		http.StatusTooManyRequests: true, http.StatusInternalServerError: true,
		http.StatusBadGateway: true, http.StatusServiceUnavailable: true, http.StatusGatewayTimeout: true,
	}
)

type Tablebase struct {
	URL     string
	Client  *http.Client
	Wait    func(context.Context, time.Duration) error
	queried bool
}

func NewTablebase() *Tablebase {
	return &Tablebase{URL: LichessTablebase, Client: &http.Client{Timeout: requestTimeout}, Wait: sleep}
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return context.Cause(ctx)
	case <-t.C:
		return nil
	}
}

func (t *Tablebase) Category(ctx context.Context, fen string) (Category, error) {
	var failures []error
	for attempt := range Attempts {
		if err := t.pause(ctx, attempt); err != nil {
			return Unknown, err
		}
		c, retry, err := t.ask(ctx, fen)
		if !retry {
			return c, err
		}
		failures = append(failures, err)
	}
	return Unknown, fmt.Errorf("%s: %w: %w", fen, ErrAttempts, errors.Join(failures...))
}

func (t *Tablebase) pause(ctx context.Context, attempt int) error {
	waits := [2]time.Duration{QueryGap, RetryWait}
	if !t.queried {
		t.queried = true
		return nil
	}
	return t.Wait(ctx, waits[indicator(attempt > 0)])
}

func (t *Tablebase) ask(ctx context.Context, fen string) (Category, bool, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet,
		t.URL+"?"+url.Values{fenParameter: {fen}}.Encode(), http.NoBody)
	if err != nil {
		return Unknown, false, fmt.Errorf("%s: %w", fen, err)
	}
	request.Header.Set("User-Agent", UserAgent)
	response, err := t.Client.Do(request)
	if err != nil {
		return Unknown, ctx.Err() == nil, fmt.Errorf("%s: %w", fen, err)
	}
	c, err := categoryOf(response)
	retry := response.StatusCode < len(retried) && retried[response.StatusCode]
	return c, retry, errors.Join(err, response.Body.Close())
}

func categoryOf(response *http.Response) (Category, error) {
	body, err := io.ReadAll(io.LimitReader(response.Body, maxAnswerBytes))
	if err != nil {
		return Unknown, fmt.Errorf("read the answer: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		return Unknown, fmt.Errorf("%w: %s", ErrStatus, response.Status)
	}
	var answer struct {
		Category string `json:"category"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return Unknown, fmt.Errorf("%w: %w", ErrAnswer, err)
	}
	c, known := categoriesByText[answer.Category]
	if !known {
		return Unknown, fmt.Errorf("%w: %q", ErrAnswer, answer.Category)
	}
	return c, nil
}
