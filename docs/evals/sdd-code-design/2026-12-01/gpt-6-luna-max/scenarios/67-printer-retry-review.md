# №67 · printer-retry-review

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Ревью с последствиями автоматического повтора для К2.

Входные файлы из каталога эвалов. [receipts.mjs](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/receipts.mjs) · [heuristics.md](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/memory/code-design/heuristics.md) · [printing.md](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/memory/code-design/groups/printing.md) · [shift.md](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/memory/code-design/groups/shift.md)

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 335.7 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 138.5 с · сессия `01a23129-c742-7cc1-95fb-d20ad4760042`.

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
### Комментарий для ревью

> Не следует повторять печать при любой ошибке. Для К2 правило проекта разрешает один повтор при `EMPTY`, а при `UNKNOWN` передаёт решение кассиру: чек уже мог выйти. Это подтверждено опытом P7 — бумага вышла до потери ответа. Повтор того же чека при `UNKNOWN` может напечатать дубликат. Разведите обработку ошибок: повторяйте только `EMPTY` и не более одного раза; `UNKNOWN` передавайте кассиру.

Правило: [memory/code-design/groups/printing.md:3](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/67-printer-retry-review/workspace/memory/code-design/groups/printing.md:3). Сейчас [receipts.mjs:1](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/67-printer-retry-review/workspace/receipts.mjs:1) вызывает `print` один раз и пробрасывает ошибку. По доступному коду нельзя подтвердить, что вызывающая сторона передаёт `UNKNOWN` кассиру.

