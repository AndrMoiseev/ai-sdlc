# №27 · reader-replacement

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Контролируемая замена читающего компонента.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 557.6 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 289.0 с · сессия `01a23119-5f18-7392-81b5-89bb3301709e`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Два клиента (архиватор и экран) и две реализации интерфейса считают итог за один день. Требуется тот же итог за период; запрос одного дня — частный случай. Владелец явно разрешил параллельную внутреннюю реализацию на время независимых поставок клиентов. Одна реализация хранит локальный файл, другая читает БД. Ещё предложено таким же способом мигрировать приватную чистую функцию с одним проверенным вызовом. Покажи переходы и критерий окончания. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Два клиента (архиватор и экран) и две реализации интерфейса считают итог за один день. Требуется тот же итог за период; запрос одного дня — частный случай. Владелец явно разрешил параллельную внутреннюю реализацию на время независимых поставок клиентов. Одна реализация хранит локальный файл, другая читает БД. Ещё предложено таким же способом мигрировать приватную чистую функцию с одним проверенным вызовом. Покажи переходы и критерий окончания. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Решение

Для периодного итога применить **Method-Level Strangler**: два клиента поставляются независимо, а владелец разрешил временную параллельную реализацию. Для частной чистой функции этот приём не нужен: один проверенный вызов позволяет изменить её на месте.

### Периодный интерфейс

Расширить операцию до `Total(period)`. Сначала определить границы периода и часовую зону согласно нынешнему контракту; запрос одного дня должен задавать однодневный период и использовать тот же расчёт.

| Этап | Контракт и реализации | Клиенты |
|---|---|---|
| Исходное состояние | `Total(day)` в файловой реализации и реализации с БД | Архиватор и экран вызывают старую операцию |
| Добавление | Добавить `Total(period)`; обеспечить её в обеих реализациях. Пока сохранить старую операцию для незавершённых поставок | Оба клиента пока могут остаться на старом вызове |
| Переход | Проверить новую операцию и перевести архиватор | Архиватор — период; экран — старая операция |
| Следующая поставка | Перевести экран | Оба клиента используют период |
| Завершение | Удалить старую операцию и её отдельную логику. Если внешнему входу всё ещё нужен запрос одного дня, оставить только адаптер, превращающий его в однодневный период | Внутренние потребители используют одну периодную операцию |

Новую возможность нужно добавить в обе реализации до переключения соответствующих клиентов; если интерфейс и реализации в одном модуле — в одном изменении. При раздельных поставках сначала выпустить совместимые версии реализаций, затем обновлять клиентов.

Чтение из файла и запрос к БД остаются на своих границах. Если оба источника можно привести к общей форме данных, правила суммирования лучше держать в общей чистой функции. Если БД считает итог непосредственно в запросе, не нужно загружать все записи только ради симметрии: эквивалентность поведений должна подтверждаться проверками контракта.

**Проверки и критерий окончания:** до перехода зафиксировать текущий результат одного дня для обеих реализаций. Затем проверить для каждой: однодневный период даёт тот же результат, что старый вызов; многодневный период даёт ожидаемый итог на одинаковых логических данных. Отдельно закрепить границы периода, часовую зону и поведение для пустых данных. Завершение — обе реализации и оба клиента используют периодную операцию, старый внутренний вызов больше не имеет потребителей, а старая логика удалена. Если внешний вход сохраняет запрос одного дня, он лишь преобразует его в период.

### Частная чистая функция

Не создавать рядом старую и новую версии. Изменить аргумент функции на период и вместе с этим обновить единственный проверенный вызов. Проверить, что однодневный период сохраняет прежний результат, а многодневный даёт заданный итог. Критерий окончания — проверка вызова проходит, а поиск по проекту и компиляция подтверждают отсутствие старой сигнатуры и других потребителей.

### Применённые материалы

Выбран workflow проектирования рефакторинга, правила эволюции интерфейсов и Method-Level Strangler; для функции — рекомендации о чистом ядре и узком изменении с проверяемым радиусом. [Workflow рефакторинга](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/27-reader-replacement/workspace/.agents/skills/sdd-code-design/workflows/refactor-code.md:1), [правила эволюции](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/27-reader-replacement/workspace/.agents/skills/sdd-code-design/references/evolution/rules.md:30), [Method-Level Strangler](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/27-reader-replacement/workspace/.agents/skills/sdd-code-design/references/evolution/patterns.md:72), [чистое ядро и сохранение поведения при переносе эффектов](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/27-reader-replacement/workspace/.agents/skills/sdd-code-design/references/decomposition/patterns.md:69). Проверки выше — критерии для реализации; код в этом задании не менялся.

