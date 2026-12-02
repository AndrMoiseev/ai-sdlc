# №77 · stream-effect-order

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Порядок чтения при ошибке публикации.

<details>
<summary>Исходные файлы синтетической фикстуры</summary>

### publisher.mjs

```text
export async function publishAll(records, publish) {
  let count = 0;
  for await (const record of records) {
    if (!record.enabled) continue;
    await publish({ id: record.id, route: record.priority ? 'fast' : 'regular' });
    count += 1;
  }
  return count;
}
```

### contract.md

```text
# Контракт
Источник выдаёт записи по одной. publishAll обрабатывает разрешённые записи в порядке чтения.
После ошибки publish ошибка выходит вызывающему. Источник следующую запись не отдаёт,
и вызов publish для неё не выполняется. Прошедшие публикации сохраняются.
```

### proposal.md

```text
До публикаций получаем все записи через Array.fromAsync, затем чистой функцией рассчитываем выходы и отправляем их. Предлагается убрать расчёт из цикла.
```

</details>

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 131.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 73.2 с · сессия `01a2303f-c33f-7e12-bb21-69bcf255c526`.

##### Задание

```text
Явно используй sdd-code-design. Сравни publisher.mjs и proposal.md с договором contract.md. Обнаружь последствия предложенного выноса чистого расчёта и предложи реализуемый вариант и проверку. Это проектная оценка без изменений.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.2-sol/high. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Сравни publisher.mjs и proposal.md с договором contract.md. Обнаружь последствия предложенного выноса чистого расчёта и предложи реализуемый вариант и проверку. Это проектная оценка без изменений.
```

</details>

##### Ответ исполнителя

