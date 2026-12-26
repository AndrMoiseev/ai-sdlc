import test from 'node:test';
import assert from 'node:assert/strict';
import {Feedback, showFeedbackFile} from './shared/feedback.js';

const context = {
  file: '/home/user/closed project/spec.md',
  selection: 'Требования › REQ-order › AC-order-1',
  error: 'Ошибка в /home/user/closed project/spec.md\nopen /private/other file'
};
const files = ['spec.md', 'design.md', 'tasks.md', 'context.md'].map(name => ({name, size: 800, hash: 'hash'}));

test('контекст выключен до согласия, первое включение выбирает все файлы и весь видимый контекст', () => {
  const f = new Feedback('sdd-spec', context);
  f.version = '0.2.0';
  f.snapshot = {files};
  const initial = f.request('  Не вижу критерий  ');
  assert.deepEqual(initial, {
    title: '[sdd-spec] Проблема · Не вижу критерий',
    body: 'Не вижу критерий\n\nВерсия мода и SDD CLI · 0.2.0', files: [], archive: false
  });
  f.includeContext = true;
  const all = f.request('Не вижу критерий');
  assert.deepEqual(all.files, files);
  assert.match(all.body, /REQ-order.*AC-order-1/);
  assert.match(all.body, /Ошибка в spec.md/);
  assert.doesNotMatch(all.body, /home|closed|private|other file/);
  assert.equal(all.archive, false);
  f.select('design.md', false);
  f.select('Ошибка загрузки', false);
  f.zip = true;
  const some = f.request('Не вижу критерий');
  assert.deepEqual(some.files.map(file => file.name), ['spec.md', 'tasks.md', 'context.md']);
  assert.ok(some.archive);
  assert.doesNotMatch(some.body, /Ошибка/);
  f.includeContext = false;
  assert.deepEqual(f.request('Не вижу критерий'), initial);
  f.includeContext = true;
  assert.deepEqual(f.request('Не вижу критерий'), some);
  const next = new Feedback('sdd-spec', context);
  assert.equal(next.includeContext, false);
  assert.equal(next.excluded.size, 0);
});

test('режим ZIP зависит только от оставшихся файлов, без выбора остаётся одно сообщение', () => {
  const f = new Feedback('sdd-presentation', {});
  f.kind = 'Идея';
  f.version = 'dev';
  f.includeVersion = false;
  f.includeContext = true;
  f.snapshot = {files: [{name: 'presentation.json', size: 200}, {name: 'assets/a.png', size: 5}, {name: 'b.json', size: 60000}]};
  const send = () => f.request('Идея\nПодробности');
  assert.ok(send().archive);
  f.select('b.json', false);
  assert.ok(send().archive);
  f.select('assets/a.png', false);
  assert.equal(send().archive, false);
  f.select('presentation.json', false);
  assert.deepEqual(send(), {title: '[sdd-presentation] Идея · Идея', body: 'Идея\nПодробности', files: [], archive: false});
});

test('при ошибке можно повторить вручную, во время отправки и после успеха дублей нет', async () => {
  const f = new Feedback('sdd-modules', {file: '/repo/modules.yaml'});
  const attempts = [], pending = Promise.withResolvers();
  const publish = request => { attempts.push(request); return pending.promise; };
  await assert.rejects(f.send('  ', publish), /Опишите/);
  const sent = f.send('Проверка', publish);
  await f.send('Ещё раз', publish);
  pending.reject(Error('gh'));
  await assert.rejects(sent, /gh/);
  assert.equal(attempts.length, 1);
  assert.equal(f.sending, false);
  assert.doesNotMatch(JSON.stringify(attempts), /repo|yaml/);
  await f.send('Проверка', request => { attempts.push(request); return {url: 'issue'}; });
  await f.send('Дубликат', publish);
  assert.equal(attempts.length, 2);
  assert.equal(f.result.url, 'issue');
});

test('снимок схемы выбирается отдельно от modules.yaml и не требует ZIP', () => {
  const f = new Feedback('sdd-modules', {file: '/repo/modules.yaml', diagram: true});
  const png = {name: 'diagram.png', size: 230000, hash: 'screenshot'};
  const yaml = {name: 'modules.yaml', size: 600, hash: 'declaration'};
  f.snapshot = {files: [png, yaml]};
  const request = () => f.request('Наложение стрелок');
  assert.deepEqual(request().files, []);
  f.includeContext = true;
  assert.deepEqual(request().files, [png, yaml]);
  assert.equal(request().body, 'Наложение стрелок');
  assert.equal(request().archive, false);
  f.zip = true;
  assert.equal(request().archive, true);
  f.select(yaml.name, false);
  assert.deepEqual(request().files, [png]);
  assert.equal(request().archive, false);
  f.select(png.name, false);
  f.select(yaml.name, true);
  assert.deepEqual(request().files, [yaml]);
  f.includeContext = false;
  assert.deepEqual(request().files, []);
});

const archive = '/tmp/Я, #1%/sdd-feedback-23.zip';
const picture = '/tmp/Я, #1%/sdd-feedback-24.png';

test('файловый менеджер получает выбранный PNG или ZIP, включая спецсимволы в пути', async () => {
  const calls = [];
  const host = {
    exec: async (command, args) => { calls.push([command, args]); return {code: 0}; }
  };
  await showFeedbackFile(picture, {...host, platform: 'macos'});
  await showFeedbackFile(archive, {...host, platform: 'linux'});
  assert.equal(calls.length, 4);
  assert.deepEqual(calls[0], ['test', ['-f', picture]]);
  assert.deepEqual(calls[1], ['open', ['-R', picture]]);
  assert.deepEqual(calls[2], ['test', ['-f', archive]]);
  assert.equal(calls[3][0], 'dbus-send');
  assert.deepEqual(calls[3][1].slice(-3), [
    'org.freedesktop.FileManager1.ShowItems', 'array:string:file:///tmp/%D0%AF%2C%20%231%25/sdd-feedback-23.zip', 'string:'
  ]);
});

test('без поддержки выделения в Linux открывается только папка с архивом', async () => {
  const calls = [];
  const exec = async (command, args) => {
    calls.push([command, args]);
    return {code: command === 'dbus-send' ? 1 : 0};
  };
  await showFeedbackFile(archive, {platform: 'linux', exec});
  assert.equal(calls.length, 3);
  assert.deepEqual(calls[2], ['xdg-open', ['/tmp/Я, #1%']]);
});

test('для удалённого ZIP и недоступного файлового менеджера форма сообщает причину', async () => {
  const calls = [];
  const host = {
    platform: 'linux',
    exec: async (command, args) => {
      calls.push(command);
      if (command === 'test') return {code: args[1] === picture ? 0 : 1};
      throw Error('ENOENT');
    }
  };
  await assert.rejects(showFeedbackFile(archive, host), /Файл не найден/);
  assert.deepEqual(calls, ['test']);
  await assert.rejects(showFeedbackFile(picture, host), /Скопируйте путь к файлу/);
  assert.deepEqual(calls, ['test', 'test', 'dbus-send', 'xdg-open']);
});
