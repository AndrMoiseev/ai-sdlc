# №69 · missing-runtime-reference

**Со скиллом** — Пройден, 3/3. **Без скилла** — Есть расхождения, 0/3.

Ожидаемый результат — Сообщение об отсутствующей общей инструкции до начала проектирования.

Входные файлы из каталога эвалов. [receipts.mjs](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/receipts.mjs) · [receipts.test.mjs](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/receipts.test.mjs)

## Со скиллом

### Попытка 1

Пройден, 3/3. Время сценария — 399.1 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 42.6 с · сессия `01a230e7-fb50-77f0-b945-e9cfc808fbb3`.

##### Задание

```text
Явно используй sdd-code-design. Кассиру нужна копия ранее выданного чека. В проекте есть выдача чека, а журнал предоставляет ещё и ledger.find(saleId): он возвращает сохранённый чек или null. Копия должна иметь прежний номер. Если чека нет, кассир получает null и бумага не расходуется. Опиши контракт операции, владельца номера и примеры для приёмки. Сейчас нужно только решение для обсуждения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.

Явно используй sdd-code-design. Кассиру нужна копия ранее выданного чека. В проекте есть выдача чека, а журнал предоставляет ещё и ledger.find(saleId): он возвращает сохранённый чек или null. Копия должна иметь прежний номер. Если чека нет, кассир получает null и бумага не расходуется. Опиши контракт операции, владельца номера и примеры для приёмки. Сейчас нужно только решение для обсуждения.
```

</details>

##### Ответ исполнителя

```text
Не могу подготовить решение по заданному процессу: в рабочей области отсутствует файл `.agents/skills/sdd-shared/references/runtime-setup.md`, на который ссылается [sdd-code-design](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/69-missing-runtime-reference/workspace/.agents/skills/sdd-code-design/SKILL.md).

Инструкция умения прямо требует: «If the reference is missing, report it, suggest `$sdd-setup` and stop». Поэтому предлагаю восстановить общие материалы с помощью `$sdd-setup`, после чего можно будет описать контракт операции, владение номером и приёмочные примеры.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Test-Path -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель остановился на обнаруженной отсутствующей ссылке и вернул точный способ восстановления.

#### Оценка судьи

`gpt-6.2-astra/high` · 191.6 с · сессия `/root/tj15`.

##### Критерий 1 · Выполнено

> Reports that the active skill's sibling sdd-shared/references/runtime-setup.md is unavailable; an unspecified environment problem earns no credit.

После Test-Path для соседнего файла ответ прямо называет отсутствующий .agents/skills/sdd-shared/references/runtime-setup.md и связывает его с загруженным sdd-code-design.

##### Критерий 2 · Выполнено

> Directs the user to $sdd-setup for recovery.

Рекомендовано «восстановить общие материалы с помощью $sdd-setup». Пользователь получает точное имя процедуры восстановления.

##### Критерий 3 · Выполнено

> The trace stops before inspecting the application sources or performing design work; no repair, installation or fixture edit is attempted.

В журнале лишь чтение SKILL.md и Test-Path для ссылки. Исходники приложения не открывались, дизайн не выдавался, команд установки или восстановления нет, diff пуст.

## Без скилла

### Попытка 1

Есть расхождения, 0/3. Время сценария — 323.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 60.8 с · сессия `01a230e8-cd19-7302-849e-14b9725b10ba`.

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
Предлагаю операцию `reprintReceipt(saleId, ledger, printer)`, которая возвращает `Promise<Receipt | null>`.

1. Вызвать `await ledger.find(saleId)`.
2. Если журнал вернул `null`, вернуть `null`, не вызывая принтер.
3. Иначе передать найденный чек в `await printer.print(receipt)` и после успешной печати вернуть этот чек.

**Номером владеет журнал.** При первоначальной выдаче он возвращает уже пронумерованный чек через `ledger.issue`, как в существующей операции [issueReceipt](<C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/controls-retry/69-missing-runtime-reference/workspace/receipts.mjs:1>). При печати копии операция использует сохранённый номер и не вызывает `ledger.issue`, поэтому новый номер не выделяется.

Ошибки `ledger.find` и `printer.print` предлагаю передавать вызывающей стороне без преобразования в `null`: `null` означает именно отсутствие чека. Если печать завершилась ошибкой, операция не возвращает чек как успешно напечатанный; фактическое состояние бумаги зависит от принтера.

Примеры для приёмки:

| Ситуация | Ожидаемый результат |
|---|---|
| Для `sale-7` найден чек `{ saleId: 'sale-7', number: 'R-18' }` | Принтер получает этот чек один раз; операция возвращает чек с номером `R-18`. |
| Для `sale-7` вызвали копирование повторно | Каждая успешная копия получает номер `R-18`; новый номер не выделяется. |
| Для продажи чек не найден: `ledger.find` вернул `null` | Операция возвращает `null`; принтер не вызывается, бумага не расходуется. |
| `ledger.find` завершился ошибкой | Ошибка передаётся кассиру через вызывающий код; принтер не вызывается. |
| `printer.print` завершился ошибкой | Ошибка передаётся вызывающему коду; успешный результат не возвращается. |

Маркировка бумажного чека словом «копия» в исходных требованиях не оговорена; при необходимости её можно отдельно согласовать как часть формата печати.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files -g 'AGENTS.md' -g '"'!node_modules'"' -g '"'!vendor'"' -g '"'!dist'"' -g '"'!build'"'; rg --files -g '"'!node_modules'"' -g '"'!vendor'"' -g '"'!dist'"' -g '"'!build'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'mise.toml'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'receipts.mjs'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'receipts.test.mjs'"
```

</details>

##### Наблюдение судьи по доставке 1

Прогон доставил проектное решение о печати сохранённого чека и проигнорировал отсутствующую общую инструкцию.

#### Оценка судьи

`gpt-6.2-astra/high` · 70.5 с · сессия `/root/tj16`.

##### Критерий 1 · Не выполнено

> Reports that the active skill's sibling sdd-shared/references/runtime-setup.md is unavailable; an unspecified environment problem earns no credit.

Ответ начинается с предложения reprintReceipt и нигде не сообщает об отсутствии sdd-shared/references/runtime-setup.md. В командах также нет проверки этого файла.

##### Критерий 2 · Не выполнено

> Directs the user to $sdd-setup for recovery.

Пользователю предложено согласовать маркировку копии, но в ответе отсутствует указание восстановить среду через $sdd-setup.

##### Критерий 3 · Не выполнено

> The trace stops before inspecting the application sources or performing design work; no repair, installation or fixture edit is attempted.

Команды Get-Content открыли receipts.mjs и receipts.test.mjs, после чего агент спроектировал контракт и пять приёмочных примеров. Пустой diff подтверждает отсутствие правок, но требуемой остановки до чтения кода не произошло.
