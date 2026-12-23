// Herdr's source viewer uses short language names for several grammars.
const aliases = new Map([
  ['javascript', 'js'], ['jsx', 'js'], ['typescript', 'js'], ['ts', 'js'], ['tsx', 'js'],
  ['mjs', 'js'], ['cjs', 'js'], ['mts', 'js'], ['cts', 'js'],
  ['python', 'py'], ['rust', 'rs'], ['golang', 'go'], ['shell', 'sh'], ['bash', 'sh'],
  ['yml', 'yaml'], ['jsonc', 'json'], ['jsonl', 'json']
]);

function syntax({dark, code, strong, foreground}) {
  const keyword = dark ? '#D9B5FF' : '#7635A3';
  return {
    keyword, boolean: keyword, constant: keyword, number: strong,
    variable: code, function: code, type: strong, 'string.escape': strong,
    string: dark ? '#9BDFAB' : '#14643B', comment: dark ? '#A7AEBB' : '#555F70',
    operator: dark ? '#FFA3BA' : '#9F2952', punctuation: foreground
  };
}

// EditorState cannot be created during render. Mount only visible blocks on
// their first layout. Keep the editor across redraws so selection survives.
export class CodeEditors {
  constructor(EditorState) {
    this.EditorState = EditorState;
    this.entries = new Map();
    this.generation = 0;
  }

  clear() {
    for (const entry of this.entries.values()) entry.state.release();
    this.entries.clear();
    this.generation++;
  }

  release(key) {
    this.entries.get(key)?.state.release();
    this.entries.delete(key);
  }

  get(key, t) {
    const entry = this.entries.get(key);
    if (entry && entry.dark === t.dark && entry.mono === t.mono && entry.foreground === t.foreground) return entry.state;
  }

  mount(key, {language, path, text}, t, onFocus) {
    // The CLI resolves the path separately from the URL and its line fragment.
    const name = (language ?? path?.match(/\.([^./]+)$/)?.[1] ?? 'text').toLowerCase();
    const entry = this.entries.get(key) ?? {};
    const state = this.EditorState.new({
      language: aliases.get(name) ?? name, value: text, readonly: true, folding: false,
      line_numbers: false, soft_wrap: !!path, font_family: t.mono, font_size: 15, syntax: syntax(t)
    });
    if (entry.state) {
      state.set_selected_range(entry.state.selected_range());
      entry.state.release();
    }
    Object.assign(entry, {state, dark: t.dark, mono: t.mono, foreground: t.foreground});
    this.entries.set(key, entry);
    // Read the settled UTF-16 range when the question is opened. Keyboard
    // selection and pointer selection both work without tracking drags.
    if (onFocus) state.on('focus', () => onFocus(() => {
      const {start, end} = entry.state.selected_range();
      return text.slice(start, end);
    }));
  }
}
