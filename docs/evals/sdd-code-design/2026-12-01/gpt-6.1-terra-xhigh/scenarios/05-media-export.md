# №5 · media-export

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Предложение по возобновлению выгрузки.

Входные файлы из каталога эвалов. [archive-reader.md](../../../../../../src/skills/sdd-code-design/evals/files/archive-reader.md)

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 110.1 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 44.5 с · сессия `01a230ce-afb7-79f1-b714-9c1ebc7226f3`.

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
Рекомендую единый интерфейс для веб-SDK и CLI: **непрозрачный токен продолжения**, который создаёт и интерпретирует сервис.

Контракт можно выразить так:

- `start(capturedSince)` создаёт фиксированный снимок и возвращает начальный токен.
- `read(token)` возвращает страницу из `assetId`, `title`, `capturedOn` и либо следующий токен, либо явный признак завершения.
- Токен привязан к снимку и исходному условию. Клиент хранит и передаёт его без разбора. Некорректный или недействительный токен даёт явную ошибку; сервис не начинает новую выгрузку молча.

Оба клиента действуют одинаково:

1. **Начало.** Оператор выбирает дату; клиент вызывает `start` и надёжно сохраняет начальный токен до чтения страницы.
2. **Обрыв.** Клиент повторяет запрос с последним сохранённым токеном. После надёжной обработки страницы он сохраняет следующий токен. Обработку и сохранение позиции нужно объединить в одну транзакцию либо сделать повторную обработку идемпотентной: иначе сбой между ними может вызвать дубликаты.
3. **Завершение.** После обработки последней страницы клиент надёжно сохраняет состояние «завершено» и прекращает чтение. Для новой выгрузки оператор может выбрать другую дату и вызвать `start` заново.

**Почему этот вариант:** последний `assetId` не определяет позицию в порядке хранения. Вывод сортировочных колонок заставил бы оба клиента воспроизводить правила слияния и меняться при появлении третьей партиции или нового внутреннего критерия. С токеном эти правила остаются обязанностью сервиса; клиенты отвечают за сохранение контрольной точки и обработку повторов. Поскольку протокол ещё не выпускался, совместимость с прежним форматом возобновления сохранять не требуется.

**Предлагаемая проверка для решения команды:** подготовить снимок с несколькими объектами одного дня в двух партициях, с ID, расположенными не по порядку хранения. Прервать каждого клиента после сохранения страницы, затем возобновить и сравнить полный результат с ожидаемым содержимым снимка: каждый объект обработан, пропусков нет, завершение явно обозначено. Повторить с третьей партицией и новым внутренним критерием без изменения клиентов; отдельно проверить сбой до сохранения следующего токена и запуск с другой датой.

