export function accents({dark, font_family}) {
  return {
    dark, mono: font_family,
    strong: dark ? '#FFBF62' : '#A04700',
    code: dark ? '#76D6FF' : '#006596',
    link: dark ? '#CEAAFF' : '#7035B9'
  };
}

export function ink(run, theme) {
  if (run.link) return theme.link;
  if (run.strong) return theme.strong;
  return run.code ? theme.code : theme.foreground;
}

const content = runs => (runs ?? []).map(run => run.text).join('');

export function plainAccents({markdown, blocks}) {
  if (!blocks) return markdown;
  return blocks.map(block => {
    if (block.code) return block.code.text;
    if (block.markdown) return block.markdown;
    if (block.rows) return block.rows.map(row => row.map(content).join('\t')).join('\n');
    return content(block.runs);
  }).join('\n\n');
}

// Wrap whole words. Adjacent fragments (e.g. a backticked name followed
// by a comma) share a word, but each keeps its own color and link target.
// Selection offsets address the visible text across the whole article part.
export function layoutProse(blocks) {
  let value = '';
  function paragraph(runs) {
    const start = value.length, lines = [[]];
    let word;
    for (const run of runs ?? []) {
      for (const piece of run.text.match(/[^\n\t ]+|[ \t]+|\n/g) ?? []) {
        if (/^[ \t\n]/.test(piece)) {
          if (piece === '\n') lines.push([]);
          word = null;
        } else {
          if (!word) {
            word = {start: value.length, fragments: []};
            lines.at(-1).push(word);
          }
          word.fragments.push({...run, text: piece});
          word.end = value.length + piece.length;
        }
        value += piece;
      }
    }
    return {lines, start, end: value.length};
  }
  const pieces = blocks.map((block, i) => {
    if (i) value += '\n\n';
    if (block.code || block.markdown) {
      value += block.code?.text ?? block.markdown;
      return block;
    }
    if (block.rows) return {rows: block.rows.map((row, r) => {
      if (r) value += '\n';
      return row.map((cell, c) => {
        if (c) value += '\t';
        return paragraph(cell);
      });
    })};
    if (block.marker) value += block.marker + ' ';
    return {marker: block.marker, ...paragraph(block.runs)};
  });
  return {pieces, value};
}

export function excerpt(value, anchor, current) {
  const start = Math.min(anchor.start, current.start), end = Math.max(anchor.end, current.end);
  return {start, end, text: value.slice(start, end).trim()};
}
