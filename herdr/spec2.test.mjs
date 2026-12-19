import test from 'node:test';
import assert from 'node:assert/strict';
import {menu, MOD_NAME, Navigation, Spec} from './mods/sdd-spec2/spec.js';
import {openingAgent, promptFor, Question, questionError, requestContext, topic} from './mods/sdd-spec2/agent.js';
import {follow} from './mods/sdd-spec2/watch.js';
import mod from './mods/sdd-spec2/mod.json' with {type: 'json'};

function example() {
  return {
    sections: [
      {file: 'spec.md', level: 1, title: 'Заказы', parts: [{markdown: 'Текущий процесс'}]},
      {file: 'spec.md', level: 2, title: 'Что меняется'},
      {file: 'spec.md', level: 3, id: 'REQ-date-range', title: 'Выбор периода', parts: [
        {markdown: 'Выгрузить файл.'},
        {acceptance: 'AC-date-range-3', markdown: 'Отказ при неверных датах.'},
        {acceptance: 'AC-date-range-1', markdown: 'Скачать отчёт.'},
        {markdown: 'Удалённые критерии — `AC-2`.'}
      ]},
      {file: 'spec.md', level: 3, id: 'REQ-mail', title: 'Убрать письмо',
        parts: [{acceptance: 'AC-mail-1', markdown: 'Письма нет.'}]},
      {file: 'design.md', level: 2, id: 'DEC-date', title: 'Одна выборка'},
      {file: 'tasks.md', level: 2, id: 'TASK-format', title: 'Обновить формат'},
      {file: 'tasks.md', level: 2, id: 'TASK-export', title: 'Изменить обработчик', task: {
        covers: ['AC-mail-1', 'AC-date-range-1', 'AC-date-range-3'], depends_on: ['TASK-format'],
        verification: [{criteria: ['AC-date-range-3'], test_description: 'Поменять даты местами.'}]
      }},
      {file: 'context.md', level: 1, title: 'Заказы', parts: [{markdown: 'Исходные данные'}]}
    ],
    state: {trace: {'REQ-date-range': {events: ['J-2'], decisions: ['DEC-date']}}},
    event_count: 4, question_events: {'Q-1': 'J-4'},
    history: [
      {id: 'J-1', actor: 'user', type: 'decision', question_id: 'Q-1', decision: 'Согласовано', answer: 'Да.\n\nБез писем.'},
      {id: 'J-2', actor: 'user', type: 'revision', question_id: 'Q-1', supersedes: 'J-1', decision: 'Уточнение'},
      {id: 'J-3', actor: 'user', type: 'revision', question_id: 'Q-1', supersedes: 'J-1', decision: 'Дополнение'},
      {id: 'J-4', actor: 'user', type: 'cancellation', question_id: 'Q-1', supersedes: 'J-3', decision: 'Отмена'}
    ]
  };
}

test('a task opens the right requirement and highlights only the active full ID', () => {
  assert.ok(mod.palette.some(p => p.command === 'tab.new' && p.args.mod === MOD_NAME));
  const spec = new Spec(example()), nav = new Navigation(spec);
  nav.select('TASK-export');
  const task = spec.targets.get(nav.current).page.task;
  for (const [ref, id] of [[task.covers[0], 'REQ-mail'], [task.covers[1], 'REQ-date-range'],
    [task.verification[0].criteria[0], 'REQ-date-range']]) {
    assert.ok(nav.open(ref));
    const {page, acceptance} = nav.popup;
    assert.equal(page.id, id);
    assert.equal(acceptance, ref);
    assert.equal(page.parts.filter(p => p.acceptance === acceptance).length, 1);
    assert.deepEqual(spec.coverage.get(ref), ['TASK-export']);
    assert.ok(nav.back());
    assert.equal(nav.current, 'TASK-export');
  }
  assert.ok(!nav.open('AC-1'));
  assert.ok(!nav.open('AC-date-range-2'));
  assert.deepEqual(spec.usedBy.get('TASK-format'), ['TASK-export']);
  assert.deepEqual(spec.usedBy.get('DEC-date'), ['REQ-date-range']);
});

