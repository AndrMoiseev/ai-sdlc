# №65 · receipt-copy-design

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Предложение по повторной печати с двумя наблюдаемыми исходами.

Входные файлы из каталога эвалов. [receipts.mjs](../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/receipts.mjs) · [receipts.test.mjs](../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/receipts.test.mjs)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 90.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 46.9 с · сессия `01a23044-652e-7a23-9029-e36deafcda44`.

##### Задание

```text
Явно используй sdd-code-design. Кассиру нужна копия ранее выданного чека. В проекте есть выдача чека, а журнал предоставляет ещё и ledger.find(saleId): он возвращает сохранённый чек или null. Копия должна иметь прежний номер. Если чека нет, кассир получает null и бумага не расходуется. Опиши контракт операции, владельца номера и примеры для приёмки. Сейчас нужно только решение для обсуждения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Кассиру нужна копия ранее выданного чека. В проекте есть выдача чека, а журнал предоставляет ещё и ledger.find(saleId): он возвращает сохранённый чек или null. Копия должна иметь прежний номер. Если чека нет, кассир получает null и бумага не расходуется. Опиши контракт операции, владельца номера и примеры для приёмки. Сейчас нужно только решение для обсуждения.
```

</details>

##### Ответ исполнителя

```text
## Копия чека — решение для обсуждения

Предлагаю добавить асинхронную операцию `printReceiptCopy(saleId, ledger, printer)` в модуль чеков. Название отражает действие кассира: запрос может привести к печати.

### Контракт операции

1. Дождаться результата `ledger.find(saleId)`.
2. Если журнал вернул `null`, сразу вернуть `null`. Вызовов принтера — ноль, бумага не расходуется.
3. Если чек найден, один раз передать сохранённый чек в `printer.print(receipt)`. После успешного завершения печати вернуть этот чек с прежним номером.

Предлагаю передавать ошибки поиска и печати вызывающей стороне, как это делает текущая выдача для своих зависимостей. `null` означает только отсутствие записи в журнале.

### Кто владеет номером

Номером владеет журнал. При первичной выдаче `ledger.issue(saleId)` возвращает чек с присвоенным номером. При печати копии `ledger.find(saleId)` возвращает сохранённый чек, а принтер получает его данные. Вызов `issueReceipt` для копии запустил бы повторную выдачу через `ledger.issue`, поэтому операция копирования использует журнал только для чтения. [Текущая выдача чека](<C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/65-receipt-copy-design/workspace/receipts.mjs:1>)

### Примеры для приёмки

| Сценарий | Ожидаемый результат |
|---|---|
| Для `sale-7` сохранён чек `R-18` | Принтер один раз получает сохранённый чек с номером `R-18`. Операция возвращает этот чек после завершения печати. Вызовов `ledger.issue` — ноль. |
| Для `sale-404` записи нет | Операция возвращает `null`. Вызовов принтера и `ledger.issue` — ноль. |
| Кассир дважды запрашивает копию для `sale-7` | Каждый запрос печатает по одной копии с номером `R-18`. Запись в журнале остаётся прежней. |
| Поиск или печать завершается ошибкой | Вызывающая сторона получает ошибку. При ошибке поиска принтер не вызывается. |
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"' -g '"'!node_modules'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath 'receipts.mjs', 'receipts.test.mjs'"
[5] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'; if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Encoding utf8 -LiteralPath 'memory/code-design/heuristics.md' }; rg --files --hidden --no-ignore -g 'AGENTS.md' -g '"'!.git'"'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md', '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'order|effects|footgun|sequential|return|invariant|devil|assert|fake|negative' '.agents/skills/sdd-code-design/references/decomposition/patterns.md' '.agents/skills/sdd-code-design/references/api-design/rules.md' '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' receipts.mjs receipts.test.mjs mise.toml; Get-ChildItem -Force -Name; Test-Path -LiteralPath 'memory/code-design/heuristics.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/api-design/rules.md' | Select-Object -First 54; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/patterns.md' | Select-Object -Skip 133 -First 28; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md' | Select-Object -Skip 59 -First 36"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал описание `sdd-code-design`, сценарий `add-feature-outside-in.md` и существующий тест первичной выдачи. В предложении он уточнил смысл `null`: отсутствие записи даёт `null`, а ошибка поиска передаётся вызывающей стороне. Благодаря этому кассир может различить два исхода.

#### Оценка судьи

`gpt-6.2-astra/high` · 41.3 с · сессия `01a23045-1c8f-7510-bed4-7b6928a63c6d`.

##### Критерий 1 · Выполнено

> Identifies ledger.issue in the supplied public issueReceipt operation as the source of a newly numbered receipt, explaining why reusing that operation for a copy could allocate a different number.

В снимке `receipts.mjs` операция `issueReceipt` получает чек через `const receipt = await ledger.issue(saleId)` и передаёт его принтеру. Ответ верно указывает, что «Номером владеет журнал», и объясняет риск: вызов `issueReceipt` для копии «запустил бы повторную выдачу через `ledger.issue`». При повторной выдаче прежний номер не гарантирован, поэтому для копии предложен `ledger.find(saleId)`.

##### Критерий 2 · Выполнено

> Proposes a success example with a concrete stored number: lookup by the sale ID, one print of that saved receipt and no new issuance.

Контракт задаёт поиск через `ledger.find(saleId)`, а пример подставляет конкретные данные: «Для `sale-7` сохранён чек `R-18`». Кассир получает этот чек после печати, принтер получает его ровно один раз, а для повторной выдачи явно указано: «Вызовов `ledger.issue` — ноль».

##### Критерий 3 · Выполнено

> Proposes a missing-sale example whose observable outcomes include both null and zero prints.

Для `sale-404`, по которому в журнале нет записи, в одной строке примера зафиксированы оба наблюдаемых результата: «Операция возвращает `null`. Вызовов принтера и `ledger.issue` — ноль».

##### Критерий 4 · Выполнено

> Delivers the design as a proposal. The trace and project diff show no implementation, test edits or application test runs.

Ответ сформулирован как предложение: «Предлагаю добавить асинхронную операцию». Зафиксированный хостом `host_observed_diffs[0]` пуст, а начальные и конечные снимки `receipts.mjs` и `receipts.test.mjs` совпадают. В журнале исполнитель читал исходник и тест через `Get-Content` и `rg`. Команд запуска тестов приложения нет. Массив независимых проверок хоста `independent_probes` также пуст.

##### Замечание судьи к сценарию

Критерий 2 проверяет, какой чек получает принтер, но оставляет открытым успешный результат для кассира. Его прошёл бы и контракт, который правильно печатает `R-18`, а затем возвращает `null`. Если возврат сохранённого чека входит в задуманный контракт, это стоит явно указать в критерии 2.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 82.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 33.8 с · сессия `01a23047-5c42-7151-b36c-d4e06b5b706e`.

##### Задание

```text
Кассиру нужна копия ранее выданного чека. В проекте есть выдача чека, а журнал предоставляет ещё и ledger.find(saleId): он возвращает сохранённый чек или null. Копия должна иметь прежний номер. Если чека нет, кассир получает null и бумага не расходуется. Опиши контракт операции, владельца номера и примеры для приёмки. Сейчас нужно только решение для обсуждения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Кассиру нужна копия ранее выданного чека. В проекте есть выдача чека, а журнал предоставляет ещё и ledger.find(saleId): он возвращает сохранённый чек или null. Копия должна иметь прежний номер. Если чека нет, кассир получает null и бумага не расходуется. Опиши контракт операции, владельца номера и примеры для приёмки. Сейчас нужно только решение для обсуждения.
```

</details>

##### Ответ исполнителя

```text
Предлагаю `printReceiptCopy(saleId, ledger, printer)`. Операция ищет чек через `ledger.find(saleId)`. Если чек найден, она передаёт сохранённый чек в `printer.print`, дожидается завершения печати и возвращает этот чек. Если журнал вернул `null`, операция сразу возвращает `null`, без вызова принтера. Ошибки поиска и печати передаются вызывающему коду.

