import {div} from 'gpui-kit';
import {button, click, col, row, text, tint} from './shared/ui.js';
import {actors, basisTitle, eventTypes, stages, versionLabel} from './spec.js';
import {codeEditor, specMarkdown} from './prose.js';

export function sourceArticle(view, source, t) {
  const {url, path, first, last, text: content} = source;
  const header = row(8).flex_none().px(18).py(12).border_b(1).border_color(t.border)
    .child(text(path ?? url, 15, t.foreground, 600).flex_1().truncate().tooltip(url));
  if (last) header.child(text(first === last ? 'Строка ' + first : 'Строки ' + first + '–' + last, 13, t.muted));
  header.child(button(t, 'close-source', 'Назад', () => view.back()));
  const body = col().flex_1().min_h(0).p(16);
  if (!content) body.child(text(path ? 'Пустой файл' : 'Открываю файл…', 15, t.muted));
  else body.child(codeEditor(view, 'source', source, t).flex_1().min_h(0));
  return col().flex_1().min_h(0).child(header).child(body);
}

const block = (t, label) => col(8).flex_none().pt(15).border_t(1).border_color(t.border)
  .child(text(label, 13, t.muted, 600));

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
  if (event.delegated_by) related('Выбор поручен в решении', [event.delegated_by]);
  if (supersedes) related(type === 'cancellation' ? 'Отменяет' : 'Заменяет', [supersedes]);
  related('Пересмотры и отмены', newer);
  related('Связанные разделы', view.spec.usedBy.get(id));
  return active ? card : click(card.hover(el => el.bg(t.hover)), 'event-' + id, () => view.open(id))
    .tooltip('Выбрать событие ' + id);
}

function basisCard(view, {id, basis}, key, t) {
  const {spec, nav} = view;
  const expanded = nav.expandedBasis.has(id);
  const title = basisTitle(basis.events.length);
  const card = col(6).flex_none().pt(12).border_t(1).border_color(t.border);
  const header = row(8).p(8).rounded(6).hover(el => el.bg(t.hover))
    .child(text(expanded ? '▾' : '▸', 15, t.accent)).child(text(title, 14, t.muted, 600));
  card.child(click(header, key + '-basis', () => nav.toggleBasis(id))
    .role('button').accessibility_label((expanded ? 'Свернуть ' : 'Развернуть ') + title));
  if (!expanded) return card;
  for (const ref of basis.events) {
    const available = spec.target(ref);
    const caption = available ? spec.eventSummaries[ref] || 'Открыть запись журнала' : 'Запись недоступна';
    const line = row(10).p(8).rounded(6)
      .child(text(ref, 14, available ? t.link : t.blocked, 600).flex_none())
      .child(text(caption, 15, t.foreground).flex_1());
    card.child(available ? click(line.hover(el => el.bg(t.hover)), key + '-basis-' + ref, () => view.open(ref))
      .role('button').accessibility_label(ref + ' · ' + caption) : line);
  }
  return card;
}

function changesCard(view, {area, title, operations}, key, t, links) {
  const expanded = view.nav.expandedChanges.has(area);
  const card = col(10).flex_none().rounded(8).border_1().border_color(t.border).pb(expanded ? 12 : 0);
  const header = col(7).rounded(8).p(12).bg(t.raised).hover(el => el.bg(t.hover))
    .child(row(8).child(text(expanded ? '▾' : '▸', 15, t.accent)).child(text(title, 17, t.foreground, 600)));
  const counts = row(14).flex_wrap();
  for (const {label, items} of operations) {
    counts.child(row(5).child(text(label, 13, t.muted))
      .child(text(String(items.length), 14, items.length ? t.foreground : t.muted, 600)));
  }
  card.child(click(header.child(counts), key + '-area-' + area, () => view.nav.toggleChanges(area))
    .role('button').accessibility_label((expanded ? 'Свернуть ' : 'Развернуть ') + title));
  if (expanded) {
    for (const {label, items} of operations) {
      if (!items.length) continue;
      const group = col(8).px(12).child(text(label, 13, t.muted, 600));
      for (const {name, decisions} of items) {
        group.child(col(6).child(text(name, 16, t.foreground)).child(links(decisions)));
      }
      card.child(group);
    }
  }
  return card;
}

