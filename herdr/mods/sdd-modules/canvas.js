import {div, PathBuilder, svg} from 'gpui-kit';
import {h_flex, v_flex} from 'gpui-base';
import {MOD_NAME} from './diagram.js';
import {layout, linkAt} from './layout.js';

export const row = (gap = 0) => h_flex().min_w(0).items_center().gap(gap);
export const col = (gap = 0) => v_flex().min_w(0).gap(gap);
export const text = (value, size, color, weight = 400) => div().min_w(0)
  .text_size(size).line_height(1.35).font_weight(weight).text_color(color).child(value);
export const click = (el, id, action) => el.id(id).cursor_pointer().role('button')
  .on_click((event, cx) => { cx.stop_propagation(); action(cx, event); cx.notify(); });
export const button = (t, id, label, act) => click(row().flex_none().px(10).h(32).rounded(7)
  .bg(t.raised).hover(el => el.bg(t.hover)).child(text(label, 14, t.foreground, 550)), id, act);
export const packageIcon = (size, ink) => svg('mods/' + MOD_NAME + '/package.svg').size(size).flex_none().text_color(ink);

export function color(t, node) {
  const [r,g,b] = t.surface.slice(1, 7).match(/../g).map(hex => parseInt(hex, 16));
  const dark = r * 0.3 + g * 0.6 + b * 0.1 < 136;
  const palette = dark
    ? {regular: '#84b5ff', shared: '#60d7bc', service: '#ce9cff'}
    : {regular: '#245ab1', shared: '#047460', service: '#8040b0'};
  return palette[node.kind];
}

function region(t, parent, {outside, count, x, y, w, h}, graph, scale) {
  const px = value => value * scale;
  const title = outside
    ? (parent ? 'За пределами уровня' : 'Внешние модули')
    : (parent ? 'Подмодули' : 'Модули приложения');
  const ink = outside ? t.muted : t.foreground;
  return col().absolute().left(px(x)).top(px(y)).w(px(w)).h(px(h)).rounded(px(17))
    .border_1().border_color(outside ? t.border : t.accent.slice(0, 7) + '66')
    .bg(outside ? t.chrome : t.surface)
    .child(row(px(6)).h(px(graph.header)).px(px(graph.pad)).justify_between()
      .child(text(title, px(14), ink, 600).truncate())
      .child(text(String(count), px(13), ink, 600).flex_none()));
}

function card(view, t, box, scale, adjacent) {
  const {node, outside, x, y, w, h} = box, {diagram} = view;
  const selected = diagram.selected === node;
  const ink = color(t, node), px = value => value * scale;
  const name = outside ? node.fullName : node.name;
  const caption = name.length > 21 && name.includes('.') ? '…' + name.slice(name.lastIndexOf('.')) : name;
  const body = col(px(3)).justify_center().flex_1()
    .child(text(caption, px(caption.length > 16 ? 15 : 18), t.foreground, 650).truncate());
  if (node.flavor) body.child(text(node.flavor, px(14), ink, 500).truncate());
  if (box.purpose.length) {
    const description = col().flex_none().mt(px(2));
    for (const line of box.purpose) {
      description.child(text(line, px(13), t.muted).line_height(1.25).truncate());
    }
    body.child(description);
  }
  const tile = col().absolute().left(px(x)).top(px(y)).w(px(w)).h(px(h))
    .rounded(px(node.external ? 6 : 11)).bg(t.surface).border(selected ? 2.5 : 1)
    .border_color(selected || adjacent ? ink : ink + '70')
    .hover(el => el.border_color(ink).bg(t.raised)).overflow_hidden()
    .child(div().absolute().inset_0().bg(ink + (selected ? '1f' : '09')));
  const header = row(px(6)).justify_between();
  const kind = text(node.kind, px(13), ink, 650).rounded(px(5)).px(px(7)).py(px(2));
  if (node.external) {
    header.h(px(35)).flex_none().px(px(10)).bg(ink)
      .child(kind.bg(t.surface))
      .child(row(px(5)).child(packageIcon(px(17), t.surface))
        .child(text('Библиотека', px(13), t.surface, 600)));
    tile.child(header).child(body.px(px(14)).pb(px(3)));
  } else {
    header.child(kind.bg(ink + '19'));
    if (!outside && node.children.length) {
      const open = row(px(6)).px(px(7)).py(px(3)).rounded(px(6))
        .bg(ink + '18').hover(el => el.bg(ink + '36'))
        .child(text('Внутри ' + node.children.length + '  ›', px(13), ink, 650));
      header.child(click(open, 'inside-' + node.id, () => view.inside(node))
        .accessibility_label('Открыть ' + node.fullName).tooltip('Перейти к подмодулям'));
    }
    tile.child(div().absolute().left(0).top(0).bottom(0).w(px(4)).bg(ink))
      .child(col(px(4)).flex_1().pl(px(16)).pr(px(12)).py(px(9)).child(header).child(body));
  }
  return click(tile, 'card-' + node.id, (_, event) => {
    if (view.canvas.moved) return;
    if (event.click_count === 2 && node.children.length && !outside) view.inside(node);
    else view.select(node);
  }).accessibility_label([node.fullName, node.external && 'Библиотека', node.kind, node.flavor, node.purpose]
    .filter(Boolean).join(' · '))
    .tooltip([node.fullName, node.purpose, !node.external && node.package].filter(Boolean).join('\n'));
}

