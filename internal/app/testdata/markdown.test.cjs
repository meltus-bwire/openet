const fs = require("fs");
const vm = require("vm");
const source = fs.readFileSync(process.argv[2], "utf8");
const context = {
  esc: (value) => String(value ?? "").replace(/[&<>"']/g, (character) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[character]),
};
vm.createContext(context);
vm.runInContext(source + "\nthis.Markdown = Markdown;", context);
const render = (text) => context.Markdown.render(text).replace(/^<div class="markdown">/, "").replace(/<\/div>$/, "");
const failures = [];
function same(name, text, expected) {
  const actual = render(text);
  if (actual !== expected) failures.push(name + "\n  expected: " + expected + "\n  actual:   " + actual);
}
function safe(name, text) {
  const actual = render(text);
  const tags = actual.match(/<[^>]*>/g) || [];
  const allowed = /^<\/?(p|br|strong|em|del|code|pre|h3|h4|h5|h6|ul|ol|li|blockquote|hr|table|thead|tbody|tr|th|td)>$|^<div class="markdown-table">$|^<\/div>$|^<a href="(https?:\/\/|mailto:)[^"<>]*" target="_blank" rel="noopener noreferrer">$|^<\/a>$/;
  for (const tag of tags) if (!allowed.test(tag)) failures.push(name + "\n  produced a tag outside the fixed set: " + tag + "\n  from: " + JSON.stringify(text));
}
same("paragraph with breaks", "one\ntwo\n\nthree", "<p>one<br>two</p><p>three</p>");
same("emphasis", "a **bold** and *soft* and ~~gone~~ word", "<p>a <strong>bold</strong> and <em>soft</em> and <del>gone</del> word</p>");
same("snake case is left alone", "call read_turn_signal and my_var_name now", "<p>call read_turn_signal and my_var_name now</p>");
same("inline code is literal", "use `a **b** <c>` here", "<p>use <code>a **b** &lt;c&gt;</code> here</p>");
same("heading", "## Plan", "<h4>Plan</h4>");
same("fenced code", "```go\nif a < b && c {\n}\n```", "<pre><code>if a &lt; b &amp;&amp; c {\n}</code></pre>");
same("unclosed fence takes the rest", "```\n<script>", "<pre><code>&lt;script&gt;</code></pre>");
same("list", "- one\n- two", "<ul><li>one</li><li>two</li></ul>");
same("ordered list", "1. one\n2. two", "<ol><li>one</li><li>two</li></ol>");
same("nested list", "- one\n  - inner\n- two", "<ul><li>one<ul><li>inner</li></ul></li><li>two</li></ul>");
same("task list", "- [ ] todo\n- [x] done", "<ul><li>☐ todo</li><li>☑ done</li></ul>");
same("quote", "> careful\n> now", "<blockquote><p>careful<br>now</p></blockquote>");
same("rule", "a\n\n---\n\nb", "<p>a</p><hr><p>b</p>");
same("link", "see [docs](https://example.com/a?b=1&c=2)", '<p>see <a href="https://example.com/a?b=1&amp;c=2" target="_blank" rel="noopener noreferrer">docs</a></p>');
same("bare address", "open https://example.com/x.", '<p>open <a href="https://example.com/x" target="_blank" rel="noopener noreferrer">https://example.com/x</a>.</p>');
same("script link stays text", "[x](javascript:alert(1))", "<p>[x](javascript:alert(1))</p>");
same("data link stays text", "[x](data:text/html,hi)", "<p>[x](data:text/html,hi)</p>");
same("markup is escaped", '<img src=x onerror="alert(1)">', "<p>&lt;img src=x onerror=&quot;alert(1)&quot;&gt;</p>");
same(
  "table",
  "| File | Lines |\n|---|---|\n| a.go | 10 |\n| b.go | 20 |",
  '<div class="markdown-table"><table><thead><tr><th>File</th><th>Lines</th></tr></thead><tbody><tr><td>a.go</td><td>10</td></tr><tr><td>b.go</td><td>20</td></tr></tbody></table></div>',
);
same("empty", "", "");
same("missing", undefined, "");
const hostile = [
  '<script>alert(1)</script>',
  '[a](https://x.com" onclick="alert(1))',
  '[a](https://x.com"onmouseover=alert(1)//)',
  '[<img src=x onerror=alert(1)>](https://x.com)',
  "https://x.com/\"onmouseover=\"alert(1)",
  "`</code><script>alert(1)</script>`",
  "```\n</code></pre><script>alert(1)</script>\n```",
  "**<b onclick=alert(1)>x</b>**",
  "| <script>a</script> | b |\n|---|---|\n| <i>c</i> | d |",
  "- <svg onload=alert(1)>\n  - [x] <iframe src=javascript:alert(1)>",
  "> <style>*{display:none}</style>",
  "# <h1 onclick=alert(1)>t</h1>",
  "[a](mailto:x@y.z?subject=<script>)",
  "\u00000\u0000 `code` \u00001\u0000",
  "[a](https://x.com) \u00000\u0000",
  "<a href=\"javascript:alert(1)\">x</a>",
  "[a](JaVaScRiPt:alert(1))",
  "[a](https://x.com/'onfocus='alert(1))",
];
for (const [index, text] of hostile.entries()) safe("hostile input " + index, text);
if (failures.length) {
  console.log(failures.join("\n\n"));
  process.exit(1);
}
console.log("ok");
