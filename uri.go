package gotp

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Key is the content of an otpauth:// URI. Exactly one of TOTP and HOTP is
// set.
type Key struct {
	// Issuer is the service the account belongs to. It may be empty.
	Issuer string
	// Account identifies the user, typically an email address.
	Account string
	// TOTP is set for otpauth://totp/ URIs.
	TOTP *TOTP
	// HOTP is set for otpauth://hotp/ URIs.
	HOTP *HOTP
	// Counter is the initial counter of an HOTP key.
	Counter uint64
}

// buildURI assembles an otpauth:// URI in the Key URI Format used by
// authenticator apps. extraKey and extraVal carry the one parameter that
// differs between the two types: period or counter.
func buildURI(kind, issuer, account string, secret []byte, digits int, alg Algorithm, extraKey, extraVal string) (string, error) {
	if len(secret) == 0 {
		return "", ErrEmptySecret
	}
	digits, err := checkDigits(digits)
	if err != nil {
		return "", err
	}
	if _, err := alg.hash(); err != nil {
		return "", err
	}
	if account == "" {
		return "", errors.New("gotp: account is empty")
	}
	if strings.Contains(issuer, ":") || strings.Contains(account, ":") {
		return "", errors.New("gotp: issuer and account must not contain a colon")
	}

	label := url.PathEscape(account)
	if issuer != "" {
		label = url.PathEscape(issuer) + ":" + label
	}

	var b strings.Builder
	b.WriteString("otpauth://" + kind + "/" + label)
	b.WriteString("?secret=" + EncodeSecret(secret))
	if issuer != "" {
		// Some apps read "+" literally, so spaces are written as %20.
		b.WriteString("&issuer=" + strings.ReplaceAll(url.QueryEscape(issuer), "+", "%20"))
	}
	b.WriteString("&algorithm=" + alg.String())
	b.WriteString("&digits=" + strconv.Itoa(digits))
	b.WriteString("&" + extraKey + "=" + extraVal)
	return b.String(), nil
}

// ParseURI parses an otpauth:// URI. Missing algorithm, digits and period
// parameters take their defaults; an HOTP URI must have a counter.
func ParseURI(uri string) (*Key, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return nil, fmt.Errorf("gotp: invalid URI: %w", err)
	}
	if u.Scheme != "otpauth" {
		return nil, errors.New("gotp: URI scheme is not otpauth")
	}
	kind := strings.ToLower(u.Host)
	if kind != "totp" && kind != "hotp" {
		return nil, fmt.Errorf("gotp: unknown OTP type %q", u.Host)
	}
	q := u.Query()

	key := &Key{Account: strings.TrimPrefix(u.Path, "/")}
	if issuer, account, ok := strings.Cut(key.Account, ":"); ok {
		key.Issuer, key.Account = issuer, strings.TrimLeft(account, " ")
	}
	if issuer := q.Get("issuer"); issuer != "" {
		key.Issuer = issuer
	}

	secret, err := DecodeSecret(q.Get("secret"))
	if err != nil {
		return nil, err
	}

	alg := SHA1
	if s := q.Get("algorithm"); s != "" {
		switch strings.ToUpper(s) {
		case "SHA1":
			alg = SHA1
		case "SHA256":
			alg = SHA256
		case "SHA512":
			alg = SHA512
		default:
			return nil, fmt.Errorf("gotp: unknown algorithm %q", s)
		}
	}

	digits := DefaultDigits
	if s := q.Get("digits"); s != "" {
		digits, err = strconv.Atoi(s)
		if err != nil || digits < 6 || digits > 8 {
			return nil, fmt.Errorf("gotp: invalid digits %q", s)
		}
	}

	if kind == "hotp" {
		s := q.Get("counter")
		if s == "" {
			return nil, errors.New("gotp: HOTP URI has no counter")
		}
		key.Counter, err = strconv.ParseUint(s, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("gotp: invalid counter %q", s)
		}
		key.HOTP = &HOTP{Secret: secret, Digits: digits, Algorithm: alg}
		return key, nil
	}

	period := DefaultPeriod
	if s := q.Get("period"); s != "" {
		secs, err := strconv.Atoi(s)
		if err != nil || secs < 1 {
			return nil, fmt.Errorf("gotp: invalid period %q", s)
		}
		period = time.Duration(secs) * time.Second
	}
	key.TOTP = &TOTP{Secret: secret, Digits: digits, Algorithm: alg, Period: period}
	return key, nil
}
