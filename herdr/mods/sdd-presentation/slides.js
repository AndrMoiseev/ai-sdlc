import { div, image, PathBuilder } from 'gpui-kit';
import { coverLinkAt, graphColumns, selection } from './presentation.js';
import { drawMap } from './map-slide.js';
import { drawSequence } from './sequence-slide.js';
import { drawStates } from './states-slide.js';
import { drawComparisonMatrix, drawDecisionTable } from './table-slide.js';
import { drawCode } from './code-slide.js';
import { drawEntityDiagram } from './entity-diagram-slide.js';
import { focusOn, revealBar } from './reveal-slide.js';
import { blue, box, button, click, col, ink, line, link, linkButton, muted, mono, number,
  pale, row, rule, tag, white } from './ui.js';

function coverImage(view, {image: file, links}, width) {
  const art = div().relative().flex_none().w(width).h(width * 592 / 670)
    .child(image(view.images.get(file)).size_full());
  if (!links?.some(l => l.area)) return art;
  const hit = e => coverLinkAt(links, e.local_position, e.bounds);
  const hover = (target, cx) => {
    if (view.coverHover === target) return;
    view.coverHover = target;
    cx.notify();
  };
  if (view.coverHover) {
    const points = view.coverHover.area.map(([x, y]) => [x + '%', y + '%']);
    const outline = PathBuilder.stroke(2).add_polygon(points, true).build();
    art.cursor_pointer().child(window.paint_path(outline, link).absolute().inset_0());
  }
  return art.id('cover-image')
    .on_mouse_move((e, cx) => hover(hit(e), cx))
    .on_hover((inside, cx) => {
      if (!inside) { view.coverPress = undefined; hover(undefined, cx); }
    })
    .on_mouse_down('left', e => { view.coverPress = hit(e); })
    .on_mouse_up('left', (e, cx) => {
      const target = hit(e), pressed = view.coverPress;
      view.coverPress = undefined;
      if (!target || target !== pressed) return;
      cx.stop_propagation();
      view.goTo(target.to);
      cx.notify();
    });
}