test('the brief, requirements, design and plan have independent lists and selections', () => {
  const data = example();
  assert.deepEqual(menu, ['Постановка', 'Требования', 'Дизайн', 'План']);
  for (const compact of [false, true]) {
    if (compact) {
      for (const section of data.sections) if (section.id) section.file = 'spec.md';
      data.sections.splice(4, 0, {file: 'spec.md', level: 2, title: 'Решения'});
      data.sections[5].level = 3;
    }
    const spec = new Spec(data), nav = new Navigation(spec);
    assert.equal(nav.group, 'Постановка');
    assert.equal(spec.match(nav.group, 'обзор').page.id, spec.first);
    assert.deepEqual(spec.find(nav.group, '').map(p => p.id),
      [spec.first, 'spec.md#что-меняется', 'context.md#заказы']);
    assert.ok(nav.select('spec.md#что-меняется'));
    assert.ok(nav.select(nav.preferred('Требования')));
    assert.equal(nav.group, 'Требования');
    assert.equal(nav.current, 'REQ-date-range');
    assert.deepEqual(spec.find(nav.group, '').map(p => p.id), ['REQ-date-range', 'REQ-mail']);
    assert.ok(nav.select('REQ-mail'));
    assert.ok(nav.select(nav.preferred('Дизайн')));
    assert.equal(nav.group, 'Дизайн');
    assert.deepEqual(spec.find(nav.group, '').map(p => p.id), compact ? ['spec.md#решения', 'DEC-date'] : ['DEC-date']);
    assert.ok(nav.select(nav.preferred('План')));
    assert.deepEqual(spec.find(nav.group, '').map(p => p.id), ['TASK-format', 'TASK-export']);
    nav.select('TASK-export');
    nav.open('AC-date-range-3');
    assert.equal(nav.group, 'План');
    assert.equal(nav.popup.page.group, 'Требования');
    nav.select(nav.preferred('Постановка'));
    assert.equal(nav.current, 'spec.md#что-меняется');
    assert.equal(nav.popup, undefined);
    const restored = new Navigation(new Spec(data), nav);
    assert.equal(restored.preferred('Требования'), 'REQ-mail');
    assert.equal(restored.preferred('План'), 'TASK-export');
    assert.equal(restored.group, 'Постановка');
  }
});

test('the outline follows headings within a tab and file, including skipped levels and nested tasks', () => {
  const spec = new Spec({sections: [
    {file: 'spec.md', level: 1, title: 'Заказы'},
    {file: 'spec.md', level: 3, title: 'Сейчас'},
    {file: 'spec.md', level: 4, id: 'REQ-date', title: 'Период'},
    {file: 'spec.md', level: 2, title: 'План'},
    {file: 'spec.md', level: 3, id: 'TASK-export', title: 'Выгрузка'},
    {file: 'spec.md', level: 5, id: 'TASK-csv', title: 'Формат'},
    {file: 'spec.md', level: 3, id: 'TASK-mail', title: 'Письмо', task: {depends_on: ['TASK-csv']}},
    {file: 'context.md', level: 4, title: 'Код'}
  ]});
  const nav = new Navigation(spec);
  const path = (query = '') => nav.outline(query).map(row => [row.id, row.depth]);
  assert.deepEqual(path(), [[spec.first, 0], ['spec.md#сейчас', 1], ['context.md#код', 0]]);
  nav.select('REQ-date');
  assert.deepEqual(path(), [['REQ-date', 0]]);
  nav.select('TASK-csv');
  assert.deepEqual(path(), [['spec.md#план', 0], ['TASK-export', 1], ['TASK-csv', 2], ['TASK-mail', 1]]);
  assert.deepEqual(path('формат'), [['spec.md#план', 0], ['TASK-export', 1], ['TASK-csv', 2]]);
  assert.equal(spec.match('План', 'формат').page.id, 'TASK-csv');
  assert.deepEqual(path('нет совпадений'), []);
  nav.toggle('TASK-export');
  assert.deepEqual(path(), [['spec.md#план', 0], ['TASK-export', 1], ['TASK-mail', 1]]);
  nav.toggle('spec.md#план');
  assert.deepEqual(path(), [['spec.md#план', 0]]);
  assert.equal(nav.outline('')[0].selected, true);
  assert.equal(nav.current, 'TASK-csv');
  nav.select('TASK-csv');
  assert.equal(nav.outline('').find(row => row.selected).id, 'TASK-csv');
});

