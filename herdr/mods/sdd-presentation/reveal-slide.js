import { blue, button, col, ink, line, mono, muted, number, row } from './ui.js';

// На последнем шаге можно снять выделение и изучить весь слайд.
export function revealBar(view, frame, width, scale) {
  const steps = view.slide().reveal, {index, step} = frame;
  const px = n => Math.round(n * scale), small = Math.max(12, px(14));
  const act = key => cx => view.command(key, cx);
  const tools = row(7).flex_wrap()
    .child(button('reveal-prev', '↑', act('step-prev'), false, small).opacity(index ? 1 : 0.4).tooltip('Предыдущий шаг'))
    .child(mono(step ? number(index + 1) + ' / ' + number(steps.length) : 'Все шаги', small, muted));
  if (index < steps.length - 1)
    tools.child(button('reveal-next', 'Шаг ↓', act('step-next'), true, small).tooltip('Следующий шаг · Пробел'));
  tools.child(step ? button('show-all', 'Показать всё', act('show-all'), index === steps.length - 1, small)
    : button('reveal-first', 'Сначала', act('step-first'), false, small));
  if (!step) return tools;
  const note = col(3).pl(px(12)).border_l(3).border_color(blue)
    .child(line(step.label, px(17), ink, 660));
  if (step.text) note.child(line(step.text, small, muted));
  return width < px(650) ? col(9).child(tools).child(note) : row(px(18)).child(tools).child(note.flex_1());
}

export function focusOn(frame, id, element) {
  if (frame?.focus && !frame.focus.has(id)) element.opacity(0.48);
  return element;
}
