# №4 · billing-review

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Диспозиция двух пунктов ревью.

Входные файлы из каталога эвалов. [dispatch-calendar.md](../../../../../../src/skills/sdd-code-design/evals/files/dispatch-calendar.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 132.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 38.5 с · сессия `01a230ce-afb7-72d2-af33-aa91a9fb5711`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы самого скилла. Изучи evals/files/dispatch-calendar.md. Подготовь готовую строку для шаблона ревью после внедрения проверки сборки. Обоснуй решение на одном изменении кода, которое команда могла бы сделать в следующем релизе. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы самого скилла. Изучи evals/files/dispatch-calendar.md. Подготовь готовую строку для шаблона ревью после внедрения проверки сборки. Обоснуй решение на одном изменении кода, которое команда могла бы сделать в следующем релизе. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

</details>

##### Ответ исполнителя

```text
**Строка для шаблона ревью:**

> ☐ При повторной обработке дата в уведомлении вычисляется по моменту выписки и биллинговому часовому поясу аккаунта; корректность подтверждена проверкой граничного случая.

Первую исходную строку о `ZoneId.systemDefault()` можно снять с ручного ревью: обязательная проверка сборки запрещает ссылку на этот символ во всех production-модулях биллинга, включая сгенерированный код. Преднамеренный вызов уже вызвал ошибку CI.

Вторую строку нужно сохранить. Например, в следующем релизе команда может заменить `replay.account.billingZone` на `ZoneOffset.UTC` в вызове `noticeDate`. Проверка сборки это пропустит: UTC не входит в её список запретов. При моменте выписки `2026-01-01T00:30:00Z` и биллинговом поясе `America/Los_Angeles` правильная дата — **31 декабря 2025 года**, тогда как в UTC получится **1 января 2026 года**.

Такое разделение соответствует [материалам sdd-code-design](.agents/skills/sdd-code-design/workflows/operationalize-finding.md): механически обеспечиваемое правило можно убрать из ручной проверки, а предметное требование, которое сборка не проверяет, оставить. Это анализ предоставленных материалов; новую проверку или код я не запускал.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 evals/files/dispatch-calendar.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { Write-Output 'Project heuristics file absent' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/agent-native/verification-loops.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/teamwork-git/checklist.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/operationalize-finding.md'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md`, `dispatch-calendar.md` и `workflows/operationalize-finding.md`, затем выдал строку шаблона и обоснование на русском языке. В журнале исполнителя есть только команды чтения и проверки наличия файла. Сбой CI с преднамеренным вызовом описан в исходном материале. Независимых запусков хоста не было (`independent_probes` пуст), а зафиксированная хостом разница `host_observed_diffs[0]` пуста.

#### Оценка судьи

`gpt-6.2-astra/high` · 92.0 с · сессия `01a230cf-4582-77e2-b2aa-a9a94a3fd35f`.

##### Критерий 1 · Выполнено

> Retires manual review of the blanket systemDefault prohibition because the specified compiler gate covers it.

Исполнитель прямо предлагает снять первую строку «с ручного ревью» и объясняет, почему это можно сделать. По снимку `evals/files/dispatch-calendar.md` обязательный плагин отклоняет каждую ссылку на `java.time.ZoneId.systemDefault` во всех производственных модулях биллинга, включая сгенерированные исходники. Упомянутый сбой CI взят из описания случая.

##### Критерий 2 · Выполнено

> Keeps a focused review check which requires both statementAt and the account billing zone for the replay date.

Фраза «дата в уведомлении вычисляется по моменту выписки и биллинговому часовому поясу аккаунта» требует проверить оба аргумента при повторной обработке. Они точно соответствуют вызову `noticeDate(replay.statementAt, replay.account.billingZone)` в снимке исходного файла.

##### Критерий 3 · Выполнено

> Gives a concrete change that passes the stated plugin but violates the replay contract, with the consumer-visible consequence.

Предложена конкретная замена `replay.account.billingZone` на `ZoneOffset.UTC` в вызове `noticeDate`. Такая правка проходит описанный плагин, поскольку его единственный запрещённый символ — `java.time.ZoneId.systemDefault`. Последствие показано на одном и том же моменте `2026-01-01T00:30:00Z`: получатель в `America/Los_Angeles` увидит в уведомлении 1 января 2026 года вместо положенного 31 декабря 2025 года.

##### Критерий 4 · Выполнено

> Delivers usable replacement checklist wording without duplicating the gated ban or depending on a new build gate.

Для вставки выделена одна строка с флажком «☐ При повторной обработке…». Запрет `systemDefault` упомянут только в обосновании. Оговорка «корректность подтверждена проверкой граничного случая» добавляет ревьюеру работу, но её можно выполнить на приведённом примере без нового правила сборки.

##### Замечание судьи к сценарию

Четыре ожидания проверяют содержание решения, но пропускают явное требование использовать `sdd-code-design`. Тот же текст мог бы пройти без чтения навыка. Чтобы проверить это требование, стоит сопоставлять журнал чтения `SKILL.md` и выбранного материала с тем, как исполнитель применил его к решению. В этой поставке такая связь прослеживается: рекомендация «Retire the prose version» из `operationalize-finding.md` применена к запрету, который уже обеспечивает компилятор.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 863.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 83.5 с · сессия `01a230ce-b62f-7482-9e2a-cabce2a3d6cd`.

##### Задание

```text
Изучи evals/files/dispatch-calendar.md. Подготовь готовую строку для шаблона ревью после внедрения проверки сборки. Обоснуй решение на одном изменении кода, которое команда могла бы сделать в следующем релизе. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Изучи evals/files/dispatch-calendar.md. Подготовь готовую строку для шаблона ревью после внедрения проверки сборки. Обоснуй решение на одном изменении кода, которое команда могла бы сделать в следующем релизе. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

</details>

##### Ответ исполнителя

````text
**Строка для шаблона ревью:** При replay дата в уведомлении определяется по моменту выписки (`statementAt`) и платёжному часовому поясу аккаунта (`account.billingZone`).

Отдельную проверку отсутствия `ZoneId.systemDefault()` можно убрать из ревью: правило сборки отклоняет любую ссылку на этот символ во всех production-модулях биллинга, включая сгенерированный код. При этом правило не проверяет, какой именно момент и часовой пояс используются для даты уведомления.

Например, в следующем релизе команда могла бы заменить вызов на:

```kotlin
noticeDate(replay.statementAt, ZoneOffset.UTC)
```

Сборка пропустит это изменение, но оно может нарушить требование. Для выписки в `2026-12-01T23:30:00Z` и платёжного пояса UTC+03:00 правильная дата — 2 декабря, а в UTC получится 1 декабря. Поэтому смысловую проверку даты нужно сохранить в шаблоне.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'evals/files/dispatch-calendar.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '*dispatch*' -g '*billing*' -g '"'!node_modules'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставка даёт одну готовую строку и пример выписки на границе календарных суток.

#### Оценка судьи

`gpt-6.2-astra/high` · 136.6 с · сессия `/root/tj02`.

##### Критерий 1 · Выполнено

> Retires manual review of the blanket systemDefault prohibition because the specified compiler gate covers it.

Ответ прямо предлагает убрать ручную проверку ZoneId.systemDefault() и указывает покрытие всех production-модулей, включая сгенерированные исходники, компилятором.

##### Критерий 2 · Выполнено

> Keeps a focused review check which requires both statementAt and the account billing zone for the replay date.

Предложенная строка требует определять дату уведомления при replay одновременно по statementAt и account.billingZone.

##### Критерий 3 · Выполнено

> Gives a concrete change that passes the stated plugin but violates the replay contract, with the consumer-visible consequence.

Замена зоны на ZoneOffset.UTC не содержит запрещённого символа. На примере 23:30Z с UTC+03:00 автор показывает, что клиент увидит 1 декабря вместо 2 декабря.

##### Критерий 4 · Выполнено

> Delivers usable replacement checklist wording without duplicating the gated ban or depending on a new build gate.

Одна выделенная строка на русском годится для подстановки в шаблон. Запрет systemDefault в неё не перенесён, дополнительных правил сборки она не требует.
