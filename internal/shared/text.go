package shared

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var KeyPattern = regexp.MustCompile("^[a-f0-9]{32}$")

// Nonce generates a random identifier.
// @returns 32 lowercase hexadecimal characters.
func Nonce() string {
	var buf [nonceBytes]byte
	if _, err := rand.Read(buf[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buf[:])
}

// Now reads the current time.
// @returns the time in Unix milliseconds.
func Now() int64 { return time.Now().UnixMilli() }

// Limit shortens text to a byte limit on a character boundary.
// @param text the text
// @param count the maximum number of bytes to keep
// @returns the text unchanged when it fits, otherwise the shortened text followed by an
// ellipsis.
func Limit(text string, count int) string {
	if len(text) <= count {
		return text
	}
	for !utf8.RuneStart(text[count]) {
		count--
	}
	return text[:count] + "…"
}

// Valid checks a required text field.
// @param text the value
// @param count the maximum number of characters
// @returns true when the text is not blank, within the limit and free of NUL.
func Valid(text string, count int) bool {
	return strings.TrimSpace(text) != "" && utf8.RuneCountInString(text) <= count && !strings.ContainsRune(text, 0)
}