function arrow({bends, link}, graph, scale, ink, active) {
  const at = (x,y) => [100 * x / graph.width + '%', 100 * y / graph.height + '%'];
  const stroke = PathBuilder.stroke((active ? 2.8 : 1.8) * scale);
  if (link.type === 'nested') stroke.dash_array([3 * scale, 5 * scale]);
  if (link.type === 'inherited') stroke.dash_array([10 * scale, 5 * scale]);
  stroke.move_to(...at(bends[0].x, bends[0].y));
  for (const bend of bends) {
    const {mid, y, tx, ty, end} = bend;
    stroke.cubic_bezier_to(...at(tx, ty), ...at(mid, y), ...at(mid, ty));
    if (bend !== bends.at(-1)) stroke.line_to(...at(end, ty));
  }
  const {end: tip, ty: endY} = bends.at(-1);
  const head = PathBuilder.fill().move_to(...at(tip, endY))
    .line_to(...at(tip - 10, endY - 5)).line_to(...at(tip - 10, endY + 5)).close();
  return div().absolute().inset_0()
    .child(window.paint_path(stroke.build(), ink).absolute().inset_0())
    .child(window.paint_path(head.build(), ink).absolute().inset_0());
}

const clamp = (n, min, max) => Math.max(min, Math.min(n, max));

export class Canvas {
  constructor() {
    this.size = {width: 950, height: 550};
    this.reset();
  }

  reset() {
    this.center = null;
    this.hovered = this.pressed = undefined;
    this.zoom = null;
    this.x = this.y = 0;
  }

  zoomBy(factor) {
    this.hovered = undefined;
    this.zoom = clamp(this.scale * factor, 0.05, 2);
    this.x *= this.zoom / this.scale;
    this.y *= this.zoom / this.scale;
  }

  render(view, t, zoom) {
    const {diagram} = view;
    const width = this.size.width / zoom, height = this.size.height / zoom;
    if (this.cards !== diagram.cards || this.width !== width) {
      this.hovered = this.pressed = undefined;
      this.graph = layout(diagram, width);
      this.cards = diagram.cards;
      this.width = width;
    }
    const graph = this.graph;
    const fit = Math.min(width / graph.width, height / graph.height);
    if (this.center && (this.zoom ?? fit) < 0.65) this.zoom = 0.9;
    const scale = this.scale = this.zoom ?? clamp(fit, 0.05, 1.1);
    const dx = (width - graph.width * scale) / 2, dy = (height - graph.height * scale) / 2;
    if (this.center) {
      const box = graph.boxes.get(this.center);
      if (box) {
        this.x = (graph.width / 2 - box.x - box.w / 2) * scale;
        this.y = (graph.height / 2 - box.y - box.h / 2) * scale;
      }
      this.center = null;
    }
    this.x = clamp(this.x, Math.min(0,dx), Math.max(0,-dx));
    this.y = clamp(this.y, Math.min(0,dy), Math.max(0,-dy));
    const left = dx + this.x, top = dy + this.y;
    const scene = div().absolute().left(left).top(top)
      .w(graph.width * scale).h(graph.height * scale);
    for (const area of graph.regions) scene.child(region(t, diagram.parent, area, graph, scale));
    const adjacent = new Set();
    const focused = this.hovered ?? diagram.selectedLink;
    for (const route of graph.routes) {
      const {from, to} = route.link;
      const active = focused ? focused === route.link : diagram.selected === from || diagram.selected === to;
      if (active) { adjacent.add(from); adjacent.add(to); }
      const ink = active ? color(t, focused?.to ?? diagram.selected) : diagram.selected ? t.border : t.muted;
      scene.child(arrow(route, graph, scale, ink, active));
    }
    for (const box of graph.boxes.values()) scene.child(card(view, t, box, scale, adjacent.has(box.node)));
    const hit = ({local_position: point}) => point && linkAt(graph,
      (point.x / zoom - left) / scale, (point.y / zoom - top) / scale, Math.max(5, 8 / scale));
    const hover = (link, cx) => {
      if (this.hovered === link) return;
      this.hovered = link;
      cx.notify();
    };
    const frame = div().id('canvas').relative().flex_1().min_h(0).min_w(0).overflow_hidden().bg(t.canvas)
      .on_size_change((size, cx) => {
        this.size = size;
        this.hovered = undefined;
        this.center = diagram.selected;
        cx.notify();
      })
      .on_mouse_move((event, cx) => { if (!this.drag) hover(hit(event), cx); })
      .on_hover((inside, cx) => { if (!inside) hover(undefined, cx); })
      .on_mouse_down('left', (event) => {
        view.focus.focus();
        this.pressed = hit(event);
        this.drag = {start: event.position, x: this.x, y: this.y};
        this.moved = false;
      })
      .on_window_mouse_move(({position}, cx) => {
        if (!this.drag) return;
        const x = position.x - this.drag.start.x, y = position.y - this.drag.start.y;
        if (!this.moved && Math.abs(x) + Math.abs(y) < 5) return;
        this.moved = true;
        this.hovered = this.pressed = undefined;
        this.x = this.drag.x + x / zoom;
        this.y = this.drag.y + y / zoom;
        cx.notify();
      })
      .on_window_mouse_up('left', () => { this.drag = null; })
      .on_click((_, cx) => {
        if (this.moved) return;
        view.select(this.pressed);
        this.hovered = this.pressed = undefined;
        cx.notify();
      })
      .on_scroll_wheel((event, cx) => {
        this.hovered = undefined;
        if (event.modifiers.control || event.modifiers.platform) this.zoomBy(Math.exp(event.delta.y / 360));
        else { this.x += event.delta.x / zoom; this.y += event.delta.y / zoom; }
        cx.stop_propagation();
        cx.notify();
      })
      .on_pinch((event, cx) => { this.zoomBy(1 + event.delta); cx.notify(); });
    if (this.hovered) frame.cursor_pointer();
    else if (dx < 0 || dy < 0) frame.cursor_grab();
    return frame.child(scene);
  }
}