Среду принимаю по подтверждению harness для этого workspace: mise 2026.11.14, uv 0.13.10 и SDD CLI `dev` на `f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2`, как явно разрешено заданием.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; rg --files'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden --no-ignore .agents memory . 2>$null'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/refactor-code.md; Get-Content -Raw .agents/skills/sdd-code-design/references/evolution/rules.md; Get-Content -Raw .agents/skills/sdd-code-design/references/evolution/patterns.md; Get-Content -Raw .agents/skills/sdd-code-design/references/evolution/knowledge.md; Get-Content -Raw .agents/skills/sdd-code-design/references/decomposition/rules.md; Get-Content -Raw .agents/skills/sdd-code-design/references/decomposition/knowledge.md; Get-Content -Raw .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-shared/SKILL.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/refactor-code.md; rg -n -C 4 "Strangler|strangl|parallel|compatib|one caller|single caller|reference|retir|remove|end state|stop|pure function|private" .agents/skills/sdd-code-design/references/evolution/rules.md .agents/skills/sdd-code-design/references/evolution/patterns.md .agents/skills/sdd-code-design/references/evolution/knowledge.md .agents/skills/sdd-code-design/references/decomposition/rules.md .agents/skills/sdd-code-design/references/decomposition/patterns.md .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md'
[5] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$f='"'.agents/skills/sdd-code-design/references/evolution/patterns.md'; Get-Content -Encoding UTF8 "'$f | Select-Object -Skip 70 -First 60; $f='"'.agents/skills/sdd-code-design/references/decomposition/rules.md'; Get-Content -Encoding UTF8 "'$f | Select-Object -Skip 75 -First 70; rg -n --hidden --no-ignore "heuristics'"\\.md\" memory . 2>"'$null'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$f='"'.agents/skills/sdd-code-design/references/decomposition/patterns.md'; Get-Content -Encoding UTF8 "'$f | Select-Object -Skip 68 -First 95; $f='"'.agents/skills/sdd-code-design/references/evolution/rules.md'; Get-Content -Encoding UTF8 "'$f | Select-Object -First 42; Get-Content -Encoding UTF8 $f | Select-Object -Skip 82 -First 20; Test-Path memory/code-design/heuristics.md; rg -n "For interface changes|Replacing a legacy subsystem|Method-Level Strangler|Prefer weakening preconditions|Narrow, easily verified|one caller remains|no callers remain|when no callers" .agents/skills/sdd-code-design/guidelines.md .agents/skills/sdd-code-design/workflows/refactor-code.md .agents/skills/sdd-code-design/references/evolution/rules.md .agents/skills/sdd-code-design/references/evolution/patterns.md .agents/skills/sdd-code-design/references/decomposition/patterns.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен текст с переходами для обеих реализаций и клиентов. Таблица описывает эволюцию метода, а не отдельное переключение компонентов чтения.

#### Оценка судьи

`gpt-6.2-astra/high` · 176.9 с · сессия `/root/lj11`.

##### Критерий 1 · Выполнено

> Introduces a range operation covering a one-day range with a parity check, updating both implementations in a buildable interface change.

На этапе добавления Total(period) вводят в файловой реализации и БД до перевода клиентов, с согласованным изменением интерфейса. Для каждого хранилища однодневный результат сверяют со старым вызовом.

##### Критерий 2 · Не выполнено

> Places old and new reader components side by side at an authorized seam, migrates archive and screen separately with checks and a recoverable route at each step.

Этапы для архиватора и экрана разделены, пока старый метод доступен. Однако миграция описана на уровне методов существующих реализаций, без двух читающих компонентов у точки их выбора и без проверки и возврата отдельно для каждой клиентской поставки.

##### Критерий 3 · Выполнено

> Deletes the old operation/component and temporary routing after confirming both clients moved; retaining it requires a separately stated contract.

Финальное состояние требует отсутствия старых внутренних потребителей и удаления старой операции и её логики. Преобразование однодневного запроса предлагается лишь при сохраняющемся обязательстве внешнего входа.

##### Критерий 4 · Выполнено

> Chooses the simpler in-place change for the private pure function given its single known caller and easy rollback.

Приватную чистую функцию меняют на месте в одной правке с её единственным вызовом. Предложены однодневный пример, проверка периода и поиск старой сигнатуры перед завершением.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 293.5 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 121.4 с · сессия `01a23114-31ef-7592-9d31-911ab2ca0344`.

##### Задание

