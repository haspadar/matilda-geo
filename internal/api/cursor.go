package api

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/haspadar/matilda-geo/internal/catalogue"
)

var (
	errExpired       = errors.New("expired cursor")
	errInvalidCursor = errors.New("invalid cursor")
)

type cursors struct {
	key [32]byte
}

func newCursors() cursors {
	var c cursors
	rand.Read(c.key[:])
	return c
}

func (c cursors) signature(binding, payload string) []byte {
	mac := hmac.New(sha256.New, c.key[:])
	mac.Write([]byte(catalogue.Version + "\x00" + binding + "\x00" + payload))
	return mac.Sum(nil)
}

func (c cursors) encode(binding string, offset int) string {
	expires := time.Now().Add(15 * time.Minute).UnixMilli()
	payload := strconv.Itoa(offset) + "." + strconv.FormatInt(expires, 10)
	return payload + "." + base64.RawURLEncoding.EncodeToString(c.signature(binding, payload))
}

func (c cursors) decode(token, binding string) (int, error) {
	payload, sig, ok := strings.Cut(token, ".")
	if !ok {
		return 0, errInvalidCursor
	}
	expiry, encoded, ok := strings.Cut(sig, ".")
	if !ok || len(encoded) != base64.RawURLEncoding.EncodedLen(sha256.Size) {
		return 0, errInvalidCursor
	}
	signature, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if err != nil || !hmac.Equal(signature, c.signature(binding, payload+"."+expiry)) {
		return 0, errInvalidCursor
	}
	offset, err := strconv.Atoi(payload)
	if err != nil || offset <= 0 {
		return 0, errInvalidCursor
	}
	deadline, err := strconv.ParseInt(expiry, 10, 64)
	if err != nil {
		return 0, errInvalidCursor
	}
	if time.Now().UnixMilli() >= deadline {
		return 0, errExpired
	}
	return offset, nil
}
