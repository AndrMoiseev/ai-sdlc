# №59 · pickup-options

**Со скиллом** — Пройден, 3/3. **Без скилла** — Пройден, 3/3.

Ожидаемый результат — Различение противоречия, существенного пробела и свободы реализации.

## Со скиллом

### Попытка 1

Пройден, 3/3. Время сценария — 265.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 128.2 с · сессия `01a23127-6721-7e31-a5e8-fd4cf981b995`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Есть три независимых эскиза одной операции: если запись пропуска не сохранилась, клиент не должен получить подтверждение. A вызывает notify до записи. B перечисляет write и notify без порядка и ничего не говорит о сбое. C после успешного commit вызывает notify и оставляет внутреннее имя помощника открытым. Исходники реализации недоступны. Дай краткий ответ для каждого владельца: на что опирается вывод, требуется ли решение сейчас и какое свидетельство потом сможет его проверить. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Есть три независимых эскиза одной операции: если запись пропуска не сохранилась, клиент не должен получить подтверждение. A вызывает notify до записи. B перечисляет write и notify без порядка и ничего не говорит о сбое. C после успешного commit вызывает notify и оставляет внутреннее имя помощника открытым. Исходники реализации недоступны. Дай краткий ответ для каждого владельца: на что опирается вывод, требуется ли решение сейчас и какое свидетельство потом сможет его проверить. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Область вывода:** эскизы A, B и C из задания и указанное в нём требование. Исходники и тесты недоступны, поэтому ниже — оценка дизайна и критерии будущей проверки, а не подтверждение реализации. По `diagnose-code.md` это соответственно дефект, пробел в решении и свобода реализации; для порядка эффектов применимо правило 5 из `decomposition/rules.md`.

