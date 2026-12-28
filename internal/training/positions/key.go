package positions

import (
	"slices"
	"strings"
	"unicode"

	"github.com/SuzerainY/stone-chess-go/v2/internal/chess"
)

const (
	epdFields     = 4
	castlingOrder = "KQkq"
)

var (
	keyBySide       = [chess.NumColors]func(string) string{chess.White: sameEPD, chess.Black: mirroredEPD}
	mirroredSides   = strings.NewReplacer("w", "b", "b", "w")
	mirroredEPRanks = strings.NewReplacer("3", "6", "6", "3")
)

func epdOf(fen string) string {
	return strings.Join(strings.Fields(fen)[:epdFields], " ")
}

func keyOf(fen string, side chess.Color) string {
	return keyBySide[side](epdOf(fen))
}

func sameEPD(epd string) string {
	return epd
}

func mirroredEPD(epd string) string {
	fields := strings.Fields(epd)
	ranks := strings.Split(fields[0], "/")
	slices.Reverse(ranks)
	fields[0] = swapCase(strings.Join(ranks, "/"))
	fields[1] = mirroredSides.Replace(fields[1])
	fields[2] = mirroredCastling(fields[2])
	fields[3] = mirroredEPRanks.Replace(fields[3])
	return strings.Join(fields, " ")
}

func swapCase(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsUpper(r) {
			return unicode.ToLower(r)
		}
		return unicode.ToUpper(r)
	}, s)
}

func mirroredCastling(rights string) string {
	letters := []byte(swapCase(rights))
	slices.SortFunc(letters, func(a, b byte) int {
		return strings.IndexByte(castlingOrder, a) - strings.IndexByte(castlingOrder, b)
	})
	return string(letters)
}