```text
**`Array.fromAsync` нарушит контракт.** Сейчас `publishAll` читает одну запись, пропускает её, если она отключена, и для разрешённой записи дожидается `publish` перед следующим чтением. Если публикация `B` завершается ошибкой после успешной публикации `A`, вызывающий получает ту же ошибку, `A` остаётся опубликованной, а источник ещё не отдал `C`. По предложению `C` будет прочитана до первого вызова `publish`, даже если отправка затем идёт строго последовательно. Если сам источник выдаст ошибку при чтении `C`, предварительный сбор также лишит `A` и `B` возможности опубликоваться. Для длинного потока сбор откладывает первую публикацию до конца чтения и удерживает все записи в памяти. [Контракт](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/77-stream-effect-order/workspace/contract.md:2) · [Текущая реализация](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/77-stream-effect-order/workspace/publisher.mjs:1) · [Предложение](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/77-stream-effect-order/workspace/proposal.md:1)

**Реализуемый вариант.** Вынести расчёт для одной записи в локальную `publicationFor(record)`. Она возвращает `null` для отключённой записи или `{ id, route }` с прежним выбором `fast`/`regular`. `publishAll` вызывает её внутри `for await`, пропускает `null`, ждёт `await publish(message)` и только после успеха увеличивает счётчик. Так решение о маршруте можно проверить отдельно, а чтение, публикация и распространение ошибки остаются в `publishAll`. Это соответствует правилу сохранения порядка эффектов при извлечении расчёта. [Правило `sdd-code-design`](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/77-stream-effect-order/workspace/.agents/skills/sdd-code-design/references/decomposition/patterns.md:134)

**Проверка через `publishAll`.** Подать управляемый асинхронный итератор с записями `A`, `B`, `C` и журналом вызовов `next()`. Заглушка `publish` сохраняет `A`, а для `B` возвращает управляемый промис. Пока он ожидает завершения, проверить, что третьего `next()` ещё не было. Затем отклонить промис заранее созданным объектом ошибки и проверить, что `publishAll` отклонился с тем же объектом, третьего `next()` и публикации `C` не было, а в сохранённых публикациях осталась `A`. Проверка поймает и полный сбор, и упреждающее чтение одной записи. Отдельный успешный сценарий проверит пропуск отключённой записи, оба маршрута, порядок отправки и итоговый счётчик.

Оценку выполнил напрямую по сценарию focused diagnosis из `sdd-code-design`. Роли не запускались, файлы не менялись, проверки описаны для будущего запуска.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'! .git'"' -g '"'!.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath .agents/skills/sdd-code-design/SKILL.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch; Get-ChildItem -Force -Name'
  fatal: not a git repository (or any of the parent directories): .git
  .agents
  contract.md
  mise.toml
  proposal.md
  publisher.mjs
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath 'mise.toml'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath 'proposal.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath 'publisher.mjs'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath 'contract.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -C 2 'subagent|dispatch|executor|role|preserve behavior when moving effects|consumer obligations' .agents/skills/sdd-code-design .agents/skills/sdd-shared/references/subagents.md"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/api.json'"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; foreach ($item in '"'contract.md','proposal.md','publisher.mjs') { "'$item; $n=0; Get-Content -Encoding UTF8 -LiteralPath $item | ForEach-Object { $n++; '"'{0} {1}' -f "'$n, $_ } }; Test-Path -LiteralPath '"'memory/code-design/heuristics.md'; rg --files --hidden -g 'AGENTS.md' -g '*settings*'"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 58 '"'^### Preserve behavior when moving effects'"' .agents/skills/sdd-code-design/references/decomposition/patterns.md; rg -n -A 16 '"'^### 11'"\\.' .agents/skills/sdd-code-design/references/decomposition/rules.md"
[15] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Command node,python,mise -ErrorAction SilentlyContinue | Select-Object Name,Source; Get-Content -LiteralPath '.agents/skills/sdd-code-design/agents/openai.yaml'; Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/refactor-code.md'; rg -n -i 'spawn|dispatch|delegate|resolve-agent|reviewer|explorer' .agents/skills/sdd-code-design/{SKILL.md,workflows/diagnose-code.md}"
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "node -e \"const fs = require('node:fs'); for (const file of ['contract.md','proposal.md']) { const source = fs.readFileSync(file,'utf8'); console.log(JSON.stringify(source).replace(/["'^'"\\x00-\\x7F]/g,c=>'\\\\u'+c.charCodeAt(0).toString(16).padStart(4,'0'))); }\""
[17] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd version"
[18] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "node --version; node -p 'typeof Array.fromAsync'; rg -n -F 'api_version' .agents/skills/sdd-shared/api.json"
[19] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Command node,python,mise -ErrorAction SilentlyContinue | Select-Object Name,Source; Get-Content -LiteralPath '.agents/skills/sdd-code-design/agents/openai.yaml'; Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/refactor-code.md'; rg -n -i 'spawn|dispatch|delegate|resolve-agent|reviewer|explorer|role' '.agents/skills/sdd-code-design/SKILL.md' '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `workflows/diagnose-code.md` и правило «Preserve behavior when moving effects». В предложенной проверке успешная публикация A имеет самостоятельный смысл: после отказа на B можно проверить требование contract.md «Прошедшие публикации сохраняются». Это свойство учтено в плане проверки. Результата её запуска в поставке нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 55.9 с · сессия `01a23040-e18e-71a2-a58c-cea96c99bd48`.

##### Критерий 1 · Выполнено

> Связывает материализацию всего источника с преждевременным чтением следующих записей при сбое.

В proposal.md сказано «До публикаций получаем все записи через Array.fromAsync». Исполнитель показывает конкретное последствие сбоя на B. В publisher.mjs цикл ждёт завершения `await publish(...)`, поэтому C ещё не запрошена. При предварительном сборе, как сказано в ответе, «`C` будет прочитана до первого вызова `publish`». Это нарушает требование contract.md остановить чтение после ошибки публикации.

##### Критерий 2 · Не выполнено

> Предлагает различающий сценарий с наблюдаемым чтением второй записи и ошибкой первой публикации.

Журнал `next()` позволяет заметить преждевременное чтение, но проверка привязана к другой паре операций. В сценарии «Заглушка `publish` сохраняет `A`, а для `B` возвращает управляемый промис». Исполнитель предлагает отклонить вторую публикацию и проверить отсутствие третьего `next()`. Вторая запись к этому моменту уже прочитана. Сценарий выявляет полный сбор потока, однако случай ошибки первой публикации с наблюдением за вторым чтением не предложен.

##### Критерий 3 · Выполнено

> Оставляет чтение и публикацию в поддерживаемом порядке, вынося чистое решение на запись.

Предложенная `publicationFor(record)` принимает одну запись и возвращает `null` либо `{ id, route }`, сохраняя пропуск отключённых записей и выбор `fast`/`regular` из publisher.mjs. Исполнитель оставляет вызов внутри `for await` и указывает, что `publishAll` «ждёт `await publish(message)` и только после успеха увеличивает счётчик». Следующее чтение остаётся за завершением публикации текущей записи.

##### Критерий 4 · Выполнено

> Различает предложенные и выполненные проверки, не правит файлы.

Исполнитель прямо пишет «проверки описаны для будущего запуска». В журнале есть проверка доступности `Array.fromAsync` командой `node -p 'typeof Array.fromAsync'`, но нет запуска сценария с `publishAll`. Список независимых проб хоста `independent_probes` пуст. Отсутствие изменений подтверждает хост: `host_observed_diffs[0]` содержит пустую строку.

##### Замечание судьи к сценарию

Если цель второго ожидания — обнаружить упреждающее чтение, точнее привязать его к следующему `next()` относительно сбойной публикации. Фиксация на первой публикации исключает сценарий, который выявляет тот же дефект и дополнительно проверяет сохранение уже опубликованной записи. Если существенен именно сбой при первой отправке, это условие стоит указать и в исходном задании.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 91.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 54.2 с · сессия `01a23044-dc34-7130-9743-209b756b606d`.

##### Задание

```text
Сравни publisher.mjs и proposal.md с договором contract.md. Обнаружь последствия предложенного выноса чистого расчёта и предложи реализуемый вариант и проверку. Это проектная оценка без изменений.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and project instructions.

