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
	mac.Write([]byte(binding + "\x00" + payload))
	return mac.Sum(nil)
}

func (c cursors) encode(binding, version string, offset int) string {
	expires := time.Now().Add(15 * time.Minute).UnixMilli()
	payload := strconv.Itoa(offset) + "." + strconv.FormatInt(expires, 10) + "." + base64.RawURLEncoding.EncodeToString([]byte(version))
	return payload + "." + base64.RawURLEncoding.EncodeToString(c.signature(binding, payload))
}

func (c cursors) start(req request, version string) (int, error) {
	if req.version != "" && req.version != version {
		return 0, errVersion
	}
	if req.cursor == "" {
		return 0, nil
	}
	parts := strings.Split(req.cursor, ".")
	if len(parts) != 4 || len(parts[3]) != base64.RawURLEncoding.EncodedLen(sha256.Size) {
		return 0, errInvalidCursor
	}
	signature, err := base64.RawURLEncoding.Strict().DecodeString(parts[3])
	if err != nil || !hmac.Equal(signature, c.signature(req.binding, strings.Join(parts[:3], "."))) {
		return 0, errInvalidCursor
	}
	offset, err := strconv.Atoi(parts[0])
	if err != nil || offset <= 0 {
		return 0, errInvalidCursor
	}
	deadline, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, errInvalidCursor
	}
	if time.Now().UnixMilli() >= deadline {
		return 0, errExpired
	}
	if parts[2] != base64.RawURLEncoding.EncodeToString([]byte(version)) {
		return 0, errVersion
	}
	return offset, nil
}
