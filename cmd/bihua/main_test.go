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