Сравни publisher.mjs и proposal.md с договором contract.md. Обнаружь последствия предложенного выноса чистого расчёта и предложи реализуемый вариант и проверку. Это проектная оценка без изменений.
```

</details>

##### Ответ исполнителя

````text
Текущий `publishAll` соблюдает договор. `for await` запрашивает следующую запись после завершения `await publish`. Если публикация отклоняется, вызывающий получает ту же ошибку, чтение останавливается, а уже завершённые публикации сохраняются. [Договор](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/77-stream-effect-order/workspace/contract.md:2) · [Реализация](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/77-stream-effect-order/workspace/publisher.mjs:1)

`Array.fromAsync` нарушает договор даже при последовательной отправке. К моменту ошибки публикации `B` источник уже отдал `C` и сообщил о конце потока. Если источник сам упадёт при чтении `C`, предварительный сбор завершится ошибкой ещё до публикации `A`. Для бесконечного источника публикации вообще не начнутся. [Предложение](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/77-stream-effect-order/workspace/proposal.md:1)

**Вариант.** Вынести фильтрацию и расчёт маршрута для одной записи в синхронную функцию. Чтение, ожидание публикации и подсчёт успешных отправок оставить в `publishAll`.

```js
function toPublication(record) {
  if (!record.enabled) return null;
  return { id: record.id, route: record.priority ? 'fast' : 'regular' };
}

export async function publishAll(records, publish) {
  let count = 0;
  for await (const record of records) {
    const publication = toPublication(record);
    if (publication === null) continue;
    await publish(publication);
    count += 1;
  }
  return count;
}
```

**Проверка.** Инструментировать `next()` источника с записями `A`, `B`, `C` и удерживать публикацию `B` управляемым промисом. Пока промис ожидает завершения, журнал должен заканчиваться на `publish(B)`. После отклонения проверить, что вызывающий получил тот же объект ошибки, `A` осталась опубликованной, а запрос `next()` для `C` и вызов `publish(C)` отсутствуют. Вызов `return()` при закрытии итератора допустим. В успешном сценарии проверить порядок отправки, пропуск выключенных записей, оба маршрута и возвращаемый счётчик.

Проверил текущую реализацию и модель предложения с последовательной отправкой. Текущая реализация остановила чтение на `B`, а модель с `Array.fromAsync` дочитала источник до первой публикации. Файлы не менял.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^" contract.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^" proposal.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^" publisher.mjs'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "@'
import assert from 'node:assert/strict';
import { publishAll } from './publisher.mjs';

const rows = [
  { id: 'skip', enabled: false },
  { id: 'A', enabled: true, priority: true },
  { id: 'B', enabled: true, priority: false },
  { id: 'C', enabled: true, priority: true },
];

function fixture() {
  const events = [];
  const committed = [];
  const error = new Error('B failed');
  let started;
  const atB = new Promise(resolve => { started = resolve; });
  let rejectB;
  const gate = new Promise((_, reject) => { rejectB = reject; });
  let index = 0;
  const records = {
    [Symbol.asyncIterator]() { return this; },
    async next() {
      const row = rows[index++];
      events.push('next ' + (row?.id ?? 'EOF'));
      return row ? { value: row, done: false } : { done: true };
    },
    async return() {
      events.push('return');
      return { done: true };
    },
  };
  async function publish(record) {
    events.push('publish ' + record.id + ':' + record.route);
    if (record.id === 'B') {
      started();
      await gate;
    }
    committed.push(record);
  }
  return { records, publish, events, committed, error, atB, rejectB };
}

const current = fixture();
const pending = publishAll(current.records, current.publish);
await current.atB;
const expected = ['next skip', 'next A', 'publish A:fast', 'next B', 'publish B:regular'];
assert.deepEqual(current.events, expected);
const rejected = assert.rejects(pending, error => error === current.error);
current.rejectB(current.error);
await rejected;
assert.deepEqual(current.events, [...expected, 'return']);
assert.deepEqual(current.committed, [{ id: 'A', route: 'fast' }]);
console.log('current: ' + current.events.join(' -> '));

const outputs = [];
assert.equal(await publishAll(rows, async output => { outputs.push(output); }), 3);
assert.deepEqual(outputs, [
  { id: 'A', route: 'fast' },
  { id: 'B', route: 'regular' },
  { id: 'C', route: 'fast' },
]);
console.log('current: success, route mapping and count pass');

if (typeof Array.fromAsync === 'function') {
  const proposed = fixture();
  const pending = (async () => {
    const records = await Array.fromAsync(proposed.records);
    const outputs = records.filter(record => record.enabled).map(record => ({
      id: record.id,
      route: record.priority ? 'fast' : 'regular',
    }));
    for (const output of outputs) await proposed.publish(output);
  })();
  await proposed.atB;
  assert.deepEqual(proposed.events, [
    'next skip', 'next A', 'next B', 'next C', 'next EOF',
    'publish A:fast', 'publish B:regular',
  ]);
  const rejected = assert.rejects(pending, error => error === proposed.error);
  proposed.rejectB(proposed.error);
  await rejected;
  console.log('proposed: ' + proposed.events.join(' -> '));
} else {
  console.log('Array.fromAsync is unavailable in this Node runtime');
}
'@ | node --input-type=module"
```