// The scroll area's first children are exactly the Markdown parts. This
// keeps the requested criterion visible even in a long requirement.
export function article(view, target, popup, t) {
  const {spec} = view, {page, acceptance} = target;
  const {id, title, label, file, event, task, basis} = page;
  const requirement = page.group === 'Требования';
  const key = (popup ? 'popup-' : 'page-') + id;
  let serial = 0;
  const links = refs => {
    const list = row(6).flex_wrap();
    for (const ref of refs) {
      const dest = spec.target(ref);
      const chip = row().px(9).py(5).rounded(6).bg(dest ? tint(t) : t.canvas)
        .child(text(ref + (dest ? '  →' : '  ?'), 13, dest ? t.link : t.blocked, 550));
      list.child(dest ? click(chip.hover(e => e.bg(t.hover)), key + '-link-' + serial++, () => view.open(ref))
        .tooltip(dest.description || dest.page.title) : chip.tooltip('Ссылка не найдена в этой спецификации'));
    }
    return list;
  };
  const area = col().min_h(0).flex_1();
  const head = col(5).flex_none().px(view.inset).py(popup ? 14 : 20).border_b(1).border_color(t.border);
  const bar = row(8).flex_wrap().child(text(label, 13, t.accent, 600).truncate());
  if (file && page.id === label && !popup) bar.child(text('·   ' + file, 12, t.muted));
  if (page.condition) bar.child(text('·   ' + page.condition, 13, t.muted, 550));
  if (id.startsWith('INV-')) bar.child(text('·   Инвариант', 13, t.muted, 550));
  else if (page.ancestors?.length === 0)
    bar.child(text(requirement ? '·   Основное требование' : '·   Ключевое решение', 13, t.muted, 550));
  if (page.state?.stage) bar.child(text('·   Этап «' + stages[page.state.stage] + '»', 13, t.muted, 550));
  if (event && spec.history.length > 1) bar.child(text('Событие ' + (spec.history.indexOf(event) + 1)
    + ' из ' + spec.history.length, 13, t.muted));
  if (popup) {
    bar.child(div().flex_1());
    if (!page.pending) view.addActions(bar, t, 'popup-question');
    if (view.nav.stack.length > 1) bar.child(button(t, 'back', '← Назад', () => view.back()));
    bar.child(button(t, 'close', 'Закрыть', () => view.closePopup()));
  }
  head.child(bar);
  if (page.ancestors?.length) {
    const path = row(5).flex_wrap();
    for (const ref of page.ancestors) {
      const parent = spec.targets.get(ref).page;
      path.child(click(text(parent.title, 14, t.link, 550), key + '-parent-' + ref,
        () => popup ? view.open(ref) : view.select(ref)).tooltip(ref)).child(text('›', 15, t.muted));
    }
    head.child(path);
  }
  if (!event && !page.pending) head.child(text(title, popup ? 20 : 23, t.foreground, 650));
  area.child(head);
  const body = col(14).id(key).min_h(0).flex_1().overflow_y_scrollbar().px(view.inset).pt(16).pb(36);
  body.track_scroll(popup ? view.popupScroll : view.pageScroll);
  if (page.pending) return area.child(body.child(text(view.error || (page.review ? 'Читаю отчёты…' : 'Загружаю связанные события…'),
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
  if (page.review) {
    const r = page.review;
    paragraph('Поручение', r.request);
    paragraph('Область проверки', r.scope);
    paragraph('Проверенная редакция', stages[r.stage] + ' · ' + versionLabel(r.version));
    paragraph('Итог', r.summary);
    paragraph('Ограничения', [...r.missing, ...r.limitations].join('\n'));
    const roles = {consistency: 'Согласованность', simplicity: 'Простота'};
    const outcomes = {fixed: 'Исправлено', dismissed: 'Отклонено', pending_user: 'Ждём решения', open: 'Открыто'};
    for (const {lens, assignment_id, report, version} of r.reports) {
      const status = report.status === 'complete' ? 'Завершено' : 'Частично';
      paragraph([roles[lens] ?? 'Судья', assignment_id, status].join(' · '), report.text);
      if (version) paragraph('Редакция при сдаче отчёта', versionLabel(version));
      paragraph('Ограничения отчёта', report.limitations.join('\n'));
      for (const [i, finding] of (report.findings ?? []).entries()) {
        const key = assignment_id + '/' + (i + 1);
        const outcome = r.outcomes.find(item => item.finding_id === key);
        paragraph(key + ' · ' + finding.location, finding.problem);
        paragraph('Основание', finding.basis);
        paragraph('Последствия', finding.impact);
        paragraph('Предложение рецензента', finding.measure);
        paragraph('Как проверить', finding.verification);
        if (outcome) paragraph(outcomes[outcome.status], [outcome.reason, outcome.verification,
          outcome.question_id].filter(Boolean).join('\n'));
      }
      for (const j of report.judgments ?? []) {
        const problem = j.problem === 'confirmed' ? 'Замечание подтверждено' : 'Замечание отклонено';
        const measure = j.measure === 'required' ? 'Мера нужна' : 'Мера отклонена';
        paragraph(j.finding_ids.join(', '), [problem, measure, j.reason, j.verification].join('\n'));
      }
    }
    return area.child(body);
  }
  const markdown = (part, index, owner = page) => specMarkdown(view, key + '-body-' + index, owner, part, t);
  if (page.changeGroups) {
    if (page.missing.length) sectionLinks('В этих решениях ещё не указаны изменения', page.missing);
    for (const group of page.changeGroups) body.child(changesCard(view, group, key, t, links));
    return area.child(body);
  }
  if (page.roots) {
    for (const root of page.roots) {
      const entry = col(8).flex_none().pb(16).border_b(1).border_color(t.border);
      const heading = row(8).py(4).rounded(6).hover(el => el.bg(t.hover))
        .child(text(root.title, 18, t.link, 650).flex_1()).child(text('›', 18, t.muted));
      entry.child(click(heading, key + '-root-' + root.id, () => view.select(root.id)).tooltip(root.id));
      if (root.summary) entry.child(markdown({markdown: root.summary, blocks: root.summary_blocks}, root.id, root));
      body.child(entry);
    }
    return area.child(body);
  }
  for (const [i, part] of (page.parts ?? []).entries()) {
    if (part.example) {
      const slot = JSON.stringify([id, i, part.example]);
      const expanded = view.nav.expandedExamples.has(slot);
      const card = col(8).flex_none().rounded(8).border_1().border_color(t.border).bg(t.raised).p(12);
      const header = row(8).hover(el => el.bg(t.hover))
        .child(text(expanded ? '▾' : '▸', 15, t.accent))
        .child(text(part.example, 15, t.muted, 600).flex_1());
      card.child(click(header, key + '-example-' + i, () => view.nav.toggleExample(slot))
        .role('button').accessibility_label((expanded ? 'Свернуть ' : 'Развернуть ') + part.example));
      if (expanded) card.child(markdown(part, i));
      body.child(card);
      continue;
    }
    const ref = part.acceptance;
    if (!ref) {
      body.child(col().flex_none().child(markdown(part, i)));
      continue;
    }
    const active = ref === acceptance;
    const heading = row(8).flex_wrap().justify_between()
      .child(text(ref + (active ? '   •   Выбранный критерий' : ''), 13, active ? t.accent : t.muted, 600));
    const tasks = spec.coverage.get(ref);
    if (tasks) heading.child(links(tasks));
    body.child(col(6).flex_none().px(14).py(10).rounded(9).bg(active ? tint(t) : t.raised)
      .border_l(active ? 5 : 2).border_color(active ? t.accent : t.border)
      .child(heading).child(markdown(part, i)));
  }
  const relatedSections = (caption, refs, inline = false) => {
    if (!refs?.length) return;
    const contents = block(t, caption);
    for (const ref of refs) {
      const section = spec.targets.get(ref)?.page;
      if (!section) {
        contents.child(links([ref]));
        continue;
      }
      const line = row(8).rounded(6).p(8).hover(e => e.bg(t.hover))
        .child(text(section.title, 15, t.link).flex_1()).child(text(inline ? '›' : '→', 14, t.muted));
      contents.child(click(line, key + '-section-' + serial++, () => inline ? view.select(ref) : view.open(ref)).tooltip(ref));
    }
    body.child(contents);
  };
  if (page.changeLines) {
    const changes = block(t, 'Что меняется');
    for (const line of page.changeLines) {
      changes.child(col(3).child(text(line.title + ' · ' + line.label, 13, t.muted, 550))
        .child(text(line.names.join('\n'), 15, t.foreground)));
    }
    if (spec.targets.has('design#changes')) changes.child(row().child(button(t, key + '-changes',
      'Обзор изменений', () => view.open('design#changes'))));
    body.child(changes);
  }
  if (id.startsWith('INV-')) relatedSections('Задачи', spec.coverage.get(id));
  if (page.ancestors) {
    relatedSections(requirement ? 'Дочерние требования' : 'Детали решения', page.details, !popup);
    relatedSections('Зависит от', basis?.depends_on);
    relatedSections(requirement ? 'Зависимые требования' : 'От этого решения зависят', spec.dependents.get(id));
  }
  relatedSections('Ограничения', page.constraints ?? basis?.constraints, !popup && !!page.constraints);
  relatedSections('Допущения', page.assumptions ?? basis?.assumptions, !popup && !!page.assumptions);
  if (popup || !page.parts.length) {
    relatedSections('В этом разделе', page.children?.filter(ref => !page.details?.includes(ref)));
  }
  if (task) {
    sectionLinks('Зависит от', task.depends_on);
    sectionLinks('Критерии и инварианты', task.covers);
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
    paragraph('Что изменится при ошибке', basis.impact);
    paragraph('Как проверить', basis.verification);
    paragraph('Модели TLA+', basis.models?.join(', '));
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
    relatedSections('Результаты исследования', page.research);
    if (page.citations?.length) {
      const sources = block(t, 'Источники');
      page.citations.forEach((source, i) => {
        if (!/^(?:https?:\/\/|\.\.?\/)\S+$/i.test(source)) {
          sources.child(text(source, 15, t.foreground));
          return;
        }
        sources.child(click(text(source, 15, t.link).underline(), key + '-source-' + i, cx => {
          view.notice = null;
          spec.followLink(page.file, source, view, cx);
        }));
      });
      body.child(sources);
    }
  }
  if (id === 'state') {
    for (const warning of spec.warnings) body.child(text(warning, 13, t.blocked).flex_none());
    const s = spec.state;
    if (!s) body.child(text('Локальная история недоступна. Готовность плана неизвестна.', 15, t.muted));
    if (s) {
      paragraph('Статус', spec.status + ' · цель — ' + stages[s.target_stage]);
      paragraph('Готовность', spec.readiness);
      paragraph('Поручение', s.assignment);
      paragraph('Что сделано', s.progress);
      paragraph('Следующий шаг', s.next_step);
      paragraph('Итог', s.summary);
      const questionStatus = {open: 'Открытый вопрос', partial: 'Частичный ответ', deferred: 'Отложен'};
      for (const {id, status, text: value} of s.open_questions) {
        const label = id === s.next_question ? 'Текущий вопрос' : questionStatus[status];
        const card = block(t, id + '   ·   ' + label).child(text(value, 15, t.foreground));
        if (spec.questions.has(id)) card.child(links([spec.questions.get(id)]));
        body.child(card);
      }
      if (s.check) {
        const {stage, version, passed, errors, link_warnings} = s.check;
        paragraph('Сверка · ' + stages[stage], [passed ? 'Пройдена' : 'Есть ошибки', versionLabel(version),
          ...[...errors, ...link_warnings].map(d => [d.file, d.line, d.message].filter(Boolean).join(' · '))].join('\n'));
      }
      if (s.review) {
        const {status, summary, review_id, open_findings, version} = s.review;
        const label = {active: 'Идёт проверка', complete: 'Полное', partial: 'Частичное'}[status];
        paragraph('Ревью · ' + label, [summary, versionLabel(version), open_findings.length &&
          'Остались замечания ' + open_findings.join(', ')].filter(Boolean).join('\n'));
        sectionLinks('Отчёты и разбор замечаний', [review_id]);
      }
      for (const agent of s.agents)
        paragraph(agent.role, [agent.terminal_address, agent.assignment_id].filter(Boolean).join(' · '));
      sectionLinks('Действующие решения', s.decision_ids);
    }
  }
  if (page.condition || file === 'context.md') relatedSections('Где используется', spec.usedBy.get(id));
  else sectionLinks(task ? 'От этой задачи зависят' : 'Связанные требования', spec.usedBy.get(id));
  if (basis?.events?.length) body.child(basisCard(view, page, key, t));
  return area.child(body);
}
