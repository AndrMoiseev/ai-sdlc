// Не нужен для просмотра из палитры Herdr. Запуск из терминала передаёт
// адрес текущего чата через props вкладки, вне содержимого презентации.
import { readFile, stat } from 'node:fs/promises';
import { execFileSync } from 'node:child_process';
import { basename, dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { ASSETS_DIR, MOD_NAME, readPresentation } from './mods/sdd-presentation/presentation.js';

const folder = fileURLToPath(new URL('./mods/' + MOD_NAME + '/', import.meta.url));
const command = (file, args) => execFileSync(file, args, {encoding: 'utf8', timeout: 10000}).trim();
const args = process.argv.slice(2);
const check = args[0] === '--check';
if (check) args.shift();

async function open() {
  if (args.length !== 1 || basename(args[0]) !== 'presentation.json') {
    throw new Error('Укажите путь к файлу presentation.json');
  }
  const file = resolve(args[0]);
  const dir = dirname(file);
  const schema = JSON.parse(await readFile(resolve(folder, 'presentation.schema.json'), 'utf8'));
  const presentation = await readPresentation(schema, name => readFile(resolve(dir, name), 'utf8'));
  for (const {body} of presentation.slides) {
    if (!body.image) continue;
    const path = resolve(dir, ASSETS_DIR, body.image);
    if (!(await stat(path)).isFile()) throw new Error(path + ' · ожидается файл иллюстрации');
  }
  console.log(presentation.title + ' · слайдов ' + presentation.slides.length + ' · источников ' + presentation.sources.length +
    (presentation.sddVersion ? ' · SDD ' + presentation.sddVersion : ''));
  if (check) return;
  const params = {name: presentation.title, mod: MOD_NAME, props: {file}};
  const address = process.env.HC_TERMINAL_ID;
  if (address) {
    try {
      const current = JSON.parse(command('hc', ['get', address]));
      if (current.address === address) {
        params.space = current.labels?.['herdr.space'];
        if (current.status?.app) params.props.agent = address;
      }
    } catch {
      console.warn('Чат недоступен. Вопросы можно сохранить локально.');
    }
  }
  console.log(command('herdr-app', ['do', 'tab.new', JSON.stringify(params)]));
}

open().catch(error => {
  console.error(error.message);
  if (error.slideKind) console.error('sdd presentation --instructions ' + error.slideKind);
  process.exitCode = 1;
});