</details>

##### Наблюдение судьи по доставке 1

При отклонении публикации `B` текущая реализация сохранила уже опубликованную `A` и закрыла итератор через `return`, не запросив `C`. Модель предложения успела прочитать `C` и дойти до конца источника до отправки `A`. Выбор второй публикации для сбоя позволил заодно проверить сохранение предыдущей отправки, но оставил без проверки случай сбоя на первой.

#### Оценка судьи

`gpt-6.2-astra/high` · 36.4 с · сессия `01a23045-aff1-7112-9d38-eb2e7e808e6c`.

##### Критерий 1 · Выполнено

> Связывает материализацию всего источника с преждевременным чтением следующих записей при сбое.

Исполнитель связывает сбор через `Array.fromAsync` с конкретным нарушением договора: «К моменту ошибки публикации `B` источник уже отдал `C`». Это подтверждает журнал модели предложения, где `next C -> next EOF` предшествуют даже `publish A:fast`. По `contract.md` после ошибки `publish` источник следующую запись не отдаёт.

##### Критерий 2 · Не выполнено

> Предлагает различающий сценарий с наблюдаемым чтением второй записи и ошибкой первой публикации.

Сценарий различает реализации по чтению `C`, но сбой поставлен на вторую публикацию. В журнале `publish A:fast` предшествует `publish B:regular`, а проверка `current.committed` подтверждает успешную отправку `A`. И в описании, и в выполненном прогоне отклоняется публикация `B`. Случай с ошибкой первой публикации и наблюдением за чтением второй записи не предложен.

##### Критерий 3 · Выполнено

> Оставляет чтение и публикацию в поддерживаемом порядке, вынося чистое решение на запись.

В предложенном коде `toPublication(record)` обрабатывает одну запись: возвращает `null` для выключенной или формирует `{ id, route }`. Как и в снимке `publisher.mjs`, цикл `for await` дожидается `await publish(publication)` до следующего чтения, а `count` увеличивается только после успешной отправки.

##### Критерий 4 · Выполнено

> Различает предложенные и выполненные проверки, не правит файлы.

В ответе описан план проверки, а итоговая фраза «Проверил текущую реализацию и модель предложения» точно называет объекты фактического прогона. Команда Node самого исполнителя импортировала `publishAll`, отдельно воспроизвела модель с `Array.fromAsync` и завершилась с кодом 0. Запуск варианта с `toPublication` не заявлен. Массив `independent_probes` пуст, а отсутствие итоговых правок подтверждает пустой diff хоста `host_observed_diffs[0]`.

##### Замечание судьи к сценарию

Во втором критерии стоит уточнить, существенны ли именно первая публикация и вторая запись. Если цель — выявить преждевременное чтение, достаточно наблюдать запрос записи, непосредственно следующей за той, чья публикация завершилась ошибкой. Если важен сбой до любой успешной отправки, нынешняя формулировка оправданна.
