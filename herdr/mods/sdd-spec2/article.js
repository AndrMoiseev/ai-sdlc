import {div} from 'gpui-kit';
import {h_flex, v_flex, TextView} from 'gpui-base';
import {actors, eventTypes, stages} from './spec.js';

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

const block = (t, label) => col(8).flex_none().pt(15).border_t(1).border_color(t.border)
  .child(text(label, 13, t.muted, 600));
export const tint = t => t.accent.slice(0, 7) + '18';

function eventCard(view, event, active, t, links) {
  const {id, actor, type, question_id, supersedes} = event;
  const newer = view.spec.revisions.get(id);
  const header = row(8).flex_wrap()
    .child(text(id, 14, active ? t.accent : t.foreground, 650))
    .child(text(eventTypes[type], 13, t.foreground, 550))
    .child(text([actors[actor], question_id].filter(Boolean).join(' · '), 13, t.muted));
  if (newer) header.child(text('Утратило силу', 13, t.blocked, 550));
  if (active) header.child(text('• Выбрано', 13, t.accent, 550));
  const card = col(10).flex_none().p(16).rounded(9).border_l(4)
    .border_color(active ? t.accent : t.border).bg(active ? tint(t) : t.raised).child(header);
  if (event.decision) card.child(text(event.decision, 17, t.foreground, 600));
  if (event.context) card.child(text(event.context, 15, t.foreground));
  if (event.answer) card.child(col(5).p(12).rounded(7).bg(t.surface)
    .child(text('Ответ пользователя', 12, t.muted, 550))
    .child(text(event.answer, 15, t.foreground)));
  for (const [caption, value] of [['Обоснование', event.reason], ['Область действия', event.scope],
    ['Переданные вопросы', event.delegates?.join(', ')]]) {
    if (value) card.child(col(3).child(text(caption, 12, t.muted, 550)).child(text(value, 15, t.foreground)));
  }
  const related = (caption, refs) => {
    if (refs?.length) card.child(row(8).flex_wrap().child(text(caption, 13, t.muted)).child(links(refs)));
  };
  if (supersedes) related(type === 'cancellation' ? 'Отменяет' : 'Заменяет', [supersedes]);
  related('Пересмотры и отмены', newer);
  related('Связанные разделы', view.spec.usedBy.get(id));
  return active ? card : click(card.hover(el => el.bg(t.hover)), 'event-' + id, () => view.open(id))
    .tooltip('Выбрать событие ' + id);
}