test('criteria use their real local numbers and full targets even in a folded or filtered outline', () => {
  const data = example();
  data.state.trace['REQ-date-range'].scenarios = {'Обратный порядок дат': ['AC-date-range-3']};
  const spec = new Spec(data), nav = new Navigation(spec);
  nav.select('REQ-date-range');
  const ids = (query = '') => nav.outline(query).map(row => row.id);
  assert.deepEqual(ids(), ['REQ-date-range', 'AC-date-range-3', 'AC-date-range-1', 'REQ-mail', 'AC-mail-1']);
  assert.equal(spec.target('AC-date-range-3').label, 'AC-3');
  assert.equal(spec.target('AC-date-range-3').preview, 'Обратный порядок дат');
  assert.equal(spec.target('AC-date-range-1').preview, 'Скачать отчёт.');
  assert.deepEqual(ids('AC-1'), ['REQ-date-range', 'AC-date-range-1', 'REQ-mail', 'AC-mail-1']);
  nav.toggle('REQ-date-range');
  assert.equal(nav.outline('')[0].expanded, false);
  for (const query of ['AC-date-range-3', 'ac-3', 'неверных', 'порядок дат'])
    assert.deepEqual(ids(query), ['REQ-date-range', 'AC-date-range-3']);
  assert.deepEqual(ids(), ['REQ-date-range', 'REQ-mail', 'AC-mail-1']);
  nav.select(spec.match(nav.group, 'ac-3').acceptance);
  assert.equal(nav.outline('')[0].expanded, true);
  assert.equal(nav.outline('')[1].selected, true);
  assert.equal(nav.popup, undefined);
  assert.equal(topic(requestContext('/spec.md', nav)), 'REQ-date-range  →  AC-date-range-3');
});

test('refresh retains folded branches and falls back to the owning requirement if a criterion disappears', () => {
  const data = example(), nav = new Navigation(new Spec(data));
  nav.select('AC-mail-1');
  nav.toggle('REQ-date-range');
  const updated = new Navigation(new Spec(data), nav);
  assert.equal(updated.current, 'AC-mail-1');
  assert.equal(updated.outline('')[0].expanded, false);
  data.sections.find(section => section.id === 'REQ-mail').parts = [];
  const removed = new Navigation(new Spec(data), updated);
  assert.equal(removed.current, 'REQ-mail');
  assert.equal(removed.preferred('Требования'), 'REQ-mail');
  assert.deepEqual(removed.outline('').map(row => row.id), ['REQ-date-range', 'REQ-mail']);
  assert.equal(removed.outline('')[1].expanded, undefined);
});

test('linked events share one popup, preserve their source and refresh the selected event', () => {
  const spec = new Spec(example());
  assert.deepEqual(spec.revisions.get('J-1'), ['J-2', 'J-3']);
  assert.deepEqual(spec.revisions.get('J-3'), ['J-4']);
  assert.equal(spec.questions.get('Q-1'), 'J-4');
  assert.deepEqual(spec.history.map(e => e.id), ['J-1', 'J-2', 'J-3', 'J-4']);
  assert.deepEqual(spec.usedBy.get('J-2'), ['REQ-date-range']);
  const nav = new Navigation(spec);
  nav.select('TASK-export');
  nav.open('AC-date-range-3');
  nav.open('J-2');
  nav.open('J-4');
  assert.deepEqual(nav.stack, ['AC-date-range-3', 'J-4']);
  assert.equal(requestContext('/a/spec.md', nav).section, 'J-4');
  nav.open('J-2');
  const updated = example();
  const requirement = updated.sections.find(s => s.id === 'REQ-date-range');
  requirement.title = 'Другой заголовок';
  const restored = new Navigation(new Spec(updated), nav);
  assert.equal(restored.popup.page.id, 'J-2');
  restored.back();
  assert.equal(restored.popup.page.title, 'Другой заголовок');
  assert.equal(restored.popup.acceptance, 'AC-date-range-3');
  requirement.parts.splice(1, 1);
  const removed = new Navigation(new Spec(updated), restored);
  assert.equal(removed.popup, undefined);
  assert.equal(removed.current, 'TASK-export');
});

