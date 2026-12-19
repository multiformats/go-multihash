package multihash

import (
	"bytes"
	"testing"
)

func TestIdentityMultihashSumContract(t *testing.T) {
	h, err := GetHasher(IDENTITY)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}

	prefix := []byte("prefix:")
	got := h.Sum(prefix)
	want := []byte("prefix:hello")
	if !bytes.Equal(got, want) {
		t.Fatalf("Sum(prefix) = %q, want %q", got, want)
	}

	// Returned slice must not alias internal buffer across Reset/Write.
	snap := h.Sum(nil)
	h.Reset()
	if _, err := h.Write([]byte("XXXXX")); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(snap, []byte("hello")) {
		t.Fatalf("Sum(nil) aliased internal buffer: got %q, want %q", snap, "hello")
	}
}