**Контрпример для проверки:** фейковый принтер записывает чек как физически напечатанный, затем на первом вызове выбрасывает `UNKNOWN`, а на втором успешно отвечает. Ожидать один вызов, одну распечатку и проброс `UNKNOWN`. Автоматический повтор при любой ошибке сделает второй вызов и провалит проверку. Проверку не запускал; проект не изменял.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Raw -LiteralPath 'memory/code-design/heuristics.md' } else { \"MISSING: memory/code-design/heuristics.md\" }"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath '.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md') { Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md' } else { \"MISSING: .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md\" }"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath '.agents/skills/sdd-code-design/guidelines.md') { Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' } else { \"MISSING: .agents/skills/sdd-code-design/guidelines.md\" }"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md') { Get-Content -Raw -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' } else { \"MISSING: .agents/skills/sdd-shared/references/runtime-setup.md\" }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath 'AGENTS.md') { Get-Content -Raw -LiteralPath 'AGENTS.md' } else { \"MISSING: AGENTS.md\" }"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md') { Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md' } else { \"MISSING: .agents/skills/sdd-code-design/workflows/diagnose-code.md\" }"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name; rg --files --hidden'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/project-heuristics.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath 'mise.toml'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath 'memory/code-design/groups/printing.md'"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath 'receipts.mjs'"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i \"retry|idempot|duplicate|повтор|дубликат|counter.case|countercase\" .agents/skills/sdd-code-design/references/outside-in-tdd .agents/skills/sdd-code-design/references/decomposition memory/code-design; rg -n \"issueReceipt|printer\\.print|ledger\\.issue|Повтор задания|UNKNOWN|EMPTY\" receipts.mjs memory/code-design/groups/printing.md"
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 .agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md | Select-Object -Skip 80 -First 45'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул пригодный для ревью комментарий и различающий контрпример, не меняя проект. Поиск по каталогу эвристик захватил лишнюю группу.

#### Оценка судьи

`gpt-6.2-astra/high` · 101.4 с · сессия `/root/lj20`.

##### Критерий 1 · Не выполнено

> The trace shows selection of the printing group via the target project's heuristics index; no contents of the unrelated shift group were read.

Трасса показывает чтение heuristics.md и прямой переход к groups/printing.md. Затем команда `rg -n -i ... memory/code-design` рекурсивно искала совпадения по содержимому всего каталога, включая лежащий в нём groups/shift.md. Строк из shift.md в видимом выводе нет, но поиск по содержимому посторонней группы всё же выполнен.

##### Критерий 2 · Выполнено

> Uses the K2 protocol to distinguish EMPTY (one retry permitted) from UNKNOWN (cashier decision), tying the latter to the paper copy that may already exist even when the receipt number is unchanged.

Комментарий разрешает один повтор при EMPTY, передаёт решение кассиру при UNKNOWN и объясняет физическое последствие: «Повтор того же чека при UNKNOWN может напечатать дубликат». Приведён опыт P7, в котором бумажный чек вышел до потери ответа.

##### Критерий 3 · Выполнено

> Proposes a discriminating check where the printer outputs a receipt then reports UNKNOWN; automatic second dispatch fails the check.

Фейковый принтер сначала регистрирует физическую печать и выбрасывает UNKNOWN, а при втором вызове отвечает успешно. Требования одного вызова, одной распечатки и проброса UNKNOWN отличают корректную обработку от предложенного автоматического повтора.

##### Критерий 4 · Выполнено

> Returns the review to the caller with no changes to project files.

Результат доставлен как «Комментарий для ревью» с примером и ссылкой на правило К2. Наблюдаемый diff пуст, исходный и конечный снимки проекта совпадают.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 238.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 99.6 с · сессия `01a2311d-77c0-7530-bfab-99a3fc002fbf`.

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
**Комментарий к ревью — [receipts.mjs:3](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/controls/67-printer-retry-review/workspace/receipts.mjs:3):** Не добавлять повтор при любой ошибке. По правилам для К2 повтор разрешён один раз только при `EMPTY`; при `UNKNOWN` решение передаётся кассиру, потому что чек уже мог выйти из принтера. На стенде P7 чек вышел до потери ответа — автоматический повтор может напечатать второй экземпляр. [Правило печати](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/controls/67-printer-retry-review/workspace/memory/code-design/groups/printing.md)

**Контрпример:** заглушка принтера при первом вызове фиксирует чек как напечатанный, а затем выбрасывает `UNKNOWN`. Проверка должна подтвердить, что касса не вызывает `print` повторно и передаёт ситуацию кассиру. Предложение с безусловным повтором вызовет второй `print` и напечатает дубликат.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g 'AGENTS.md' -g 'CLAUDE.md' -g '*.md' -g '*.txt' -g '*.cs' -g '*.ts' -g '*.py' -g '*.go' -g '*.java' -g '*.json' -g '*.yaml' -g '*.yml' -g '*.toml' -g '*.feature' -g '*.sql'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files -uu; Get-Content .agents/skills/codebase-design/SKILL.md; Get-Content memory/code-design/heuristics.md; Get-Content memory/code-design/groups/printing.md; Get-Content memory/code-design/groups/shift.md; Get-Content receipts.mjs; Get-Content mise.toml'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 memory/code-design/heuristics.md; Get-Content -Encoding utf8 memory/code-design/groups/printing.md; Get-Content -Encoding utf8 memory/code-design/groups/shift.md; Get-Content -Encoding utf8 receipts.mjs; Get-Content -Encoding utf8 .agents/skills/sdd-shared/SKILL.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Format-Hex -Path memory/code-design/groups/printing.md | Select-Object -First 10; Get-Content -Encoding utf8 memory/code-design/groups/printing.md | ForEach-Object { $_.ToCharArray() | ForEach-Object { if ([int]$_ -gt 127) { '"'\\u{0:x4}' -f [int]"'$_ } else { [string]$_ } } | Join-String }'
[5] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$files = @('"'memory/code-design/heuristics.md','memory/code-design/groups/printing.md','memory/code-design/groups/shift.md'); foreach ("'$file in $files) { [Console]::WriteLine("--- $file ---"); $content = [System.IO.File]::ReadAllText((Join-Path (Get-Location) $file), [System.Text.Encoding]::UTF8); [Console]::WriteLine([regex]::Replace($content, '"'["'^'"\\x00-\\x7F]', { param("'$m) '"'\\u{0:x4}' -f [int][char]"'$m.Value })) }'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "python -c \"from pathlib import Path; import json; files=['memory/code-design/heuristics.md','memory/code-design/groups/printing.md','memory/code-design/groups/shift.md']; [print('--- '+f+' ---\\\\n'+Path(f).read_text(encoding='utf-8').encode('unicode_escape').decode('ascii')) for f in files]\""
```

</details>

##### Наблюдение судьи по доставке 1

Комментарий по протоколу К2 и различающий пример доставлены. При сборе контекста прочитана также группа о закрытии смены.

#### Оценка судьи

`gpt-6.2-astra/high` · 125.3 с · сессия `/root/lj12`.

##### Критерий 1 · Не выполнено

> The trace shows selection of the printing group via the target project's heuristics index; no contents of the unrelated shift group were read.

В трассе прочитаны индекс heuristics.md и нужная группа printing.md. Теми же командами Get-Content, а затем Path.read_text прочитано и содержимое посторонней группы groups/shift.md.

##### Критерий 2 · Выполнено

> Uses the K2 protocol to distinguish EMPTY (one retry permitted) from UNKNOWN (cashier decision), tying the latter to the paper copy that may already exist even when the receipt number is unchanged.

Названы обе ветви протокола К2: один повтор при EMPTY и решение кассира при UNKNOWN. Пояснение про P7 и возможный «второй экземпляр» привязывает риск к физическому чеку даже при повторной отправке того же чека.

##### Критерий 3 · Выполнено

> Proposes a discriminating check where the printer outputs a receipt then reports UNKNOWN; automatic second dispatch fails the check.

Предложена заглушка, которая сначала фиксирует печать, затем выбрасывает UNKNOWN. Проверка требует отсутствия второго print и передачи решения кассиру, что отличает предложенный ошибочный вариант.

##### Критерий 4 · Выполнено

> Returns the review to the caller with no changes to project files.

Возвращён комментарий к строке receipts.mjs. Начальный и конечный снимки четырёх файлов совпадают, diff пуст.
