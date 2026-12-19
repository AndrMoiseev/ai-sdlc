import { div } from 'gpui-kit';
import { change, mapDescriptions, mapLabel, modes, visible } from './map.js';
import { focusOn, revealBar } from './reveal-slide.js';
import { mapLayout } from './map-layout.js';
import { arrow, blue, box, click, col, ink, line, link, linkButton, muted, pale, row, rule, tag, white } from './ui.js';

const marks = {
  added:   {sign: '+', label: 'Добавлено', color: '#097052', fill: '#d8f4e6'},
  changed: {sign: 'Δ', label: 'Изменено', color: link, fill: '#e0e6ff'},
  removed: {sign: '−', label: 'Удалено', color: '#b12e38', fill: '#ffe2e2'},
  same:    {sign: '=', label: 'Без изменений', color: muted, fill: '#eaecef'}
};

export function drawMap(view, width, height, scale, selected) {
  const slide = view.slide();
  const {map, parents, mode, components, links, item} = selected;
  const frame = parents.length ? undefined : selected.frame;
  const layout = mapLayout(map, width, scale);
  const px = n => Math.round(scale * n), small = Math.max(12, px(14));
  const changes = mode === 'changes';
  const related = edge => edge === item || edge.from === item?.id || edge.to === item?.id;
  const neighbors = new Set(links.filter(related).flatMap(e => [e.from, e.to]));
  const select = part => {
    view.diagramCommand('select-' + part.id);
    if (part.inside) view.diagramCommand('inside');
  };
  const mark = (part, active = false) => {
    const m = marks[change(part)];
    return row().flex_none().justify_center().size(px(23)).rounded(6).bg(active ? white : m.fill)
      .child(line(m.sign, px(17), m.color, 660).line_height(1.1));
  };

  function heading() {
    const breadcrumb = parents.length ? [slide.title, ...parents.map(c => c.label)].join('  /  ') : slide.eyebrow;
    const title = col(7).flex_1()
      .when(!!breadcrumb, el => el.child(row(9).child(div().w(27).h(2).bg(blue)).child(tag(breadcrumb, px(12)))))
      .child(line(map.title ?? slide.heading ?? slide.title, px(width < 670 ? 30 : 38), ink, 660).line_height(1.12));
    const tabs = row(2).flex_none().rounded(10).p(3).bg('#e9eae8');
    for (const [key, label] of Object.entries(modes)) {
      if (!parents.every(p => visible(p, key))) continue;
      const active = key === mode;
      tabs.child(click(row().px(px(13)).py(px(8)).rounded(8).bg(active ? blue : '#e9eae8')
        .hover(s => s.bg(active ? link : white)).child(line(label, small, active ? white : ink, 560)),
      'mode-' + key, () => view.diagramCommand('mode-' + key)));
    }
    return (width < 680 ? col(12).items_start() : row(15)).child(title).child(tabs);
  }

  function component(c) {
    const on = c === item, adjacent = neighbors.has(c.id);
    const card = row(px(11)).px(px(13)).rounded(12).border_1().border_color(on || adjacent ? blue : rule)
      .bg(on ? blue : white).hover(s => s.border_color(blue).bg(on ? link : pale));
    if (changes) card.child(mark(c, on));
    const name = col(2).flex_1().child(line(c.label, px(18), on ? white : ink, 660).truncate());
    if (c.hint) name.child(line(c.hint, small, on ? pale : muted).truncate());
    card.child(name);
    if (c.inside) card.child(line('↗', px(20), on ? white : link, 560));
    if (layout) {
      const {x,y,w,h} = layout.cards.get(c.id);
      card.absolute().left(x).top(y).w(w).h(h);
    } else card.py(11);
    return click(focusOn(on ? null : frame, c.id, card), 'component-' + c.id, () => select(c)).tooltip(c.label + (c.inside ? ' · Открыть схему' : ''));
  }

  function connection(edge) {
    const on = edge === item, active = related(edge);
    const color = changes && change(edge) !== 'same' ? marks[change(edge)].color : muted;
    const label = layout ? edge.label : mapLabel({...selected, item: edge});
    const chip = row(6).rounded(9).border_1().border_color(active ? blue : '#cdd1dc')
      .bg(on ? blue : active ? pale : white).hover(s => s.bg(on ? link : pale).border_color(blue))
      .child(line(label, small, on ? white : active ? link : color, 560));
    if (layout) {
      const {mx, my, labelW} = layout.routes.get(edge.id);
      chip.absolute().justify_center().left(mx - labelW / 2).top(my - px(15)).w(labelW).h(px(30));
    } else chip.p(10);
    return click(focusOn(on ? null : frame, edge.id, chip), 'connection-' + edge.id, () => select(edge)).tooltip(mapLabel({...selected, item: edge}));
  }

  function diagram() {
    if (!layout) {
      const stack = col(9);
      const add = (part, element) => {
        stack.child(element);
        if (part === item) stack.child(readout());
      };
      for (const g of map.groups) {
        const rows = g.components.filter(c => visible(c, mode));
        if (rows.length) stack.child(tag(g.label, small, muted).pt(6));
        for (const c of rows) add(c, component(c));
      }
      if (links.length) stack.child(tag('Связи', small, muted).pt(6));
      for (const edge of links) add(edge, connection(edge));
      return stack;
    }
    const labels = row().justify_between().children(map.groups.map(g =>
      tag(g.label, Math.max(11, px(12)), muted).w(layout.w)));
    const canvas = div().relative().flex_none().w_full().h(layout.height);
    for (const edge of links) {
      const color = related(edge) ? blue : changes && change(edge) === 'added' ? '#47a789' : '#a2aabb';
      canvas.child(arrow(layout.routes.get(edge.id), width, layout.height, scale, color, related(edge)));
    }
    return col(px(11)).child(labels).child(canvas.children(components.map(component)).children(links.map(connection)));
  }

  function legend() {
    const legend = row(px(16)).flex_wrap().min_h(px(24));
    if (changes) {
      const kinds = new Set([...components, ...links].map(change));
      for (const [key, m] of Object.entries(marks)) {
        if (kinds.has(key)) legend.child(row(6)
          .child(line(m.sign, px(16), m.color, 660)).child(line(m.label, small, muted)));
      }
    }
    if (layout) legend.child(div().flex_1());
    const prompt = !links.length ? 'Выберите компонент' :
      layout ? 'Выберите компонент или подпись на стрелке' : 'Выберите компонент или связь';
    return legend.child(line(prompt, small, muted));
  }

  function readout() {
    const type = item.from ? 'Связь' : 'Компонент';
    const title = col(4).justify_center()
      .child(row(6).when(changes && !!item.from, el => el.child(mark(item))).child(tag(type, px(12))))
      .child(line(item.label, px(20), ink, 660));
    if (item.from) title.child(line(mapLabel(selected, false), small, muted));
    if (item.inside) title.child(linkButton('inside', 'Открыть схему', () => view.diagramCommand('inside'), small));
    const text = col(px(7)).justify_center();
    for (const [label, value] of mapDescriptions(item, mode)) {
      const description = line(value, px(17), ink);
      text.child(label && width >= 630 ? row(7).items_start()
        .child(line(label, px(16), link, 560).w(px(64)).flex_none()).child(description.flex_1()) :
        label ? col(2).child(line(label, small, link, 560)).child(description) : description);
    }
    const details = width < 630 ? col(12).child(title).child(text) :
      row(px(18)).items_stretch().child(title.w(width * 0.26)).child(text.flex_1());
    return box(pale).p(px(17)).min_h(layout ? px(139) : 0).justify_center().child(details);
  }

  const result = col(px(20)).min_h(height).py(px(22)).w_full().flex_none().justify_center();
  result.child(heading());
  if (slide.lead && !parents.length) result.child(line(slide.lead, px(17), muted));
  if (frame) result.child(revealBar(view, frame, width, scale));
  if (!item) return result.child(box(pale).p(18).child(line('В этом режиме нет компонентов.', small, muted)));
  if (layout) result.child(diagram()).child(col(px(12)).child(legend()).child(readout()));
  else result.child(legend()).child(diagram());
  if (!parents.length && (slide.note || slide.details)) {
    const more = row(12).flex_wrap();
    if (slide.note) more.child(line(slide.note, small, muted));
    for (const [i,d] of (slide.details ?? []).entries())
      more.child(linkButton('detail-' + i, d.label, () => view.open('detail', d), small));
    result.child(more);
  }
  return result;
}