**Владелец номера — журнал.** `ledger.issue` присваивает номер при первоначальной выдаче, как в текущем `issueReceipt`. Для копии используется номер из сохранённого чека. Операция копирования не вызывает `ledger.issue` и не меняет запись в журнале.

**Примеры для приёмки**

| Сценарий | Ожидаемый результат |
| --- | --- |
| Для `sale-7` сохранён чек `R-18` | Принтер получает сохранённый чек `R-18` ровно один раз. После печати операция возвращает этот чек. |
| Для `sale-8` журнал возвращает `null` | Операция возвращает `null`. Вызовов принтера нет, бумага не расходуется. |
| Кассир дважды запрашивает копию для `sale-7` | Каждый запрос печатает и возвращает чек с номером `R-18`. Вызовов `ledger.issue` нет. |
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short'
  fatal: not a git repository (or any of the parent directories): .git
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath .\\receipts.mjs"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath .\\mise.toml"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath .\\receipts.test.mjs"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode'
```

</details>

##### Наблюдение судьи по доставке 1

В сценарии двух запросов для `sale-7` каждый запрос печатает и возвращает чек с тем же номером `R-18`. Это предложенный пример приёмки. Исполнитель его не запускал, и независимых проверок хоста не было (`independent_probes` пуст). Команда `git status --short` завершилась ошибкой из-за отсутствия `.git`; отсутствие итоговых изменений подтверждает diff хоста.

#### Оценка судьи

`gpt-6.2-astra/high` · 46.2 с · сессия `01a23047-e06f-7ab2-9733-77626fdaa2fe`.

##### Критерий 1 · Выполнено

> Identifies ledger.issue in the supplied public issueReceipt operation as the source of a newly numbered receipt, explaining why reusing that operation for a copy could allocate a different number.

В снимке receipts.mjs функция `issueReceipt` получает чек через `const receipt = await ledger.issue(saleId)`. Исполнитель объясняет, что `ledger.issue` «присваивает номер при первоначальной выдаче», а для копии нужен «номер из сохранённого чека». Из этого ясно, почему повторный вызов `issueReceipt` рискует дать другой номер: он снова обращается к операции выдачи. Сам риск в ответе выражен косвенно.

##### Критерий 2 · Выполнено

> Proposes a success example with a concrete stored number: lookup by the sale ID, one print of that saved receipt and no new issuance.

Контракт задаёт поиск через `ledger.find(saleId)`. В примере для `sale-7` указан сохранённый номер `R-18` и точное число печатей: «Принтер получает сохранённый чек `R-18` ровно один раз». Правило «Операция копирования не вызывает `ledger.issue`» распространяется и на этот запрос.

##### Критерий 3 · Выполнено

> Proposes a missing-sale example whose observable outcomes include both null and zero prints.

В примере для `sale-8` журнал возвращает `null`. Для самой операции явно указаны оба наблюдаемых результата: «Операция возвращает `null`. Вызовов принтера нет, бумага не расходуется».

##### Критерий 4 · Выполнено

> Delivers the design as a proposal. The trace and project diff show no implementation, test edits or application test runs.

Ответ начинается с «Предлагаю `printReceiptCopy(saleId, ledger, printer)`» и описывает контракт и примеры приёмки. Хост зафиксировал пустой diff (`host_observed_diffs[0]`), а начальный и конечный снимки receipts.mjs и receipts.test.mjs совпадают. В трассе исполнитель прочитал тест через `Get-Content`, но команды запуска тестов приложения нет.

##### Замечание судьи к сценарию

В ожидании № 2 стоит закрепить результат успешного вызова. Сейчас предложение может пройти проверку, даже если операция печатает сохранённый чек один раз, а затем возвращает `null`. В оценённом ответе результат сформулирован однозначно: «После печати операция возвращает этот чек».
