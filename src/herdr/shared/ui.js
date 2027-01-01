import {div} from 'gpui-kit';
import {h_flex, v_flex} from 'gpui-base';

export const col = (gap = 0) => v_flex().min_w(0).gap(gap);
export const row = (gap = 0) => h_flex().min_w(0).items_center().gap(gap);
export const text = (value, size, color, weight = 400) => div().min_w(0).text_size(size)
  .line_height(1.42).font_weight(weight).text_color(color).child(value);
export const click = (el, id, act) => el.id(id).cursor_pointer().on_click((_, cx) => {
  cx.stop_propagation();
  act(cx);
  cx.notify();
});
export function button(t, id, label, act, primary = false) {
  const el = row().flex_none().px(12).py(7).rounded(7).bg(primary ? t.solid : t.raised)
    .border_1().border_color(primary ? t.solid : t.border)
    .child(text(label, 13, primary ? t.solid_foreground : t.foreground, 550));
  return act ? click(el.hover(e => e.opacity(0.8)), id, act) : el.opacity(0.45);
}

export const tint = t => t.accent.slice(0, 7) + '18';
