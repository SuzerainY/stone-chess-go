package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/SuzerainY/stone-chess-go/v2/internal/positiontypes"
)

var (
	errUsage = errors.New("usage: position-types [-proof] [-json] < FENs, one a line; " +
		"or position-types -list; or position-types -answers")
	errUnreadable = errors.New("lines that could not be read as positions")
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("position-types: ")
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		log.Fatal(err)
	}
}

func run(args []string, in io.Reader, out, errOut io.Writer) error {
	flags := flag.NewFlagSet("position-types", flag.ContinueOnError)
	flags.SetOutput(errOut)
	var o positiontypes.Options
	flags.BoolVar(&o.Proof, "proof", false, "give the reason for every type")
	flags.BoolVar(&o.JSON, "json", false, "write each answer as one line of JSON")
	list := flags.Bool("list", false, "write the list of types as JSON, and read nothing")
	answers := flags.Bool("answers", false, "write the types of the list's corpus as answers.tsv, and read nothing")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %w", errUsage, err)
	}
	if flags.NArg() != 0 || chosen(*list, *answers, o.Proof || o.JSON) > 1 {
		return errUsage
	}
	this, err := positiontypes.ThisList()
	if err != nil {
		return err
	}
	switch {
	case *list:
		return positiontypes.WriteList(out, &this)
	case *answers:
		return positiontypes.WriteCorpusAnswers(out, &this)
	}
	return answerLines(in, out, &this, o)
}

func chosen(modes ...bool) int {
	n := 0
	for _, on := range modes {
		if on {
			n++
		}
	}
	return n
}

func answerLines(in io.Reader, out io.Writer, this *positiontypes.List, o positiontypes.Options) error {
	unreadable, err := positiontypes.AnswerLines(in, out, this, o)
	if err != nil {
		return err
	}
	if unreadable > 0 {
		return fmt.Errorf("%w: %d", errUnreadable, unreadable)
	}
	return nil
}
