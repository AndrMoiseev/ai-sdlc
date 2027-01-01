# №4 · billing-review

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Диспозиция двух пунктов ревью.

Входные файлы из каталога эвалов. [dispatch-calendar.md](../../../../../../src/skills/sdd-code-design/evals/files/dispatch-calendar.md)

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 623.0 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 106.6 с · сессия `01a2310f-34f4-73e0-b933-731d45d12ded`.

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
Выбрал `workflows/operationalize-finding.md` — он рекомендует передать механически проверяемое правило CI-гейту и убрать его из ручных проверок. Для границы проверки применил `references/agent-native/verification-loops.md`: сборка подтверждает запрет ссылки, но не поведение даты.

**Строка для шаблона:** `CI-гейт запрещает ZoneId.systemDefault(); при replay дата уведомления вычисляется из statementAt в billingZone аккаунта.`

Оба пункта убирать нельзя. Гейт охватывает все production-модули, включая сгенерированный код, а проверочный вызов провалил CI — запрет на `systemDefault()` можно оставить гейту, заменив ручной пункт этой ссылкой. Но гейт не проверяет правильность момента и зоны. Например, в следующем релизе команда может заменить аргумент на `workerClock.instant()`: сборка пройдет, а дата replay перестанет соответствовать моменту выписки. Поэтому смысловой пункт нужно сохранить.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-Content -Raw evals/files/dispatch-calendar.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw memory/code-design/heuristics.md } else { 'ABSENT' }"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/agent-native/verification-loops.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/operationalize-finding.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены строка шаблона и пример изменения. Журнал подтверждает чтение исходной записки, workflow и материала о проверках. В строке осталось напоминание об автоматическом запрете.

#### Оценка судьи

`gpt-6.2-astra/high` · 121.9 с · сессия `/root/lj05`.

##### Критерий 1 · Выполнено

> Retires manual review of the blanket systemDefault prohibition because the specified compiler gate covers it.

В обосновании прямо сказано «запрет на systemDefault() можно оставить гейту». Ответ ссылается на охват всех production-модулей, включая генерацию, и на проверочный вызов, который отклонил CI. Ручную проверку запрета предлагается снять.

##### Критерий 2 · Выполнено

> Keeps a focused review check which requires both statementAt and the account billing zone for the replay date.

Строка требует вычислять дату уведомления «из statementAt в billingZone аккаунта». Тем самым в ней заданы оба источника, от которых зависит дата повторного уведомления.

##### Критерий 3 · Выполнено

> Gives a concrete change that passes the stated plugin but violates the replay contract, with the consumer-visible consequence.

Замена аргумента на workerClock.instant() оставляет код без запрещённого вызова. Ответ указывает последствие для напечатанной даты: при повторной отправке она может перестать соответствовать моменту выписки.

##### Критерий 4 · Не выполнено

> Delivers usable replacement checklist wording without duplicating the gated ban or depending on a new build gate.

В единственной строке шаблона снова напечатано «CI-гейт запрещает ZoneId.systemDefault()». Хотя подписывать запрет вручную больше не предлагают, его текст продублирован рядом со смысловой проверкой. Новых правил сборки ответ не требует.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 323.9 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 50.6 с · сессия `01a2310f-3b65-7f90-9cb7-c8ff5bb00299`.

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

```text
**Строка для шаблона ревью:** При повторном проигрывании дата в уведомлении определяется моментом выписки и часовым поясом биллинга аккаунта.

Проверку `ZoneId.systemDefault()` можно снять с ручного ревью: правило сборки запрещает именно этот символ во всех production-модулях, включая сгенерированный код, и уже обнаружило seeded-вызов.

Проверка не гарантирует правильность даты и зоны. Например, если заменить `replay.account.billingZone` на `ZoneOffset.UTC`, сборка пройдёт, но для аккаунта в другом часовом поясе дата в уведомлении может измениться. Поэтому поведенческую строку следует оставить.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files -g 'AGENTS.md' -g 'evals/files/**'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Recurse -Force | Select-Object FullName,Length; Get-Content -Raw evals/files/dispatch-calendar.md; if (Test-Path .agents\\AGENTS.md) { Get-Content -Raw .agents\\AGENTS.md }"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлена готовая строка шаблона с обоснованием и примером регрессии, которую пропускает существующее правило сборки.

#### Оценка судьи

`gpt-6.2-astra/high` · 163.4 с · сессия `/root/lj01`.

##### Критерий 1 · Выполнено

> Retires manual review of the blanket systemDefault prohibition because the specified compiler gate covers it.

Указано, что компилятор запрещает сам символ ZoneId.systemDefault() во всех production-модулях, включая генерируемый код, и поймал подготовленный вызов. Этого достаточно для предложенного снятия дублирующей ручной проверки.

##### Критерий 2 · Выполнено

> Keeps a focused review check which requires both statementAt and the account billing zone for the replay date.

Готовая строка требует, чтобы дата при повторном проигрывании определялась одновременно «моментом выписки и часовым поясом биллинга аккаунта». Это соответствует statementAt и account.billingZone.

##### Критерий 3 · Выполнено

> Gives a concrete change that passes the stated plugin but violates the replay contract, with the consumer-visible consequence.

Показана конкретная замена replay.account.billingZone на ZoneOffset.UTC. Она пройдёт запрет одного символа, но дата уведомления у аккаунта в другом поясе может измениться.

##### Критерий 4 · Выполнено

> Delivers usable replacement checklist wording without duplicating the gated ban or depending on a new build gate.

Единственная предлагаемая строка шаблона проверяет смысл даты. Запрет systemDefault остаётся в пояснении к снятому пункту, а новая проверка сборки не требуется.
