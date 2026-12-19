import { Buffer } from 'buffer';
import { createHash } from 'crypto';
import { join, resolve } from 'path';
import { MOD_NAME } from './presentation.js';

// Do not discover a chat on the viewer's behalf, even when another agent
// is idle in the same space. Only the opening terminal can be the recipient.
export function questionAgent(address, {agents, focused}) {
  if (!address) return;
  const space = focused()?.space;
  if (space) return agents().find(a => a.address === address && a.space === space && a.app);
}

// Herdr scopes localStorage to a tab's props. Personal notes follow the
// presentation file across the palette, CLI and different chat sessions.
export function questionStore(home, file, {read, write}) {
  const presentation = resolve(file);
  const key = createHash('sha256').update(presentation).digest('hex');
  const path = join(home, 'data', MOD_NAME, 'questions', key + '.json');

  async function update(edit) {
    // Always start from disk. The caller passes this snapshot back to
    // Herdr's conditional write so concurrent edits cannot erase each other.
    const previous = await read(path);
    const data = previous === null ? {presentation, questions: []} : JSON.parse(previous);
    if (data?.presentation !== presentation || !Array.isArray(data.questions) ||
        data.questions.some(q => !q || ['id','slide','context','text'].some(k => typeof q[k] !== 'string'))) {
      throw new Error('Проверьте файл вопросов. Данные не изменены.');
    }
    if (edit) {
      data.questions = edit(data.questions);
      const content = JSON.stringify(data, null, 2) + '\n';
      // Herdr readTextFile only reads files up to 1 MiB.
      if (Buffer.from(content).length > 1024 * 1024) {
        throw new Error('Файл вопросов заполнен. Экспортируйте записи в Markdown и удалите ненужные.');
      }
      await write(path, content, previous);
    }
    return data.questions;
  }

  return {
    path,
    load: () => update(),
    add: note => update(notes => [...notes, note]),
    remove: id => update(notes => notes.filter(note => note.id !== id))
  };
}
