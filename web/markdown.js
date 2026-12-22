"use strict";
const Markdown = (() => {
  const fence = /^\s*(```|~~~)/;
  const heading = /^\s{0,3}(#{1,6})\s+(.*?)\s*#*\s*$/;
  const rule = /^\s{0,3}([-*_])(?:\s*\1){2,}\s*$/;
  const quote = /^\s{0,3}>\s?(.*)$/;
  const listItem = /^(\s*)([-*+]|\d{1,9}[.)])\s+(.*)$/;
  const orderedMarker = /^\d/;
  const taskItem = /^\[( |x|X)\]\s+(.*)$/;
  const tableDivider = /^\s*\|?\s*:?-{1,}:?\s*(\|\s*:?-{1,}:?\s*)*\|?\s*$/;
  const tableEdge = /^\s*\||\|\s*$/g;
  const codeSpan = /(`+)([^`]|[^`][\s\S]*?[^`])\1(?!`)/g;
  const link = /\[([^\]\n]+)\]\(([^()\s]+)\)/g;
  const bareAddress = /(^|[\s(])(https?:\/\/(?:(?!&(?:quot|#39|lt|gt);)[^\s<>()])*(?:(?!&(?:quot|#39|lt|gt);)[^\s<>().,;:!?]))/g;
  const strong = /(\*\*|__)(?=\S)([\s\S]*?\S)\1/g;
  const emphasis = /(^|[^\w*])(\*|_)(?=\S)([^*_\n]*?\S)\2(?![\w*])/g;
  const strike = /~~(?=\S)([\s\S]*?\S)~~/g;
  const safeAddress = /^(https?:\/\/|mailto:)/i;
  const slot = /\u0000(\d+)\u0000/g;
  const slotMark = "\u0000";
  const headingTags = ["h3", "h4", "h5", "h5", "h6", "h6"];
  const doneBox = "☑ ";
  const openBox = "☐ ";
  const tabWidth = 4;
  const headerRows = 2;
  const orderedTag = "ol";
  const unorderedTag = "ul";
  const indentOf = (line) => line.match(/^\s*/)[0].replace(/\t/g, " ".repeat(tabWidth)).length;
  function anchor(address, label) {
    return '<a href="' + address + '" target="_blank" rel="noopener noreferrer">' + label + "</a>";
  }
  function inline(source) {
    const kept = [];
    const keep = (html) => slotMark + (kept.push(html) - 1) + slotMark;
    let text = esc(String(source).replaceAll(slotMark, ""));
    text = text.replace(codeSpan, (whole, ticks, code) => keep("<code>" + code.trim() + "</code>"));
    text = text.replace(link, (whole, label, address) => (safeAddress.test(address) ? keep(anchor(address, label)) : whole));
    text = text.replace(bareAddress, (whole, lead, address) => lead + keep(anchor(address, address)));
    text = text.replace(strong, "<strong>$2</strong>");
    text = text.replace(emphasis, "$1<em>$3</em>");
    text = text.replace(strike, "<del>$1</del>");
    return text.replace(slot, (whole, index) => kept[Number(index)]);
  }
  function cells(line) {
    return line
      .replace(tableEdge, "")
      .split("|")
      .map((cell) => cell.trim());
  }
  function table(lines, start) {
    const head = cells(lines[start]);
    let next = start + headerRows;
    let body = "";
    while (next < lines.length && lines[next].includes("|") && lines[next].trim()) {
      const row = cells(lines[next]);
      body += "<tr>" + head.map((title, column) => "<td>" + inline(row[column] ?? "") + "</td>").join("") + "</tr>";
      next++;
    }
    const top = "<tr>" + head.map((title) => "<th>" + inline(title) + "</th>").join("") + "</tr>";
    return ['<div class="markdown-table"><table><thead>' + top + "</thead><tbody>" + body + "</tbody></table></div>", next];
  }
  function list(lines, start, depth) {
    const [, , firstMarker] = lines[start].match(listItem);
    const tag = orderedMarker.test(firstMarker) ? orderedTag : unorderedTag;
    let next = start;
    let html = "";
    while (next < lines.length) {
      const item = lines[next].match(listItem);
      if (!item || indentOf(lines[next]) < depth) break;
      if (indentOf(lines[next]) > depth) {
        const [nested, after] = list(lines, next, indentOf(lines[next]));
        html = html.replace(/<\/li>$/, nested + "</li>");
        next = after;
        continue;
      }
      const [, , , written] = item;
      const [, box, label] = written.match(taskItem) || [];
      let content = label === undefined ? inline(written) : (box === " " ? openBox : doneBox) + inline(label);
      next++;
      while (next < lines.length && lines[next].trim() && !listItem.test(lines[next]) && indentOf(lines[next]) > depth) {
        content += "<br>" + inline(lines[next].trim());
        next++;
      }
      html += "<li>" + content + "</li>";
    }
    return ["<" + tag + ">" + html + "</" + tag + ">", next];
  }
  function startsBlock(lines, index) {
    const line = lines[index];
    return (
      fence.test(line) ||
      heading.test(line) ||
      rule.test(line) ||
      quote.test(line) ||
      listItem.test(line) ||
      (line.includes("|") && index + 1 < lines.length && tableDivider.test(lines[index + 1]) && lines[index + 1].includes("-"))
    );
  }
  function blocks(lines) {
    let html = "";
    let index = 0;
    while (index < lines.length) {
      const line = lines[index];
      if (!line.trim()) {
        index++;
        continue;
      }
      const fenced = line.match(fence);
      if (fenced) {
        const code = [];
        index++;
        while (index < lines.length && !lines[index].trim().startsWith(fenced[1])) code.push(lines[index++]);
        index++;
        html += "<pre><code>" + esc(code.join("\n")) + "</code></pre>";
        continue;
      }
      const title = line.match(heading);
      if (title) {
        const [, marks, words] = title;
        const tag = headingTags[marks.length - 1];
        html += "<" + tag + ">" + inline(words) + "</" + tag + ">";
        index++;
        continue;
      }
      if (rule.test(line)) {
        html += "<hr>";
        index++;
        continue;
      }
      if (quote.test(line)) {
        const quoted = [];
        while (index < lines.length && quote.test(lines[index])) quoted.push(lines[index++].match(quote)[1]);
        html += "<blockquote>" + blocks(quoted) + "</blockquote>";
        continue;
      }
      if (listItem.test(line)) {
        const [rendered, after] = list(lines, index, indentOf(line));
        html += rendered;
        index = after;
        continue;
      }
      if (startsBlock(lines, index)) {
        const [rendered, after] = table(lines, index);
        html += rendered;
        index = after;
        continue;
      }
      const paragraph = [];
      while (index < lines.length && lines[index].trim() && (paragraph.length === 0 || !startsBlock(lines, index))) paragraph.push(inline(lines[index++].trim()));
      html += "<p>" + paragraph.join("<br>") + "</p>";
    }
    return html;
  }
  /**
   * Renders Markdown written by an agent or the user as HTML that is safe to insert.
   * @param text the Markdown source, treated as untrusted
   * @returns HTML built only from escaped text and a fixed set of elements, wrapped in a markdown container.
   */
  function render(text) {
    return '<div class="markdown">' + blocks(String(text ?? "").replace(/\r\n?/g, "\n").split("\n")) + "</div>";
  }
  return { render };
})();
