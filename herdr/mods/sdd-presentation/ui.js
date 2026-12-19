import { div, PathBuilder } from 'gpui-kit';
import { h_flex, v_flex } from 'gpui-base';

export const ink = '#171922', paper = '#f8f8f5', white = '#ffffff', blue = '#354bea';
export const muted = '#5c626f', rule = '#d8dce2', pale = '#e9edff', link = '#263bc9';
export const sans = 'Ubuntu Sans derivative SDD';
export const number = n => String(n).padStart(2, '0');
export const col = (gap = 0) => v_flex().min_w(0).gap(gap);
export const row = (gap = 0) => h_flex().min_w(0).gap(gap).items_center();
export const line = (s, size, color = ink, weight = 400) => div().min_w(0).text_size(size)
  .line_height(1.4).text_color(color).font_weight(weight).child(s);
export const mono = (s, size, color = link) => line(s, size, color, 600)
  .font_family('Ubuntu Sans Mono derivative SDD').line_height(1.35);
export const click = (view, id, act) => view.id(id).cursor_pointer()
  .on_click((_, cx) => { cx.stop_propagation(); act(cx); cx.notify(); });
export const tag = (s, size, color = link) => mono(s.toUpperCase(), size, color);
export const box = (fill = white) => col().bg(fill).rounded(13).border_1().border_color(fill === white ? rule : fill);
export const button = (id, label, act, primary = false, size = 13) =>
  click(row().flex_none().justify_center().px(12).py(8).rounded(9).border_1()
    .border_color(primary ? blue : rule).bg(primary ? blue : white)
    .hover(s => s.bg(primary ? link : pale))
    .child(line(label, size, primary ? white : ink, 560).line_height(1.2)), id, act);
export const linkButton = (id, label, act, size = 13) =>
  click(line(label + '  ↗', size, link, 560).py(4).hover(s => s.text_color(blue)), id, act);

export function arrow(route, width, height, scale, color, active) {
  const {sx, sy, tx, ty, mx, dx, dy} = route;
  const point = (x, y) => [100 * x / width + '%', 100 * y / height + '%'];
  const path = PathBuilder.stroke((active ? 2.5 : 1.8) * scale).move_to(...point(sx, sy));
  if (route.outside) path.line_to(...point(sx, route.my)).line_to(...point(tx, route.my)).line_to(...point(tx, ty));
  else if (dx && sy !== ty) path.cubic_bezier_to(...point(tx, ty), ...point(mx, sy), ...point(mx, ty));
  else path.line_to(...point(tx, ty));
  const wing = sign => point(tx - (dx * 7 + dy * sign * 5) * scale, ty - (dy * 7 + dx * sign * 5) * scale);
  path.move_to(...wing(-1)).line_to(...point(tx, ty)).line_to(...wing(1));
  return window.paint_path(path.build(), color).absolute().inset_0();
}
