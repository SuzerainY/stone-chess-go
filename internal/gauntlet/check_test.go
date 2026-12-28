package gauntlet

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SuzerainY/stone-chess-go/v2/internal/uciclient"
)

const (
	fakeEngineEnv = "GAUNTLET_FAKE_ENGINE"
	helloSuffix   = ".uci"
	logSuffix     = ".log"
	testTimeout   = 30 * time.Second
	hashOption    = "option name Hash type spin default 1 min 1 max 1024"
)

func TestMain(m *testing.M) {
	if os.Getenv(fakeEngineEnv) != "" {
		if err := runFakeEngine(); err != nil {
			fmt.Fprintln(os.Stderr, "fake engine:", err)
		}
		return
	}
	m.Run()
}

func runFakeEngine() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	hello, err := os.ReadFile(exe + helloSuffix)
	if err != nil {
		return err
	}
	log, err := os.OpenFile(exe+logSuffix, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	return errors.Join(answer(os.Stdin, os.Stdout, log, string(hello)), log.Close())
}

func answer(in io.Reader, out, log io.Writer, hello string) error {
	replies := map[string]string{"uci": hello + "uciok\n", "isready": "readyok\n"}
	s := bufio.NewScanner(in)
	for s.Scan() {
		if _, err := fmt.Fprintln(log, s.Text()); err != nil {
			return err
		}
		if s.Text() == "quit" {
			return nil
		}
		if _, err := io.WriteString(out, replies[s.Text()]); err != nil {
			return err
		}
	}
	return s.Err()
}

type fakeEngine struct {
	path string
	sum  string
}

func newFakeEngine(t *testing.T, file string, hello ...string) fakeEngine {
	t.Helper()
	t.Setenv(fakeEngineEnv, "1")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), file)
	if err := os.WriteFile(path, data, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+helloSuffix, []byte(strings.Join(hello, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return fakeEngine{path: path, sum: hex.EncodeToString(sum[:])}
}

func (e fakeEngine) received(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(e.path + logSuffix)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(strings.ReplaceAll(string(data), "\r", "")), "\n")
}

func (e fakeEngine) anchor(t *testing.T, name string, options ...Option) Anchor {
	t.Helper()
	return Anchor{Name: name, Rating: 1800, Margin: 20, SHA256: digest(t, e.sum), Path: e.path, Options: options}
}

func checkContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	t.Cleanup(cancel)
	return ctx
}

func TestCheckSetsEveryOptionOfEveryEngine(t *testing.T) {
	overhead := "option name Move Overhead type spin default 100 min 0 max 5000"
	threads := "option name Threads type spin default 1 min 1 max 8"
	stone := newFakeEngine(t, "stone.exe", "id name Stone 0.1.0", overhead)
	anchor := newFakeEngine(t, "anchor.exe", "id name Halogen 6", hashOption, threads)
	r := Roster{
		Stone:   Stone{Name: "Stone", Options: []Option{{"Move Overhead", "100"}}},
		Anchors: []Anchor{anchor.anchor(t, "Halogen 6", Option{"Hash", "128"}, Option{"Threads", "1"})},
	}
	if err := Check(checkContext(t), r, stone.path); err != nil {
		t.Fatalf("Check = %v, want nil", err)
	}
	for _, want := range []struct {
		engine fakeEngine
		line   string
	}{
		{stone, "setoption name Move Overhead value 100"},
		{anchor, "setoption name Hash value 128"},
		{anchor, "setoption name Threads value 1"},
		{anchor, "quit"},
	} {
		if got := want.engine.received(t); !slices.Contains(got, want.line) {
			t.Errorf("%s received %q, want %q among them", filepath.Base(want.engine.path), got, want.line)
		}
	}
}

func TestCheckRefusesAnAnchorThatDiffersFromTheList(t *testing.T) {
	stone := newFakeEngine(t, "stone.exe", "id name Stone")
	anchor := newFakeEngine(t, "anchor.exe", "id name Halogen3.0", hashOption)
	wrongSum := anchor.anchor(t, "Halogen3.0")
	wrongSum.SHA256[0] ^= 1
	missing := anchor.anchor(t, "Halogen3.0")
	missing.Path += ".missing"
	hash128, threads1 := Option{"Hash", "128"}, Option{"Threads", "1"}
	cases := []struct {
		name   string
		anchor Anchor
		want   error
	}{
		{"another binary", wrongSum, errSHA256Mismatch},
		{"a missing binary", missing, os.ErrNotExist},
		{"an unknown option", anchor.anchor(t, "Halogen3.0", hash128, threads1), uciclient.ErrUnknownOption},
		{"a Hash above the maximum", anchor.anchor(t, "Halogen3.0", Option{"Hash", "2048"}), uciclient.ErrOptionValue},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := Roster{Stone: Stone{Name: "Stone"}, Anchors: []Anchor{c.anchor}}
			if err := Check(checkContext(t), r, stone.path); !errors.Is(err, c.want) {
				t.Errorf("Check = %v, want %v", err, c.want)
			}
		})
	}
}

func TestCheckRefusesAStoneOptionStoneDoesNotHave(t *testing.T) {
	stone := newFakeEngine(t, "stone.exe", "id name Stone")
	anchor := newFakeEngine(t, "anchor.exe", "id name A", hashOption)
	r := Roster{
		Stone:   Stone{Name: "Stone", Options: []Option{{"Hash", "128"}}},
		Anchors: []Anchor{anchor.anchor(t, "A", Option{"Hash", "128"})},
	}
	if err := Check(checkContext(t), r, stone.path); !errors.Is(err, uciclient.ErrUnknownOption) {
		t.Errorf("Check = %v, want ErrUnknownOption", err)
	}
}

