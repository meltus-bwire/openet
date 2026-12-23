package shared

import (
	"strings"
	"testing"
)

func TestPlainKeepsTheWordsOfAReviewCommentAndDropsItsMarkup(test *testing.T) {
	comment := "<!-- generated:v1 -->\r\n\r\n<!-- layout\nspanning lines -->\n\n## Review comments\n\n<dl><dd>\n\n<details>\n<summary>&nbsp;&nbsp;<sub><picture><source media=\"(prefers-color-scheme: dark)\" srcset=\"https://example.com/major-dark.svg\" /><img width=\"36\" alt=\"Major\" src=\"https://example.com/major.svg\"></picture></sub> <strong>Major</strong> · Count lines &amp; not segments</summary>\n\n\n\n`tally.py` returns 2 for a one-line file.   \n<br/>\nSee <a href=\"https://example.com/docs\">the docs</a>.\n\n</details>\n</dd></dl>\n"
	want := "## Review comments\n\nMajor · Count lines & not segments\n\n`tally.py` returns 2 for a one-line file.\n\nSee the docs."
	if got := Plain(comment); got != want {
		test.Fatalf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestPlainLeavesCodeAndComparisonsAlone(test *testing.T) {
	for _, text := range []string{
		"Use `map[string]List<Item>` and check `count < limit && limit > 0`.",
		"```go\nfunc Max[T int | float64](left, right T) T { if left<right { return right }; return left }\n```",
		"Returns Result<T, Error> when x <= y.",
		"Plain sentence with no markup.",
	} {
		if got := Plain(text); got != text {
			test.Fatalf("changed %q into %q", text, got)
		}
	}
}

func TestPlainReturnsNothingForMarkupOnly(test *testing.T) {
	if got := Plain("<!-- note -->\n<details>\n<summary></summary>\n</details>\n&nbsp;"); got != "" {
		test.Fatalf("markup alone left %q", got)
	}
	if strings.Contains(Plain("a<br>b"), "<") {
		test.Fatal("a line break tag was kept")
	}
}

func TestPlainReturnsCodeExactlyAsWritten(test *testing.T) {
	for _, text := range []string{
		"Replace `<span>Ready</span>` with ``<em>`Done`</em>``.",
		"Keep `&amp;` and `<!-- note -->` and `<br>` as they are.",
		"Before\n\n```html\n<details>\n  <summary>Title &amp; more</summary>\n\n\n\n  <!-- kept -->\n</details>\n```\n\nAfter",
		"~~~\n<li>one</li>\n```\nstill code &lt;\n~~~",
		"Example:\n\n    <div class=\"box\">\n    \t&nbsp;indented <br>\n\nDone",
		"````\n```\n<br>\n```\n````",
	} {
		if got := Plain(text); got != text {
			test.Fatalf("code was changed:\ngot  %q\nwant %q", got, text)
		}
	}
	mixed := "<details><summary>Fix</summary>\n\nUse `<b>x</b>` here &amp; there.\n</details>"
	if got := Plain(mixed); got != "Fix\n\nUse `<b>x</b>` here & there." {
		test.Fatalf("markup around inline code: %q", got)
	}
}

func TestPlainKeepsWordsApartWhereBlockTagsStood(test *testing.T) {
	for text, want := range map[string]string{
		"<ul><li>Close file</li><li>Release lock</li></ul>":                 "Close file\n\nRelease lock",
		"first<br>second<br/>third":                                         "first\nsecond\nthird",
		"<table><tr><td>Name</td><td>Value</td></tr></table>":               "Name  Value",
		"A <strong>bold</strong> and <em>plain</em> <a href=\"x\">link</a>": "A bold and plain link",
		"<h3>Title</h3>Body":                                                "Title\nBody",
	} {
		if got := Plain(text); got != want {
			test.Fatalf("Plain(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestPlainDecodesOnlyCompleteEntities(test *testing.T) {
	for text, want := range map[string]string{
		"See https://example.com/search?x=1&not=2&copy=3&amp=4": "See https://example.com/search?x=1&not=2&copy=3&amp=4",
		"Tom &amp; Jerry &lt;3 &#39;quoted&#39; &#x2014; done":  "Tom & Jerry <3 'quoted' — done",
		"R&D and AT&T; costs &unknownname; more":                "R&D and AT&T; costs &unknownname; more",
	} {
		if got := Plain(text); got != want {
			test.Fatalf("Plain(%q) = %q, want %q", text, got, want)
		}
	}
}
