package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Bithomp/avatar-go/avatar"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "avatar.png")
	var stderr bytes.Buffer
	if code := run([]string{"test seed", path}, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, &stderr)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	if err := avatar.WritePNG(&want, "test seed"); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want.Bytes()) {
		t.Fatal("CLI and library PNGs differ")
	}
}

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
	}{
		{nil, 2},
		{[]string{""}, 2},
		{[]string{"seed"}, 3},
		{[]string{"seed", ""}, 3},
		{[]string{"seed", t.TempDir()}, 1},
	} {
		var stderr bytes.Buffer
		if code := run(tc.args, &stderr); code != tc.code || stderr.Len() == 0 {
			t.Errorf("args %q: exit %d, want %d with diagnostic, got %q", tc.args, code, tc.code, stderr.String())
		}
	}
}
