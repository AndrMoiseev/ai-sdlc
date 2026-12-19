import { codeRows, versions } from './code.js';
import { box, button, click, col, ink, line, link, mono, muted, number, pale, row, tag } from './ui.js';

const colors = {
  lines:  {mark:' ', text:'#e7ecfa', bg:'#1b2030', active:'#2c385b'},
  before: {mark:'−', text:'#ffc2bb', bg:'#392832', active:'#54313b'},
  after:  {mark:'+', text:'#a1efcd', bg:'#163637', active:'#174b42'}
};

export function drawCode(view, body, selected, width, scale) {
  const {item, blocks, index, mode, frame} = selected;
  const px = n => Math.round(scale * n), small = Math.max(12, px(14));
  const act = key => cx => view.command(key, cx);
  const tools = row(6).flex_wrap();
  if (body.kind === 'diff') for (const [id, label] of Object.entries(versions))
    tools.child(button('version-' + id, label, act('mode-' + id), mode === id, small));
  const visible = new Set(blocks);
  const sections = codeRows(view.slide().body.blocks, mode).filter(s => visible.has(s.block));
  const source = sections.flatMap(s => s.rows.map(r => r.text)).join('\n');
  if (sections.length && mode !== 'changes')
    tools.child(button('copy-code', 'Копировать', cx => cx.write_to_clipboard(source), false, small));
  const head = row(9).flex_wrap().justify_between()
    .child(mono(body.file ?? (body.kind === 'code' ? 'Код' : 'Сравнение версий'), small, muted))
    .child(tools);
  const sheet = box('#1b2030').py(px(10)).overflow_hidden();
  const last = sections.reduce((n,s) => s.rows.reduce((m,r) => Math.max(m, r.before ?? 0, r.after ?? 0), n), 0);
  const gutter = px(11 + 8 * Math.max(2, String(last).length));
  const left = mode === 'changes' || mode === 'before';
  const right = mode !== 'before';
  const size = Math.max(12, px(width < 500 ? 14 : 16));
  for (const {block, rows} of sections) {
    const active = block === item;
    const content = col().py(px(4)).border_l(3).border_color(active ? '#98adff' : '#1b2030')
      .hover(s => s.border_color('#cbd7ff'));
    for (const r of rows) {
      const c = colors[r.field];
      const strip = row(2).items_start().px(px(8)).py(2).bg(active ? c.active : c.bg);
      const num = n => mono(n === undefined ? '' : String(n), size, '#98a7c6').w(gutter).flex_none();
      if (left) strip.child(num(r.before));
      if (right) strip.child(num(r.after));
      if (mode === 'changes') strip.child(mono(c.mark, size, c.text).w(px(19)).flex_none());
      strip.child(mono(r.text.replaceAll('\t','    ') || ' ', size, c.text).flex_1());
      content.child(strip);
    }
    if (frame?.focus && !frame.focus.has(block.id) && !active) content.opacity(0.55);
    sheet.child(click(content, 'block-' + block.id, act('select-' + block.id)).tooltip(block.label));
  }
  if (!item) sheet.child(line('В этой версии нет строк.', size, '#c7d4ed').p(14));
  const panel = col(px(12)).child(head).child(sheet);
  if (!item) return panel;
  const detail = col(4).child(line(item.label, px(18), link, 660)).child(line(item.text, px(16), ink));
  const controls = row(7).flex_none().child(tag('Блок ' + number(index+1) + ' / ' + number(blocks.length), small));
  if (!frame && blocks.length > 1) controls
    .child(button('block-prev', '↑', act('step-prev')).opacity(index ? 1 : 0.4).tooltip('Предыдущий блок'))
    .child(button('block-next', '↓', act('step-next')).opacity(index < blocks.length-1 ? 1 : 0.4).tooltip('Следующий блок'));
  const note = width < px(600) ? col(9).child(controls).child(detail) : row(px(20)).child(controls).child(detail.flex_1());
  return panel.child(box(pale).p(px(15)).child(note));
}
