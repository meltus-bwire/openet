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
