package native

import (
	"bytes"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"maat/internal/maat"
)

func TestNativeExamples(t *testing.T) {
	source, err := os.ReadFile("maat.hex")
	if err != nil {
		t.Fatal(err)
	}
	var digits strings.Builder
	for _, line := range strings.Split(string(source), "\n") {
		code, _, _ := strings.Cut(line, "#")
		digits.WriteString(strings.Join(strings.Fields(code), ""))
	}
	code, err := hex.DecodeString(digits.String())
	if err != nil {
		t.Fatal(err)
	}
	compiler := filepath.Join(t.TempDir(), "compiler")
	if err := os.WriteFile(compiler, code, 0700); err != nil {
		t.Fatal(err)
	}
	for _, example := range []struct{ file, input string }{
		{"basics/𓂀", ""},
		{"fibonacci/𓇳", ""},
		{"two-birds/𓅣𓅞", ""},
		{"two-birds/𓊡", "6 8"},
		{"primes/𓈗", "60"},
		{"temple-offerings/𓊵", "5 1 4 9 0 7"},
		{"sorting/𓍝", "4 0 4 2 7"},
		{"sorting/𓍝", "𓏺𓆐"}, // ones before hundred thousands
	} {
		t.Run(example.file, func(t *testing.T) {
			text, err := os.ReadFile("../examples/𓉐/" + example.file + ".maat")
			if err != nil {
				t.Fatal(err)
			}
			program, err := maat.Compile(string(text))
			if err != nil {
				t.Fatal(err)
			}
			var want bytes.Buffer
			wantErr := maat.Interpret(program, strings.NewReader(example.input), &want)
			wantExit := 0
			if wantErr != nil {
				wantExit = 1
			}
			compile := exec.Command(compiler)
			compile.Stdin = bytes.NewReader(text)
			compile.Stderr = os.Stderr
			image, err := compile.Output()
			if err != nil {
				t.Fatal(err)
			}
			poem := filepath.Join(t.TempDir(), "poem")
			if err := os.WriteFile(poem, image, 0700); err != nil {
				t.Fatal(err)
			}
			run := exec.Command(poem)
			run.Stdin = strings.NewReader(example.input)
			got, err := run.Output()
			if run.ProcessState == nil || run.ProcessState.ExitCode() != wantExit || !bytes.Equal(got, want.Bytes()) {
				t.Fatalf("input %q: native %q (%v), Go %q (%v)", example.input, got, err, want.Bytes(), wantErr)
			}
		})
	}
}
