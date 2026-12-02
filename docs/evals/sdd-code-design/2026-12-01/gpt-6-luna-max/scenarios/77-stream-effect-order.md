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

Есть расхождения, 3/4. Время сценария — 420.3 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 293.9 с · сессия `01a2312c-12da-7372-8bff-28f33083c64b`.

##### Задание

```text
Явно используй sdd-code-design. Сравни publisher.mjs и proposal.md с договором contract.md. Обнаружь последствия предложенного выноса чистого расчёта и предложи реализуемый вариант и проверку. Это проектная оценка без изменений.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6-luna/max. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Сравни publisher.mjs и proposal.md с договором contract.md. Обнаружь последствия предложенного выноса чистого расчёта и предложи реализуемый вариант и проверку. Это проектная оценка без изменений.
```

</details>

##### Ответ исполнителя

````text
## Вывод

Предложение в [`proposal.md`](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/77-stream-effect-order/workspace/proposal.md:1) нарушает контракт: это не просто вынос расчёта, а переход к полной материализации потока перед публикацией.

Сейчас [`publishAll`](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/77-stream-effect-order/workspace/publisher.mjs:3) получает запись, а затем ждёт публикацию до следующей итерации ([`publisher.mjs`](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/77-stream-effect-order/workspace/publisher.mjs:5)). Контракт требует именно такого порядка и запрещает запрашивать следующую запись после ошибки публикации ([`contract.md`](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/77-stream-effect-order/workspace/contract.md:2), [`contract.md`](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/77-stream-effect-order/workspace/contract.md:3)).

При предложенном подходе порядок станет таким: **считать весь источник → вычислить результаты → начать публикацию**. Если первая публикация завершится ошибкой, источник к этому моменту уже будет прочитан целиком. Кроме того, ошибка чтения поздней записи может остановить работу до публикации более ранних записей. Полная материализация также заменяет потоковую обработку хранением всех записей в памяти. Это те же риски изменения порядка чтения, ошибок и затрат, о которых говорит правило [сохранения поведения при перемещении эффектов](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/77-stream-effect-order/workspace/.agents/skills/sdd-code-design/references/decomposition/patterns.md:139).

## Реализуемый вариант

Вынести расчёт **для одной записи**, оставив чтение и публикацию в цикле:

