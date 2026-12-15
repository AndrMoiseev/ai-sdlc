import test from 'node:test';
import assert from 'node:assert/strict';
import { questionAgent, questionStore } from '../cli/internal/herdr/mods/sdd-presentation/questions.js';

const home = '/personal/herdr';
const file = '/project/deck/presentation.json';
const note = {id:'n1', slide:'delivery', context:'Доставка · Шаг 2', text:'Когда повторить?', state:{id:'ack'}};

function memory() {
  const files = new Map();
  return {
    files,
    read: async path => files.get(path) ?? null,
    write: async (path, content, previous) => {
      if ((files.get(path) ?? null) !== previous) throw Error('conflict');
      files.set(path, content);
    }
  };
}

test('без адреса просмотрщик даже не ищет агента, при отключении не выбирает соседний чат', () => {
  const idle = {address:'t1', app:'codex', space:'one', status:'idle'};
  const host = {agents:()=>[idle], focused:()=>({space:'one'})};
  assert.equal(questionAgent(undefined, {agents:assert.fail, focused:assert.fail}), undefined);
  assert.equal(questionAgent('t2',host), undefined);
  assert.equal(questionAgent('t1', {...host, focused:()=>({space:'two'})}), undefined);
  assert.equal(questionAgent('t1', {...host, focused:()=>null}), undefined);
  assert.equal(questionAgent('t1', {...host, agents:()=>[{...idle,app:null}]}), undefined);
  assert.equal(questionAgent('t1',host), idle);
});

test('после закрытия вкладки другая вкладка открывает список по пути к презентации', async () => {
  const io = memory();
  const first = questionStore(home, file, io);
  assert.deepEqual(await first.load(), []);
  assert.equal(io.files.size, 0);
  await first.add(note);
  assert.match(first.path, /^\/personal\/herdr\/data\/sdd-presentation\/questions\/[0-9a-f]{64}\.json$/);
  assert.deepEqual(await questionStore(home, file, io).load(), [note]);
  assert.deepEqual(await questionStore(home, '/other/deck/presentation.json', io).load(), []);
  assert.deepEqual(await questionStore('/other/herdr', file, io).load(), []);
});

test('правки из двух вкладок сохраняют чужие вопросы и удаляют только выбранный ID', async () => {
  const io = memory();
  const a = questionStore(home, file, io), b = questionStore(home, file, io);
  const another = {...note, id:'n2'};
  await a.add(note);
  await b.add(another);
  assert.deepEqual(await a.remove(note.id), [another]);
  const [one,two] = await Promise.allSettled([a.add(note),b.add({...note,id:'n3'})]);
  assert.equal(one.status, 'fulfilled');
  assert.match(two.reason.message, /conflict/);
  assert.deepEqual(await b.load(), [another,note]);
});

test('повреждённый и чужой файл вопросов остаются нетронутыми', async () => {
  const io = memory();
  const store = questionStore(home, file, io);
  for (const content of ['{', '[]', '{"presentation":"other","questions":[]}', JSON.stringify({presentation:file,questions:[{}]})]) {
    io.files.set(store.path, content);
    await assert.rejects(store.add(note));
    assert.equal(io.files.get(store.path), content);
  }
  io.files.clear();
  await assert.rejects(store.add({...note, text:'я'.repeat(530000)}), /заполнен/);
  assert.equal(io.files.size, 0);
});
