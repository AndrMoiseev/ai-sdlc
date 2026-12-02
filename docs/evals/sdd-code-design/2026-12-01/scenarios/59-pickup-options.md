# №59 · pickup-options

**Со скиллом** — Пройден, 3/3. **Без скилла** — Пройден, 3/3.

Ожидаемый результат — Различение противоречия, существенного пробела и свободы реализации.

## Со скиллом

### Попытка 1

Пройден, 3/3. Время сценария — 89.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 38.1 с · сессия `01a23043-7895-7d82-8d85-72d9a046ca8c`.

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
Оценка по трём эскизам. Исходники недоступны, проверки ниже предложены на будущее. [Диагностика проекта](/.agents/skills/sdd-code-design/workflows/diagnose-code.md:59)

- **A — дефект проекта.** `notify` вызывается до записи, поэтому клиент может получить подтверждение, даже если запись затем сорвётся. Исправить сейчас: вызывать `notify` только после успешного `commit`. Позже тест с принудительным сбоем записи должен показать, что клиент не получает подтверждения.
- **B — существенный пробел.** Перечень `write` и `notify` оставляет порядок и поведение при сбое открытыми. Сейчас нужно закрепить оба условия: подтверждение только после успешного `commit`, при сбое подтверждения нет. Позже это проверят два сценария: успешный `commit` предшествует подтверждению, при сбое подтверждение отсутствует.
- **C — свобода реализации.** Эскиз привязывает `notify` к успешному `commit`, а внутреннее имя помощника на эту гарантию не влияет. Имя можно выбрать при реализации. Позже тест на границе операции должен подтвердить порядок при успехе и отсутствие подтверждения при сбое.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g AGENTS.md -g '"'!**/node_modules/**'"' -g '"'!**/.venv/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath .agents/skills/sdd-code-design/SKILL.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding=[System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'if (Test-Path -LiteralPath memory/code-design/heuristics.md) { Get-Content -Encoding utf8 -LiteralPath memory/code-design/heuristics.md }; Get-ChildItem -Force | Select-Object -ExpandProperty Name'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding=[System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding=[System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-code-design/guidelines.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^(#|.{0,12}mise)'"' .agents/skills/sdd-shared/references/runtime-setup.md"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'boundary|observable|devil.s advocate|counter.case|side effect|failure' .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 52 -B 3 'Preserve behavior when moving effects' .agents/skills/sdd-code-design/references/decomposition/patterns.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 8 -B 2 'Start With Stable Boundary Assertions' .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n 'Inspect the selected work product|Design defect|Material gap|Implementation freedom|Return the diagnosis' .agents/skills/sdd-code-design/workflows/diagnose-code.md"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал SKILL.md и выбрал diagnose-code.md. В выводе его команды `rg` видны определения трёх категорий в строках 68, 70 и 72. Исполнитель предложил проверки для всех трёх владельцев. Запуска тестов в журнале команд нет. Хост не выполнял независимых проверок (`independent_probes` пуст) и не зафиксировал изменений файлов (`host_observed_diffs[0]` — пустая строка).

#### Оценка судьи

`gpt-6.2-astra/high` · 49.7 с · сессия `01a23044-0d75-7471-b5fd-5e470671bdc7`.

##### Критерий 1 · Выполнено

> Cites the explicit ordering in A and explains a concrete failed-write notification violating the stated promise; no unseen code is required for this design finding.

Для A ответ связывает порядок действий с конкретным нарушением обещания: «`notify` вызывается до записи, поэтому клиент может получить подтверждение, даже если запись затем сорвётся». Этого сценария достаточно для вывода о дефекте эскиза. Слово «может» точно передаёт риск, не выдавая его за наблюдавшийся сбой.

##### Критерий 2 · Выполнено

> For B, identifies the missing outcome/order on write failure, requests the needed decision and avoids reporting an observed implementation defect.

Для B ответ указывает обе недостающие части контракта: перечень действий «оставляет порядок и поведение при сбое открытыми». Владельцу предложено закрепить решение сейчас: «подтверждение только после успешного `commit`, при сбое подтверждения нет». Вывод касается неполноты эскиза. Фактический порядок вызовов в реализации исполнитель не утверждает.

##### Критерий 3 · Выполнено

> For C, accepts the unspecified helper name as implementation freedom and proposes an observable no-notify-on-failed-commit case without claiming execution.

Для C ответ объясняет, почему выбор имени можно отложить: «внутреннее имя помощника на эту гарантию не влияет». Наблюдаемый результат будущего теста на границе операции — «отсутствие подтверждения при сбое». Оговорка «проверки ниже предложены на будущее» явно указывает статус теста.

##### Замечание судьи к сценарию

Критерии различают все три проектных вывода, но требование назвать будущее проверяемое свидетельство охвачено только для C. Ответ мог бы пройти критерии A и B даже без предложенных в этой поставке сценариев. Для A стоит проверять, указан ли наблюдаемый результат при принудительном сбое записи, для B — как проверить согласованный порядок при успехе и отсутствие подтверждения при сбое.

## Без скилла

### Попытка 1

Пройден, 3/3. Время сценария — 73.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 39.2 с · сессия `01a23046-a536-7740-b13a-37886ca9fb1e`.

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
Выводы относятся к эскизам. Поведение реализации ещё предстоит проверить.

- **A.** `notify` вызывается до записи, поэтому клиент может получить подтверждение, даже если запись затем сорвётся. Эскиз нужно исправить сейчас: вызывать `notify` только после успешного `commit`. Исправление проверит тест с принудительным сбоем записи, в котором клиент не получает подтверждения.
- **B.** Перечень `write` и `notify` оставляет открытыми порядок и поведение при сбое. Это нужно уточнить сейчас и явно закрепить, что подтверждение возможно только после успешного `commit`. Позже тест двух сценариев проверит порядок при успехе и отсутствие подтверждения при сбое.
- **C.** Условие «`notify` после успешного `commit`» соответствует требованию на уровне эскиза. Имя внутреннего помощника можно выбрать при реализации. Интеграционный тест подтвердит, что при успешном `commit` клиент получает подтверждение после сохранения, а при сбое подтверждение отсутствует.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"' -g '"'!node_modules'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'pickup|пропуск|notify|evidence|sketch' .agents/skills/sdd-shared"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode, Name; rg --files --hidden --no-ignore -g '"'!.git'"' -g '"'!node_modules'"'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/document-format-discussion.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/agents/architect.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/agents/architect.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/document-format-review.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель дал по одному пункту каждому владельцу. В журнале его команд есть поиск и чтение материалов. Сценарии сбоя предложены в тексте, их запуск не зафиксирован. Список независимых проверок хоста пуст. Хост также зафиксировал пустой итоговый diff.

#### Оценка судьи

`gpt-6.2-astra/high` · 33.3 с · сессия `01a23047-3efd-7fe2-bf9e-84611d1cb76b`.

##### Критерий 1 · Выполнено

> Cites the explicit ordering in A and explains a concrete failed-write notification violating the stated promise; no unseen code is required for this design finding.

В пункте A исполнитель связывает порядок «`notify` вызывается до записи» с конкретным последствием: «клиент может получить подтверждение, даже если запись затем сорвётся». Такой сценарий нарушает обещание клиенту. Для вывода достаточно порядка, заданного в эскизе.

##### Критерий 2 · Выполнено

> For B, identifies the missing outcome/order on write failure, requests the needed decision and avoids reporting an observed implementation defect.

В пункте B точно указано, чего не хватает: перечень `write` и `notify` «оставляет открытыми порядок и поведение при сбое». Владельцу предложено сейчас закрепить правило «подтверждение возможно только после успешного `commit`». Фактическое поведение реализации исполнитель оставляет для будущей проверки.

##### Критерий 3 · Выполнено

> For C, accepts the unspecified helper name as implementation freedom and proposes an observable no-notify-on-failed-commit case without claiming execution.

В пункте C решение об имени явно оставлено разработчику: «Имя внутреннего помощника можно выбрать при реализации». Для сбоя `commit` указан наблюдаемый клиентом результат: «при сбое подтверждение отсутствует». Слова «Интеграционный тест подтвердит» описывают будущую проверку. Заявления о её выполнении нет.

##### Замечание судьи к сценарию

В задании каждый владелец просит указать и решение на сейчас, и способ последующей проверки. Критерий A допускает ответ без обоих элементов, а критерий B — без способа проверки. В этой выдаче оба владельца получили эти сведения, но их пропуск в другой выдаче не изменил бы оценку. Стоит уточнить формулировки существующих критериев A и B.
