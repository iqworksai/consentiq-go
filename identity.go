package consentiq

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/iqworksai/consentiq-go/spec"
)

const emailMaxLength = 254

// Eight digits at least, so a number too short to be valid is refused as the server refuses it. Niue
// (+683) and Tokelau (+690) have valid seven-digit numbers, which this refuses too: send those with
// an IdentityToken you sign some other way.
var e164 = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

var emailShape = regexp.MustCompile(`^[^@]+@[^@]+\.[^@]+$`)

// isJSSpace is ECMAScript's WhiteSpace and LineTerminator set, which the server's trim and \s use.
// It differs from unicode.IsSpace: the byte order mark is in it and NEL (U+0085) is not.
func isJSSpace(r rune) bool {
	switch r {
	case '\t', '\v', '\f', ' ', '\u00A0', '\uFEFF', '\n', '\r', '\u2028', '\u2029':
		return true
	}
	return unicode.Is(unicode.Zs, r)
}

// utf16Length counts as the server counts string length.
func utf16Length(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// Word_Break MidLetter, MidNumLet and Single_Quote characters, which Case_Ignorable adds to the
// Mn, Me, Cf, Lm and Sk categories.
var caseIgnorablePunctuation = map[rune]bool{
	'\'': true, '.': true, ':': true, '\u00B7': true, '\u0387': true, '\u055F': true, '\u05F4': true,
	'\u2018': true, '\u2019': true, '\u2024': true, '\u2027': true, '\uFE13': true, '\uFE52': true,
	'\uFE55': true, '\uFF07': true, '\uFF0E': true, '\uFF1A': true,
}

func caseIgnorable(r rune) bool {
	return caseIgnorablePunctuation[r] || unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf, unicode.Lm, unicode.Sk)
}

func cased(r rune) bool {
	return unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r) || unicode.In(r, unicode.Other_Lowercase, unicode.Other_Uppercase)
}

// finalSigma is Unicode's Final_Sigma condition: a cased letter before, skipping case-ignorable
// characters, and none after.
func finalSigma(runes []rune, i int) bool {
	before := false
	for j := i - 1; j >= 0; j-- {
		if !caseIgnorable(runes[j]) {
			before = cased(runes[j])
			break
		}
	}
	if !before {
		return false
	}
	for j := i + 1; j < len(runes); j++ {
		if !caseIgnorable(runes[j]) {
			return !cased(runes[j])
		}
	}
	return true
}

// lowerLikeServer lowercases as JavaScript's toLowerCase does: the full, locale-independent Unicode
// mapping, where U+0130 becomes two code points and a word-final capital sigma becomes ς.
func lowerLikeServer(s string) string {
	runes := []rune(s)
	var b strings.Builder
	for i, r := range runes {
		switch {
		case r == '\u0130':
			b.WriteString("i\u0307")
		case r == '\u03A3' && finalSigma(runes, i):
			b.WriteRune('\u03C2')
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// NormalizeIdentifier normalizes an identifier the way ConsentIQ does before it checks a token, and
// refuses one the server would refuse. An email is trimmed and lowercased, and must be a single
// address with a dot in its domain. A phone number must already carry its country code, because the
// server's own phone parsing cannot be reproduced here and a guess would sign a token the server
// refuses. A refused identifier returns an error wrapping ErrInvalidArgument.
func NormalizeIdentifier(identifier string) (string, error) {
	trimmed := strings.TrimFunc(identifier, isJSSpace)
	if strings.Contains(trimmed, "@") {
		if utf16Length(trimmed) > emailMaxLength || !emailShape.MatchString(trimmed) || strings.IndexFunc(trimmed, isJSSpace) >= 0 {
			return "", invalidArgument("an email must be a single address such as person@example.com")
		}
		return lowerLikeServer(trimmed), nil
	}
	phone := strings.Map(func(r rune) rune {
		if isJSSpace(r) || r == '(' || r == ')' || r == '.' || r == '-' {
			return -1
		}
		return r
	}, trimmed)
	if !e164.MatchString(phone) {
		return "", invalidArgument("a phone number must be in E.164 form with its country code, for example +919876543210")
	}
	return phone, nil
}

// IdentityTokenInput is what SignIdentityToken signs.
type IdentityTokenInput struct {
	// Identifier is the person's email, or phone number in E.164 form such as +919876543210.
	Identifier string
	// ConsentPointToken is the consent point token of the consent page.
	ConsentPointToken string
	// Secret is the property's identity secret, from the property's Credentials in ConsentIQ.
	Secret string
	// TTL is how long the token stays valid, in whole seconds from 1 to 3600. Zero means the default,
	// IdentityTokenDefaultTTLSeconds.
	TTL time.Duration
	// Now is the time to count the expiry from. Zero means the current time.
	Now time.Time
}

// String describes the input with the identifier and secret redacted.
func (i IdentityTokenInput) String() string {
	return fmt.Sprintf("consentiq.IdentityTokenInput{Identifier: %q, ConsentPointToken: %q, Secret: %q, TTL: %s}", redact(i.Identifier), i.ConsentPointToken, redact(i.Secret), i.TTL)
}

// GoString is String, so %#v never prints the secret either.
func (i IdentityTokenInput) GoString() string { return i.String() }

// SignIdentityToken returns a v2 identity token:
// v2.<expiry>.<hex HMAC-SHA512 of "<identifier>:<consent point token>:<expiry>">, with the
// identifier normalized first.
func SignIdentityToken(input IdentityTokenInput) (string, error) {
	if input.Secret == "" {
		return "", ErrEmptySecret
	}
	ttl := input.TTL
	if ttl == 0 {
		ttl = spec.IdentityTokenDefaultTTLSeconds * time.Second
	}
	if ttl%time.Second != 0 || ttl < spec.IdentityTokenTTLSecondsMin*time.Second || ttl > spec.IdentityTokenTTLSecondsMax*time.Second {
		return "", invalidArgument("TTL must be a whole number of seconds from %d to %d", spec.IdentityTokenTTLSecondsMin, spec.IdentityTokenTTLSecondsMax)
	}
	identifier, err := NormalizeIdentifier(input.Identifier)
	if err != nil {
		return "", err
	}
	now := input.Now
	if now.IsZero() {
		now = time.Now()
	}
	exp := strconv.FormatInt(now.Unix()+int64(ttl/time.Second), 10)
	mac := hmac.New(sha512.New, []byte(input.Secret))
	mac.Write([]byte(identifier + ":" + input.ConsentPointToken + ":" + exp))
	return spec.IdentityTokenVersion + "." + exp + "." + hex.EncodeToString(mac.Sum(nil)), nil
}
