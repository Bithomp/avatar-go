package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/Bithomp/avatar-go/avatar"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "avatar.png")
	var stderr bytes.Buffer
	if code := run([]string{"test text", path}, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, &stderr)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	if err := avatar.WritePNG(&want, "test text"); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want.Bytes()) {
		t.Fatal("CLI and library PNGs differ")
	}
}

func TestCustomSize(t *testing.T) {
	const text = " -Bithomp "
	path := filepath.Join(t.TempDir(), "avatar.png")
	var stderr bytes.Buffer
	if code := run([]string{"-size", "127", text, path}, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, &stderr)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	want, err := avatar.GenerateWithSize(text, 127)
	if err != nil {
		t.Fatal(err)
	}
	img, ok := got.(*image.NRGBA)
	if !ok || img.Bounds() != want.Bounds() || !bytes.Equal(img.Pix, want.Pix) {
		t.Fatal("custom CLI output differs from the library image")
	}
}

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
	}{
		{nil, 2},
		{[]string{""}, 2},
		{[]string{"text"}, 3},
		{[]string{"text", ""}, 3},
		{[]string{"text", t.TempDir()}, 1},
		{[]string{"-size"}, 2},
		{[]string{"-size", "0", "text", "out.png"}, 2},
		{[]string{"-size", "-1", "text", "out.png"}, 2},
		{[]string{"-size", "4097", "text", "out.png"}, 2},
		{[]string{"-size", "bad", "text", "out.png"}, 2},
		{[]string{"-size", "128", "text"}, 3},
	} {
		var stderr bytes.Buffer
		if code := run(tc.args, &stderr); code != tc.code || stderr.Len() == 0 {
			t.Errorf("args %q: exit %d, want %d with diagnostic, got %q", tc.args, code, tc.code, stderr.String())
		}
	}
}
