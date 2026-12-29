package bitwarden

import (
	"encoding/base32"
	"testing"
	"time"
)

// RFC 6238's test vectors, and the seeds bw has to work out itself.
func TestTOTPCode(t *testing.T) {
	b32 := func(key string) string { return base32.StdEncoding.EncodeToString([]byte(key)) }
	sha1Key := b32("12345678901234567890")
	for _, tc := range []struct {
		seed string
		at   int64
		code string
	}{
		{"otpauth://totp/x?digits=8&secret=" + sha1Key, 59, "94287082"},
		{"otpauth://totp/x?digits=8&secret=" + sha1Key, 1111111109, "07081804"},
		{"otpauth://totp/x?digits=8&algorithm=SHA256&secret=" + b32("12345678901234567890123456789012"), 59, "46119246"},
		{"otpauth://totp/x?digits=8&algorithm=sha512&secret=" + b32("1234567890123456789012345678901234567890123456789012345678901234"), 59, "90693936"},
		{sha1Key, 59, "287082"},
		{"gezd gnbv gy3t qojq gezd gnbv gy3t qojq", 59, "287082"},
		{"otpauth://totp/x?period=60&secret=" + sha1Key, 59, "755224"},
	} {
		code, until, ok := totpCode(tc.seed, time.Unix(tc.at, 0))
		if !ok || code != tc.code {
			t.Errorf("%s at %d = %q, %v; want %s", tc.seed, tc.at, code, ok, tc.code)
		}
		if tc.at == 59 && until.Unix() != 60 {
			t.Errorf("%s at %d changes at %d, want 60", tc.seed, tc.at, until.Unix())
		}
	}
	for _, seed := range []string{"", "steam://ABCDEFGH", "otpauth://hotp/x?secret=" + sha1Key, "not base32!",
		"otpauth://totp/x?digits=0&secret=" + sha1Key, "otpauth://totp/x?period=0&secret=" + sha1Key,
		"otpauth://totp/x?algorithm=MD5&secret=" + sha1Key, "otpauth://totp/x"} {
		if code, _, ok := totpCode(seed, time.Unix(59, 0)); ok {
			t.Errorf("%q gave %s", seed, code)
		}
	}
}
