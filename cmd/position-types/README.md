# position-types

`position-types` names the position types of chess positions: whether a position is a middlegame or an ending, which side is ahead in material, whether a king is in the center, whether there is an isolated queen's pawn or an outpost, and 41 types in all. It uses the same code as the Stone chess engine's training tools. The types, their rules and their versions are in [docs/position-types.md](https://github.com/SuzerainY/stone-chess-go/blob/main/docs/position-types.md).

Each release holds:

| File | What it is |
|---|---|
| `position-types-vX.Y.Z-windows-amd64.exe` | the program for Windows on 64-bit Intel or AMD |
| `position-types-vX.Y.Z-linux-amd64` | the program for Linux on 64-bit Intel or AMD |
| `answers.tsv` | the program's answers for the list's corpus of positions, to check another implementation against |
| `README.md` | this file |
| `LICENSE` | the program's license |
| `SHA256SUMS` | the SHA-256 of each file |

The program needs nothing else installed. Both builds run on any 64-bit Intel or AMD processor, and before each release is published, each build is run on its own system and checked to reproduce `answers.tsv` exactly.

## Running it

The program reads FENs from standard input, one a line, and answers each line in order. A line needs at least the first four fields of a FEN: the board, the side to move, castling and en passant, as in `8/8/8/8/8/8/8/K6k w - -`. The two clocks may be left out. The castling field is read but never used, so Chess960 FENs work too.

On Windows, rename the download to `position-types.exe`, put your FENs in `positions.txt`, and in PowerShell run:

```
Get-Content positions.txt | .\position-types.exe
```

On Linux, rename the download to `position-types`, then run:

```
chmod +x position-types
./position-types < positions.txt
```

The first line names the list's version and fingerprint. Then comes each FEN, followed by one indented line for each type it has. Add `-proof` to give the reason for each type:

```
$ echo "r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 4 4" | ./position-types -proof
position types 2.0.0 85c48c56ed92edd6cfb2260b7b6ad79ebe623b531893c82af1e113ceadb974c4
r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 4 4
  phase-middlegame: phase 24 (17 to 24; knights and bishops count 1, rooks 2, queens 4)
  men-8-plus: men, kings included 32 (at least 8)
  material-level: points: white 39, black 39; difference 0 (at most 1; pawns count 1, knights and bishops 3, rooks 5, queens 9); neither side is ahead
  symmetric-pawn-files: every file holds as many white pawns as black | white: pawns 8 (at least 4) | black: pawns 8 (at least 4)
  kings-uncastled: phase 24 (at least 17) | white: king e1; the king is on its first rank; the king is on the d- or e-file | black: king e8; the king is on its first rank; the king is on the d- or e-file
```

A reason gives each number the rule measured, with the limits it had to meet, the squares that made it hold, and the facts it checked. A rule that holds for each side, or for several pieces, gives one part for each, separated by ` | `.

- A position whose side to move is in check is answered "not covered", with no types.
- A line that is not a FEN, a blank line included, is answered with the reason it could not be read. The lines after it are still answered, so there is always one answer for each line. The program then exits with status 1.
- `-json` writes each answer as one line of JSON, with the list's version and fingerprint in each.
- `-list` writes the list of types as JSON.
- `-answers` writes `answers.tsv` again, from the corpus the program carries.

## Calling it from Python

```python
import json
import subprocess

fens = ["r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 4 4"]
run = subprocess.run(
    ["./position-types", "-json"],  # on Windows: [r".\position-types.exe", "-json"]
    input="\n".join(fens) + "\n",
    capture_output=True,
    text=True,
)
for line in run.stdout.splitlines():
    answer = json.loads(line)
    if "types" in answer:
        print(answer["fen"], [t["name"] for t in answer["types"]])
    else:
        print(answer["fen"], answer.get("error") or answer.get("not_covered"))
```

Pass many FENs in one run rather than starting the program once for each FEN. The exit status is 1 when a line could not be read, so read the answers rather than relying on `check=True`. Add `-proof` to get each type's reason in its `proof` field.

## Checking another implementation

`answers.tsv` is the program's answer for every position of the list's corpus: a sample of positions from Stone's self-play games, then, for each type, up to 50 positions that have it and 50 that do not. Its first lines start with `#`: the list's version and fingerprint, then notes. Next comes the column header, `fen` and `types`. Each following row is a FEN, a tab, and the position's types separated by spaces, in the list's order. Each FEN's castling, en passant and clock fields are filler, `- - 0 1`, since no type reads them. Every row is a complete FEN that the program reads back to the same types.

To check your own implementation of the same list version, compute the types of each FEN and compare:

```python
with open("answers.tsv", encoding="utf-8") as f:
    rows = [line.rstrip("\n").split("\t") for line in f if not line.startswith("#")][1:]
wrong = [fen for fen, types in rows if my_types(fen) != types.split()]
print(len(wrong), "of", len(rows), "positions differ")
```

Here `my_types` is your function: it returns the names of a position's types in the list's order. A different list version has different answers, so compare against the `answers.tsv` released with that version.

## Checking the downloads

On Linux, run `sha256sum -c SHA256SUMS` in the folder that holds the downloads. On Windows, run `Get-FileHash <file>` in PowerShell and compare the hash with the file's line in `SHA256SUMS`.

## Building from source

With Go installed, from a checkout of the repository:

```
go build -o position-types ./cmd/position-types
```

The program is in `cmd/position-types` and `internal/positiontypes`. It uses only `internal/board` and `internal/chess` beyond that, and no evaluation or search.

## License

The program is under the MIT License, in `LICENSE`. `answers.tsv` is dedicated to the public domain under CC0 1.0 (https://creativecommons.org/publicdomain/zero/1.0/), as its header says: you may use it for any purpose without asking.
