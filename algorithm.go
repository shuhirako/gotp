package gotp

import (
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"hash"
	"strconv"
	"strings"
)

// Algorithm is the hash function used inside HMAC.
type Algorithm int

// Supported algorithms. The zero value is SHA1, which is what authenticator
// apps assume unless told otherwise.
const (
	SHA1 Algorithm = iota
	SHA256
	SHA512
)

// algorithms is the single place that lists what each Algorithm is called in
// otpauth:// URIs and which hash it stands for.
var algorithms = [...]struct {
	name    string
	newHash func() hash.Hash
}{
	SHA1:   {"SHA1", sha1.New},
	SHA256: {"SHA256", sha256.New},
	SHA512: {"SHA512", sha512.New},
}

func (a Algorithm) valid() bool { return a >= 0 && int(a) < len(algorithms) }

// String returns the name used in otpauth:// URIs.
func (a Algorithm) String() string {
	if !a.valid() {
		return "Algorithm(" + strconv.Itoa(int(a)) + ")"
	}
	return algorithms[a].name
}

// parseAlgorithm is the inverse of String, ignoring case.
func parseAlgorithm(s string) (Algorithm, bool) {
	for a, entry := range algorithms {
		if strings.EqualFold(s, entry.name) {
			return Algorithm(a), true
		}
	}
	return 0, false
}
