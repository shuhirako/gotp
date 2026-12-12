# gotp

[![CI](https://github.com/shuhirako/gotp/actions/workflows/ci.yml/badge.svg)](https://github.com/shuhirako/gotp/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/shuhirako/gotp.svg)](https://pkg.go.dev/github.com/shuhirako/gotp)

One-time passwords for Go: TOTP (RFC 6238) and HOTP (RFC 4226), `otpauth://` URIs, and QR codes for enrolling a key in an authenticator app.

It uses only the standard library, including the QR code encoder.

```sh
go get github.com/shuhirako/gotp
```

Requires Go 1.24 or later.

## TOTP

A secret is all you need. The zero value of every other field is the default that authenticator apps expect: 6 digits, SHA-1, 30 seconds.

```go
secret := gotp.NewSecret(0) // 20 random bytes; store this per user

totp := gotp.TOTP{Secret: secret}

code, err := totp.Now()
ok := totp.Verify(code, time.Now())
```

Set the other fields to change the defaults:

```go
totp := gotp.TOTP{
	Secret:    secret,
	Digits:    8,
	Algorithm: gotp.SHA256,
	Period:    time.Minute,
	Skew:      1, // also accept the previous and next code
}
```

### Rejecting reused codes

A code is valid for its whole time step, so it can be replayed within that window. gotp keeps no state; `Match` returns the step a code belongs to so you can store the last accepted one:

```go
step, ok := totp.Match(code, time.Now())
if !ok || step <= user.LastStep {
	return errInvalidCode
}
user.LastStep = step
```

## HOTP

```go
hotp := gotp.HOTP{Secret: secret}

code, err := hotp.At(counter)
ok := hotp.Verify(code, counter)
```

`Sync` also checks the next few counters, for when the user generated codes without using them. It returns the counter to store for next time:

```go
next, ok := hotp.Sync(code, user.Counter, 5)
if ok {
	user.Counter = next
}
```

## Secrets

Secrets are raw bytes. Authenticator apps show them as Base32:

```go
text := gotp.EncodeSecret(secret)       // "GEZDGNBVGY3TQOJQ..."
secret, err := gotp.DecodeSecret(text)  // accepts lower case, spaces and hyphens
```

## Enrolling with a QR code

`URI` builds the `otpauth://` URI that authenticator apps read, and the `qr` package turns it into an image:

```go
import "github.com/shuhirako/gotp/qr"

uri, err := totp.URI("Example", "alice@example.com")
// otpauth://totp/Example:alice@example.com?secret=...&issuer=Example&algorithm=SHA1&digits=6&period=30

code, err := qr.Encode(uri, qr.M)
err = code.WritePNG(w, 8) // 8 pixels per module
```

`code.Image(scale)` returns an `image.Image` instead, and `code.Black(x, y)` gives the raw modules if you want to render it yourself.

`gotp.ParseURI` reads a URI back into a `TOTP` or `HOTP`.

The `qr` package encodes any text in byte mode, at all versions (1 to 40) and error correction levels (`L`, `M`, `Q`, `H`). It does not decode QR codes.

## License

MIT
