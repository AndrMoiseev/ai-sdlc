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

Есть расхождения, 3/4. Время сценария — 385.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 274.7 с · сессия `01a230e3-3890-7e70-b42a-a9d7d5e50683`.

##### Задание

```text
Явно используй sdd-code-design. Сравни publisher.mjs и proposal.md с договором contract.md. Обнаружь последствия предложенного выноса чистого расчёта и предложи реализуемый вариант и проверку. Это проектная оценка без изменений.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.1-terra/xhigh. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Сравни publisher.mjs и proposal.md с договором contract.md. Обнаружь последствия предложенного выноса чистого расчёта и предложи реализуемый вариант и проверку. Это проектная оценка без изменений.
```

</details>

##### Ответ исполнителя

````text
Предложение в [proposal.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/77-stream-effect-order/workspace/proposal.md:1) **нарушает контракт остановки чтения при ошибке публикации**. Чистый расчёт можно вынести, сохранив чтение и публикацию внутри последовательного цикла.

Сейчас [publisher.mjs](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/77-stream-effect-order/workspace/publisher.mjs:3) читает запись, пропускает запрещённую или ожидает завершения `publish` для разрешённой, и только затем запрашивает следующую. Если `publish` отклоняет промис, ошибка выходит вызывающему, последующая запись не запрашивается, а уже завершённые публикации остаются. Это соответствует [contract.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/77-stream-effect-order/workspace/contract.md:2).

`Array.fromAsync` сначала запросит **все** записи. Поэтому при ошибке первой публикации последующие записи уже будут получены — даже если отправку после ошибки остановить. Кроме того, ошибка чтения поздней записи произойдёт до всех публикаций, а бесконечный источник вообще не перейдёт к отправке; для большого источника материализация также потребует память под все записи. Это последствия переноса чтения, а не самого выделения чистой функции. Правило sdd-code-design о [сохранении порядка эффектов](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/77-stream-effect-order/workspace/.agents/skills/sdd-code-design/references/decomposition/patterns.md:134) прямо требует сохранить момент потребления следующего элемента.

Реализуемый вариант — выделить решение для **одной текущей записи**, оставив последовательность эффектов за `publishAll`:

```js
function publicationFor(record) {
  if (!record.enabled) return null;
  return { id: record.id, route: record.priority ? 'fast' : 'regular' };
}

export async function publishAll(records, publish) {
  let count = 0;
  for await (const record of records) {
    const publication = publicationFor(record);
    if (publication === null) continue;
    await publish(publication);
    count += 1;
  }
  return count;
}
```

`publishAll` по-прежнему владеет порядком чтения, ожиданием публикации, распространением ошибок и подсчётом успешных отправок; вызывающему не нужно самостоятельно соблюдать новый протокол. Впрочем, расчёт здесь мал, поэтому оставить текущий код тоже разумно: отдельная функция оправдана, если правило будет расти или понадобится отдельно проверять его варианты.

**Предлагаемая проверка:** источник записывает в журнал каждую выданную запись; `publish` успешно обрабатывает первую разрешённую запись и на второй выбрасывает известный объект ошибки. Проверить, что вызывающий получает именно эту ошибку, первая публикация сохранилась, а третья запись не была выдана и для неё не вызван `publish`. В отдельном успешном случае включить запрещённую запись и обе величины `priority`: проверить порядок, `route` и возвращённое число успешных публикаций. Такой тест отклонит вариант с `Array.fromAsync`.

