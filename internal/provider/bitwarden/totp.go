package bitwarden

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"hash"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// totpCode is the code a login's seed gives at now (RFC 6238), and when
// the next one takes over. The seed is a base32 key or an otpauth://totp
// URI; ok is false for any other, like Steam's, which is left to bw.
func totpCode(seed string, now time.Time) (code string, until time.Time, ok bool) {
	secret, digits, period, newHash := seed, 6, int64(30), sha1.New
	if u, err := url.Parse(seed); err != nil || u.Scheme != "" {
		if err != nil || u.Scheme != "otpauth" || u.Host != "totp" {
			return "", time.Time{}, false
		}
		q := u.Query()
		secret = q.Get("secret")
		if s := q.Get("digits"); s != "" {
			if digits, err = strconv.Atoi(s); err != nil || digits < 1 || digits > 10 {
				return "", time.Time{}, false
			}
		}
		if s := q.Get("period"); s != "" {
			if period, err = strconv.ParseInt(s, 10, 32); err != nil || period < 1 {
				return "", time.Time{}, false
			}
		}
		switch strings.ToUpper(q.Get("algorithm")) {
		case "", "SHA1":
		case "SHA256":
			newHash = sha256.New
		case "SHA512":
			newHash = sha512.New
		default:
			return "", time.Time{}, false
		}
	}
	secret = strings.TrimRight(strings.ToUpper(strings.ReplaceAll(secret, " ", "")), "=")
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil || len(key) == 0 {
		return "", time.Time{}, false
	}
	step := now.Unix() / period
	return hotp(newHash, key, uint64(step), digits), time.Unix((step+1)*period, 0), true
}

// hotp is RFC 4226's code for a counter.
func hotp(newHash func() hash.Hash, key []byte, counter uint64, digits int) string {
	mac := hmac.New(newHash, key)
	_ = binary.Write(mac, binary.BigEndian, counter)
	sum := mac.Sum(nil)
	at := sum[len(sum)-1] & 0xf
	n := uint64(binary.BigEndian.Uint32(sum[at:]) & 0x7fffffff)
	mod := uint64(1)
	for range digits {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", digits, n%mod)
}