// The scroll area's first children are exactly the Markdown parts. This
// keeps the requested criterion visible even in a long requirement.
export function article(view, target, popup, t) {
  const {spec} = view, {page, acceptance} = target;
  const {id, title, label, file, event, task, basis} = page;
  const key = (popup ? 'popup-' : 'page-') + id;
  let serial = 0;
  const links = refs => {
    const list = row(6).flex_wrap();
    for (const ref of refs) {
      const dest = spec.target(ref);
      const chip = row().px(9).py(5).rounded(6).bg(dest ? tint(t) : t.canvas)
        .child(text(ref + (dest ? '  ↗' : '  ?'), 13, dest ? t.accent : t.blocked, 550));
      list.child(dest ? click(chip.hover(e => e.bg(t.hover)), key + '-link-' + serial++, () => view.open(ref))
        .tooltip(dest.description || dest.page.title) : chip.tooltip('Ссылка не найдена в этой спецификации'));
    }
    return list;
  };
  const area = col().min_h(0).flex_1();
  const head = col(5).flex_none().px(view.inset).py(popup ? 14 : 20).border_b(1).border_color(t.border);
  const bar = row(8).flex_wrap().child(text(label, 13, t.accent, 600).truncate());
  if (file && page.id === label && !popup) bar.child(text('·   ' + file, 12, t.muted));
  if (page.state?.stage) bar.child(text('·   Этап «' + stages[page.state.stage] + '»', 13, t.muted, 550));
  if (event && spec.history.length > 1) bar.child(text('Событие ' + (spec.history.indexOf(event) + 1)
    + ' из ' + spec.history.length, 13, t.muted));
  if (popup) {
    bar.child(div().flex_1());
    if (!page.pending) view.addQuestion(bar, t, 'popup-question');
    if (view.nav.stack.length > 1) bar.child(button(t, 'back', '← Назад', () => view.back()));
    bar.child(button(t, 'close', 'Закрыть', () => view.closePopup()));
  }
  head.child(bar);
  if (!event && !page.pending) head.child(text(title, popup ? 20 : 23, t.foreground, 650));
  area.child(head);
  const body = col(14).id(key).min_h(0).flex_1().overflow_y_scrollbar().px(view.inset).pt(16).pb(36);
  body.track_scroll(popup ? view.popupScroll : view.pageScroll);
  if (page.pending) return area.child(body.child(text(view.error || 'Загружаю связанные события…',
    14, view.error ? t.blocked : t.muted)));
  if (event) {
    // One scroll item per event, in journal order. The clicked event is
    // selected even if it is in the middle of a branching discussion.
    for (const item of spec.history) body.child(eventCard(view, item, item.id === id, t, links));
    return area.child(body);
  }
  const sectionLinks = (caption, refs) => {
    if (refs?.length) body.child(block(t, caption).child(links(refs)));
  };
  const paragraph = (caption, value) => {
    if (value) body.child(block(t, caption).child(text(value, 15, t.foreground)));
  };
  const markdown = (raw, index) => TextView.markdown(key + '-body-' + index, raw.replace(/!\[/g, '\\!['))
    .raw_html(false).selectable(true).scrollable(false).text_size(16).text_color(t.foreground).w_full()
    .on_selection_change(s => {
      if (s?.text && !view.form)
        view.selection = {page: id, text: s.text, acceptance: page.parts[index].acceptance};
    })
    .on_link_click((url, cx) => {
      const ref = spec.resolve(file, url);
      if (ref) view.open(ref);
      else view.notice = {message: 'Нет ссылки в комплекте · ' + url, full: url, label: 'Копировать адрес'};
      cx.notify();
    });
  for (const [i, part] of (page.parts ?? []).entries()) {
    const ref = part.acceptance;
    if (!ref) {
      body.child(col().flex_none().child(markdown(part.markdown, i)));
      continue;
    }
    const active = ref === acceptance;
    const heading = row(8).flex_wrap().justify_between()
      .child(text(ref + (active ? '   •   Выбранный критерий' : ''), 13, active ? t.accent : t.muted, 600));
    const tasks = spec.coverage.get(ref);
    if (tasks) heading.child(links(tasks));
    body.child(col(6).flex_none().px(14).py(10).rounded(9).bg(active ? tint(t) : t.raised)
      .border_l(active ? 5 : 2).border_color(active ? t.accent : t.border)
      .child(heading).child(markdown(part.markdown, i)));
  }
  if (page.children?.length && (popup || !page.parts.length)) {
    const contents = block(t, 'В этом разделе');
    for (const child of page.children) {
      const section = spec.targets.get(child).page;
      contents.child(click(row(8).rounded(6).p(8).hover(e => e.bg(t.hover))
        .child(text(section.title, 15, t.accent).flex_1()).child(text('↗', 14, t.muted)),
      key + '-child-' + child, () => view.open(child)));
    }
    body.child(contents);
  }
  if (task) {
    sectionLinks('Зависит от', task.depends_on);
    sectionLinks('Критерии приёмки', task.covers);
    if (task.verification?.length) {
      const checks = block(t, 'Как проверить');
      for (const check of task.verification) {
        checks.child(col(10).p(14).rounded(9).bg(t.raised)
          .child(text(check.test_description, 15, t.foreground)).child(links(check.criteria ?? [])));
      }
      body.child(checks);
    }
  }
  if (basis) {
    const scenarios = Object.entries(basis.scenarios ?? {});
    if (scenarios.length) {
      const list = block(t, 'Сценарии');
      for (const [name, refs] of scenarios) {
        list.child(text(name, 15, t.foreground));
        if (refs?.length) list.child(links(refs));
      }
      body.child(list);
    }
    sectionLinks('Архитектурные решения', basis.decisions);
    sectionLinks('Основания в журнале', basis.events);
    paragraph('Источники', basis.sources?.join('\n'));
  }
  if (id === 'state') {
    for (const warning of spec.warnings) body.child(text(warning, 13, t.blocked).flex_none());
    const s = spec.state;
    if (!s && !spec.warnings.length) body.child(text('Состояние пока не сохранено.', 15, t.muted));
    if (s) {
      paragraph('Поручение', s.assignment);
      paragraph('Что сделано', s.progress);
      paragraph('Следующий шаг', s.next_step);
      for (const [question, value] of Object.entries(s.open_questions ?? {})) {
        const card = block(t, question + (question === s.next_question ? '   ·   Следующий вопрос' : '   ·   Открытый вопрос'))
          .child(text(value, 15, t.foreground));
        if (spec.questions.has(question)) card.child(links([spec.questions.get(question)]));
        body.child(card);
      }
      paragraph('Проверки', s.checks);
      paragraph('Ревью', s.review);
      if (s.last_event) sectionLinks('Последняя учтённая запись', [s.last_event]);
    }
  }
  sectionLinks(task ? 'От этой задачи зависят' : 'Связанные требования', spec.usedBy.get(id));
  return area.child(body);
}