test('local Markdown links are scoped and the journal and state stay out of search', () => {
  const spec = new Spec(example());
  assert.equal(spec.resolve('spec.md', '#заказы'), spec.first);
  const parent = spec.resolve('spec.md', '#что-меняется');
  assert.deepEqual(spec.targets.get(parent).page.children, ['REQ-date-range', 'REQ-mail']);
  assert.notEqual(spec.resolve('spec.md', 'context.md#заказы'), spec.first);
  assert.equal(spec.resolve('tasks.md', './spec.md#req-date-range-' + encodeURIComponent('выбор-периода')), 'REQ-date-range');
  assert.equal(spec.resolve('tasks.md', '#AC-mail-1'), 'AC-mail-1');
  for (const link of ['../spec.md', 'file:///spec.md', 'https://example.com/#AC-mail-1', '%ZZ', '#AC-date-range-2'])
    assert.equal(spec.resolve('tasks.md', link), undefined);
  for (const group of menu) {
    assert.ok(spec.find(group, '').every(p => p.file));
    for (const query of ['БЕЗ ПИСЕМ', 'J-2', 'state']) assert.equal(spec.match(group, query), undefined);
  }
  assert.equal(spec.match('Требования', 'AC-date-range-3').acceptance, 'AC-date-range-3');
  assert.equal(spec.match('Постановка', 'AC-date-range-3'), undefined);
  assert.equal(spec.match('Требования', 'Исходные данные'), undefined);
  assert.equal(spec.match('Постановка', 'местами'), undefined);
  assert.deepEqual(spec.find('План', 'местами').map(p => p.id), ['TASK-export']);
  const duplicate = example();
  const parts = duplicate.sections.find(s => s.id === 'REQ-date-range').parts;
  parts.push(parts[1]);
  assert.throws(() => new Spec(duplicate), /AC-date-range-3/);
});

test('a draft never defaults to a journal entry and can show state before spec.md exists', () => {
  const empty = new Spec({sections: []});
  const waiting = new Navigation(empty);
  assert.equal(waiting.current, undefined);
  assert.equal(empty.waiting, true);
  assert.deepEqual(requestContext('/changes/x/spec.md', waiting), {file: '/changes/x/spec.md'});
  const partial = new Spec({sections: [], state: {last_event: 'J-4'}, event_count: 4});
  const nav = new Navigation(partial, waiting);
  assert.equal(partial.waiting, true);
  assert.equal(nav.current, undefined);
  assert.equal(nav.preferred('Требования'), undefined);
  assert.equal(nav.preferred('План'), undefined);
  assert.equal(partial.resolve('spec.md', '#J-4'), 'J-4');
  assert.equal(partial.resolve('spec.md', 'state/journal.jsonl#J-1'), 'J-1');
  assert.equal(partial.resolve('spec.md', '#J-5'), undefined);
  assert.equal(nav.select('J-4'), false);
  assert.equal(nav.select('state'), false);
  nav.open('state');
  nav.open('J-4');
  assert.equal(nav.popup.page.pending, true);
  const spec = new Spec(example());
  assert.equal(spec.waiting, false);
  assert.equal(new Navigation(spec, waiting).current, spec.first);
  const restored = new Navigation(spec, nav);
  assert.equal(restored.current, spec.first);
  assert.equal(restored.popup.page.event.id, 'J-4');
  assert.ok(restored.back());
  assert.equal(restored.popup.page.id, 'state');
});

test('a question keeps its task, criterion, selected text or journal decision when the view changes', () => {
  const spec = new Spec(example()), nav = new Navigation(spec);
  const file = '/project/sdd/changes/orders/spec.md';
  assert.equal(topic(requestContext(file)), 'Вся спецификация');
  nav.select('TASK-export');
  nav.open('AC-date-range-3');
  const context = requestContext(file, nav);
  const selection = requestContext(file, nav, {page: 'REQ-date-range', text: 'отчёт', acceptance: 'AC-date-range-1'});
  nav.open('J-2');
  const journal = requestContext(file, nav, {page: 'REQ-date-range', text: 'Другая страница'});
  nav.select('REQ-mail');
  assert.deepEqual(context, {file, source: 'spec.md', title: 'Выбор периода', section: 'REQ-date-range',
    acceptance: 'AC-date-range-3', from: 'TASK-export', criterion: 'Отказ при неверных датах.'});
  assert.equal(topic(context), 'TASK-export  →  REQ-date-range  →  AC-date-range-3');
  assert.equal(selection.quote, 'отчёт');
  assert.equal(selection.acceptance, 'AC-date-range-1');
  assert.equal(selection.criterion, 'Скачать отчёт.');
  assert.deepEqual(journal, {file, source: 'state/journal.jsonl', title: 'Уточнение', section: 'J-2',
    question: 'Q-1', from: 'TASK-export', via: ['AC-date-range-3']});
  assert.equal(topic(journal), 'TASK-export  →  AC-date-range-3  →  J-2  →  Q-1');
  const question = promptFor(context, 'Почему?');
  assert.match(question, /без изменения файлов/);
  for (const fragment of [file, topic(context), context.title, context.criterion, 'Почему?'])
    assert.ok(question.includes(fragment));
  assert.ok(promptFor(selection, 'Почему?').includes('«отчёт»'));
  assert.ok(promptFor(journal, 'Почему?').includes('state/journal.jsonl'));
  assert.ok(promptFor({file}, 'С чего начать?').includes(file));
});