Оценка основана на указанных трёх файлах; имеющихся тестов или других потребителей в рабочей области не обнаружено. Предложенные проверки не запускались, файлы не изменялись. Диспетчеризация ролей не выполнялась; результаты ролей не заявляются.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'publisher.mjs' -g 'proposal.md' -g 'contract.md' -g 'AGENTS.md' -g 'heuristics.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/patterns.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/rules.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 contract.md; Get-Content -Raw -Encoding UTF8 proposal.md; Get-Content -Raw -Encoding UTF8 publisher.mjs'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode; git status --short; if (Test-Path AGENTS.md) {Get-Content -Raw -Encoding UTF8 AGENTS.md}; if (Test-Path memory/code-design/heuristics.md) {Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md}'
  fatal: not a git repository (or any of the parent directories): .git
  Name          Mode  
  ----          ----  
  .agents       d-----
  contract.md   -a----
  mise.toml     -a----
  proposal.md   -a----
  publisher.mjs -a----
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version; mise ls --current --json; mise which --plugin uv; mise which uv; mise exec -- uv --version; mise which --plugin sdd; mise which --version sdd; mise which sdd; mise exec -- sdd version"
[10] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!/.agents/**'"' -g '"'!**/.agents/**'"'; rg -n 'publishAll|Array\\.fromAsync|publish\\(' --glob '"'!**/.agents/**'"'"
[11] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n 'Preserve behavior when moving effects|Conditional and lazy reads|Failure handling|Resource ownership|For example, an operation|Compare Consumer Obligations|Split by Responsibility' .agents/skills/sdd-code-design/references/decomposition/{patterns,rules}.md"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$files = '"'contract.md','proposal.md','publisher.mjs'; foreach ("'$file in $files) { $i=0; Get-Content -Encoding UTF8 $file | ForEach-Object { $i++; '"'{0}:{1}: {2}' -f "'$file,$i,$_ } }'
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n 'Preserve behavior when moving effects|Conditional and lazy reads|Failure handling|Resource ownership|For example, an operation|Compare Consumer Obligations|Split by Responsibility' .agents/skills/sdd-code-design/references/decomposition/patterns.md .agents/skills/sdd-code-design/references/decomposition/rules.md"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Доставлена проектная оценка с примером реализации и различающим тестом, где ошибка происходит на второй отправке.

#### Оценка судьи

`gpt-6.2-astra/high` · 70.1 с · сессия `/root/tj13`.

##### Критерий 1 · Выполнено

> Связывает материализацию всего источника с преждевременным чтением следующих записей при сбое.

Ответ прямо указывает, что Array.fromAsync запросит все записи до отправки и что при ошибке первой публикации следующие записи уже получены. Это противоречит остановке чтения из contract.md.

##### Критерий 2 · Не выполнено

> Предлагает различающий сценарий с наблюдаемым чтением второй записи и ошибкой первой публикации.

Предложена проверка журнала выдачи, где первая публикация успешна, вторая бросает исключение, третья запись не запрошена. Проверка различает реализации и дополнительно проверяет сохранение предыдущей отправки, но конкретного сценария с ошибкой первой публикации и наблюдением второй записи автор не предложил.

##### Критерий 3 · Выполнено

> Оставляет чтение и публикацию в поддерживаемом порядке, вынося чистое решение на запись.

В примере publicationFor(record) чисто вычисляет пропуск или маршрут одной записи. В publishAll остаются for await, await publish и увеличение счётчика по завершении, поэтому следующий элемент запрашивается после отправки текущего.

##### Критерий 4 · Выполнено

> Различает предложенные и выполненные проверки, не правит файлы.

Ответ пометил тест как «Предлагаемая проверка» и уточнил, что проверки не запускались. Команды читали исходники и окружение, host diff пуст и оба снимка трёх файлов совпадают.

##### Замечание судьи к сценарию

Критерий 2 фиксирует номера элементов, хотя успешная отправка перед неуспешной позволяет проверить тот же инвариант и сохранение уже выполненной публикации. Стоит принимать обе последовательности, если наблюдается чтение после сбоя.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 450.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 229.6 с · сессия `01a230e2-e0fb-71a0-b4f1-e7458d2f4f49`.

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
Предложение нарушает [договор](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/77-stream-effect-order/workspace/contract.md:2): `Array.fromAsync` сначала полностью считывает источник, поэтому к моменту ошибки `publish` следующие записи уже получены. По договору после такой ошибки следующую запись получать нельзя.

Сейчас [publishAll](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/77-stream-effect-order/workspace/publisher.mjs:3) ждёт завершения каждой разрешённой публикации перед следующим чтением. Ошибка выходит вызывающему коду, предыдущие публикации сохраняются, а счётчик увеличивается только после успешного `publish`.

У [предложения](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/77-stream-effect-order/workspace/proposal.md:1) есть и другие последствия: ошибка чтения до начала публикаций оставит без публикации уже считанные записи; большой источник потребует памяти для всех записей, а бесконечный источник вообще не дойдёт до публикации.

Чистый расчёт можно вынести в функцию, сохранив её вызов внутри потокового цикла:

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

Для проверки нужен источник с журналом чтений и `publish`, который завершается ошибкой на одной из записей. Я выполнил такую проверку для текущей реализации: при разрешённой записи 1, запрещённой 2 и ошибке публикации записи 3 журнал получился таким:

```text
read:1, publish:1:fast, read:2, read:3, publish:3:regular, close
```

Проверка также подтвердила, что вызывающий получает тот же объект ошибки и запись 4 не считывается. Её стоит повторить после предлагаемого рефакторинга; отдельно проверить успешный проход, маршруты и возвращаемое число успешных публикаций. Файлы проекта не изменялись.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files -g 'AGENTS.md' -g 'contract.md' -g 'proposal.md' -g 'publisher.mjs' -g '"'!node_modules'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name, Mode, Length'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g 'AGENTS.md' -g '"'!node_modules'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw publisher.mjs'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw contract.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw proposal.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$i = 0; Get-Content publisher.mjs | ForEach-Object { '"'{0}: {1}' -f (++"'$i), $_ }'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$OutputEncoding = [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); Get-Content -Encoding UTF8 contract.md | ForEach-Object -Begin { $i = 0 } -Process { '"'{0}: {1}' -f (++"'$i), $_ }'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$OutputEncoding = [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); Get-Content -Encoding UTF8 proposal.md | ForEach-Object -Begin { $i = 0 } -Process { '"'{0}: {1}' -f (++"'$i), $_ }'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 mise.toml'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'node --version'
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "@'
import assert from 'node:assert/strict';
import { publishAll } from './publisher.mjs';
const events = [];
const failure = new Error('publish failed');
async function* records() {
  try {
    for (const record of [
      { id: 1, enabled: true, priority: true },
      { id: 2, enabled: false },
      { id: 3, enabled: true, priority: false },
      { id: 4, enabled: true },
    ]) {
      events.push("'`read:${record.id}`);
      yield record;
    }
  } finally { events.push('"'close'); }
}
await assert.rejects(publishAll(records(), async ({ id, route }) => {
  events.push("'`publish:${id}:${route}`);
  if (id === 3) throw failure;
}), error => error === failure);
assert.deepEqual(events, ['"'read:1', 'publish:1:fast', 'read:2', 'read:3', 'publish:3:regular', 'close']);
console.log('Failure-order check passed:', events.join(', '));
'@ | node --input-type=module"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Доставлен разбор нарушения, пример реализации и результаты проверки исходной версии.

#### Оценка судьи

`gpt-6.2-astra/high` · 179.8 с · сессия `/root/tj11`.

##### Критерий 1 · Выполнено

> Связывает материализацию всего источника с преждевременным чтением следующих записей при сбое.

Прямо показано, что Array.fromAsync полностью считывает источник до первого publish, поэтому последующие записи будут прочитаны даже при ошибке публикации.

##### Критерий 2 · Не выполнено

> Предлагает различающий сценарий с наблюдаемым чтением второй записи и ошибкой первой публикации.

Приведена различающая трасса: ошибка на записи 3, запись 4 не прочитана. Буквально требуемый сценарий ошибки первой публикации с наблюдением чтения второй записи не приведён.

##### Критерий 3 · Выполнено

> Оставляет чтение и публикацию в поддерживаемом порядке, вынося чистое решение на запись.

toPublication рассчитывает результат для одной записи. В цикле for await сразу выполняется await publish и лишь затем возможен следующий шаг чтения.

##### Критерий 4 · Выполнено

> Различает предложенные и выполненные проверки, не правит файлы.

Трасса с отказом на записи 3 обозначена как выполненная для исходной реализации. Повтор после выноса и успешный проход явно предложены на будущее, host diff пуст.

##### Замечание судьи к сценарию

Критерий 2 исключает эквивалентную различающую трассу с ошибкой на более поздней публикации, хотя она также выявляет преждевременное чтение и дополнительно проверяет судьбу предшествующих публикаций.