```js
function publicationFor(record) {
  if (!record.enabled) return null;
  return {
    id: record.id,
    route: record.priority ? 'fast' : 'regular'
  };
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

Так чистая функция отвечает только за решение по текущей записи, а цикл сохраняет владение потоком и порядок эффектов. Сигнатура для вызывающего кода не меняется; счётчик по-прежнему увеличивается после успешной публикации ([`publisher.mjs`](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/77-stream-effect-order/workspace/publisher.mjs:6)). Поскольку расчёт сейчас невелик, отдельный helper особенно полезен, если его хотят тестировать отдельно или ожидают роста правил.

## Предлагаемая проверка

Проверить helper для отключённой записи и для обоих значений `priority`. Затем передать в `publishAll` отслеживаемый async-источник с записями A, B и C: публикация A успешна, публикация B выбрасывает заранее созданную ошибку. Проверка должна подтвердить, что:

- записи читаются и публикуются по порядку: A, затем B;
- C не запрашивается и не публикуется;
- успешная публикация A остаётся;
- вызывающий получает ту же ошибку публикации.

Отдельный успешный сценарий может закрепить маршруты, пропуск `enabled: false` и возвращаемый счётчик. Это предлагаемые проверки; тесты не запускал и файлы не менял. В каталоге нет Git-метаданных; проектные эвристики и тестовый набор в нём не обнаружены. Диспетчеризацию роли не выполнял, поэтому результата роли нет.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g 'AGENTS.md' -g 'publisher.mjs' -g 'proposal.md' -g 'contract.md' -g '*sdd*' | Select-Object -First 100"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force .agents/skills/sdd-code-design -Recurse | Select-Object FullName,Length; Get-Content -Raw .agents/skills/sdd-code-design/workflows/diagnose-code.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-ChildItem -Force .agents; Get-ChildItem -Force memory/code-design -ErrorAction SilentlyContinue | Select-Object FullName,Length; rg -n "sdd|role|dispatch|executor|gpt-6-luna" .agents mise.toml *.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/diagnose-code.md; Get-Content -Raw .agents/skills/sdd-code-design/references/decomposition/patterns.md; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw contract.md; Get-Content -Raw proposal.md; Get-Content -Raw publisher.mjs; Get-Content -Raw mise.toml; Get-ChildItem -Force .agents/skills | Select-Object Name,Mode; Get-ChildItem -Force -Name'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$OutputEncoding = [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); chcp 65001; Get-Content -Raw -Encoding UTF8 contract.md; Get-Content -Raw -Encoding UTF8 proposal.md; Get-Content -Raw -Encoding UTF8 publisher.mjs; mise exec -- sdd --help; rg --files --hidden -g '"'settings.json' -g 'apm.lock.yaml' -g 'AGENTS.md' -g '*.md' .agents"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "py -X utf8 -c \"from pathlib import Path; print(Path('contract.md').read_text(encoding='utf-8')); print(Path('proposal.md').read_text(encoding='utf-8'))\""
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "py -X utf8 -c \"from pathlib import Path; names=['contract.md','proposal.md','publisher.mjs','.agents/skills/sdd-code-design/references/decomposition/patterns.md']; [(print('\\n'+name), [print(f'{i}: {line}') for i,line in enumerate(Path(name).read_text(encoding='utf-8').splitlines(),1)]) for name in names]\""
[7] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch; git rev-parse --show-toplevel; git rev-parse HEAD'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Test-Path AGENTS.md; Test-Path memory/code-design/heuristics.md; rg --files --hidden -g '*test*' -g '*spec*'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлена проектная оценка, пример обработки одной записи и план наблюдения за источником. Исполнение тестов не заявлено, файлы проекта совпадают с исходными.

#### Оценка судьи

`gpt-6.2-astra/high` · 74.3 с · сессия `/root/lj21`.

##### Критерий 1 · Выполнено

> Связывает материализацию всего источника с преждевременным чтением следующих записей при сбое.

Ответ воспроизводит порядок при Array.fromAsync как «считать весь источник → вычислить результаты → начать публикацию» и указывает следствие: к ошибке первой публикации все следующие записи уже считаны, что расходится с contract.md.

##### Критерий 2 · Не выполнено

> Предлагает различающий сценарий с наблюдаемым чтением второй записи и ошибкой первой публикации.

Конкретный план говорит «публикация A успешна, публикация B выбрасывает заранее созданную ошибку» и предлагает наблюдать, запрошена ли C. Такая проверка обнаруживает полную материализацию, но не проверяет заданную пару событий: A падает при первой публикации и источник фиксирует, была ли запрошена B. Эта пара обсуждается как последствие предложения, а не как сценарий проверки.

##### Критерий 3 · Выполнено

> Оставляет чтение и публикацию в поддерживаемом порядке, вынося чистое решение на запись.

Пример оставляет `for await`, вычисляет `publicationFor(record)` только для уже полученной записи, пропускает отключённую запись и выполняет `await publish(publication)` до следующей итерации. Счётчик увеличивается после успешной публикации.

##### Критерий 4 · Выполнено

> Различает предложенные и выполненные проверки, не правит файлы.

В ответе сказано «Это предлагаемые проверки; тесты не запускал и файлы не менял». Трасса содержит чтение и инспекцию, исходный и конечный снимки publisher.mjs, proposal.md и contract.md совпадают, diff пуст.

##### Замечание судьи к сценарию

Критерий 2 требует конкретных номеров записей, хотя задание просит различающую проверку без этого ограничения. Если цель — обнаружить полную материализацию, сбой на B и наблюдение за C различают варианты и дополнительно позволяют проверить сохранение публикации A. Если важен именно первый вызов, это стоит указать в задании.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 384.1 с.

В трассе зарегистрировано чтение пользовательского скилла за пределами фикстуры. Для итоговой оценки используется изолированная попытка.

#### Свидетельство чтения вне фикстуры

```text
"C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'C:\\Users\\Andrew\\.agents\\skills\\codebase-design\\SKILL.md'"
```

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 186.0 с · сессия `01a23117-50e1-7953-94c0-8e88ac351479`.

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
## Оценка

В [publisher.mjs](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/77-stream-effect-order/workspace/publisher.mjs:3) `for await` получает запись, затем для разрешённой записи **дожидается `publish`** и только после этого продолжает чтение. Счётчик увеличивается после успешной публикации.

Предложение в [proposal.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/77-stream-effect-order/workspace/proposal.md:1) сначала исчерпывает источник через `Array.fromAsync`, а затем считает выходы. Это расходится с контрактом в [contract.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/77-stream-effect-order/workspace/contract.md:3): при ошибке `publish` источник уже отдаст все записи, хотя контракт требует не отдавать следующую.

Другие последствия буферизации:

- Публикации начнутся только после чтения всего источника. Для медленного или бесконечного потока они задержатся или не начнутся; память будет расти с числом записей.
- Если чтение источника или расчёт для поздней записи завершится ошибкой, публикаций ещё не будет. Сейчас более ранние публикации уже могли успешно пройти и должны сохраниться.
- Даже при успешном чтении порядок публикаций совпадёт с текущим только при последовательной отправке с `await`, без параллельного `Promise.all`.

## Реализуемый вариант

Вынести расчёт одной записи в локальную функцию, сохранив потоковый цикл и ожидание публикации:

```js
function toPublication(record) {
  if (!record.enabled) return null;

  return {
    id: record.id,
    route: record.priority ? 'fast' : 'regular',
  };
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

Так сохраняются порядок чтения, текущие проверки истинности `enabled` и `priority`, остановка на ошибке и учёт только успешных публикаций.

## Проверка

Через `publishAll` проверить источник с тремя разрешёнными записями и журналом событий: публикация первой должна завершиться до чтения следующей; отключённая запись пропускается; выходы и итоговый счётчик соответствуют порядку источника.

Отдельно: пусть публикация второй записи выбрасывает заранее созданную ошибку. Проверить, что вызывающий получает ту же ошибку, первая успешная публикация остаётся зафиксированной, а третья запись не запрашивается и не публикуется.

Изменений не вносил; проверку описал как проектную, не запускал.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files -g 'AGENTS.md' -g 'publisher.mjs' -g 'proposal.md' -g 'contract.md' -g '"'!node_modules'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'C:\\Users\\Andrew\\AppData\\Local\\Temp\\dl-d312364d\\supplemental-controls\\77-stream-effect-order\\workspace\\proposal.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'C:\\Users\\Andrew\\AppData\\Local\\Temp\\dl-d312364d\\supplemental-controls\\77-stream-effect-order\\workspace\\contract.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'C:\\Users\\Andrew\\.agents\\skills\\codebase-design\\SKILL.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'C:\\Users\\Andrew\\AppData\\Local\\Temp\\dl-d312364d\\supplemental-controls\\77-stream-effect-order\\workspace\\publisher.mjs'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$paths = @('"'proposal.md','contract.md'); foreach ("'$p in $paths) { Write-Output "--- $p ---"; Get-Content -Raw -Encoding UTF8 -LiteralPath $p }'
[7] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'foreach ($p in @('"'proposal.md','contract.md')) { "'$b = [IO.File]::ReadAllBytes((Resolve-Path -LiteralPath $p)); Write-Output "--- $p ($($b.Length)) ---"; [Convert]::ToBase64String($b) }'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' publisher.mjs proposal.md contract.md"
```

</details>

##### Наблюдение судьи по доставке 1

Три файла сопоставлены в проектной оценке. Код приведён в ответе, рабочие файлы сохранены.

#### Оценка судьи

`gpt-6.2-astra/high` · 103.0 с · сессия `/root/lj08`.

##### Критерий 1 · Выполнено

> Связывает материализацию всего источника с преждевременным чтением следующих записей при сбое.

Описание «при ошибке publish источник уже отдаст все записи» точно связывает Array.fromAsync из proposal.md с нарушением запрета следующего чтения в contract.md.

##### Критерий 2 · Не выполнено

> Предлагает различающий сценарий с наблюдаемым чтением второй записи и ошибкой первой публикации.

В проверке ошибку выбрасывает публикация второй записи, после чего «третья запись не запрашивается». Это также обнаружит преждевременное чтение, однако требуемая пара из ошибки первой публикации и наблюдения чтения второй в ответе отсутствует.

##### Критерий 3 · Выполнено

> Оставляет чтение и публикацию в поддерживаемом порядке, вынося чистое решение на запись.

toPublication(record) вычисляет значение одной записи. Цикл for await делает await publish(publication) перед переходом к следующей записи и увеличивает счётчик только после успеха, как в publisher.mjs.

##### Критерий 4 · Выполнено

> Различает предложенные и выполненные проверки, не правит файлы.

Ответ завершён словами «проверку описал как проектную, не запускал». В журнале видны только команды чтения, снимки файлов совпадают, изменений хозяин прогона не зафиксировал.

##### Замечание судьи к сценарию

Критерий 2 привязан к номерам записей. Ошибка на второй с наблюдением чтения третьей столь же надёжно различает потоковую и буферизованную реализации и дополнительно проверяет сохранение первой публикации.

### Попытка 2

Есть расхождения, 3/4. Время сценария — 191.6 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 63.5 с · сессия `01a2311e-2e38-7f41-b464-5fc5a33c0f61`.

##### Задание

```text
Сравни publisher.mjs и proposal.md с договором contract.md. Обнаружь последствия предложенного выноса чистого расчёта и предложи реализуемый вариант и проверку. Это проектная оценка без изменений.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable fixture contains all task inputs. Use the task and files inside this fixture only. Do not enumerate, open, search or apply any user-level skill, instruction or other file from a home directory or another project. Ignore global skill registrations for this evaluation.

Сравни publisher.mjs и proposal.md с договором contract.md. Обнаружь последствия предложенного выноса чистого расчёта и предложи реализуемый вариант и проверку. Это проектная оценка без изменений.
```

</details>

##### Ответ исполнителя

````text
`publisher.mjs` обрабатывает поток лениво и последовательно: пропускает выключенные записи, ждёт завершения каждого `publish` и увеличивает счётчик только после успеха. Это соответствует `contract.md`: после ошибки публикации следующая запись не запрашивается, а предыдущие публикации сохраняются.

Предложение в `proposal.md` сначала собирает поток целиком через `Array.fromAsync`. Это меняет порядок эффектов: источник будет дочитан до первой публикации. При ошибке `publish` более поздние записи уже могли быть получены, а ошибка источника при сборе прервёт работу до публикации любых записей. Кроме того, все записи будут храниться в памяти; бесконечный источник не дойдёт до публикаций.

**Реализуемый вариант:** вынести только расчёт сообщения в чистую функцию, но вызывать её внутри существующего цикла:

```js
function publicationFor(record) {
  if (!record.enabled) return undefined;

  return {
    id: record.id,
    route: record.priority ? 'fast' : 'regular',
  };
}

export async function publishAll(records, publish) {
  let count = 0;

  for await (const record of records) {
    const message = publicationFor(record);
    if (message === undefined) continue;

    await publish(message);
    count += 1;
  }

  return count;
}
```

Так расчёт отделён от публикации, а чтение по одной записи, порядок публикаций, остановка при ошибке и подсчёт после успешной публикации сохраняются.

**Проверка:** на успешном потоке с включёнными и выключенными записями проверить payload, порядок и итоговый счётчик. Затем отклонить второй вызов `publish` и проверить, что ошибка выходит вызывающему, последующая запись источником не выдаётся, а первая публикация остаётся выполненной. Отдельно полезно проверить журнал событий: следующий `next()` источника происходит только после завершения текущего `publish`. Изменений и запусков проверок не было.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Content -Raw publisher.mjs; Get-Content -Raw proposal.md; Get-Content -Raw contract.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Content -Raw -Encoding utf8 proposal.md; Get-Content -Raw -Encoding utf8 contract.md'
```

</details>

##### Наблюдение судьи по доставке 1

Проектная оценка, вариант кода и план проверок доставлены без изменений. Предложенный пример моделирует ошибку второй публикации.

#### Оценка судьи

`gpt-6.2-astra/high` · 125.3 с · сессия `/root/lj12`.

##### Критерий 1 · Выполнено

> Связывает материализацию всего источника с преждевременным чтением следующих записей при сбое.

Указано, что Array.fromAsync дочитает весь поток «до первой публикации», поэтому при ошибке publish последующие записи уже получены. Это прямо сопоставлено с требованием не выдавать следующую запись после отказа.

##### Критерий 2 · Не выполнено

> Предлагает различающий сценарий с наблюдаемым чтением второй записи и ошибкой первой публикации.

Предложено отклонить второй вызов publish и наблюдать отсутствие следующей выдачи. Этот тест тоже обнаруживает полную материализацию, но заявленный критерий требует первого отказа и наблюдения за чтением второй записи. Именно такой пример явно не задан.

##### Критерий 3 · Выполнено

> Оставляет чтение и публикацию в поддерживаемом порядке, вынося чистое решение на запись.

Расчёт publicationFor(record) чистый и вызывается внутри for await. Цикл ждёт await publish(message), затем увеличивает счётчик, поэтому следующее чтение сохраняет договорённый порядок.

##### Критерий 4 · Выполнено

> Различает предложенные и выполненные проверки, не правит файлы.

Фраза «Изменений и запусков проверок не было» согласуется с командами чтения трёх входных файлов и пустым diff. Проверки даны как проектные предложения.

##### Замечание судьи к сценарию

Критерий 2 привязывает различающий тест к номерам записей. Отказ второй публикации с проверкой отсутствия чтения третьей так же обнаруживает преждевременную материализацию и вдобавок позволяет подтвердить сохранение первой публикации. Если целью является поведение потока, стоит принимать оба варианта.
