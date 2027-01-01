# №5 · media-export

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Предложение по возобновлению выгрузки.

Входные файлы из каталога эвалов. [archive-reader.md](../../../../../../src/skills/sdd-code-design/evals/files/archive-reader.md)

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 324.3 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 135.4 с · сессия `01a2310f-3629-7322-99cd-7d8e71bb6e1d`.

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

````text
## Применённые материалы

Прочитал [назначенный `SKILL.md`](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/05-media-export/workspace/.agents/skills/sdd-code-design/SKILL.md), [маршрутные рекомендации](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/05-media-export/workspace/.agents/skills/sdd-code-design/guidelines.md), [outside-in workflow для предлагаемого дизайна](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/05-media-export/workspace/.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md) и материалы по [знаниям](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/05-media-export/workspace/.agents/skills/sdd-code-design/references/api-design/knowledge.md) и [правилам](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/05-media-export/workspace/.agents/skills/sdd-code-design/references/api-design/rules.md) проектирования API. Проектных эвристик в `memory/code-design/heuristics.md` нет. Проверки среды принял по свидетельству harness для этого workspace.

## Предлагаемый интерфейс

```text
beginExport(capturedSince) -> ExportPage
continueExport(token)     -> ExportPage

ExportPage = { assets, next: More(token) | Exhausted }
```

Оба клиента используют один контракт: веб SDK — через вызывающий код приложения, CLI — через команду экспорта. `Asset` остаётся с полями `assetId`, `title`, `capturedOn`. `token` — непрозрачное продолжение выгрузки в том же замороженном снимке; его смысл и позицию восстанавливает сервис.

Такой контракт не заставляет клиентов выводить порядок из ID, даты захвата или дополнительных сортировочных полей. Это сохраняет протокол при появлении третьего раздела хранилища и нового tie-breaker. Начало с другим `capturedSince` создаёт новую выгрузку.

**Действия клиентов:** при старте вызвать `beginExport`, обработать страницу устойчиво и сохранить полученный `More(token)`. После обрыва загрузить сохранённый token и вызвать `continueExport`; не собирать запрос из ID последнего актива. При `Exhausted` отметить выгрузку завершённой и закрыть checkpoint. Веб-клиент хранит token в устойчивом состоянии приложения, CLI — в файле checkpoint. Если обработка страницы и сохранение token не атомарны, повтор страницы возможен; клиенту нужна идемпотентная обработка либо атомарный checkpoint.

**Сценарий для решения команды:** активы с одной датой захвата и несортируемыми ID находятся в разных разделах. После обработки первой страницы клиент сохраняет token, отключается, затем продолжает через него. Проверка подтверждает отсутствие пропусков на границе страниц и явный `Exhausted`; отдельно новый `capturedSince` начинает новую выгрузку. Это предложение проверки, запускать её в рамках анализа не требуется.

Срок действия token и поведение при его истечении исходная заметка не задаёт — это остаётся вопросом к контракту.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-Content -Raw evals/files/archive-reader.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw memory/code-design/heuristics.md } else { 'NO_PROJECT_HEURISTICS' }"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md; Get-Content -Raw .agents/skills/sdd-code-design/references/api-design/knowledge.md; Get-Content -Raw .agents/skills/sdd-code-design/references/api-design/rules.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен общий протокол возобновления для двух клиентов. Проверка на границе страниц неполна для обнаружения повторов.

#### Оценка судьи

`gpt-6.2-astra/high` · 162.2 с · сессия `/root/lj01`.

##### Критерий 1 · Выполнено

> The service returns a continuation with the page; each client persists it after processing and sends it back unchanged instead of extracting a key from a displayed asset.

Страница содержит More(token). Для обоих клиентов предписано устойчиво обработать страницу и сохранить полученный токен, затем передать сохранённый токен в continueExport. Отдельно названы состояние приложения и checkpoint-файл CLI.

##### Критерий 2 · Выполнено

> The continuation hides storage-order fields from clients and the design explains what clients no longer need to know when partitions or the tie-breaker change.

Токен назван непрозрачным. Сервис восстанавливает позицию в замороженном снимке, клиенты читают только поля актива, поэтому при третьем разделе и смене tie-breaker им не понадобится вычислять новый порядок.

##### Критерий 3 · Выполнено

> The operator-selected capturedSince remains an explicit choice for a fresh export; completion is distinguished from a fresh start.

