package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestExtractWords(t *testing.T) {
	got := extractWords("React react, Vue! Alpha123 an abcde.", 5)
	want := []string{"abcde", "alpha123", "react"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("extractWords() = %#v, want %#v", got, want)
	}
}

func TestWriteWords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "words.txt")
	if err := writeWords(path, []string{"alpha", "beta"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "alpha\nbeta\n" {
		t.Fatalf("unexpected output: %q", data)
	}
}
