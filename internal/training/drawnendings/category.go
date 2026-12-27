package drawnendings

type Category uint8

const (
	Unknown Category = iota
	Win
	SyzygyWin
	MaybeWin
	CursedWin
	Draw
	BlessedLoss
	MaybeLoss
	SyzygyLoss
	Loss
	NumCategories
)

var (
	categoryTexts = [NumCategories]string{
		"unknown", "win", "syzygy-win", "maybe-win", "cursed-win", "draw", "blessed-loss", "maybe-loss", "syzygy-loss",
		"loss",
	}
	categoriesByText = categoryNames()
)

func (c Category) String() string {
	return categoryTexts[c]
}

func categoryNames() map[string]Category {
	names := map[string]Category{}
	for c := range NumCategories {
		names[c.String()] = c
	}
	return names
}
