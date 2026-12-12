// Package gotp implements one-time passwords: HOTP (RFC 4226) and TOTP
// (RFC 6238), using only the standard library.
//
// The zero value of every option is the common default, so a secret is all
// that is needed for codes compatible with authenticator apps:
//
//	totp := gotp.TOTP{Secret: secret}
//	code, err := totp.Now()
//	ok := totp.Verify(code, time.Now())
//
// Secrets are raw bytes. Use [NewSecret] to create one, and [EncodeSecret] and
// [DecodeSecret] to convert to and from the Base32 text that authenticator
// apps display.
//
// [TOTP.URI] and [HOTP.URI] build otpauth:// URIs for enrolling a key in an
// authenticator app, and [ParseURI] reads them back. The qr subpackage turns
// such a URI into a QR code image.
//
// # Replay protection
//
// This package keeps no state. A code stays valid for its whole time step (or
// until the counter advances), so a server should remember the last accepted
// step from [TOTP.Match], or the next counter from [HOTP.Sync], and reject
// anything that is not newer.
package gotp
