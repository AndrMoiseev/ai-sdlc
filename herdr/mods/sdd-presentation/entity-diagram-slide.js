import { div } from 'gpui-kit';
import { relationLabel } from './entity-diagram.js';
import { relationLayout } from './map-layout.js';
import { focusOn } from './reveal-slide.js';
import { arrow, blue, box, click, col, ink, line, link, mono, muted, pale, row, rule, tag, white } from './ui.js';

export function drawEntityDiagram(view, body, selected, width, scale) {
  const {entities, links} = body;
  const {item, entry, neighbors, related, frame} = selected;
  const px = n => Math.round(n * scale), small = Math.max(12, px(14));
  const act = key => cx => view.command(key, cx);
  const counts = (edge, reverse) => reverse ? edge.toCount + ' ← ' + edge.fromCount :
    edge.fromCount + ' → ' + edge.toCount;
  // Оставляем место для двух кратностей. Для плотных схем и узкой
  // вкладки используем список с полными именами обоих концов.
  const layout = relationLayout(entities, links.map(l => ({...l, label:counts(l)})), width, scale);
  function card(entity) {
    const on = item === entity, adjacent = neighbors.has(entity.id);
    const head = row(4).px(px(11)).py(px(6)).rounded(8).bg(on ? blue : adjacent ? pale : '#f1f2f5')
      .child(line(entity.label, px(17), on ? white : adjacent ? link : ink, 660).truncate().flex_1())
      .child(mono(String(entity.attributes.length), small, on ? white : muted));
    const panel = box().rounded(10).border_color(on || adjacent ? blue : rule)
      .hover(s => s.border_color(blue)).child(head);
    for (const field of entity.attributes.slice(0,2)) {
      panel.child(row(5).px(px(11)).pt(px(4))
        .child(mono(field.label, small, ink).truncate().flex_1()).child(mono(field.type, small, muted).truncate()));
    }
    if (layout) {
      const {x,y,w,h} = layout.cards.get(entity.id);
      panel.absolute().left(x).top(y).w(w).h(h);
    } else panel.pb(8);
    if (!on) focusOn(frame, entity.id, panel);
    return click(panel, 'entity-' + entity.id, act('select-' + entity.id)).tooltip(entity.label + ' · Все атрибуты');
  }
  function connection(edge) {
    const on = item === edge, active = related.includes(edge);
    const route = layout?.routes.get(edge.id);
    const chip = col(1).items_center().justify_center().rounded(9).border_1()
      .border_color(active ? blue : rule).bg(on ? blue : white).hover(s => s.border_color(blue));
    if (route) {
      const {mx, my, labelW, dx} = route;
      chip.absolute().left(mx-labelW/2).top(my-px(15)).h(px(30)).w(labelW)
        .child(mono(counts(edge, dx < 0), small, on ? white : active ? link : ink));
    } else chip.p(9).child(line(edge.label, px(16), on ? white : ink, 560))
      .child(line(relationLabel(entities, edge), small, on ? pale : muted));
    if (!on) focusOn(frame, edge.id, chip);
    return click(chip, 'relation-' + edge.id, act('select-' + edge.id)).tooltip(edge.label + ' · ' + relationLabel(entities, edge));
  }
  function diagram() {
    if (!layout) return col(7).children(entities.map(card)).children(links.map(connection));
    const canvas = div().relative().w_full().h(layout.height).flex_none();
    for (const edge of links) {
      const active = related.includes(edge);
      canvas.child(arrow(layout.routes.get(edge.id), width, layout.height, scale, active ? blue : '#a4adbf', active));
    }
    return canvas.children(entities.map(card)).children(links.map(connection));
  }
  function attributes() {
    const list = col(3);
    for (const field of item.attributes) {
      const on = entry === field;
      const strip = row(8).flex_wrap().px(px(10)).py(px(6)).rounded(7).bg(on ? blue : white)
        .hover(s => s.bg(on ? link : '#f2f4ff')).child(mono(field.label, small, on ? white : ink))
        .child(mono(field.type, small, on ? pale : muted));
      if (field.constraint) strip.child(line(field.constraint, small, on ? white : link, 560));
      list.child(click(strip, 'attribute-' + field.id, act('attribute-' + field.id)));
    }
    return list;
  }
  const details = col(5).child(tag(item.from ? item.label : item.label + ' · ' + item.attributes.length, small));
  if (item.from) details.child(line(relationLabel(entities, item), px(19), ink, 660));
  if (entry) details.child(mono(entry.label + ' · ' + entry.type, px(17), ink));
  details.child(line(entry?.text ?? item.text, px(16)));
  if (!item.from && related.length) {
    const links = row(10).flex_wrap();
    related.forEach(l => links.child(click(line(l.label + '  ↗', small, link, 560).py(4),
      'inspect-' + l.id, act('select-' + l.id))));
    details.child(links);
  }
  const info = item.from ? details : width < px(590) ? col(10).child(details).child(attributes()) :
    row(px(20)).items_start().child(details.flex_1()).child(attributes().flex_1());
  return col(px(16)).child(diagram()).child(box(pale).p(px(16)).child(info));
}
