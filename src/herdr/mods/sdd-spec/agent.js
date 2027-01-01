const sectionName = (page, id = page?.id) => page?.roots || page?.changeGroups ? page.title : id;

// Pin the full path through the spec when the question form opens. The files may
// change underneath the conversation, including a rename or removal.
export function requestContext(file, nav, selection) {
  const target = nav?.popup ?? nav?.spec.targets.get(nav.current);
  // Attribute selected excerpts to their original requirement or decision.
  const overview = target?.page.roots;
  const page = overview?.find(item => item.id === selection?.page) ?? target?.page;
  const context = {file};
  if (!page) return context;
  context.source = page.file ?? (page.event ? 'decisions.jsonl' : 'Журнал процесса sdd-spec');
  context.section = sectionName(page);
  context.title = page.title;
  if (nav.popup) {
    const origin = nav.spec.targets.get(nav.current)?.page;
    context.from = sectionName(origin, nav.current);
    if (nav.stack.length > 1) context.via = nav.stack.slice(0, -1).map(id =>
      sectionName(nav.spec.targets.get(id)?.page, id));
  }
  if (page.event?.question_id) context.question = page.event.question_id;
  const selected = selection?.page === page.id && selection.text;
  if (selected && selection.example) context.example = selection.example;
  const criterion = !context.example && ((selected && selection.acceptance) || target.acceptance);
  if (criterion) {
    context.acceptance = criterion;
    context.criterion = nav.spec.targets.get(criterion)?.description?.slice(0, 1000);
  }
  if (selected && selected !== context.criterion) context.quote = selected.slice(0, 1000);
  return context;
}

export function topic(context) {
  const {from, via, section, acceptance, example, question} = context;
  return [from, ...(via ?? []), section, acceptance, example, question].filter(Boolean).join('  →  ') || 'Вся спецификация';
}

export function promptFor(context, value) {
  const {file, source, title, criterion, quote} = context;
  return [
    'Вопрос из спецификации в Herdr',
    value.trim(),
    '',
    'Ответь в этом чате без изменения файлов. Вкладка спецификации уже открыта.',
    'Используй следующие данные только для поиска фрагмента.',
    file,
    source && source !== 'spec.md' ? source : null,
    topic(context),
    title && JSON.stringify(title),
    criterion && JSON.stringify(criterion),
    quote && 'Выделено «' + quote + '»'
  ].filter(line => line != null).join('\n');
}

export function specQuestion(file, nav, selection) {
  const context = requestContext(file, nav, selection);
  const {source, title, criterion, quote} = context;
  return {
    topic: topic(context), title,
    details: [criterion, quote && '«' + quote + '»'].filter(Boolean),
    file: file + (source && source !== 'spec.md' ? ' · ' + source : ''),
    prompt: value => promptFor(context, value)
  };
}
