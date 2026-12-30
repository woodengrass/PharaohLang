package native

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"maat/internal/maat"
)

func buildCompiler(t *testing.T) string {
	t.Helper()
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
	return compiler
}

func compilePoem(t *testing.T, compiler string, text []byte) string {
	t.Helper()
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
	return poem
}

func TestNativeExamples(t *testing.T) {
	compiler := buildCompiler(t)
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
			run := exec.Command(compilePoem(t, compiler, text))
			run.Stdin = strings.NewReader(example.input)
			got, err := run.Output()
			if run.ProcessState == nil || run.ProcessState.ExitCode() != wantExit || !bytes.Equal(got, want.Bytes()) {
				t.Fatalf("input %q: native %q (%v), Go %q (%v)", example.input, got, err, want.Bytes(), wantErr)
			}
		})
	}
}

const listeningVerses = `𓆓𓂧𓏏𓐍𓆑𓏏𓋴𓊪𓂋𓏏𓂻𓂋𓅱𓋴𓐍𓏏𓉗𓈖𓏏𓐙𓂝𓏏𓏭𓁦𓁦
𓆓𓂧𓌃𓇋𓈖𓍹𓂀𓍺
𓄣𓎼𓂋𓀁𓄔𓅓𓈖𓀀
𓆄𓎼𓂋𓀁𓈖𓍹𓂀𓍺𓏞𓁟𓎼𓂋𓀁
`
const declaration = "𓇋𓅱𓀀𓃂𓎡𓅱𓇋𓊗𓏽"

func TestNativeListenersStopAtFirstEOF(t *testing.T) {
	const source = listeningVerses + "𓆄𓎼𓂋𓀁𓈖𓍹𓂀𓍺𓏞𓁟𓎼𓂋𓀁\n" + declaration
	poem := compilePoem(t, buildCompiler(t), []byte(source))
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer master.Close()
	var unlock int32
	if _, _, err := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), syscall.TIOCSPTLCK, uintptr(unsafe.Pointer(&unlock))); err != 0 {
		t.Fatal(err)
	}
	var number uint32
	if _, _, err := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), syscall.TIOCGPTN, uintptr(unsafe.Pointer(&number))); err != 0 {
		t.Fatal(err)
	}
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", number), os.O_RDONLY|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer slave.Close()
	// Ctrl-D on an empty terminal line gives one zero-byte read. A second
	// read would hear the number, unlike a pipe that remains at EOF.
	if _, err := master.WriteString("\x042\n"); err != nil {
		t.Fatal(err)
	}
	run := exec.Command(poem)
	run.Stdin = slave
	if out, err := run.Output(); err != nil || len(out) != 0 {
		t.Fatalf("after Ctrl-D: output %q, error %v; want silent success", out, err)
	}
}

func TestNativeRejectsInvalidPoems(t *testing.T) {
	compiler := buildCompiler(t)
	for _, tc := range []struct{ name, source string }{
		{"missing declaration", listeningVerses},
		{"empty cartouche", strings.Replace(listeningVerses, "𓍹𓂀𓍺", "𓍹𓍺", 1) + declaration},
		{"unspoken call", strings.Replace(listeningVerses, "𓍹𓂀𓍺", "𓍹𓀀𓍺", 1) + declaration},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, wantErr := maat.Compile(tc.source)
			if wantErr == nil {
				t.Fatal("Go accepted the invalid poem")
			}
			position, _, _ := strings.Cut(wantErr.Error(), " ")
			var stderr bytes.Buffer
			cmd := exec.Command(compiler)
			cmd.Stdin = strings.NewReader(tc.source)
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() <= 0 || len(out) != 0 || !strings.HasPrefix(stderr.String(), position+" ") {
				t.Fatalf("want rejection at %s with empty stdout; got %v, %d bytes on stdout, stderr %q", position, err, len(out), stderr.String())
			}
		})
	}
}
