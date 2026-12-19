import { div } from 'gpui-kit';
import { stateSelection, transitionLabel } from './states.js';
import { statesLayout } from './map-layout.js';
import { arrow, blue, box, button, click, col, ink, line, link, linkButton, muted, number,
  pale, row, rule, tag, white } from './ui.js';

export function drawStates(view, width, height, scale) {
  const slide = view.slide();
  const {machine, frames, depth, current, item, events, owner, complete, trail, parents, preview, entries} =
    stateSelection(slide.body, view.state());
  const px = n => Math.round(scale * n), small = Math.max(12, px(14));
  const act = key => () => view.diagramCommand(key);
  const selected = item !== current;
  const child = current && frames[depth + 1]?.current;
  const browsing = preview.length > 0;
  const layout = statesLayout(machine, width, scale);
  const green = '#087353';

  function heading() {
    const title = col(7).child(row(9).child(div().w(27).h(2).bg(blue))
      .child(tag((slide.eyebrow ?? slide.title) + '  /  Уровень ' + (depth + 1), px(12))))
      .child(line(machine.title ?? slide.heading ?? slide.title, px(width < 700 ? 30 : 36), ink, 660).line_height(1.12));
    const tools = row(6).flex_none()
      .child(button('undo', '↶  Шаг назад', act('undo'), false, small).opacity(trail.length ? 1 : 0.45))
      .child(button('reset', '↻  Сначала', act('reset'), false, small));
    return width < 700 ? col(12).child(title).child(tools) : row(12).child(title.flex_1()).child(tools);
  }

  function path() {
    const path = row(8).flex_wrap().child(line('Сейчас', small, muted, 560));
    frames.forEach(({current: s}, i) => {
      if (i) path.child(line('›', px(20), muted));
      const here = !browsing && i === depth;
      path.child(click(row().px(10).py(4).rounded(7).bg(here ? pale : white)
        .hover(el => el.bg('#dce3ff')).child(line(s.label, small, here ? link : ink, 560)),
      'level-' + i, act('level-' + i)));
    });
    if (browsing) path.child(line('Просмотр  ·  ' + parents.map(s => s.label).join('  ›  '),
      small, link, 560).px(10).py(4).rounded(7).bg(pale));
    return path;
  }

  function card(s) {
    const active = s === current, inspect = selected && s === item;
    const final = !machine.transitions.some(t => t.from === s.id);
    const next = events.some(t => t.to === s.id && owner === depth);
    const color = active ? white : next ? link : ink;
    const dot = row().size(px(15)).flex_none().justify_center().rounded_full()
      .border_1().border_color(active ? white : final ? green : muted);
    if (active || final) dot.child(div().size(px(8)).rounded_full().bg(active ? white : green));
    const label = row(7).child(dot).child(line(s.label, px(18), color, 660).truncate());
    const caption = active && child ? child.label + '  ↗' : s.inside ? 'Открыть схему  ↗' :
      final ? 'Конечное' : s.id === machine.initial ? 'Начальное' : active ? 'Текущее' : '';
    const card = col(6).items_center().justify_center().rounded(19).px(px(10))
      .bg(active ? blue : inspect || next ? pale : white).border_1()
      .border_color(active || next || inspect ? blue : rule)
      .hover(el => el.border_color(blue).bg(active ? link : pale)).child(label);
    if (caption) card.child(line(caption, small, active ? pale : s.inside ? link : final ? green : muted).truncate());
    if (layout) {
      const {x,y,w,h} = layout.cards.get(s.id);
      card.absolute().left(x).top(y).w(w).h(h);
    } else card.py(10);
    return click(card, 'state-' + s.id, () => {
      view.diagramCommand('select-' + s.id);
      if (s.inside) view.diagramCommand('inside');
    }).tooltip(s.inside ? 'Открыть схему · ' + s.label : s.label);
  }

  function edgeButton(t) {
    const on = item === t, enabled = events.includes(t);
    const chip = row().rounded(9).bg(on ? blue : enabled ? pale : white)
      .border_1().border_color(on || enabled ? blue : '#cdd1dc')
      .hover(el => el.border_color(blue).bg(on ? link : pale))
      .child(line(layout ? t.label : t.label + ' · ' + transitionLabel(machine, t),
        small, on ? white : enabled ? link : muted, 560));
    if (layout) {
      const {mx,my,labelW} = layout.routes.get(t.id);
      chip.absolute().justify_center().left(mx - labelW / 2).top(my - px(15)).w(labelW).h(px(30));
    } else chip.p(10);
    return click(chip, 'transition-' + t.id, act('select-' + t.id)).tooltip(transitionLabel(machine,t));
  }

  function diagram() {
    if (!layout) return col(7).children(machine.states.map(card)).children(machine.transitions.map(edgeButton));
    const canvas = div().relative().w_full().h(layout.height).flex_none();
    for (const edge of machine.transitions) {
      const on = item === edge || events.includes(edge);
      canvas.child(arrow(layout.routes.get(edge.id), width, layout.height, scale, on ? blue : '#9aa5bc', on));
    }
    return canvas.children(machine.states.map(card)).children(machine.transitions.map(edgeButton));
  }

  function readout() {
    const text = col(7).justify_center();
    const actions = col(7).justify_center();
    const apply = t => button('take-' + t.id, t.label + '   →', act('take-' + t.id), true, small);
    if (selected) {
      const container = item === parents.at(-1);
      text.child(tag(container ? 'Просмотр схемы' : item.from ? 'Переход' : 'Состояние', px(12)))
        .child(line(item.from ? transitionLabel(machine, item) : item.label, px(20), ink, 660));
      if (item.text) text.child(line(item.text, px(16)));
      if (item.exit) {
        const source = machine.states.find(s => s.id === item.from);
        const exit = source.inside.states.find(s => s.id === item.exit);
        text.child(line('Выход из «' + source.label + '» через «' + exit.label + '».', small, muted));
      }
      if (events.includes(item)) actions.child(apply(item));
      if (item.inside && !container) actions.child(button('inside', 'Открыть схему   ↗', act('inside'), true, small));
      if (entries.length) {
        actions.child(line('Войти через переход', small, link, 560));
        for (const t of entries) actions.child(button('enter-' + t.id, t.label + '   →', act('enter-' + t.id), true, small));
      }
      actions.child(button('current', 'К текущему состоянию', act('current'), false, small));
    } else {
      const leaving = owner >= 0 && owner < depth;
      const label = complete ? 'Пример завершён' : leaving ? 'Выход из автомата' : 'Текущее состояние';
      text.child(tag(label, px(12), leaving || complete ? green : link))
        .child(line(current.label, px(21), ink, 660)).child(line(current.text, px(17)));
      if (child) actions.child(button('inside', 'На уровень ниже   ↗', act('inside'), !events.length, small));
      if (leaving) {
        const targets = events.map(t => frames[owner].machine.states.find(s => s.id === t.to).label);
        actions.child(line('Дальше · ' + targets.join(' / '), small, green, 560));
      }
      for (const edge of events) actions.child(apply(edge));
      if (complete) actions.child(button('repeat', 'Пройти заново', act('reset'), true, small));
    }
    const content = width < 620 ? col(14).child(text).child(actions) :
      row(px(24)).items_stretch().child(text.flex_1()).child(actions.w(px(230)));
    return box(pale).p(px(20)).min_h(px(174)).justify_center().child(content);
  }

  const page = col(px(21)).w_full().flex_none().min_h(height).py(px(20)).justify_center().child(heading());
  if (!depth && slide.lead) page.child(line(slide.lead, px(17), muted));
  page.child(path());
  const caption = row(10).flex_wrap()
    .child(line(layout ? 'Выберите состояние или подпись на стрелке для пояснения' :
      'Выберите состояние или переход для пояснения', small, muted));
  if (trail.length) caption.child(div().flex_1()).child(line('Шаг ' + number(trail.length) + ' · ' + trail.at(-1).label, small, link, 560));
  page.child(diagram()).child(col(px(10)).child(caption).child(readout()));
  if (!depth && (slide.note || slide.details)) {
    const more = row(14).flex_wrap();
    if (slide.note) more.child(line(slide.note, small, muted));
    for (const [i,d] of (slide.details ?? []).entries())
      more.child(linkButton('detail-' + i, d.label, () => view.open('detail', d), small));
    page.child(more);
  }
  return page;
}
