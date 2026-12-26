import test from 'node:test';
import assert from 'node:assert/strict';
import {openingAgent, Question, questionError} from './shared/agent.js';

const prompt = value => 'Вопрос из Herdr\n' + value;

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
  const question = new Question(prompt);
  await question.send('   ', host);
  assert.deepEqual(calls, []);
  const sending = question.send(value, host);
  await question.send(value, host);
  const expected = ['send', '--json', '--', 't1', prompt(value)];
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
  const question = new Question(prompt);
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
  assert.deepEqual(calls, [['send', '--json', '--if', 'idle', '--', 't1', prompt('Почему?')]]);
  assert.ok(!question.sent && !question.sending);
  assert.match(questionError(Error('timeout'), false).full, /проверьте чат\.\ntimeout/);
  assert.match(questionError(Error('focus failed'), true).full, /Вопрос отправлен.*\nfocus failed/);
});

test('an unavailable agent or a failed delivery leaves the question open without switching tabs', async () => {
  const question = new Question(prompt);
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
    const calls = [], question = new Question(prompt);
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
