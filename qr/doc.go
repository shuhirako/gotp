// Package qr encodes text as a QR code, using only the standard library.
//
// It exists to turn otpauth:// URIs from package gotp into something an
// authenticator app can scan, but it encodes any text:
//
//	code, err := qr.Encode(uri, qr.M)
//	err = code.WritePNG(w, 8)
//
// Text is always stored in byte mode. All versions (1 to 40) and all four
// error correction levels are supported; the smallest version that fits is
// chosen automatically.
package qr