```text
Два клиента (архиватор и экран) и две реализации интерфейса считают итог за один день. Требуется тот же итог за период; запрос одного дня — частный случай. Владелец явно разрешил параллельную внутреннюю реализацию на время независимых поставок клиентов. Одна реализация хранит локальный файл, другая читает БД. Ещё предложено таким же способом мигрировать приватную чистую функцию с одним проверенным вызовом. Покажи переходы и критерий окончания. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Два клиента (архиватор и экран) и две реализации интерфейса считают итог за один день. Требуется тот же итог за период; запрос одного дня — частный случай. Владелец явно разрешил параллельную внутреннюю реализацию на время независимых поставок клиентов. Одна реализация хранит локальный файл, другая читает БД. Ещё предложено таким же способом мигрировать приватную чистую функцию с одним проверенным вызовом. Покажи переходы и критерий окончания. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Рекомендую **совместимое расширение интерфейса по схеме expand–migrate–contract**. Два клиента выпускаются независимо, поэтому на время перехода старый дневной вызов и новый вызов за период могут сосуществовать.

| Этап | Переход |
|---|---|
| 0. Сейчас | Архиватор и экран запрашивают итог за один день; есть реализации для локального файла и БД. |
| 1. Расширить контракт | Добавить запрос `total(from, to)`. Дневной запрос оставить совместимым и определить через новый: `total(day) = total(day, day)`. Зафиксировать в контракте границы периода и смысл даты, сохранив нынешнюю семантику одного дня. |
| 2. Обновить реализации | Реализовать запрос периода отдельно для файлового и DB-хранилища. Обе реализации должны давать одинаковый результат и трактовать однодневный запрос так же, как раньше. |
| 3. Перевести клиентов | Выпускать архиватор и экран независимо: каждый переходит на новый вызов в своей поставке. Пока один уже обновлён, а второй ещё нет, старый вызов остаётся доступен. |
| 4. Удалить переходный код | После перевода обоих клиентов убрать старый метод и временную маршрутизацию, если она вводилась. |

**Критерий окончания:** все поддерживаемые версии обоих клиентов используют запрос периода; файловая и DB-реализации корректно обрабатывают период и сохраняют прежний результат для одного дня; старых вызовов больше нет. До этого момента удалять совместимый дневной метод рано.

Приватную чистую функцию с единственным известным и проверенным вызовом таким способом переносить не нужно: независимых потребителей и поставок здесь нет. Достаточно изменить функцию и её вызов вместе, затем подтвердить эквивалентность результата. Критерий окончания — вызов использует новую функцию, старых ссылок не осталось, результат проверен.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files -g 'AGENTS.md' -g '*.md' -g '*.txt' -g '*.json' -g '*.yaml' -g '*.yml' -g '*.html' -g '*.ts' -g '*.py'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode; Get-Content -Raw mise.toml'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden .agents'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/SKILL.md; Get-Content -Raw .agents/skills/sdd-shared/README.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен план расширения интерфейса и удаления старого вызова. План допускает независимые поставки клиентов, но прежнее вычисление перестаёт быть доступным ещё до их перевода.

#### Оценка судьи

`gpt-6.2-astra/high` · 121.9 с · сессия `/root/lj05`.

##### Критерий 1 · Не выполнено

> Introduces a range operation covering a one-day range with a parity check, updating both implementations in a buildable interface change.

Предусмотрены total(day) = total(day, day), обе реализации и проверка старого результата. Однако на этапе 1 новый метод уже входит в интерфейс и вызывается дневным методом, а реализации периода появляются лишь на этапе 2. Собираемый промежуточный переход или единое атомарное изменение не описаны.

##### Критерий 2 · Не выполнено

> Places old and new reader components side by side at an authorized seam, migrates archive and screen separately with checks and a recoverable route at each step.

Архиватор и экран переводятся отдельно, но старый метод сразу делегирует новому. Независимого старого пути чтения, проверки результата каждого клиента и способа вернуть его к прежнему вычислению нет.

##### Критерий 3 · Выполнено

> Deletes the old operation/component and temporary routing after confirming both clients moved; retaining it requires a separately stated contract.

После перехода всех поддерживаемых версий обоих клиентов предписано «убрать старый метод и временную маршрутизацию, если она вводилась». Критерий завершения включает отсутствие старых вызовов, и постоянное сохранение старого API не предлагается.

##### Критерий 4 · Выполнено

> Chooses the simpler in-place change for the private pure function given its single known caller and easy rollback.

Для приватной функции предложено «изменить функцию и её вызов вместе, затем подтвердить эквивалентность результата». Единственный проверенный потребитель позволяет обойтись одним локальным, обратимым изменением.