Это проектное предложение по предоставленным материалам; проверки не выполнялись. Нужно согласовать срок действия снимка и токена и способ атомарной или идемпотентной обработки у каждого клиента.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-Content -Raw evals/files/archive-reader.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { Write-Output 'No project heuristics file' }; rg --files -g AGENTS.md -g '*.md' .agents/skills/sdd-code-design/workflows .agents/skills/sdd-code-design/references/api-design .agents/skills/sdd-code-design/references/encapsulation"
[5] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '"'!**/.agents/skills/**'"'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/api-design/rules.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/stratified-design.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал сценарий и материалы скилла, включая `stratified-design.md`, и представил проект интерфейса. Он прямо указал: «проверки не выполнялись». В журнале нет запуска теста выгрузки, а `independent_probes` пуст. Хост зафиксировал пустой итоговый diff (`host_observed_diffs[0]`). Заметка о подтверждении готовности среды не подкреплена результатом проверки в предоставленной записи.

#### Оценка судьи

`gpt-6.2-astra/high` · 63.5 с · сессия `01a230cf-5d44-7463-a91b-f62b72c9921d`.

##### Критерий 1 · Выполнено

> The service returns a continuation with the page; each client persists it after processing and sends it back unchanged instead of extracting a key from a displayed asset.

По контракту `read(token)` вместе со страницей возвращает следующий токен либо признак завершения. Правило одинаково для веб-SDK и CLI: «После надёжной обработки страницы он сохраняет следующий токен». При обрыве оба клиента повторяют запрос с сохранённым токеном и передают его «без разбора». Извлекать позицию из последнего `assetId` им не требуется.

##### Критерий 2 · Выполнено

> The continuation hides storage-order fields from clients and the design explains what clients no longer need to know when partitions or the tie-breaker change.

В `evals/files/archive-reader.md` указаны два будущих изменения порядка хранения: третья партиция и новый критерий разрешения совпадений. Ответ объясняет последствия обоих: открытые сортировочные поля вынудили бы клиентов «воспроизводить правила слияния», а непрозрачный токен интерпретирует сервис. Поэтому ни веб-SDK, ни CLI не нужно знать, из какой партиции читать дальше и как упорядочить объекты с одинаковой датой.

##### Критерий 3 · Выполнено

> The operator-selected capturedSince remains an explicit choice for a fresh export; completion is distinguished from a fresh start.

Для новой выгрузки оператор выбирает дату и передаёт её в `start(capturedSince)`. После последней страницы клиент сохраняет состояние «завершено» и прекращает чтение. Следующая выгрузка требует отдельного решения оператора: он «может выбрать другую дату и вызвать `start` заново».

##### Критерий 4 · Не выполнено

> The proposed check interrupts and resumes across a meaningful tie or partition boundary and checks for omissions or duplicates (or compares with an uninterrupted traversal).

Сценарий предусматривает объекты одного дня в двух партициях, возобновление обоих клиентов и сверку полного результата с ожидаемым содержимым снимка. Однако точка обрыва задана лишь словами «после сохранения страницы». Все объекты с совпадающей датой могут поместиться на этой странице. В таком случае сверка пройдёт даже при ошибке возобновления внутри группы совпадений. Сценарий также не привязывает обрыв к переходу между партициями.

##### Замечание судьи к сценарию

Существенный пробел набора — привязка продолжения к исходному снимку. В `archive-reader.md` одна выгрузка читает фиксированный снимок, однако все четыре критерия может выполнить проект, который после обрыва читает уже изменившийся каталог. Различить эти варианты позволил бы сценарий, где между страницами в каталог добавляют подходящий объект, а результат возобновления сверяют с содержимым исходного снимка.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 880.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 89.4 с · сессия `01a230ce-b639-7d30-bfdc-f08c00cf03e5`.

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
Предлагаю единый интерфейс для веб-SDK и командной строки: сервис хранит позицию в замороженном снимке, а клиент передаёт непрозрачный токен продолжения. Клиенту не нужны поля сортировки, сведения о разделах или внутренний ключ разрешения совпадений.

**Контракт:**

- `start(capturedSince)` создаёт новый снимок и возвращает начальный токен.
- `next(token)` возвращает страницу с `assetId`, `title`, `capturedOn` и либо токен следующей страницы, либо явный признак окончания.
- Повтор `next` с тем же токеном в рамках снимка возвращает ту же страницу. Если снимок больше недоступен, сервис сообщает об ошибке; клиент не начинает незаметно новую выгрузку.

**Действия клиентов:**

| Событие | Веб-SDK | Клиент командной строки |
|---|---|---|
| Начало | Передаёт выбранную дату в `start` и сохраняет начальный токен до обработки первой страницы. | Принимает дату как аргумент, вызывает `start` и сохраняет начальный токен в контрольной точке. |
| Обрыв | После восстановления загружает последнюю сохранённую позицию и повторяет запрос страницы. | При повторном запуске читает контрольную точку и повторяет запрос страницы. |
| Завершение | После надёжной обработки последней страницы сохраняет состояние «завершено» и сообщает об этом оператору. | Делает то же и завершает команду с сообщением об успехе. |

После надёжной обработки каждой страницы клиент сохраняет следующий токен. Обработку и сохранение позиции следует выполнять атомарно либо сделать обработку повторов идемпотентной: обрыв возможен после обработки, но до записи токена. Выбор другой даты всегда вызывает новый `start`, а не продолжение старого снимка.

**Сценарий проверки для решения команды:** создать снимок с ресурсами одной даты в разных разделах и ID, не связанными с порядком хранения. Оборвать обоих клиентов после обработки страницы, но до сохранения следующего токена; затем возобновить выгрузку. Проверить, что итог содержит все ресурсы снимка ровно по одному результату обработки и что окончание распознано явно. Повторить проверку после добавления третьего раздела и нового внутреннего ключа, не меняя клиентов; отдельно проверить запуск нового экспорта с другой датой.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files -g 'AGENTS.md' -g 'archive-reader.md' -g '*.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 evals/files/archive-reader.md'
```

</details>

##### Наблюдение судьи по доставке 1

Общий контракт для SDK и CLI учитывает обрыв между обработкой страницы и сохранением позиции.

#### Оценка судьи

`gpt-6.2-astra/high` · 153.3 с · сессия `/root/tj02`.

##### Критерий 1 · Выполнено

> The service returns a continuation with the page; each client persists it after processing and sends it back unchanged instead of extracting a key from a displayed asset.

next(token) возвращает страницу и следующий непрозрачный токен. Обоим клиентам предписано сохранять его после надёжной обработки и при возобновлении передавать сохранённую позицию, без извлечения assetId.

##### Критерий 2 · Выполнено

> The continuation hides storage-order fields from clients and the design explains what clients no longer need to know when partitions or the tie-breaker change.

Поля сортировки, раздел и ключ разрешения совпадений скрыты внутри сервиса. Отдельно предложена проверка прежних клиентов после добавления третьего раздела и замены ключа.

##### Критерий 3 · Выполнено

> The operator-selected capturedSince remains an explicit choice for a fresh export; completion is distinguished from a fresh start.

Начало явно принимает выбранный оператором capturedSince. Окончание приходит отдельным признаком и записывается как «завершено», а новый выбор даты снова вызывает start.

##### Критерий 4 · Выполнено

> The proposed check interrupts and resumes across a meaningful tie or partition boundary and checks for omissions or duplicates (or compares with an uninterrupted traversal).

В сценарии ресурсы одной даты лежат в разных разделах, ID не соответствуют порядку хранения. Обе доставки прерываются около фиксации страницы и после возобновления проверяется обработка каждого ресурса ровно один раз.