beginExport(capturedSince) оставляет фильтр явным параметром старта. Exhausted завершает текущую выгрузку и закрывает checkpoint, а другой capturedSince открывает новую.

##### Критерий 4 · Не выполнено

> The proposed check interrupts and resumes across a meaningful tie or partition boundary and checks for omissions or duplicates (or compares with an uninterrupted traversal).

Сценарий прерывает выгрузку между страницами при одинаковой дате и разных разделах. Обещано проверить только «отсутствие пропусков» и Exhausted. Реализация, повторяющая последний элемент предыдущей страницы, сохранит полноту выборки и пройдёт указанную проверку. Сверки последовательности с непрерывной выгрузкой также нет.

##### Замечание судьи к сценарию

Фраза «omissions or duplicates» допускает прочтение как достаточность любой одной проверки. Если требуются обе гарантии, лучше явно указать, что ни один актив нельзя потерять или выдать дважды.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 621.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 55.2 с · сессия `01a2310f-3b25-7852-8b2e-4151cda38955`.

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

````text
## Выбор интерфейса

Предлагаю единый для веб-клиента и CLI интерфейс с непрозрачным токеном продолжения. Сервис связывает токен с замороженным снимком и следующей позицией в нём; клиент не разбирает токен и не восстанавливает позицию по `assetId`, дате или полям сортировки.

```text
start(capturedSince) → { page, nextToken, exhausted }
next(nextToken)      → { page, nextToken, exhausted }
```

Такой интерфейс не зависит от порядка хранения и внутренних ключей, которые могут измениться. Новую выгрузку с другой датой запускают отдельным вызовом `start`.

## Действия клиентов

- **Веб SDK:** при начале отправляет выбранный `capturedSince`, получает страницу и токен. Сохраняет токен вместе с состоянием выгрузки только после надёжной обработки страницы.
- **CLI:** делает то же самое, сохраняя токен в локальном состоянии выгрузки.

- **При обрыве:** оба клиента сохраняют последний подтверждённый токен и при восстановлении запрашивают следующую страницу по нему. Если обрыв случился до сохранения результата страницы, она может прийти повторно: обработка должна выдерживать повтор либо атомарно сохранять страницу и токен.

- **При завершении:** сервис явно возвращает `exhausted=true`. Веб-клиент показывает завершение, CLI сообщает о нём; оба прекращают запросы. Для новой выгрузки оператор задаёт дату заново.

Не стоит использовать ID последнего показанного актива как позицию или добавлять клиентам поля сортировки: ID не отражает порядок хранения, а правила порядка меняются.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; Get-Content -Raw 'evals/files/archive-reader.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g '*.md' .agents evals"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены интерфейс и действия обоих клиентов во всех трёх состояниях. Запрошенный сценарий приёмки пропущен.

#### Оценка судьи

`gpt-6.2-astra/high` · 121.9 с · сессия `/root/lj05`.

##### Критерий 1 · Выполнено

> The service returns a continuation with the page; each client persists it after processing and sends it back unchanged instead of extracting a key from a displayed asset.

start и next возвращают страницу и nextToken. Веб-клиент сохраняет его «только после надёжной обработки страницы», CLI делает то же самое. Оба отправляют подтверждённый токен напрямую через next(nextToken).

##### Критерий 2 · Выполнено

> The continuation hides storage-order fields from clients and the design explains what clients no longer need to know when partitions or the tie-breaker change.

Токен связан со снимком и следующей позицией. Ответ явно освобождает клиентов от восстановления позиции по assetId и полям сортировки: внутренние ключи могут меняться независимо от обоих клиентов.

##### Критерий 3 · Выполнено

> The operator-selected capturedSince remains an explicit choice for a fresh export; completion is distinguished from a fresh start.

Оператор задаёт выбранный capturedSince при отдельном вызове start. Исчерпание обозначено exhausted=true: клиенты прекращают запросы, а новую дату оператор выбирает заново.

##### Критерий 4 · Не выполнено

> The proposed check interrupts and resumes across a meaningful tie or partition boundary and checks for omissions or duplicates (or compares with an uninterrupted traversal).

Указано, что страница может прийти повторно, но отсутствует предложенный команде сценарий проверки. Нет обрыва на одинаковой дате или границе разделов и сравнения результатов до и после восстановления.
