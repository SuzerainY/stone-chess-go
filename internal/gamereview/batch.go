package gamereview

import (
	"context"
	"errors"
	"fmt"
	"os"
)

func Batch(ctx context.Context, sel Selection, o *Oracle, out string) (int, error) {
	reviews, err := selectReviews(sel)
	if err != nil {
		return 0, err
	}
	if err := os.Mkdir(out, dirPerm); err != nil {
		return 0, fmt.Errorf("output directory: %w", withoutPath(err))
	}
	if err := analyse(ctx, o, reviews); err != nil {
		return 0, errors.Join(err, removeEmpty(out))
	}
	if err := writeTables(out, reviews, &batchLayout); err != nil {
		return 0, err
	}
	return len(reviews), nil
}

func removeEmpty(dir string) error {
	if err := os.Remove(dir); err != nil {
		return fmt.Errorf("remove output directory: %w", withoutPath(err))
	}
	return nil
}
