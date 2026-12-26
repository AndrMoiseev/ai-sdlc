import {dirname} from 'path';

export const repository = 'AndrMoiseev/ai-sdlc';
export const kinds = ['Проблема', 'Идея', 'Вопрос'];
export const diagramImage = 'diagram.png';

export async function showFeedbackFile(path, {platform, exec}) {
  const run = async (command, args) => {
    try {
      return (await exec(command, args, {timeout: 5000})).code === 0;
    } catch {
      return false;
    }
  };
  // Herdr's fs only reads granted roots. The CLI saves attachments in the OS temp directory.
  if (!path.startsWith('/') || !await run('test', ['-f', path])) {
    throw Error('Файл не найден. Возможно, его переместили или удалили.');
  }
  if (platform === 'macos' && await run('open', ['-R', path])) return;
  if (platform === 'linux') {
    // ShowItems takes an array of file URIs. dbus-send splits array values on commas.
    const uri = 'file://' + path.split('/').map(encodeURIComponent).join('/');
    if (await run('dbus-send', [
      '--session', '--print-reply', '--reply-timeout=3000', '--dest=org.freedesktop.FileManager1',
      '/org/freedesktop/FileManager1', 'org.freedesktop.FileManager1.ShowItems', 'array:string:' + uri, 'string:'
    ])) return;
    // Desktops without ShowItems can still open the containing directory.
    if (await run('xdg-open', [dirname(path)])) return;
  }
  throw Error('Не удалось открыть файловый менеджер. Скопируйте путь к файлу и вставьте его в окно выбора файла.');
}

function diagnostic(error, file) {
  if (!error) return '';
  let message = String(error);
  if (file) message = message.replaceAll(file, file.split('/').at(-1));
  // A reader error can include other absolute paths, including spaces.
  return message.replace(/(^|[\s:=("'`])\/[^\n]*/gm, '$1[путь скрыт]').slice(0, 2000);
}

export class Feedback {
  constructor(mod, {file, selection, error, diagram}) {
    this.mod = mod;
    this.file = file;
    this.diagram = diagram;
    this.kind = kinds[0];
    this.version = '';
    this.includeVersion = true;
    this.includeContext = false;
    this.details = [
      {label: 'Текущий вид', text: selection},
      {label: 'Ошибка загрузки', text: diagnostic(error, file)}
    ].filter(part => part.text);
    this.excluded = new Set();
    this.zip = false;
  }

  // Keep exclusions across toggles within this draft. A new draft always
  // starts with consent off and nothing excluded.
  selected(name) { return this.includeContext && !this.excluded.has(name); }

  select(name, checked) {
    if (checked) this.excluded.delete(name);
    else this.excluded.add(name);
  }

  get files() {
    return (this.snapshot?.files ?? []).filter(file => this.selected(file.name));
  }

  // The PNG stays separate even when the YAML goes in a ZIP.
  get documents() {
    return this.files.filter(file => file.name !== diagramImage);
  }

  get needsZip() {
    const files = this.documents;
    return files.some(file => file.name.startsWith('assets/')) ||
      files.reduce((total, file) => total + file.size + file.name.length + 80, 0) > 48000;
  }

  request(value) {
    const message = value.trim();
    if (!message) throw Error('Опишите проблему, идею или вопрос.');
    const summary = Array.from(message.split('\n')[0]).slice(0, 96).join('');
    const title = '[' + this.mod + '] ' + this.kind + ' · ' + summary;
    const lines = [message];
    if (this.includeVersion && this.version) lines.push('Версия мода и SDD CLI · ' + this.version);
    for (const {label, text} of this.details) {
      if (this.selected(label)) lines.push(label + '\n\n    ' + text.replaceAll('\n', '\n    '));
    }
    const files = this.files;
    return {title, body: lines.join('\n\n'), files, archive: !!this.documents.length && (this.zip || this.needsZip)};
  }

  async send(value, publish) {
    if (this.sending || this.result) return;
    const request = this.request(value);
    this.sending = true;
    try {
      this.result = await publish(request);
    } finally {
      this.sending = false;
    }
  }
}
