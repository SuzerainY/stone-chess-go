package gamereview

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	gameIDTag      = "GameId"
	dateTag        = "UTCDate"
	clockTag       = "UTCTime"
	timeControlTag = "TimeControl"
	resultTag      = "Result"
	terminationTag = "Termination"
	eventTag       = "Event"
	ecoTag         = "ECO"
	openingTag     = "Opening"
	fenTag         = "FEN"
	startLayout    = "2006.01.02 15:04:05"
	botTitle       = "BOT"
	botOpponent    = "bot"
	humanOpponent  = "human"
	rated          = "rated"
	casual         = "casual"
)

var (
	errMissingTag  = errors.New("missing tag")
	errTimeControl = errors.New("time control is not base+increment in seconds")
	errResult      = errors.New("unknown result")
)

var requiredTags = []string{gameIDTag, dateTag, clockTag, timeControlTag, resultTag, terminationTag}

var (
	eloTags        = [chess.NumColors + 1]string{chess.White: "WhiteElo", chess.Black: "BlackElo"}
	ratingDiffTags = [chess.NumColors + 1]string{chess.White: "WhiteRatingDiff", chess.Black: "BlackRatingDiff"}
	titleTags      = [chess.NumColors + 1]string{chess.White: "WhiteTitle", chess.Black: "BlackTitle"}
	ratedWords     = map[string]string{rated: rated, casual: casual}
)

type timeControl struct {
	text      string
	base      time.Duration
	increment time.Duration
}

func checkTags(tags map[string]string) error {
	for _, name := range requiredTags {
		if _, ok := tags[name]; !ok {
			return fmt.Errorf("%w %s", errMissingTag, name)
		}
	}
	return nil
}

func parseStart(tags map[string]string) (time.Time, error) {
	start, err := time.Parse(startLayout, tags[dateTag]+" "+tags[clockTag])
	if err != nil {
		return time.Time{}, fmt.Errorf("start time: %w", err)
	}
	return start, nil
}

func parseTimeControl(text string) (timeControl, error) {
	baseText, incrementText, ok := strings.Cut(text, "+")
	base, baseErr := strconv.ParseUint(baseText, 10, 32)
	increment, incrementErr := strconv.ParseUint(incrementText, 10, 32)
	if !ok || baseErr != nil || incrementErr != nil {
		return timeControl{}, fmt.Errorf("%w: %q", errTimeControl, text)
	}
	return timeControl{
		text:      text,
		base:      time.Duration(base) * time.Second,
		increment: time.Duration(increment) * time.Second,
	}, nil
}

func ratedText(event string) string {
	first, _, _ := strings.Cut(event, " ")
	return ratedWords[first]
}

func ratingAfter(tags map[string]string, c chess.Color) string {
	elo, eloErr := strconv.Atoi(tags[eloTags[c]])
	diff, diffErr := strconv.Atoi(tags[ratingDiffTags[c]])
	if eloErr != nil || diffErr != nil {
		return ""
	}
	return strconv.Itoa(elo + diff)
}
