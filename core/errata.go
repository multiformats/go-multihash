package multihash

import (
	"bytes"
	"crypto/sha256"
	"hash"
)

type identityMultihash struct {
	bytes.Buffer
}

func (identityMultihash) BlockSize() int {
	return 32 // A prefered block size is nonsense for the "identity" "hash".  An arbitrary but unsurprising and positive nonzero number has been chosen to minimize the odds of fascinating bugs.
}

func (x *identityMultihash) Size() int {
	return x.Len()
}

func (x *identityMultihash) Sum(digest []byte) []byte {
	return x.Bytes()
}

type doubleSha256 struct {
	hash.Hash
}

func (x doubleSha256) Sum(digest []byte) []byte {
	// Per the hash.Hash contract, Sum appends the digest to b and returns the
	// resulting slice, without otherwise altering the hash state or mixing b
	// into the computation. Hash the inner sum on its own, then append.
	inner := x.Hash.Sum(nil)
	h2 := sha256.New()
	h2.Write(inner)
	return h2.Sum(digest)
}
