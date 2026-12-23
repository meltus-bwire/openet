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
var markupBreak = regexp.MustCompile(`(?i)</?(?:details|summary|dl|dd|dt|br|hr|div|table|thead|tbody|tr|blockquote|h[1-6]|ul|ol|li)(?:\s[^<>]*)?/?>`)
var markupCell = regexp.MustCompile(`(?i)</?(?:td|th)(?:\s[^<>]*)?/?>`)
var markupInline = regexp.MustCompile(`(?i)</?(?:picture|source|img|sub|sup|a|strong|em|span)(?:\s[^<>]*)?/?>`)
var markupEntity = regexp.MustCompile(`&(?:[A-Za-z][A-Za-z0-9]*|#[0-9]+|#[xX][0-9A-Fa-f]+);`)
var blankLines = regexp.MustCompile(`\n(?:[ \t]*\n){2,}`)

// Plain removes HTML comments, layout tags and character entities from Markdown written for
// a web page, such as a review comment, and collapses the blank lines they leave behind.
// Text between tags is kept, with a line break where a block or line-break tag stood. Code
// is returned unchanged: inline code, fenced blocks and indented blocks keep their tags,
// comments, entities and spacing. Angle brackets that are not layout tags are left alone.
// @param text the text to clean
// @returns the readable text, without surrounding blank lines.
func Plain(text string) string {
	var out, prose []string
	flush := func() {
		if len(prose) > 0 {
			out = append(out, plainProse(strings.Join(prose, "\n")))
			prose = nil
		}
	}
	fence, indented, blank := "", false, true
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		marker := fenceMarker(trimmed)
		switch {
		case fence != "":
			out = append(out, line)
			if strings.HasPrefix(marker, fence) && strings.Trim(trimmed, fence[:1]) == "" {
				fence = ""
			}
		case marker != "":
			flush()
			out = append(out, line)
			fence = marker
		case trimmed != "" && (indented || blank) && (strings.HasPrefix(line, indentSpaces) || strings.HasPrefix(line, "\t")):
			flush()
			out = append(out, line)
			indented = true
		default:
			prose = append(prose, line)
			indented = false
		}
		blank = trimmed == ""
	}
	flush()
	clean := strings.TrimRight(strings.Trim(blankEdges(strings.Join(out, "\n")), "\n"), " \t\n")
	if strings.HasPrefix(clean, indentSpaces) || strings.HasPrefix(clean, "\t") {
		return clean
	}
	return strings.TrimLeft(clean, " ")
}

func fenceMarker(trimmed string) string {
	for _, mark := range []string{fenceBackticks, fenceTildes} {
		if strings.HasPrefix(trimmed, mark) {
			return trimmed[:len(trimmed)-len(strings.TrimLeft(trimmed, mark[:1]))]
		}
	}
	return ""
}

func blankEdges(text string) string {
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		if strings.TrimSpace(line) == "" {
			lines[index] = ""
		}
	}
	return strings.Join(lines, "\n")
}

func plainProse(text string) string {
	var lines []string
	for _, line := range strings.Split(outsideCode(text, func(part string) string { return markupComment.ReplaceAllString(part, "") }), "\n") {
		bare := outsideCode(line, plainSpan)
		if bare == line {
			lines = append(lines, strings.TrimRight(line, " \t"))
			continue
		}
		for _, piece := range strings.Split(bare, "\n") {
			lines = append(lines, strings.TrimSpace(piece))
		}
	}
	collapsed := blankLines.ReplaceAllString(strings.Join(lines, "\n"), "\n\n")
	inner := strings.Trim(collapsed, "\n")
	if inner == "" {
		return ""
	}
	if strings.HasPrefix(collapsed, "\n") {
		inner = "\n" + inner
	}
	if strings.HasSuffix(collapsed, "\n") {
		inner += "\n"
	}
	return inner
}

func plainSpan(part string) string {
	part = markupInline.ReplaceAllString(markupCell.ReplaceAllString(markupBreak.ReplaceAllString(part, "\n"), " "), "")
	return strings.ReplaceAll(markupEntity.ReplaceAllStringFunc(part, html.UnescapeString), nonBreakingSpace, " ")
}

func outsideCode(text string, clean func(string) string) string {
	var out strings.Builder
	for text != "" {
		open := strings.Index(text, codeTick)
		if open < 0 {
			break
		}
		ticks := len(text[open:]) - len(strings.TrimLeft(text[open:], codeTick))
		length := closingTicks(text[open+ticks:], ticks)
		if length < 0 {
			out.WriteString(clean(text[:open+ticks]))
			text = text[open+ticks:]
			continue
		}
		out.WriteString(clean(text[:open]))
		out.WriteString(text[open : open+ticks+length+ticks])
		text = text[open+ticks+length+ticks:]
	}
	out.WriteString(clean(text))
	return out.String()
}

func closingTicks(text string, ticks int) int {
	for offset := 0; offset < len(text); {
		found := strings.Index(text[offset:], codeTick)
		if found < 0 {
			return -1
		}
		start := offset + found
		run := len(text[start:]) - len(strings.TrimLeft(text[start:], codeTick))
		if run == ticks {
			return start
		}
		offset = start + run
	}
	return -1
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