func TestCheckRefusesAStoneBinaryPathThatFastchessCannotStart(t *testing.T) {
	anchor := newFakeEngine(t, "anchor.exe", "id name A", hashOption)
	r := Roster{Stone: Stone{Name: "Stone"}, Anchors: []Anchor{anchor.anchor(t, "A", Option{"Hash", "128"})}}
	for _, exe := range []string{"stone.exe", absolute(t, "/my builds/stone.exe")} {
		if err := Check(checkContext(t), r, exe); !errors.Is(err, errPath) {
			t.Errorf("Check with Stone at %q = %v, want errPath", exe, err)
		}
	}
}

func TestCheckReportsEveryEngineThatFails(t *testing.T) {
	stone := newFakeEngine(t, "stone.exe", "id name Stone")
	first := newFakeEngine(t, "first.exe", "id name First")
	second := newFakeEngine(t, "second.exe", "id name Second", hashOption)
	wrongSum := first.anchor(t, "First")
	wrongSum.SHA256[0] ^= 1
	badHash := second.anchor(t, "Second", Option{"Hash", "0"})
	r := Roster{Stone: Stone{Name: "Stone"}, Anchors: []Anchor{wrongSum, badHash}}
	err := Check(checkContext(t), r, stone.path)
	if !errors.Is(err, errSHA256Mismatch) || !errors.Is(err, uciclient.ErrOptionValue) {
		t.Errorf("Check = %v, want both the SHA-256 and the Hash value refused", err)
	}
}

func TestCheckLeavesTheNameToTheListBecauseTheSHA256NamesTheBinary(t *testing.T) {
	stone := newFakeEngine(t, "stone.exe", "id name Stone")
	quirky := newFakeEngine(t, "halogen.exe", "id name Halogen3.0 author Kieren Pearson", hashOption)
	r := Roster{Stone: Stone{Name: "Stone"}, Anchors: []Anchor{quirky.anchor(t, "Halogen 3.0", Option{"Hash", "128"})}}
	if err := Check(checkContext(t), r, stone.path); err != nil {
		t.Errorf("Check = %v, want nil", err)
	}
}

func TestCheckAcceptsTheProtocolOptionsWrittenInAnyCase(t *testing.T) {
	threads := "option name Threads type spin default 1 min 1 max 8"
	stone := newFakeEngine(t, "stone.exe", "id name Stone")
	both := newFakeEngine(t, "both.exe", "id name Both", hashOption, threads)
	anchor := both.anchor(t, "Both", Option{"hash", "128"}, Option{"THREADS", "1"})
	r := Roster{Stone: Stone{Name: "Stone"}, Anchors: []Anchor{anchor}}
	if err := Check(checkContext(t), r, stone.path); err != nil {
		t.Errorf("Check = %v, want nil", err)
	}
}

func TestCheckRefusesAnAnchorWithAHashOptionButNoHashInTheList(t *testing.T) {
	stone := newFakeEngine(t, "stone.exe", "id name Stone")
	hashed := newFakeEngine(t, "hashed.exe", "id name Hashed", hashOption)
	r := Roster{Stone: Stone{Name: "Stone"}, Anchors: []Anchor{hashed.anchor(t, "Hashed")}}
	if err := Check(checkContext(t), r, stone.path); !errors.Is(err, errProtocolOption) {
		t.Errorf("Check = %v, want errProtocolOption", err)
	}
}

func TestCheckAcceptsAnAnchorWithoutHashOrThreadsAndSetsNothing(t *testing.T) {
	stone := newFakeEngine(t, "stone.exe", "id name Stone")
	bare := newFakeEngine(t, "bare.exe", "id name Bare")
	r := Roster{Stone: Stone{Name: "Stone"}, Anchors: []Anchor{bare.anchor(t, "Bare")}}
	if err := Check(checkContext(t), r, stone.path); err != nil {
		t.Fatalf("Check = %v, want nil", err)
	}
	for _, line := range bare.received(t) {
		if strings.HasPrefix(line, "setoption") {
			t.Errorf("bare.exe received %q, want no setoption", line)
		}
	}
}

func TestCheckRequiresTheProtocolHashAndThreadsOfEveryEngineThatHasThem(t *testing.T) {
	threads := "option name Threads type spin default 1 min 1 max 8"
	both := newFakeEngine(t, "both.exe", "id name Both", hashOption, threads)
	hash128, threads1 := Option{"Hash", "128"}, Option{"Threads", "1"}
	cases := []struct {
		name   string
		stone  []Option
		anchor Anchor
		engine string
		option string
	}{
		{"Threads left at its default", []Option{hash128}, both.anchor(t, "A", hash128), "A", "Threads=1"},
		{"two threads", []Option{hash128}, both.anchor(t, "A", hash128, Option{"Threads", "2"}), "A", "Threads=1"},
		{"another Hash", []Option{hash128}, both.anchor(t, "A", Option{"Hash", "64"}, threads1), "A", "Hash=128"},
		{"Stone's Hash left at its default", nil, both.anchor(t, "A", hash128, threads1), "Stone", "Hash=128"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stone := newFakeEngine(t, "stone.exe", "id name Stone", hashOption)
			r := Roster{Stone: Stone{Name: "Stone", Options: c.stone}, Anchors: []Anchor{c.anchor}}
			err := Check(checkContext(t), r, stone.path)
			want := c.engine + ": " + errProtocolOption.Error() + " " + c.option
			if !errors.Is(err, errProtocolOption) || !strings.Contains(err.Error(), want) {
				t.Errorf("Check = %v, want %q", err, want)
			}
		})
	}
}
