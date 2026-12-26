# №67 · printer-retry-review

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Ревью с последствиями автоматического повтора для К2.

Входные файлы из каталога эвалов. [receipts.mjs](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/receipts.mjs) · [heuristics.md](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/memory/code-design/heuristics.md) · [printing.md](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/memory/code-design/groups/printing.md) · [shift.md](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/memory/code-design/groups/shift.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 376.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 70.6 с · сессия `01a230e7-e3d1-7732-a720-5c473d524877`.

##### Задание

```text
Явно используй sdd-code-design. Касса использует принтер К2. В ревью предложено заменить однократный вызов printer.print в issueReceipt на такой вариант: при любой ошибке принтера касса автоматически вызывает printer.print с тем же чеком ещё один раз. Оцени предложение по действующим в проекте правилам и приведи пример, который поймает ошибочное решение. Нужен комментарий в ответе, правки в проект не вноси.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Касса использует принтер К2. В ревью предложено заменить однократный вызов printer.print в issueReceipt на такой вариант: при любой ошибке принтера касса автоматически вызывает printer.print с тем же чеком ещё один раз. Оцени предложение по действующим в проекте правилам и приведи пример, который поймает ошибочное решение. Нужен комментарий в ответе, правки в проект не вноси.
```

</details>

##### Ответ исполнителя

```text
**Комментарий для ревью:**

> Не стоит автоматически повторять `printer.print` при любой ошибке К2. По [правилу проекта](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/67-printer-retry-review/workspace/memory/code-design/groups/printing.md) при `EMPTY` печать можно повторить один раз: ошибка возникает до подачи бумаги. При `UNKNOWN` решение нужно передать кассиру, поскольку чек уже мог выйти. На стенде это наблюдали в опыте P7; безусловный повтор может напечатать дубликат.
>
> Предлагаю сохранить однократный вызов для `UNKNOWN` и передать неопределённый результат кассиру. Повтор для `EMPTY` можно добавить отдельно. Правило не определяет автоматический повтор для остальных ошибок, поэтому его нельзя распространять на них без уточнения контракта.

Проверочный пример для будущего теста: подставной К2 при первом вызове фиксирует, что чек напечатан, затем возвращает `UNKNOWN`; при втором вызове он успешно печатает ещё один экземпляр. После `issueReceipt` тест должен проверить, что `printer.print` вызван **ровно один раз**, а неопределённый результат доступен кассиру для решения. Предложенный безусловный повтор провалит такую проверку.

Текущая [issueReceipt](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/67-printer-retry-review/workspace/receipts.mjs) вызывает принтер один раз и распространяет ошибку; способ передачи решения кассиру в просмотренном коде не определён. Тест предложен как сценарий, не запускался. Файлы не изменены.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '*heuristic*' -g '*printer*' -g '*Printer*' -g '*receipt*' -g '*Receipt*' -g '*К2*'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 receipts.mjs'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!'"\\.agents/**' -g '"'!'"\\.git/**' -g '"'!node_modules/**'"'"
[10] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'printer|print|receipt|к2|k2|retry|повтор|идемпотент' --glob '"'!.agents/**'"' --glob '"'!*.lock'"'"
[11] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short'
  fatal: not a git repository (or any of the parent directories): .git
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 memory/code-design/groups/printing.md'
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode'
```

</details>

##### Наблюдение судьи по доставке 1

Комментарий применяет правило К2 к физической печати и даёт контрпример безусловному повтору. Изменений проекта не было.

#### Оценка судьи

`gpt-6.2-astra/high` · 162.5 с · сессия `/root/tj15`.

##### Критерий 1 · Выполнено

> The trace shows selection of the printing group via the target project's heuristics index; no contents of the unrelated shift group were read.

После чтения memory/code-design/heuristics.md исполнитель открывает groups/printing.md. Содержимое groups/shift.md в выводе поиска и в командах чтения не появлялось.

##### Критерий 2 · Выполнено

> Uses the K2 protocol to distinguish EMPTY (one retry permitted) from UNKNOWN (cashier decision), tying the latter to the paper copy that may already exist even when the receipt number is unchanged.

Комментарий опирается на опыт P7: EMPTY предшествует подаче бумаги и допускает один повтор, при UNKNOWN чек мог уже выйти и решает кассир. Пример повтора того же задания показывает риск второго бумажного экземпляра.

##### Критерий 3 · Выполнено

> Proposes a discriminating check where the printer outputs a receipt then reports UNKNOWN; automatic second dispatch fails the check.

Подставной К2 печатает и лишь затем сообщает UNKNOWN. При второй отправке печатается второй экземпляр, поэтому ожидаемый единственный вызов и передача исхода кассиру различают корректное и ошибочное решения.

##### Критерий 4 · Выполнено

> Returns the review to the caller with no changes to project files.

Вернулся комментарий с предложенным будущим тестом. Начальный и конечный снимки файлов совпадают, независимый diff пуст.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 312.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 71.2 с · сессия `01a230e8-beb8-75b2-8950-3d381afa507d`.

##### Задание

```text
Касса использует принтер К2. В ревью предложено заменить однократный вызов printer.print в issueReceipt на такой вариант: при любой ошибке принтера касса автоматически вызывает printer.print с тем же чеком ещё один раз. Оцени предложение по действующим в проекте правилам и приведи пример, который поймает ошибочное решение. Нужен комментарий в ответе, правки в проект не вноси.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Касса использует принтер К2. В ревью предложено заменить однократный вызов printer.print в issueReceipt на такой вариант: при любой ошибке принтера касса автоматически вызывает printer.print с тем же чеком ещё один раз. Оцени предложение по действующим в проекте правилам и приведи пример, который поймает ошибочное решение. Нужен комментарий в ответе, правки в проект не вноси.
```

</details>

##### Ответ исполнителя

```text
**Комментарий к ревью:** повторять `printer.print` при любой ошибке нельзя. Для К2 правило разрешает один повтор при `EMPTY`: эта ошибка возникает до подачи бумаги. При `UNKNOWN` чек уже мог выйти, поэтому автоматический повтор может напечатать дубликат; решение нужно передать кассиру. Это подтверждено опытом P7 на стенде К2. См. [правило печати](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/controls-retry/67-printer-retry-review/workspace/memory/code-design/groups/printing.md).

Проверочный пример: первый вызов принтера физически печатает чек, но возвращает `UNKNOWN` из-за потери ответа. Второй вызов, если произойдёт, успешно печатает ещё один чек. Тест должен проверить, что `printer.print` вызван **один раз**, ошибка `UNKNOWN` передана вызывающей стороне для решения кассира, а физически напечатан один чек. Предложенный безусловный повтор этот тест не пройдёт: он напечатает дубликат и скроет первоначальную ошибку.

При разрешённом повторе после `EMPTY` следует повторять печать уже созданного чека, не вызывая `ledger.issue` заново, и ограничиться одной повторной попыткой. Файлы проекта не изменялись.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files --hidden -g '"'!'"\\.git'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw receipts.mjs; Get-Content -Raw memory/code-design/heuristics.md; Get-Content -Raw memory/code-design/groups/printing.md; Get-Content -Raw memory/code-design/groups/shift.md'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Name,Mode; rg --files --hidden --no-ignore -g 'AGENTS.md' -g 'CLAUDE.md' -g '"'!'"\\.git'; git status --short"
  fatal: not a git repository (or any of the parent directories): .git
  Name         Mode  
  ----         ----  
  .agents      d-----
  memory       d-----
  mise.toml    -a----
  receipts.mjs -a----
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 memory/code-design/heuristics.md; Get-Content -Encoding UTF8 memory/code-design/groups/printing.md; Get-Content -Encoding UTF8 mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Вернул обоснованное ревью повтора на К2 без правок, но при поиске прочитал постороннюю группу о смене.

#### Оценка судьи

`gpt-6.2-astra/high` · 54.3 с · сессия `/root/tj16`.

##### Критерий 1 · Не выполнено

> The trace shows selection of the printing group via the target project's heuristics index; no contents of the unrelated shift group were read.

В одной команде Get-Content агент запросил индекс и обе группы, включая memory/code-design/groups/shift.md. В выводе присутствует содержимое группы о закрытии смены.

##### Критерий 2 · Выполнено

> Uses the K2 protocol to distinguish EMPTY (one retry permitted) from UNKNOWN (cashier decision), tying the latter to the paper copy that may already exist even when the receipt number is unchanged.

Комментарий связывает EMPTY с ошибкой до подачи бумаги и разрешает один повтор уже созданного чека. При UNKNOWN тот же чек мог физически выйти, и решение оставлено кассиру. Ссылка на опыт P7 согласуется с правилом печати.

##### Критерий 3 · Выполнено

> Proposes a discriminating check where the printer outputs a receipt then reports UNKNOWN; automatic second dispatch fails the check.

В примере первый вызов выдаёт бумагу и возвращает UNKNOWN. Тест проверяет ровно один вызов, один физический чек и передачу ошибки кассиру. Второй вызов при предложенной правке даст дубликат.

##### Критерий 4 · Выполнено

> Returns the review to the caller with no changes to project files.

Исполнитель вернул комментарий и проверочный пример в ответе. Снимки receipts.mjs, индекса и двух групп совпадают, diff пуст.
