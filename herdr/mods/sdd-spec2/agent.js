// Pin the full path through the spec when the question form opens. The files may
// change underneath the conversation, including a rename or removal.
export function requestContext(file, nav, selection) {
  const target = nav?.popup ?? nav?.spec.targets.get(nav.current);
  const page = target?.page;
  const context = {file};
  if (!page) return context;
  context.source = page.file ?? (page.event ? 'state/journal.jsonl' : 'state/state.yaml');
  context.section = page.id;
  context.title = page.title;
  if (nav.popup) {
    context.from = nav.current;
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

// Only the process that opened this tab can receive messages. A new
// occupant of the same terminal or another agent in this space is unrelated.
export function openingAgent(origin, space, agents, terminals) {
  if (!origin?.address || !origin.app || !space || origin.space !== space ||
      !origin.created_ms || !origin.pid) return;
  const term = terminals.find(t => t.address === origin.address);
  if (term?.state !== 'live' || term.created_ms !== origin.created_ms ||
      (term.foreground?.pid ?? term.pid) !== origin.pid) return;
  const agent = agents.find(a => a.address === origin.address && a.space === space && a.app === origin.app);
  if (!agent) return;
  // Herdr displays a seen "done" as "idle". hc checks the original status,
  // even after the user has visited the agent's tab.
  return {address: agent.address, status: ready(agent) ? term.status : agent.status};
}

export const ready = agent => agent?.status === 'idle' || agent?.status === 'done';

function deliveryError({code, stderr, stdout}) {
  const output = [stderr, stdout].filter(s => s?.trim()).join('\n');
  const error = Error(output || 'Herdr не вернул описание ошибки.');
  error.exitCode = code;
  return error;
}

export function questionError(error, sent) {
  const code = error?.exitCode;
  let message = 'Herdr не подтвердил отправку. Перед повтором проверьте чат.';
  if (sent) message = 'Вопрос отправлен, но открыть чат не удалось.';
  else if (code === 10) message = 'Состояние агента изменилось. Вопрос не отправлен.';
  else if (code === 9) message = 'Агент ждёт ответа в чате. Вопрос не отправлен.';
  else if (code === 3 || code === 11) message = 'Сессия агента недоступна. Вопрос не отправлен.';
  const details = [code != null && 'hc send · код выхода ' + code, error?.message || String(error)]
    .filter(Boolean).join('\n');
  return {message, details, full: message + '\n' + details};
}

// One instance per form. Once hc confirms delivery, even a failed tab
// switch must not offer to send the same question again.
export class Question {
  constructor(context) {
    this.context = context;
  }

  async send(value, {agent, hc, onSent, run}) {
    if (this.sending || this.sent || !value.trim()) return;
    const recipient = agent();
    if (!ready(recipient)) throw Error('Агент занят или сессия завершена.');
    this.sending = true;
    try {
      // As in the CLI session adapter, --if accepts idle but cannot match done.
      const guard = recipient.status === 'idle' ? ['--if', 'idle'] : [];
      const result = await hc(['send', '--json', ...guard, '--', recipient.address, promptFor(this.context, value)]);
      if (result.code !== 0) throw deliveryError(result);
      this.sent = true;
    } finally {
      this.sending = false;
    }
    // Finish the form even if the session vanishes or focus leaves this tab.
    onSent();
    if (agent()?.address !== recipient.address) throw Error('Сессия больше недоступна.');
    run('agent.focus', {terminal: recipient.address});
  }
}
