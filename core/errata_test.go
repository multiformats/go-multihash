package multihash

import (
	"bytes"
	"crypto/sha256"
	"testing"
)

// doubleSha256 must behave as a well-formed hash.Hash: Sum(b) appends the
// digest to b and returns the result, computed only over the written data.
func TestDoubleSha256SumContract(t *testing.T) {
	data := []byte("hello world")

	inner := sha256.Sum256(data)
	want := sha256.Sum256(inner[:]) // the correct double-SHA-256 digest

	// Sum(nil) must equal the correct double-SHA-256 digest.
	h := &doubleSha256{sha256.New()}
	h.Write(data)
	if got := h.Sum(nil); !bytes.Equal(got, want[:]) {
		t.Fatalf("Sum(nil) = %x, want %x", got, want[:])
	}

	// Sum(prefix) must return prefix followed by the same digest, leaving the
	// prefix bytes untouched and not mixing them into the computation.
	prefix := []byte{0xAA, 0xBB}
	h = &doubleSha256{sha256.New()}
	h.Write(data)
	got := h.Sum(append([]byte(nil), prefix...))
	expected := append(append([]byte(nil), prefix...), want[:]...)
	if !bytes.Equal(got, expected) {
		t.Fatalf("Sum(prefix) = %x (len %d), want %x (len %d)", got, len(got), expected, len(expected))
	}

	// Sum must not alter the running hash: a second call yields the same digest.
	if got2 := h.Sum(nil); !bytes.Equal(got2, want[:]) {
		t.Fatalf("second Sum(nil) = %x, want %x", got2, want[:])
	}
}
