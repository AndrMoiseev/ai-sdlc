import { blue, box, click, col, ink, line, link, muted, pale, row, rule, white } from './ui.js';
import { focusOn } from './reveal-slide.js';

// Общая сетка сохраняет заголовки у каждой ячейки в узкой вкладке.
// Логика выбора и интерпретация значений принадлежат типу слайда.
function grid(headers, rows, width, scale) {
  const px = n => Math.round(scale * n), small = Math.max(12, px(14));
  const stacked = width < px(125) * headers.length;
  const sheet = stacked ? col(9) : box().rounded(12).overflow_hidden();
  function cell(c, i, header = false) {
    const area = col(3).justify_center().py(px(10)).px(px(12))
      .bg(c.active ? blue : c.highlight ? pale : header ? '#eff0ed' : white);
    if (stacked && !header) area.child(line(headers[i].label, small, c.active ? pale : muted));
    if (!stacked) {
      area.flex_1().flex_grow(c.weight ?? 1);
      if (i) area.border_l(1).border_color(rule);
    } else area.rounded(8).flex_1().min_w(Math.min(width - 30, px(135)));
    const color = c.active ? white : c.highlight ? link : header || c.muted ? muted : ink;
    area.child(line(c.label, header ? small : px(16), color, c.active || c.strong || header ? 600 : 450));
    return c.act ? click(area.hover(s => s.bg(c.active ? link : '#dde4ff')), c.id, c.act) : area;
  }
  if (!stacked) sheet.child(row().items_stretch().children(headers.map((c,i) => cell(c,i,true))));
  for (const record of rows) {
    const strip = stacked ? row(4).items_stretch().flex_wrap().p(6).border_1().rounded(10).bg(white)
      .border_color(record.active ? blue : rule) : row().items_stretch().border_t(1).border_color(rule);
    strip.children(record.cells.map((c,i) => cell(c,i)));
    if (record.act) click(strip.hover(s => s.opacity(0.8)), record.id, record.act);
    sheet.child(focusOn(record.active ? null : record.frame, record.target, strip));
  }
  return sheet;
}

function explanation(label, text, scale) {
  return box(pale).p(Math.round(15 * scale)).gap(4)
    .child(line(label, Math.round(18 * scale), link, 660))
    .child(line(text, Math.round(16 * scale)));
}

export function drawDecisionTable(view, body, {values, item}, width, scale) {
  const px = n => Math.round(scale * n);
  const act = key => cx => view.command(key, cx);
  const controls = row(px(18)).items_start().flex_wrap();
  for (const c of body.conditions) {
    const choices = row(4).flex_wrap();
    c.values.forEach((value, i) => {
      const active = values[c.id] === value, key = 'value-' + c.id + '-' + (i+1);
      choices.child(click(row().px(px(12)).py(px(6)).rounded(8).bg(active ? blue : white)
        .border_1().border_color(active ? blue : rule).hover(s => s.border_color(blue))
        .child(line(value, px(15), active ? white : ink, 560)), key, act(key)));
    });
    controls.child(col(6).flex_1().min_w(Math.min(width,px(155)))
      .child(line(c.label, px(15), muted, 560)).child(choices));
  }
  const headers = [...body.conditions, {label:'Результат', weight:1.6}];
  const rows = body.rules.map(r => {
    const active = item === r;
    const cells = body.conditions.map(c => {
      const any = !Object.hasOwn(r.when,c.id);
      return {label:any ? 'Любое' : r.when[c.id], muted:any, highlight:active};
    });
    cells.push({label:r.label, active, strong:true, weight:1.6});
    return {cells, active, id:'rule-' + r.id, act:act('select-' + r.id)};
  });
  return col(px(14)).child(controls).child(grid(headers, rows, width, scale))
    .child(explanation(item.label, item.text, scale));
}

export function drawComparisonMatrix(view, body, selected, width, scale) {
  const {item, alternative, cell, frame} = selected;
  const act = key => cx => view.command(key, cx);
  const headers = [{label:'Критерий'}, ...body.alternatives.map(a => ({
    label:a.label, highlight:a === alternative, act:act('alternative-' + a.id), id:'alternative-' + a.id
  }))];
  const rows = body.criteria.map((criterion,i) => ({
    target:criterion.id, frame, active:item === criterion,
    cells:[{id:'criterion-' + criterion.id, label:criterion.label, strong:true, highlight:item === criterion,
      act:act('select-' + criterion.id)}, ...body.alternatives.map((a,j) => ({
      label:criterion.cells[a.id].value, active:criterion === item && a === alternative,
      highlight:criterion === item || a === alternative, id:'cell-' + i + '-' + j,
      act:() => view.choose({id:criterion.id, alternative:a.id})
    }))]
  }));
  return col(Math.round(14 * scale)).child(grid(headers, rows, width, scale))
    .child(explanation([item.label, alternative.label, cell.value].join('   /   '), cell.text, scale));
}
