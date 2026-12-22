package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const glyphs = "../../examples/basic.glyphs"

func runCmd(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestList(t *testing.T) {
	code, out, _ := runCmd("list", glyphs)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(out, "永  5 strokes  eternity") {
		t.Errorf("output:\n%s", out)
	}
}

func TestCheck(t *testing.T) {
	code, out, _ := runCmd("check", glyphs)
	if code != 0 || !strings.Contains(out, "glyphs ok") {
		t.Errorf("exit %d, out %q", code, out)
	}

	bad := filepath.Join(t.TempDir(), "bad.glyphs")
	os.WriteFile(bad, []byte("char 一 strokes=3\n heng M 10 50 L 90 50\nend\n"), 0o644)
	code, out, _ = runCmd("check", bad)
	if code != 1 || !strings.Contains(out, "bad.glyphs:1: error: 一:") {
		t.Errorf("exit %d, out %q", code, out)
	}
}

func TestCheckWarningOnly(t *testing.T) {
	f := filepath.Join(t.TempDir(), "w.glyphs")
	os.WriteFile(f, []byte("char 丶\n dian M 50 50 L 51 51\nend\n"), 0o644)
	code, out, _ := runCmd("check", f)
	if code != 0 || !strings.Contains(out, "warning") {
		t.Errorf("exit %d, out %q", code, out)
	}
}

func TestSheetFirstDuplicateWins(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "d.glyphs")
	src := "char 一\n heng M 10 50 L 90 50\nend\nchar 一\n heng M 10 40 L 90 40\n heng M 10 60 L 90 60\nend\n"
	os.WriteFile(f, []byte(src), 0o644)
	prefix := filepath.Join(dir, "d")
	if code, _, errs := runCmd("sheet", "-chars", "一", "-o", prefix, f); code != 0 {
		t.Fatal(errs)
	}
	data, _ := os.ReadFile(prefix + "-01.svg")
	if !strings.Contains(string(data), "1 stroke:") {
		t.Error("second definition was used")
	}
}

// regression test for #15
func TestStalePagesRemoved(t *testing.T) {
	dir := t.TempDir()
	prefix := filepath.Join(dir, "out")
	// small cells + all chars gives several pages
	if code, _, errs := runCmd("sheet", "-trace", "20", "-cols", "10", "-cell", "17", "-o", prefix, glyphs); code != 0 {
		t.Fatal(errs)
	}
	if _, err := os.Stat(prefix + "-02.svg"); err != nil {
		t.Fatalf("expected a second page: %v", err)
	}
	unrelated := filepath.Join(dir, "out-notes.svg")
	os.WriteFile(unrelated, []byte("x"), 0o644)

	if code, _, errs := runCmd("sheet", "-chars", "一", "-o", prefix, glyphs); code != 0 {
		t.Fatal(errs)
	}
	if _, err := os.Stat(prefix + "-02.svg"); !os.IsNotExist(err) {
		t.Errorf("stale page still there (err=%v)", err)
	}
	if _, err := os.Stat(prefix + "-01.svg"); err != nil {
		t.Errorf("first page missing: %v", err)
	}
	if _, err := os.Stat(unrelated); err != nil {
		t.Errorf("unrelated file was removed: %v", err)
	}
}

func TestSheetWritesFiles(t *testing.T) {
	dir := t.TempDir()
	prefix := filepath.Join(dir, "out")
	code, out, errs := runCmd("sheet", "-chars", "永大", "-o", prefix, glyphs)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	want := prefix + "-01.svg"
	if !strings.Contains(out, want) {
		t.Errorf("stdout %q doesn't mention %s", out, want)
	}
	data, err := os.ReadFile(want)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "<?xml") || !strings.Contains(string(data), "永") {
		t.Error("svg looks wrong")
	}
}

func TestSheetBadInput(t *testing.T) {
	dir := t.TempDir()
	o := filepath.Join(dir, "x")
	if code, _, _ := runCmd("sheet", "-chars", "猫", "-o", o, glyphs); code == 0 {
		t.Error("unknown char should fail")
	}
	if code, _, _ := runCmd("sheet", "-grid", "round", "-o", o, glyphs); code == 0 {
		t.Error("unknown grid should fail")
	}
	if code, _, _ := runCmd("sheet", "-o", o, "nope.glyphs"); code == 0 {
		t.Error("missing file should fail")
	}
	if code, _, _ := runCmd("frobnicate"); code != 2 {
		t.Error("unknown command should exit 2")
	}
}
