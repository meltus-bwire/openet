package shared

import (
	"crypto/rand"
	"encoding/hex"
	"html"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var KeyPattern = regexp.MustCompile("^[a-f0-9]{32}$")

var markupComment = regexp.MustCompile(`(?s)<!--.*?-->`)
var markupTag = regexp.MustCompile(`(?i)</?(?:picture|source|img|details|summary|dl|dd|dt|sub|sup|br|hr|a|strong|em|div|span|table|thead|tbody|tr|td|th|blockquote|h[1-6]|ul|ol|li)(?:\s[^<>]*)?/?>`)
var blankLines = regexp.MustCompile(`\n(?:[ \t]*\n){2,}`)

// Plain removes HTML comments, layout tags and character entities from text written for a
// web page, such as a review comment, and collapses the blank lines they leave behind.
// Text between tags is kept, and angle brackets that are not layout tags are left alone.
// @param text the text to clean
// @returns the readable text, trimmed.
func Plain(text string) string {
	lines := strings.Split(strings.ReplaceAll(markupComment.ReplaceAllString(text, ""), "\r\n", "\n"), "\n")
	for index, line := range lines {
		bare := strings.ReplaceAll(markupTag.ReplaceAllString(line, ""), nonBreakingSpaceEntity, " ")
		if bare != line {
			bare = strings.TrimSpace(bare)
		}
		lines[index] = strings.TrimRight(strings.ReplaceAll(html.UnescapeString(bare), nonBreakingSpace, " "), " \t")
	}
	return strings.TrimSpace(blankLines.ReplaceAllString(strings.Join(lines, "\n"), "\n\n"))
}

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
