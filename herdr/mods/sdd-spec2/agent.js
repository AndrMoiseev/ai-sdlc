// Pin the full path through the spec when the question form opens. The files may
// change underneath the conversation, including a rename or removal.
export function requestContext(file, nav, selection) {
  const target = nav?.popup ?? nav?.spec.targets.get(nav.current);
  // An excerpt in the automatic overview comes from a real DEC section.
  const overview = target?.page.keyDecisions;
  const page = overview?.find(item => item.id === selection?.page) ?? target?.page;
  const context = {file};
  if (!page) return context;
  context.source = page.file ?? (page.event ? 'state/journal.jsonl' : 'state/state.yaml');
  context.section = page.keyDecisions ? page.title : page.id;
  context.title = page.title;
  if (nav.popup) {
    const origin = nav.spec.targets.get(nav.current)?.page;
    context.from = origin?.keyDecisions ? origin.title : nav.current;
    if (nav.stack.length > 1) context.via = nav.stack.slice(0, -1);
  }
  if (page.event?.question_id) context.question = page.event.question_id;
  const selected = selection?.page === page.id && selection.text;
  const criterion = (selected && selection.acceptance) || target.acceptance;
  if (criterion) {
    context.acceptance = criterion;
    context.criterion = nav.spec.targets.get(criterion)?.description?.slice(0, 1000);
  }
  if (selected && selected !== context.criterion) context.quote = selected.slice(0, 1000);
  return context;
}

export function topic(context) {
  const {from, via, section, acceptance, question} = context;
  return [from, ...(via ?? []), section, acceptance, question].filter(Boolean).join('  →  ') || 'Вся спецификация';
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
