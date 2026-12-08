package out

import (
	"bytes"
	"testing"
)

func TestJSONIndented(t *testing.T) {
	var b bytes.Buffer
	if err := JSON(&b, struct {
		A int `json:"a"`
	}{1}); err != nil {
		t.Fatal(err)
	}
	if got, want := b.String(), "{\n  \"a\": 1\n}\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestJSONError(t *testing.T) {
	var b bytes.Buffer
	if err := JSON(&b, make(chan int)); err == nil {
		t.Fatal("want an error for an unsupported value")
	}
}
