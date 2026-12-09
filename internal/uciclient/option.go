package uciclient

import (
	"context"
	"errors"
	"fmt"
	"strconv"
)

var (
	ErrUnknownOption = errors.New("option not advertised by the engine")
	ErrOptionValue   = errors.New("value the engine did not advertise")
	errNoSpinRange   = errors.New("spin option advertised without integer min and max")
)

const (
	spinType = "spin"
	minWord  = "min"
	maxWord  = "max"
)

type valueRule func(value string) error

func (e *Engine) HasOption(name string) bool {
	_, ok := e.options[optionKey(name)]
	return ok
}

func (e *Engine) SetOption(ctx context.Context, name, value string) error {
	if err := e.usable(); err != nil {
		return fmt.Errorf("set option %q: %w", name, err)
	}
	accepts, ok := e.options[optionKey(name)]
	if !ok {
		return fmt.Errorf("set option %q: %w", name, ErrUnknownOption)
	}
	if err := accepts(value); err != nil {
		return fmt.Errorf("set option %q: %w", name, err)
	}
	if err := e.command(ctx, "setoption name "+name+" value "+value); err != nil {
		return fmt.Errorf("set option %q: %w", name, err)
	}
	return nil
}

func ruleFor(typeFields []string) valueRule {
	if len(typeFields) == 0 || typeFields[0] != spinType {
		return anyValue
	}
	return spinRule(typeFields[1:])
}

func anyValue(string) error {
	return nil
}

func spinRule(fields []string) valueRule {
	lo, loErr := strconv.ParseInt(valueAfter(fields, minWord), 10, 64)
	hi, hiErr := strconv.ParseInt(valueAfter(fields, maxWord), 10, 64)
	if loErr != nil || hiErr != nil {
		return refuseAll
	}
	return func(value string) error {
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || n < lo || n > hi {
			return fmt.Errorf("%w: %q, want an integer from %d to %d", ErrOptionValue, value, lo, hi)
		}
		return nil
	}
}

func refuseAll(value string) error {
	return fmt.Errorf("%w: %q: %w", ErrOptionValue, value, errNoSpinRange)
}

func valueAfter(fields []string, word string) string {
	for i := range len(fields) - 1 {
		if fields[i] == word {
			return fields[i+1]
		}
	}
	return ""
}
