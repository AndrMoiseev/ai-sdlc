import { div, PathBuilder } from 'gpui-kit';
import { sequenceSelection, stepsFor } from './sequence.js';
import { blue, box, button, click, col, ink, line, link, linkButton, mono, muted, number,
  pale, paper, row, rule, tag, white } from './ui.js';

export function drawSequence(view, width, height, scale) {
  const slide = view.slide(), body = slide.body;
  const {branch, steps, index, item, from, to} = sequenceSelection(body, view.state());
  const px = n => Math.round(scale * n), small = Math.max(12, px(14));
  const rail = px(38), lane = (width - rail) / body.participants.length;
  const positions = new Map(body.participants.map((p, i) => [p.id, rail + (i + 0.5) * lane]));
  const names = new Map(body.participants.map(p => [p.id, p.label]));
  const compact = lane < px(159) || width < 580;
  // У веток разная длина. Оставляем переключатель и кнопки на месте.
  const count = compact ? 4 : 6;
  const longest = (body.branches ?? []).reduce((n, b) => Math.max(n, stepsFor(body, b.id).length), steps.length);
  const rows = Math.min(longest, count);
  const act = action => cx => view.sequenceCommand(action, cx);

  function heading() {
    const title = col(7)
      .when(!!slide.eyebrow, el => el.child(row(9).child(div().w(27).h(2).bg(blue)).child(tag(slide.eyebrow, px(12)))))
      .child(line(slide.heading ?? slide.title, px(width < 700 ? 30 : 36), ink, 660).line_height(1.12));
    if (!branch) return title;
    const tabs = row(2).flex_none().flex_wrap().rounded(10).p(3).bg('#e9eae8');
    for (const b of body.branches) {
      const active = branch.id === b.id;
      tabs.child(click(row().px(px(12)).py(px(8)).rounded(8).bg(active ? blue : '#e9eae8')
        .hover(s => s.bg(active ? link : white)).child(line(b.label, small, active ? white : ink, 560)),
      'branch-' + b.id, act('branch-' + b.id)));
    }
    const separate = width < 740 || body.branches.reduce((n, b) => n + px(30 + 8 * b.label.length), 0) > width * 0.48;
    return separate ? col(10).items_start().child(title).child(tabs) : row(12).child(title.flex_1()).child(tabs);
  }

  function badge(i) {
    const active = i === index;
    return row().size(px(29)).justify_center().rounded_full().flex_none()
      .bg(active ? blue : i < index ? pale : '#eaece9')
      .child(mono(number(i + 1), px(13), active ? white : i < index ? link : muted));
  }

  function diagram(page, start) {
    const headH = px(44), bodyH = rows * px(48);
    const rowH = Math.min(px(72), bodyH / page.length);
    const cardW = Math.min(lane - px(18), px(189));
    const headers = div().relative().w_full().h(headH).flex_none();
    for (const p of body.participants) {
      const involved = item.from === p.id || item.to === p.id;
      headers.child(row().absolute().left(positions.get(p.id) - cardW / 2).w(cardW).h(headH).justify_center()
        .rounded(10).border_1().border_color(involved ? blue : rule).bg(involved ? pale : white)
        .child(line(p.label, px(17), involved ? link : ink, 660).truncate()));
    }
    const result = col().min_h(headH + bodyH).child(headers);
    const point = (x, y) => [100 * x / width + '%', 100 * y / rowH + '%'];
    const mid = rowH / 2;
    const lanes = PathBuilder.stroke(1).dash_array([4, 4]);
    for (const x of positions.values()) lanes.move_to(...point(x, 0)).line_to(...point(x, rowH));
    const lifelines = lanes.build();
    for (const [local, step] of page.entries()) {
      const i = start + local, active = i === index;
      const a = positions.get(step.from), b = positions.get(step.to);
      const stroke = active ? blue : i < index ? '#7485c8' : '#919db5';
      const strip = div().relative().w_full().h(rowH).flex_none().rounded(9)
        .bg(active ? '#edf0ff' : paper).hover(s => s.bg(active ? '#e2e8ff' : '#eef0f4'))
        .child(window.paint_path(lifelines, '#bfc7d8').absolute().inset_0())
        .child(badge(i).absolute().left(0).top((rowH - px(29)) / 2));
      const path = PathBuilder.stroke(active ? 2.4 : 1.7);
      if (step.reply) path.dash_array([5, 4]);
      const self = a === b;
      const side = a > width / 2 ? -1 : 1;
      const dir = self ? -side : Math.sign(b - a);
      const sy = self ? mid - px(11) : mid, ty = self ? mid + px(11) : mid;
      path.move_to(...point(a, sy));
      if (self) {
        const turn = a + side * px(37);
        path.line_to(...point(turn, sy)).line_to(...point(turn, ty));
      }
      path.line_to(...point(b, ty));
      const head = PathBuilder.stroke(active ? 2.4 : 1.7).add_polygon([
        point(b - dir * px(8), ty - px(5)), point(b, ty), point(b - dir * px(8), ty + px(5))
      ], false);
      strip.child(window.paint_path(path.build(), stroke).absolute().inset_0())
        .child(window.paint_path(head.build(), stroke).absolute().inset_0())
        .child(div().absolute().left(a - 3).top(sy - 3).size(6).rounded_full().bg(stroke));
      const labelW = Math.min(self ? lane - px(70) : Math.abs(b - a) - px(44),
        Math.max(px(75), px(23) + step.label.length * small * 0.58));
      const center = self ? a + side * (px(48) + labelW / 2) : (a + b) / 2;
      const left = Math.max(rail, Math.min(width - labelW, center - labelW / 2));
      strip.child(row().absolute().top(mid - px(15)).left(left).w(labelW).h(px(30)).rounded(8)
        .justify_center().bg(active ? blue : white).border_1().border_color(active ? blue : rule)
        .child(line(step.label, small, active ? white : ink, 560).truncate()));
      result.child(click(strip, 'step-' + step.id, act('select-' + step.id))
        .tooltip(names.get(step.from) + ' → ' + names.get(step.to) + ' · ' + step.label));
    }
    return result;
  }

  function list(page, start) {
    return col(5).min_h(rows * px(76)).children(page.map((step, local) => {
      const active = step === item;
      const card = row(10).p(9).rounded(10).border_1().border_color(active ? blue : rule)
        .bg(active ? pale : white).hover(s => s.border_color(blue))
        .child(badge(start + local)).child(col(2).flex_1()
          .child(line(names.get(step.from) + ' → ' + names.get(step.to), small, muted))
          .child(line(step.label, px(17), active ? link : ink, 560)));
      return click(card, 'step-' + step.id, act('select-' + step.id));
    }));
  }

  function controls() {
    const last = index === steps.length - 1;
    const move = (action, label, disabled) => button(action, label, act(action), false, small)
      .opacity(disabled ? 0.35 : 1);
    const play = view.playback ? 'Ⅱ  Пауза' : last ? '↻  Сначала' : '▶  Пуск';
    const player = col(6).justify_center().child(tag('Шаг ' + number(index + 1) + ' / ' + number(steps.length), px(13)));
    if (steps.length > 1) player.child(row(6)
      .child(move('step-prev', '↑', index === 0).tooltip('Предыдущий шаг · ↑'))
      .child(button('play', play, act('play'), true, small).min_w(px(114)).tooltip('Воспроизвести или остановить · P'))
      .child(move('step-next', '↓', last).tooltip('Следующий шаг · ↓')));
    const detail = col(4).flex_1().justify_center()
      .child(line(from + '  →  ' + to, px(17), link, 660))
      .child(line(item.text, px(17), ink));
    const content = width < 590 ? col(10) : row(px(23)).items_stretch();
    return box(pale).p(px(16)).min_h(px(124)).justify_center().child(content.child(player).child(detail));
  }

  // На длинной диаграмме активное сообщение и управление остаются рядом.
  const start = Math.floor(index / count) * count;
  const page = steps.slice(start, start + count);
  const result = col(px(17)).w_full().flex_none().min_h(height).py(px(19)).justify_center().child(heading());
  if (slide.lead) result.child(line(slide.lead, px(17), muted));
  result.child(compact ? list(page, start) : diagram(page, start)).child(controls());
  if (slide.note || slide.details) {
    const more = row(14).flex_wrap();
    if (slide.note) more.child(line(slide.note, small, muted));
    for (const [i,d] of (slide.details ?? []).entries())
      more.child(linkButton('detail-' + i, d.label, () => view.open('detail', d), small));
    result.child(more);
  }
  return result;
}