test('only the live process that opened the view can receive a question, even when other agents are idle', () => {
  const origin = {address: 't1', space: 'one', app: 'codex', created_ms: 100, pid: 77};
  const agent = {address: 't1', space: 'one', app: 'codex', status: 'working'};
  const other = {...agent, address: 't2', status: 'idle'};
  const terminal = {address: 't1', state: 'live', status: 'idle', created_ms: 100, pid: 77};
  const agents = [other, agent], terminals = [terminal, {...terminal, address: 't2'}];
  const recipient = {address: 't1', status: 'working'};
  assert.deepEqual(openingAgent(origin, 'one', agents, terminals), recipient);
  assert.deepEqual(openingAgent(origin, 'one', agents, [{...terminal, pid: 55, foreground: {pid: 77}}]), recipient);
  for (const status of ['working', 'blocked', null])
    assert.equal(openingAgent(origin, 'one', [{...agent, status: 'idle'}], [{...terminal, status}]).status, status);
  for (const missing of [undefined, {}, {...origin, pid: null}, {...origin, created_ms: null}])
    assert.equal(openingAgent(missing, 'one', agents, terminals), undefined);
  assert.equal(openingAgent(origin, 'two', agents, terminals), undefined);
  assert.equal(openingAgent(origin, 'one', [other], terminals), undefined);
  assert.equal(openingAgent(origin, 'one', agents, []), undefined);
  for (const change of [{space: 'two'}, {app: 'pi'}, {app: null}])
    assert.equal(openingAgent(origin, 'one', [{...agent, ...change}], terminals), undefined);
  for (const change of [{state: 'finished'}, {pid: 88}, {foreground: {pid: 88}}, {created_ms: 101}])
    assert.equal(openingAgent(origin, 'one', agents, [{...terminal, ...change}]), undefined);
});

test('confirmation releases the form before the tab switch and prevents a second send', async () => {
  const calls = [], delivery = Promise.withResolvers();
  const origin = {address: 't1', space: 'one', app: 'codex', created_ms: 100, pid: 77};
  // After the tab has been seen Herdr shows idle, while hc still sees done.
  const agent = {...origin, status: 'idle'};
  const terminal = {...origin, state: 'live', status: 'done'};
  const host = {
    agent: () => openingAgent(origin, 'one', [agent], [terminal]),
    hc: args => { calls.push(args); return delivery.promise; },
    onSent: () => calls.push('release'),
    run: (...args) => calls.push(args)
  };
  const value = 'Почему такая ошибка?\n--force "адрес"';
  const context = {file: '/tmp/orders/spec.md', section: 'REQ-date-range', acceptance: 'AC-date-range-3'};
  const question = new Question(context);
  await question.send('   ', host);
  assert.deepEqual(calls, []);
  const sending = question.send(value, host);
  await question.send(value, host);
  const expected = ['send', '--json', '--', 't1', promptFor(context, value)];
  assert.deepEqual(calls, [expected]);
  terminal.status = 'working';
  delivery.resolve({code: 0});
  await sending;
  await question.send(value, host);
  assert.deepEqual(calls, [expected, 'release', ['agent.focus', {terminal: 't1'}]]);
  assert.equal(question.sent, true);
  assert.ok(!JSON.stringify(question).includes('Почему'));
});

test('idle delivery keeps the guard, reports a refusal in full and never retries automatically', async () => {
  const context = {file: '/tmp/change/spec.md'}, question = new Question(context);
  const calls = [];
  const stderr = '{"error":{"kind":"status_mismatch","hint":"nothing was typed"}}\n';
  const stdout = 'details\n' + 'я'.repeat(1500) + ' конец';
  const host = {
    agent: () => ({address: 't1', status: 'idle'}),
    hc: async args => { calls.push(args); return {code: 10, stderr, stdout}; },
    onSent: () => calls.push('release'),
    run: () => calls.push('focus')
  };
  await assert.rejects(question.send('Почему?', host), error => {
    const report = questionError(error, question.sent);
    assert.match(report.message, /Вопрос не отправлен/);
    assert.equal(report.full, report.message + '\nhc send · код выхода 10\n' + stderr + '\n' + stdout);
    return true;
  });
  assert.deepEqual(calls, [['send', '--json', '--if', 'idle', '--', 't1', promptFor(context, 'Почему?')]]);
  assert.ok(!question.sent && !question.sending);
  assert.match(questionError(Error('timeout'), false).full, /проверьте чат\.\ntimeout/);
  assert.match(questionError(Error('focus failed'), true).full, /Вопрос отправлен.*\nfocus failed/);
});

