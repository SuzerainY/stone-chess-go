package uciclient

import (
	"context"
	"errors"
	"fmt"
)

var ErrUnknownOption = errors.New("option not advertised by the engine")

func (e *Engine) SetOption(ctx context.Context, name, value string) error {
	if err := e.usable(); err != nil {
		return fmt.Errorf("set option %q: %w", name, err)
	}
	if !e.options[optionKey(name)] {
		return fmt.Errorf("set option %q: %w", name, ErrUnknownOption)
	}
	if err := e.command(ctx, "setoption name "+name+" value "+value); err != nil {
		return fmt.Errorf("set option %q: %w", name, err)
	}
	return nil
}
