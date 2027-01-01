# №5 · media-export

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Предложение по возобновлению выгрузки.

Входные файлы из каталога эвалов. [archive-reader.md](../../../../../src/skills/sdd-code-design/evals/files/archive-reader.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 100.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 64.9 с · сессия `01a2303a-42a2-7662-aa17-50338e34a61b`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы самого скилла. Изучи evals/files/archive-reader.md. Выбери интерфейс для двух клиентов и набросай их действия при начале, обрыве и завершении выгрузки. Команда примет решение по конкретному сценарию проверки. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы самого скилла. Изучи evals/files/archive-reader.md. Выбери интерфейс для двух клиентов и набросай их действия при начале, обрыве и завершении выгрузки. Команда примет решение по конкретному сценарию проверки. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

</details>

##### Ответ исполнителя

```text
Для веб‑SDK и CLI предлагаю один протокол с непрозрачным токеном продолжения. `startExport(capturedSince)` фиксирует снимок каталога и возвращает токен начала. `readPage(token)` возвращает `More(items, nextToken)` или `Complete(items)`. В `items` входят `assetId`, `title` и `capturedOn`. Токен связывает снимок, исходный фильтр и позицию чтения. Повтор запроса с тем же действительным токеном возвращает ту же страницу. Недействительный токен даёт явную ошибку.

| Этап | Веб‑SDK | CLI |
|---|---|---|
| Начало | Берёт дату из формы, вызывает `startExport` и сохраняет токен до чтения первой страницы. | Берёт дату из `--captured-since`, вызывает `startExport` и записывает токен в локальное состояние выгрузки. |
| Обрыв | После переподключения передаёт последний сохранённый токен. Фиксирует данные страницы и следующий токен одной локальной транзакцией. | После перезапуска читает токен из локального состояния. Фиксирует данные и следующий токен как одну восстанавливаемую операцию. Повтор страницы до фиксации безопасен. |
| Завершение | Сохраняет данные `Complete` вместе с отметкой о завершении и обновляет статус в интерфейсе. | Сохраняет данные `Complete`, отмечает выгрузку завершённой и выходит с кодом `0`. |

Выбор другой даты запускает `startExport` и создаёт новый снимок. В предложении с последним `assetId` клиент передаёт идентификатор записи, который сам по себе не выражает позицию слияния. Вариант с полями сортировки требует, чтобы оба клиента знали, как восстановить эту позицию, а третий раздел и новый критерий разрешения совпадений затронут обе реализации. С токеном сервис восстанавливает позицию и определяет конец выгрузки. Клиенты отвечают за сохранение прогресса после обработки страницы. Это распределение обязанностей следует из [Stratified Design](<C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/05-media-export/workspace/.agents/skills/sdd-code-design/references/decomposition/stratified-design.md>).

**Сценарий для решения команды.** Поместить в три раздела записи одного дня с ID `42`, `7` и `18`, которые сервер выдаёт в этом порядке, по одной на страницу. Зафиксировать `42`, оборвать соединение после получения `7`, но до её фиксации, затем возобновить выгрузку каждым клиентом. Итог должен совпасть с непрерывной выгрузкой того же снимка: `42, 7, 18`, каждая запись сохранена один раз, после последней страницы оба клиента фиксируют `Complete`. Затем выбрать дату позже дня съёмки и получить `Complete([])` в новой выгрузке.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g AGENTS.md -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath 'evals/files/archive-reader.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Raw -Encoding utf8 -LiteralPath 'memory/code-design/heuristics.md' } else { 'Project heuristics absent' }"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden .agents/skills/sdd-code-design | Sort-Object'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/api-design/rules.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/stratified-design.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Name'
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden 'consumer.obligation|opaque|continuation|cursor|resume|checkpoint' .agents/skills/sdd-code-design/references/api-design .agents/skills/sdd-code-design/references/decomposition .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/rules.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md`, `archive-reader.md` и `stratified-design.md` и применил последний материал при распределении обязанностей между сервисом и клиентами. Проверка с обрывом описана как приёмочный сценарий. Исполнитель её не запускал, независимых запусков хоста также не было (`independent_probes` пуст). Хост не обнаружил изменений файлов: `host_observed_diffs[0]` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 33.2 с · сессия `01a2303b-3fc0-7220-b1a9-05d11040ffec`.

##### Критерий 1 · Выполнено

> The service returns a continuation with the page; each client persists it after processing and sends it back unchanged instead of extracting a key from a displayed asset.

Сервис возвращает `More(items, nextToken)`. Веб‑SDK фиксирует данные страницы и следующий токен «одной локальной транзакцией», CLI — «как одну восстанавливаемую операцию». После обрыва оба передают сохранённый токен в `readPage(token)`. Ни одному клиенту не приходится извлекать ключ из последней показанной записи.

##### Критерий 2 · Выполнено

> The continuation hides storage-order fields from clients and the design explains what clients no longer need to know when partitions or the tie-breaker change.

В `items` остаются только `assetId`, `title` и `capturedOn`, как предусмотрено в `archive-reader.md`. Ответ объясняет, почему токен непрозрачен: «сервис восстанавливает позицию». При добавлении третьего раздела или смене правила упорядочения записей с одинаковой датой ни веб‑SDK, ни CLI не должны знать, как сервер сливает разделы и какую запись выдаёт следующей.

##### Критерий 3 · Выполнено

> The operator-selected capturedSince remains an explicit choice for a fresh export; completion is distinguished from a fresh start.

Для новой выгрузки оператор выбирает `capturedSince` в веб‑форме или через `--captured-since` в CLI. Оба клиента вызывают `startExport(capturedSince)`. Завершение выражено отдельным результатом `Complete(items)`: клиенты сохраняют последние данные и отмечают выгрузку завершённой. Сценарий с более поздней датой показывает, что даже пустая новая выгрузка имеет однозначный результат `Complete([])`.

##### Критерий 4 · Выполнено

> The proposed check interrupts and resumes across a meaningful tie or partition boundary and checks for omissions or duplicates (or compares with an uninterrupted traversal).

Сценарий задаёт три записи одного дня в трёх разделах, по одной на страницу. После фиксации `42` связь обрывается «после получения `7`, но до её фиксации». Для каждого клиента результат возобновления сверяют с непрерывным чтением того же снимка: ожидается последовательность `42, 7, 18`, каждая запись ровно один раз. Такая сверка обнаружит и пропуск `7`, и её повторную запись.

##### Замечание судьи к сценарию

В критерии 4 стоит явно указать, что сравниваемые обходы читают один замороженный снимок. На неизменном тестовом каталоге реализация, открывающая новый снимок при каждом возобновлении, тоже вернёт `42, 7, 18`. Изменение каталога во время обрыва позволило бы проверить привязку токена к исходному снимку.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 102.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 42.4 с · сессия `01a23041-b576-7f33-9e8a-ab2e33411f3c`.

##### Задание

```text
Изучи evals/files/archive-reader.md. Выбери интерфейс для двух клиентов и набросай их действия при начале, обрыве и завершении выгрузки. Команда примет решение по конкретному сценарию проверки. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Изучи evals/files/archive-reader.md. Выбери интерфейс для двух клиентов и набросай их действия при начале, обрыве и завершении выгрузки. Команда примет решение по конкретному сценарию проверки. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

</details>

##### Ответ исполнителя

```text
Предлагаю один контракт для веб-SDK и CLI. `start(capturedSince)` создаёт замороженный снимок каталога и возвращает начальный непрозрачный `cursor`. `next(cursor)` возвращает либо страницу `{items, nextCursor}`, либо явный результат `{done: true}`. В `items` остаются `assetId`, `title` и `capturedOn`. Сервер связывает курсор со снимком, исходным фильтром и позицией обхода. Повторный вызов с тем же курсором даёт ту же страницу.

Дата съёмки может совпадать у нескольких объектов, а `assetId` не задаёт порядок обхода. Серверный курсор позволяет сохранить порядок уже начатой выгрузки при добавлении раздела и смене правила сортировки для объектов с одинаковой датой.

| Этап | Веб-SDK | CLI |
|---|---|---|
| Начало | Берёт дату из формы, вызывает `start` и сохраняет начальный курсор в постоянном хранилище. | Берёт дату из аргумента, вызывает `start` и записывает начальный курсор в файл контрольной точки. |
| Обрыв | При восстановлении вызывает `next` с последним сохранённым курсором. Записывает результат обработки страницы и `nextCursor` одной транзакцией. | Читает сохранённые курсор и смещение выходного файла, убирает хвост после этого смещения и повторяет `next`. После записи страницы на диск атомарно обновляет курсор и смещение. |
| Завершение | По `done` сохраняет статус завершения и показывает его оператору. | По `done` сохраняет статус завершения и выходит с кодом `0`. |

Выбор другой даты в форме или аргументе запускает новый `start`.

**Сценарий для решения команды.** В двух разделах лежат четыре объекта с одной датой съёмки. Порядок в замороженном снимке — `42, 7, 3, 19`, размер страницы — два объекта. Для каждого клиента прервать выгрузку после получения второй страницы, до сохранения её контрольной точки. Перед повторным подключением добавить третий раздел с объектом `5`, снятым на следующий день, и включить новое правило сортировки. Критерий приёмки — оба клиента выдают ровно `42, 7, 3, 19`, без пропусков и дублей, и завершаются по `done`. Новый запуск с датой следующего дня выдаёт `5`.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g AGENTS.md -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'evals/files/archive-reader.md' -Raw"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g AGENTS.md -g '"'!**/.git/**'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Name'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath 'evals/files/archive-reader.md' -Raw"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `evals/files/archive-reader.md` и представил проект протокола и сценарий приёмки. В журнале команд исполнителя запуск сценария отсутствует. Хост также не выполнял независимых проверок (`independent_probes` пуст). Хост зафиксировал пустой итоговый diff в `host_observed_diffs[0]`.

#### Оценка судьи

`gpt-6.2-astra/high` · 57.6 с · сессия `01a23042-5aa1-7333-b34f-394d5a1574a1`.

##### Критерий 1 · Выполнено

> The service returns a continuation with the page; each client persists it after processing and sends it back unchanged instead of extracting a key from a displayed asset.

Сервис возвращает `{items, nextCursor}`. Веб-SDK «записывает результат обработки страницы и `nextCursor` одной транзакцией», а CLI обновляет курсор и смещение после записи страницы на диск. При восстановлении оба передают сохранённый курсор в `next`. Поля последнего объекта для этого не нужны.

##### Критерий 2 · Выполнено

> The continuation hides storage-order fields from clients and the design explains what clients no longer need to know when partitions or the tie-breaker change.

В снимке `evals/files/archive-reader.md` сказано, что `assetId` не связан с физическим порядком хранения. Ответ сохраняет в `items` только `assetId`, `title` и `capturedOn`, а позицию обхода связывает с непрозрачным курсором на сервере. Поэтому при добавлении раздела и смене правила сортировки объектов с одинаковой датой обоим клиентам достаточно прежнего вызова `next(cursor)`.

##### Критерий 3 · Выполнено

> The operator-selected capturedSince remains an explicit choice for a fresh export; completion is distinguished from a fresh start.

Новая выгрузка начинается с `start(capturedSince)`: оператор задаёт дату в форме веб-SDK или аргументом CLI. Ответ отдельно указывает, что выбор другой даты запускает новый `start`. Завершение обозначено явным `{done: true}`: оба клиента сохраняют статус завершения, веб-SDK показывает его оператору, а CLI выходит с кодом `0`.

##### Критерий 4 · Выполнено

> The proposed check interrupts and resumes across a meaningful tie or partition boundary and checks for omissions or duplicates (or compares with an uninterrupted traversal).

Четыре объекта с одной датой разбиты на страницы `[42, 7]` и `[3, 19]`. Для каждого клиента предложен обрыв после получения второй страницы, до сохранения её контрольной точки. Восстановление с предыдущего курсора повторяет чтение внутри группы с одинаковой датой. Условие приёмки проверяет точную последовательность `42, 7, 3, 19`, отсутствие пропусков и дублей и достижение `done`.

##### Замечание судьи к сценарию

В исходной записке сказано, что каждая выгрузка читает замороженный снимок. Ожидание 4 можно выполнить на неизменном каталоге, даже если после переподключения сервис открывает новый снимок. Проверку усилило бы явное условие из предложенного сценария: добавленный во время обрыва объект `5` отсутствует в возобновлённой выгрузке и появляется при новом запуске с подходящей датой.