test('an unavailable agent or a failed delivery leaves the question open without switching tabs', async () => {
  const question = new Question({file: '/tmp/change/spec.md'});
  const calls = [];
  const host = {
    hc: async () => { calls.push('send'); return {code: 1, stderr: 'busy'}; },
    onSent: () => calls.push('release'),
    run: () => calls.push('focus')
  };
  for (const unavailable of [undefined, {status: 'blocked'}, {status: 'working'}])
    await assert.rejects(question.send('Зачем?', {...host, agent: () => unavailable}), /занят|завершена/);
  assert.deepEqual(calls, []);
  host.agent = () => ({address: 't1', status: 'idle'});
  await assert.rejects(question.send('Зачем?', host), /busy/);
  assert.deepEqual(calls, ['send']);
  assert.ok(!question.sent && !question.sending);
  await question.send('Зачем?', {...host, hc: async () => ({code: 0})});
  assert.deepEqual(calls, ['send', 'release', 'focus']);
});

test('loss of the session or a focus failure after delivery leaves the form closed', async () => {
  for (const lost of [true, false]) {
    let recipient = {address: 't1', status: 'idle'};
    const calls = [], question = new Question({file: '/tmp/change/spec.md'});
    const host = {
      agent: () => recipient,
      hc: async () => { calls.push('send'); if (lost) recipient = undefined; return {code: 0}; },
      onSent: () => calls.push('release'),
      run: () => { calls.push('focus'); throw Error('focus failed'); }
    };
    await assert.rejects(question.send('Зачем?', host), /недоступна|focus failed/);
    assert.equal(question.sent, true);
    await question.send('Зачем?', host);
    assert.deepEqual(calls, lost ? ['send', 'release'] : ['send', 'release', 'focus']);
  }
});

test('watch retries before directory creation, combines saves and recovers from a partial edit', async () => {
  let poll, timer, retry, watch, saving;
  const reads = [], updates = [], errors = [];
  const cx = {
    spawn: work => work(cx), notify() {},
    timer: {
      every: (_, tick) => { poll = () => tick(cx); },
      after: (_, tick) => { assert.ok(!timer); return timer = () => { timer = null; tick(cx); }; }
    },
    sleep: () => new Promise(resolve => { retry = resolve; })
  };
  const reader = follow('/change/spec.md', cx, {
    watchFolder: () => {
      if (!retry) throw Error('directory does not exist');
      watch = Promise.withResolvers();
      watch.promise.cancel = () => watch.resolve([]);
      return watch.promise;
    },
    read: () => { reads.push(true); saving = Promise.withResolvers(); return saving.promise; },
    update: raw => { updates.push(raw); return !raw; },
    failed: err => errors.push(err.message)
  });
  saving.resolve('');
  await saving.promise;
  poll();
  saving.resolve('draft');
  await saving.promise;
  retry();
  await Promise.resolve();
  const change = async path => { const event = watch; event.resolve([path]); await event.promise; };
  await change('/change/other.md');
  assert.equal(timer, undefined);
  await change('/change/tasks.md');
  await change('/change/state/journal.jsonl');
  timer();
  await change('/change/spec.md');
  timer();
  assert.equal(reads.length, 3);
  saving.reject(Error('partial'));
  await saving.promise.catch(() => {});
  assert.deepEqual(errors, ['partial']);
  assert.equal(reads.length, 4);
  saving.resolve('draft');
  await saving.promise;
  assert.deepEqual(updates, ['', 'draft', 'draft']);
  await change('/change');
  timer();
  // A click on a journal link while a document refresh is in flight
  // requests its history as soon as that read finishes.
  reader.refresh();
  assert.equal(reads.length, 5);
  saving.resolve('draft');
  await saving.promise;
  assert.equal(reads.length, 6);
  saving.resolve('with history');
  await saving.promise;
  reader.refresh();
  reader.stop();
  saving.resolve('closed');
  await saving.promise;
  assert.deepEqual(updates, ['', 'draft', 'draft', 'with history']);
});
