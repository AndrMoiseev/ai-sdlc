import {Editor, TextView} from 'gpui-base';
import {col, row, text} from './shared/ui.js';
import {excerpt, ink, layoutProse} from './markdown.js';

export function codeEditor(view, key, code, t, onFocus) {
  const {editors} = view;
  const state = editors.get(key, t);
  if (state) return Editor.new(state).w_full().font_family(t.mono).text_size(15);
  const generation = editors.generation;
  const placeholder = code.path ? text('Открываю файл…', 15, t.muted) : text(code.text, 15, t.foreground).font_family(t.mono);
  return placeholder.id(key + '-mount-' + generation).w_full().overflow_hidden()
    .on_size_change((_, cx) => {
      if (code.path && view.source !== code) return;
      if (generation !== editors.generation || editors.get(key, t)) return;
      editors.mount(key, code, t, onFocus);
      cx.notify();
    });
}

function codePanel(view, key, code, context, t) {
  const height = Math.min(code.text.split('\n').length, 16) * 23 + 10;
  return col(5).w_full().flex_none().rounded(7).bg(t.canvas).border_1().border_color(t.border)
    .px(12).py(8).child(text(code.language, 12, t.muted, 550))
    .on_mouse_down('left', (_, cx) => cx.stop_propagation())
    .child(codeEditor(view, key, code, t, selected => {
      view.selection = {...context, get text() { return selected(); }};
    }).h(height).flex_none());
}

export function specMarkdown(view, id, owner, part, t) {
  const context = {page: owner.id, acceptance: part.acceptance, example: part.example};
  function follow(url, cx) {
    view.notice = null;
    view.spec.followLink(owner.file, url, view, cx);
    cx.notify();
  }
  const native = (markdown, key) => TextView.markdown(key, markdown.replace(/!\[/g, '\\!['))
    .raw_html(false).selectable(true).scrollable(false).text_size(16).text_color(t.foreground).w_full()
    .on_selection_change(s => {
      if (s?.text && !view.form) view.selection = {...context, text: s.text};
    })
    .on_link_click(follow);
  if (!part.blocks) return native(part.markdown, id);

  const {pieces, value} = layoutProse(part.blocks);
  const selection = view.selection?.id === id && view.selection;
  function select(anchor, current, cx) {
    view.selection = {id, ...context, ...excerpt(value, anchor, current)};
    cx.notify();
  }
  function fragment(run, key, heading) {
    const label = text(run.text, run.code ? 15 : 16, ink(run, t), run.strong || heading ? 700 : 400);
    if (run.code) label.font_family(t.mono);
    if (run.italic) label.italic();
    if (run.strike) label.line_through();
    if (run.link) label.id(key).underline().cursor_pointer().tooltip(run.link).on_click((_, cx) => {
      if (view.selection?.id !== id) follow(run.link, cx);
    });
    return label;
  }
  function paragraph(p, heading = false) {
    const body = col().flex_1();
    for (const words of p.lines) {
      const line = row().w_full().flex_wrap().gap_x(4);
      for (const word of words) {
        const key = id + '-' + word.start;
        const labels = word.fragments.map((run, i) => fragment(run, key + '-' + i, heading));
        const el = labels.length === 1 ? labels[0] : row().children(labels);
        if (!word.fragments[0].link) el.cursor_text();
        if (selection && word.start >= selection.start && word.end <= selection.end) el.bg(t.selection);
        line.child(el.flex_none().max_w_full()
          .on_mouse_down('left', (event, cx) => {
            view.focus.focus();
            view.drag = {id, word};
            if (event.click_count >= 3) select(p, p, cx);
            else if (event.click_count === 2) select(word, word, cx);
            else if (view.selection) { view.selection = null; cx.notify(); }
          })
          .on_mouse_move((event, cx) => {
            const drag = view.drag;
            if (event.pressed_button !== 'left' || drag?.id !== id || drag.last === word.start) return;
            if (drag.word.start === word.start && drag.last == null) return;
            drag.last = word.start;
            select(drag.word, word, cx);
          }));
      }
      body.child(line);
    }
    return body;
  }
  const body = col(12).w_full();
  pieces.forEach((piece, index) => {
    if (piece.code) body.child(codePanel(view, id + '-code-' + index, piece.code, context, t));
    else if (piece.markdown) body.child(native(piece.markdown, id + '-native-' + index));
    else if (piece.rows) {
      const table = col().border_1().border_color(t.border).rounded(5);
      piece.rows.forEach((cells, i) => {
        const line = row().items_start();
        if (i) line.border_t(1).border_color(t.border);
        else line.bg(t.raised);
        for (const cell of cells) line.child(paragraph(cell, !i).p(8));
        table.child(line);
      });
      body.child(table);
    } else {
      const line = row(8).items_start();
      if (piece.marker) line.child(text(piece.marker, 16, t.muted).flex_none().pl(6));
      body.child(line.child(paragraph(piece)));
    }
  });
  return body;
}