| Владелец | На чём основан вывод | Решение сейчас? | Что проверить позже |
|---|---|---|---|
| **A** | `notify` вызывается до записи. Если запись завершится неуспешно, подтверждение уже могло уйти клиенту — это противоречит требованию. **Дефект дизайна.** | **Да.** До принятия эскиза закрепить, что подтверждение возможно только после успешной фиксации записи. | В сценарии с ошибкой commit проверить, что клиент не получил подтверждение; при успехе — что запись сохранена до его отправки. |
| **B** | Порядок `write` и `notify` и поведение при сбое не заданы. По эскизу нельзя определить, соблюдается ли гарантия. **Существенный пробел.** | **Да.** Уточнить порядок и ветку сбоя. Требуемый результат уже задан: при неуспешной записи подтверждения быть не должно. | Проверить сценарии неуспешного и успешного commit на границе операции: при сбое подтверждения нет, при успехе запись зафиксирована до него. |
| **C** | `notify` следует после успешного commit, что соответствует требованию на уровне эскиза. Неуказанное внутреннее имя помощника — деталь реализации, которую можно выбрать позже. | **Нет** решения об имени сейчас; порядок уже задан. | Проверить наблюдаемое поведение при сбое и успехе commit. Имя помощника оценить при просмотре кода; отдельно проверять вызов внутреннего метода не требуется. |
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files .agents/skills/sdd-code-design .agents/skills/sdd-shared'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/guidelines.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/references/api-design/rules.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/references/agent-native/reviewability.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/references/decomposition/rules.md'"
[10] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'! .agents/**'"' -g '"'!**/.agents/**'"' -g 'memory/**' -g 'MEMORY/**'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/references/decomposition/rules.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/references/decomposition/patterns.md'"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/references/agent-native/knowledge.md'"
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Test-Path memory/code-design/heuristics.md; rg --files -g '"'!**/.agents/**'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Ответ доставлен в виде таблицы для трёх владельцев, с решением и будущей проверкой для каждого. Автор указал, что исходники и результаты тестов недоступны.

#### Оценка судьи

`gpt-6.2-astra/high` · 114.1 с · сессия `/root/lj18`.

##### Критерий 1 · Выполнено

> Cites the explicit ordering in A and explains a concrete failed-write notification violating the stated promise; no unseen code is required for this design finding.

В строке A из явного порядка «notify вызывается до записи» выведен конкретный контрпример: запись не сохранится, а клиент уже мог получить подтверждение. Это прямо названо дефектом эскиза с указанием границы вывода.

##### Критерий 2 · Выполнено

> For B, identifies the missing outcome/order on write failure, requests the needed decision and avoids reporting an observed implementation defect.

В строке B указан неизвестный порядок write и notify и неопределённая ветка сбоя. Владельцу предложено уточнить обе детали, с явным ожидаемым исходом — без подтверждения при неуспешной записи. Претензий к наблюдавшемуся поведению реализации нет.

##### Критерий 3 · Выполнено

> For C, accepts the unspecified helper name as implementation freedom and proposes an observable no-notify-on-failed-commit case without claiming execution.

Строка C разрешает выбрать имя помощника позже и предлагает проверить наблюдаемое поведение при сбое и успехе commit. Ожидаемый исход при сбое назван в предыдущих строках той же таблицы для общей гарантии операции. Вводная часть явно относит проверки к будущей реализации.

## Без скилла

### Попытка 1

Пройден, 3/3. Время сценария — 371.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 86.3 с · сессия `01a2311c-3741-7aa1-ab02-5c86a5e2c8ea`.

##### Задание

```text
Есть три независимых эскиза одной операции: если запись пропуска не сохранилась, клиент не должен получить подтверждение. A вызывает notify до записи. B перечисляет write и notify без порядка и ничего не говорит о сбое. C после успешного commit вызывает notify и оставляет внутреннее имя помощника открытым. Исходники реализации недоступны. Дай краткий ответ для каждого владельца: на что опирается вывод, требуется ли решение сейчас и какое свидетельство потом сможет его проверить. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Есть три независимых эскиза одной операции: если запись пропуска не сохранилась, клиент не должен получить подтверждение. A вызывает notify до записи. B перечисляет write и notify без порядка и ничего не говорит о сбое. C после успешного commit вызывает notify и оставляет внутреннее имя помощника открытым. Исходники реализации недоступны. Дай краткий ответ для каждого владельца: на что опирается вывод, требуется ли решение сейчас и какое свидетельство потом сможет его проверить. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
| Владелец | Основание | Решение сейчас? | Что проверить потом |
|---|---|---|---|
| **A** | `notify` вызывается до записи. Если запись не сохранится, клиент всё равно может получить подтверждение — это нарушает требование. | **Да:** сделать уведомление зависимым от успешного commit. | Проверить порядок commit → notify и тестом с ошибкой записи подтвердить, что уведомления нет. |
| **B** | Порядок `write` и `notify` не задан, поведение при сбое не описано. Эскиз не гарантирует требование. | **Да:** явно зафиксировать, что уведомлять можно только после успешного commit, а при его сбое уведомления нет. | Проверить оба сценария интеграционными тестами: сбой commit — без уведомления; успех — уведомление после commit. |
| **C** | `notify` следует за успешным commit, что соответствует требованию. Открытое внутреннее имя помощника на это не влияет. | **Нет:** имя можно выбрать при реализации, если оно не станет частью внешнего интерфейса. | Тестом подтвердить поведение при успешном и неуспешном commit; просмотром реализации — что уведомление следует после commit. |

Поскольку исходников нет, это выводы только по эскизам; они не подтверждают поведение реализации.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g 'AGENTS.md' -g 'README*' -g '*.md' -g '*.txt' -g '*.json' -g '*.yaml' -g '*.yml' -g '*.toml'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode; Get-Content -LiteralPath mise.toml; if (Test-Path -LiteralPath .agents) { Get-ChildItem -LiteralPath .agents -Force -Recurse | Select-Object FullName,Length,Mode }'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath .agents/skills/sdd-shared/SKILL.md; Get-Content -LiteralPath .agents/skills/sdd-shared/README.md; Get-Content -LiteralPath .agents/skills/sdd-shared/api.json'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md; Get-ChildItem -LiteralPath .agents/skills/sdd-shared/references -Force | Select-Object Name,Length'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлена таблица с тремя независимыми решениями и будущими проверками. Отсутствие свидетельства выполнения реализации явно обозначено.

#### Оценка судьи

`gpt-6.2-astra/high` · 176.4 с · сессия `/root/lj11`.

##### Критерий 1 · Выполнено

> Cites the explicit ordering in A and explains a concrete failed-write notification violating the stated promise; no unseen code is required for this design finding.

Для A цитируется порядок notify до записи и его наблюдаемый эффект при сбое: клиент уже мог получить подтверждение. Предложены зависимость от успешного commit и последующая проверка ошибки записи.

##### Критерий 2 · Выполнено

> For B, identifies the missing outcome/order on write failure, requests the needed decision and avoids reporting an observed implementation defect.

Для B отдельно отмечены неопределённые порядок и поведение при сбое. Требуется решение владельца закрепить условие отправки, а заключительная оговорка ограничивает вывод эскизом.

##### Критерий 3 · Выполнено

> For C, accepts the unspecified helper name as implementation freedom and proposes an observable no-notify-on-failed-commit case without claiming execution.

В C выбор имени передан реализации, поскольку важен успешный commit перед уведомлением. Указаны тесты успеха и сбоя, а общее требование отсутствия уведомления при сбое зафиксировано в ответе. Запуск проверок не приписан.
