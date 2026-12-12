package gotp_test

import (
	"fmt"
	"time"

	"github.com/shuhirako/gotp"
)

func ExampleTOTP() {
	totp := gotp.TOTP{Secret: []byte("12345678901234567890")}

	// Use totp.Now() for the current code.
	code, err := totp.At(time.Unix(59, 0))
	if err != nil {
		panic(err)
	}
	fmt.Println(code)
	fmt.Println(totp.Verify(code, time.Unix(59, 0)))
	fmt.Println(totp.Verify(code, time.Unix(90, 0)))
	// Output:
	// 287082
	// true
	// false
}

func ExampleTOTP_Match() {
	// Skew 1 also accepts the previous and next code, for clock drift.
	totp := gotp.TOTP{Secret: []byte("12345678901234567890"), Skew: 1}

	var lastStep uint64 // stored per user
	accept := func(code string, now time.Time) bool {
		step, ok := totp.Match(code, now)
		if !ok || step <= lastStep {
			return false
		}
		lastStep = step
		return true
	}

	now := time.Unix(59, 0)
	fmt.Println(accept("287082", now))
	fmt.Println(accept("287082", now)) // the same code again
	// Output:
	// true
	// false
}

func ExampleTOTP_URI() {
	totp := gotp.TOTP{Secret: []byte("12345678901234567890")}
	uri, err := totp.URI("Example", "alice@example.com")
	if err != nil {
		panic(err)
	}
	fmt.Println(uri)
	// Output:
	// otpauth://totp/Example:alice@example.com?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Example&algorithm=SHA1&digits=6&period=30
}

func ExampleHOTP() {
	hotp := gotp.HOTP{Secret: []byte("12345678901234567890")}

	code, err := hotp.At(0)
	if err != nil {
		panic(err)
	}
	fmt.Println(code)

	// The user pressed the button three times; look ahead to catch up.
	next, ok := hotp.Sync("969429", 0, 5)
	fmt.Println(next, ok)
	// Output:
	// 755224
	// 4 true
}

func ExampleParseURI() {
	key, err := gotp.ParseURI("otpauth://totp/Example:alice@example.com?secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ&issuer=Example")
	if err != nil {
		panic(err)
	}
	code, _ := key.TOTP.At(time.Unix(59, 0))
	fmt.Println(key.Issuer, key.Account, code)
	// Output:
	// Example alice@example.com 287082
}

func ExampleEncodeSecret() {
	secret := []byte("12345678901234567890") // use gotp.NewSecret(0) for a real key
	text := gotp.EncodeSecret(secret)
	fmt.Println(text)

	decoded, err := gotp.DecodeSecret("gezd gnbv gy3t qojq gezd gnbv gy3t qojq")
	fmt.Println(string(decoded), err)
	// Output:
	// GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ
	// 12345678901234567890 <nil>
}
