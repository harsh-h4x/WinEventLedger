package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failure") }

func TestCLI(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "export.xml")
	b, e := os.ReadFile("../../examples/synthetic-export.xml")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"-format", "json", p}, &out, &errOut); code != 0 {
		t.Fatalf("%d %s", code, &errOut)
	}
	if !json.Valid(out.Bytes()) || !strings.Contains(out.String(), `"events": 3`) || strings.Contains(out.String(), "NEVER-PRINT") {
		t.Fatal("unexpected JSON")
	}
	out.Reset()
	if code := run([]string{p}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "Events: 3") || strings.Contains(out.String(), "SYNTHETIC-HOST") {
		t.Fatal("unexpected text report")
	}
	out.Reset()
	if code := run([]string{d}, &out, &errOut); code != 2 {
		t.Fatal("directory accepted")
	}
	link := filepath.Join(d, "link.xml")
	if e = os.Symlink(p, link); e == nil {
		if code := run([]string{link}, &out, &errOut); code != 2 {
			t.Fatal("symlink accepted")
		}
	}
	if code := run([]string{"-format", "invalid", p}, &out, &errOut); code != 2 {
		t.Fatal("invalid format accepted")
	}
	if code := run([]string{"-version"}, failingWriter{}, &errOut); code != 2 {
		t.Fatal("version write failure ignored")
	}
	if code := run([]string{p}, failingWriter{}, &errOut); code != 2 {
		t.Fatal("text write failure ignored")
	}
	if code := run([]string{"-format", "json", p}, failingWriter{}, &errOut); code != 2 {
		t.Fatal("JSON write failure ignored")
	}
	if e = os.WriteFile(p, []byte("<bad>PRIVATE-XML-DATA"), 0600); e != nil {
		t.Fatal(e)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{p}, &out, &errOut); code != 2 || out.Len() != 0 || strings.Contains(errOut.String(), "PRIVATE-XML-DATA") {
		t.Fatal("invalid input leaked or accepted")
	}
}