// Масштабируем шрифты и отступы вместе с размером вкладки.
export function drawSlide(view, width, height, scale) {
  const slide = view.slide();
  if (slide.body.kind === 'sequence') return drawSequence(view, width, height, scale);
  if (slide.body.kind === 'states') return drawStates(view, width, height, scale);
  const selected = selection(slide, view.state());
  const {item, entry, bits, outcome, frame} = selected;
  const body = frame?.body ?? slide.body;
  if (body.kind === 'map') return drawMap(view, width, height, scale, selected);
  const narrow = width < 640;
  const px = n => Math.round(scale * n);
  const gap = px(20), bodySize = px(17), small = px(14);
  const split = (a, b, ratio = 1) => narrow ? col(gap).child(a).child(b) :
    row(gap).items_stretch().child(a.flex_1().flex_grow(ratio)).child(b.flex_1());
  const linkTo = (d, i) => linkButton('detail-' + i, d.label, () => view.open('detail', d), small);
  const caption = s => tag(s, px(12));
  const label = s => line(s, small, muted);
  const text = s => line(s, bodySize);
  const choose = selected => view.choose({id: selected.id});
  const select = (o, el, active, fn = () => choose(o)) => click(focusOn(active ? null : frame, o.id,
    el.bg(active ? blue : frame?.focus?.has(o.id) ? pale : white)
      .border_1().border_color(active ? blue : rule).rounded(11).hover(s => s.border_color(blue))), 'pick-' + o.id, fn);
  const heading = size => {
    const hero = body.kind === 'cover';
    const titleLine = (s, color) => line(s, size, color, 660).line_height(hero ? 0.98 : 1.05);
    const title = col().child(titleLine(slide.heading ?? slide.title, ink));
    if (slide.accent) title.child(titleLine(slide.accent, blue));
    return col(px(hero ? 22 : 14))
      .when(!!slide.eyebrow, el => el.child(row(9).child(div().w(28).h(2).bg(blue)).child(caption(slide.eyebrow))))
      .child(title)
      .when(!!slide.lead, el => el.child(line(slide.lead, px(hero ? 20 : 18), muted)
        .line_height(1.42).max_w(px(hero ? 365 : 830))));
  };
  function details() {
    const links = row(16).flex_wrap();
    if (slide.note) links.child(label(slide.note));
    for (const [i, d] of (slide.details ?? []).entries()) links.child(linkTo(d, i));
    if (item?.detail) links.child(linkTo(item.detail, 'item'));
    if (entry?.detail) links.child(linkTo(entry.detail, 'entry'));
    return links.justify_between();
  }
  function tabs() {
    return row(6).flex_wrap().children(body.options.map(o =>
      select(o, row().px(px(16)).py(px(10)).child(line(o.label, small, item === o ? white : ink, 560)), item === o)));
  }
  function optionList(options, selected, dark = false) {
    return col(7).justify_center().children(options.map(o => {
      const active = o === selected;
      const card = col(3).p(px(12)).child(dark ? mono(o.label, small, white) : line(o.label, bodySize, active ? white : ink, 560));
      if (o.hint) card.child(line(o.hint, small, active ? pale : muted));
      if (!dark) return select(o, card, active);
      return click(card.bg(active ? blue : '#202436').rounded(8).hover(s => s.bg(active ? blue : '#333952')),
        'entry-' + o.id, () => view.choose({id: item.id, entry: o.id}));
    }));
  }
  function readout(card, fill = pale) {
    const area = box(fill).gap(px(12)).p(gap).justify_center();
    if (card.title) area.child(line(card.title, px(23), ink, 660));
    area.child(text(card.text));
    if (card.note) area.child(line(card.note, px(16), muted).pl(12).border_l(2).border_color(blue));
    return area;
  }
  function cover() {
    const titleSize = narrow ? px(50) : Math.min(px(87), Math.round(width / 10));
    const left = heading(titleSize).justify_center().child(details());
    const right = col(8).items_center().justify_center();
    if (body.image) {
      const w = Math.max(60, Math.min(width * (narrow ? 0.8 : 0.48), height * 0.89));
      right.child(coverImage(view, body, w));
    }
    if (body.links) right.child(row(15).flex_wrap().justify_center().children(body.links.map((l, i) =>
      linkButton('cover-' + i, number(i + 1) + ' ' + l.label, () => view.goTo(l.to), small)
        .when(view.coverHover === l, el => el.underline()))));
    return split(left, right);
  }
  function compare() {
    const left = heading(px(43)).justify_center();
    if (body.prompt) left.child(caption(body.prompt).pt(px(10)));
    left.child(tabs()).child(details());
    const receipt = box(pale).p(px(23)).gap(gap).justify_center()
      .child(row(10).justify_between().child(text(item.title ?? body.prompt ?? '')).child(line(item.label, px(26), ink, 660)));
    receipt.child(row(gap).flex_wrap().border_t(1).border_b(1).border_color('#bac5fa').py(gap)
      .children(item.values.map((v, i) => col(6).flex_1().min_w(112).child(tag(v.title, px(12), muted))
        .child(line(v.text, px(32), i ? link : ink, 660))
        .when(!!v.hint, el => el.child(mono(v.hint, small, ink))))));
    return split(left, receipt.child(text(item.text)), 0.89);
  }
  function choice() {
    if (body.layout === 'steps') {
      const steps = row(9).flex_wrap().children(body.options.map(o => {
        const i = slide.body.options.indexOf(o);
        const active = item === o;
        return select(o, col(px(20)).min_w(px(125)).flex_1().p(px(13))
          .child(mono(number(i + 1) + (i + 1 === slide.body.options.length ? '   ✓' : '   →'), small, active ? white : blue))
          .child(line(o.label, bodySize, active ? white : ink, 560)), active);
      }));
      const main = col(8).child(caption(item.title ?? item.label)).child(line(item.text, px(20), ink, 660));
      const tip = col(8).child(caption('На что обратить внимание')).child(text(item.note ?? ''));
      return col(12).child(steps).child(box('#eceeeb').p(gap).child(item.note ? split(main, tip, 1.2) : main));
    }
    if (body.layout === 'impact') {
      const values = box().gap(px(13)).p(gap).justify_center();
      if (body.prompt) values.child(caption(body.prompt));
      values.child(tabs());
      if (item.title) values.child(caption(item.title));
      for (const v of item.values) values.child(row(10).justify_between().border_b(1).border_color(rule).pb(8)
        .child(text(v.title)).child(line(v.text, px(21), blue, 660)));
      values.child(label(item.text));
      return split(values, col(px(13)).justify_center().children(item.rows.map((r, i) =>
        row(10).items_start().child(tag(number(i + 1), small).pt(3))
          .child(col(3).flex_1().child(line(r.title, bodySize, ink, 560)).child(line(r.text, px(16), muted))))), 0.86);
    }
    if (body.layout === 'folders') {
      const tree = box('#202436').gap(8).p(12).child(mono(item.title ?? item.label, small, '#bcc5e9'))
        .child(optionList(item.entries, entry, true));
      return col(12).child(tabs()).child(split(tree, readout(entry, white), 0.7));
    }
    return split(optionList(body.options, item), readout(item), 0.75);
  }
  function graph() {
    const nodes = body.nodes, columns = graphColumns(slide.body.nodes);
    const gapX = px(40), gapY = px(9), nodeH = px(64);
    const nodeW = (width - gapX * (columns.length - 1)) / columns.length;
    const depth = Math.max(...columns.map(c => c.length));
    const graphH = depth * (nodeH + gapY) - gapY;
    const stacked = nodeW < px(142);
    const positions = new Map();
    columns.forEach((column, i) => column.forEach((n, j) => positions.set(n.id, {
      x: i * (nodeW + gapX), y: ((depth - column.length) / 2 + j) * (nodeH + gapY)
    })));
    const diagram = stacked ? row(7).flex_wrap() : div().relative().w_full().h(graphH + px(14)).flex_none();
    const requires = item.dependsOn ?? [];
    const adjacent = n => requires.includes(n.id) || (n.dependsOn ?? []).includes(item.id);
    const highlight = n => body.flow ? adjacent(n) : requires.includes(n.id);
    function segment(x1, y1, x2, y2, color) {
      diagram.child(div().absolute().left(Math.min(x1, x2)).top(Math.min(y1, y2))
        .w(Math.abs(x2 - x1) + 2).h(Math.abs(y2 - y1) + 2).bg(color));
    }
    if (!stacked) {
      const edges = nodes.flatMap(n => (n.dependsOn ?? []).map(dep => ({
        dep, n, active: n === item || (dep === item.id && (body.flow || !requires.length))
      })));
      for (const {n, dep, active} of edges.sort((a, b) => Number(a.active) - Number(b.active))) {
        const from = positions.get(dep), to = positions.get(n.id);
        const color = active ? blue : body.flow ? '#b4bcd8' : '#e0e3eb';
        const x = from.x + nodeW, y = from.y + nodeH / 2, u = to.x - 9, v = to.y + nodeH / 2;
        const bend = x + gapX / 2;
        segment(x, y, bend, y, color);
        if (u - x > gapX) {
          segment(bend, y, bend, graphH + 6, color);
          segment(bend, graphH + 6, u - 9, graphH + 6, color);
          segment(u - 9, graphH + 6, u - 9, v, color);
          segment(u - 9, v, u, v, color);
        } else {
          segment(bend, y, bend, v, color);
          segment(bend, v, u, v, color);
        }
        diagram.child(line('›', 21, color, 560).absolute().top(v - 14).left(u - 1));
        if (body.flow) diagram.child(line('‹', 21, color, 560).absolute().top(y - 14).left(x + 1));
      }
    }
    for (const n of nodes) {
      const on = n === item, dep = highlight(n) || frame?.focus?.has(n.id);
      const {x, y} = positions.get(n.id);
      const card = col(3).px(px(11)).justify_center().rounded(10).border_1().border_color(on || dep ? blue : rule)
        .bg(on ? blue : dep ? pale : white).hover(s => s.border_color(blue))
        .child(line(n.label, px(15), on ? white : dep ? link : ink, 560));
      if (n.hint) card.child((body.flow ? line : mono)(n.hint, px(12), on ? pale : muted));
      if (stacked) card.flex_1().min_w(Math.min(width, px(145))).py(9);
      else card.absolute().left(x).top(y).w(nodeW).h(nodeH);
      diagram.child(click(focusOn(on ? null : frame, n.id, card), 'node-' + n.id, () => choose(n)));
    }
    const detail = col(5).child(text(item.text));
    if (!body.flow) detail.child(label(requires.length
      ? 'Сначала выполните ' + requires.map(id => '«' + nodes.find(n => n.id === id).label + '»').join(', ') + '.'
      : 'Можно начинать без других задач.'));
    const title = col(5).justify_center().child(item.title ? caption(item.label) : mono(item.hint ?? item.id, px(12)))
      .child(line(item.title ?? item.label, px(21), ink, 660));
    return col(8).child(diagram).child(box(pale).p(px(16)).child(split(title, detail, 0.55)));
  }
  function switches() {
    const controls = col().justify_center().children(body.controls.map((c, i) => {
      const on = bits[i] === '1';
      const track = row().w(42).h(23).p(3).flex_none().rounded_full().bg(on ? blue : '#c6ccda')
        .when(on, el => el.justify_end()).child(div().size(17).bg(white).rounded_full());
      return click(row(12).py(px(15)).px(9).rounded(10).hover(e => e.bg(pale))
        .child(col(4).flex_1().child(line(c.label, bodySize, ink, 560)).when(!!c.hint, el => el.child(label(c.hint))))
        .child(track), 'switch-' + i, () => view.choose({bits: bits.slice(0, i) + (on ? '0' : '1') + bits.slice(i + 1)}));
    }));
    return split(box().p(12).justify_center().child(controls), readout(outcome, outcome.positive ? '#e2f5e2' : '#faecdc'));
  }
  function summary() {
    const left = heading(px(47)).justify_center().child(row().child(button('summary-ask', 'Вопросы и замечания', cx => view.ask(cx), true, small)));
    const entries = col(px(15)).children(body.rows.map((r, i) =>
      focusOn(frame, r.id, col(5)).border_t(1).border_color(rule).pt(px(12))
        .child(line(r.title, px(20), frame?.focus?.has(r.id) ? link : ink, 660))
        .child(line(r.text, px(16), muted))
        .when(!!r.detail, el => el.child(linkTo(r.detail, 'summary-' + i)))
        .when(!!r.showSources, el => el.child(linkButton('summary-all-' + i, r.showSources, () => view.open('all'), small)))));
    if (slide.note || slide.details) left.child(details());
    return split(left, entries, 0.86);
  }
  const custom = {decisionTable:drawDecisionTable, comparisonMatrix:drawComparisonMatrix,
    code:drawCode, diff:drawCode, entityDiagram:drawEntityDiagram}[body.kind];
  const page = col(custom || frame ? px(15) : gap).w_full().flex_none().min_h(height).py(px(20)).justify_center();
  if (body.kind === 'cover') return page.child(cover());
  const splitHeading = body.kind === 'summary' || body.layout === 'compare';
  if (!splitHeading) page.child(heading(px(narrow ? 32 : custom || frame ? 36 : 43)));
  if (frame) page.child(revealBar(view, frame, width, scale));
  if (splitHeading) return page.child(body.kind === 'summary' ? summary() : compare());
  page.child(custom ? custom(view, body, selected, width, scale) : {choice, graph, switches}[body.kind]());
  if (slide.note || slide.details || item?.detail || entry?.detail) page.child(details());
  return page;
}
