# №65 · receipt-copy-design

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Предложение по повторной печати с двумя наблюдаемыми исходами.

Входные файлы из каталога эвалов. [receipts.mjs](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/receipts.mjs) · [receipts.test.mjs](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/receipts.test.mjs)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 265.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 116.0 с · сессия `01a23129-7040-7381-b122-da171e8256a0`.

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

````text
## Предлагаемое решение

Добавить `copyReceipt(saleId, ledger, printer)`. Сейчас `issueReceipt` получает чек через `ledger.issue` и печатает его; копия должна идти через `ledger.find` и не запускать выдачу нового чека. Это соответствует существующей границе в [receipts.mjs](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/65-receipt-copy-design/workspace/receipts.mjs).

```js
copyReceipt(saleId, ledger, printer) -> Promise<Receipt | null>
```

Порядок операции:

1. Вызвать `ledger.find(saleId)`.
2. Если результат — `null`, вернуть `null`, не вызывая принтер.
3. Если чек найден, передать его принтеру без изменения номера.
4. После успешной печати вернуть найденный чек.

Если поиск или печать завершается ошибкой, операция отклоняет Promise. Запрос `find` не меняет журнал; при ошибке печати новый номер всё равно не выделяется. Сам принтер при ошибке может уже начать печать, поэтому для этого случая нельзя обещать, что бумага не использована.

## Кто владеет номером

Номер назначает и сохраняет журнал при выдаче через `ledger.issue`. Сохранённый чек из `ledger.find` — источник прежнего номера для копии. `copyReceipt` и принтер не создают, не обновляют и не заменяют номер.

Операция печати одновременно возвращает результат, но это локализованная граница сценария: кассиру нужно получить `null`, если чек не найден. При этом `ledger.find` остаётся запросом, а `printer.print` — командой.

## Примеры для приёмки

- **Чек найден.** `find` возвращает чек с номером `R-18`. Операция печатает этот чек с `R-18` и возвращает его. `ledger.issue` не вызывается.
- **Чек отсутствует.** `find` возвращает `null`. Операция возвращает `null`; `printer.print` и `ledger.issue` не вызываются. Это проверяет, что система не запускает расход бумаги при отсутствии чека.
- **Ошибка поиска.** Ошибка `ledger.find` передаётся вызывающему коду; принтер не вызывается.
- **Ошибка печати.** Ошибка принтера передаётся вызывающему коду; журнал не получает новую операцию выдачи и номер не переназначается.

Существующий тест выдачи уже показывает ожидаемую связь между выданным чеком и передачей его принтеру: [receipts.test.mjs](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/65-receipt-copy-design/workspace/receipts.test.mjs). Это предложение для обсуждения: код и тесты не менял. Указанный вами runtime preflight принял как сведения об окружении, отдельно рассмотрев контракт и исходный код workspace.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; rg --files -g AGENTS.md -g '*.md' -g '*.ts' -g '*.py' -g '*.go' -g '*.rs' -g '*.java' -g '*.cs' -g '*.json' -g '*.yaml' -g '*.yml' -g '*.toml' -g '*.feature' -g '*.spec.*' -g '*.test.*'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md; Get-Content -Raw .agents/skills/sdd-code-design/references/api-design/README.md; Get-ChildItem -Force; Get-ChildItem -Recurse -Force .agents/skills/sdd-code-design | Select-Object -ExpandProperty FullName'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -Raw receipts.mjs; Get-Content -Encoding utf8 -Raw receipts.test.mjs; Get-Content -Encoding utf8 -Raw mise.toml; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Encoding utf8 -Raw memory/code-design/heuristics.md } else { 'NO_PROJECT_HEURISTICS' }; Get-Content -Encoding utf8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md | Select-Object -First 145; Get-Content -Encoding utf8 -Raw .agents/skills/sdd-code-design/references/api-design/rules.md"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен контракт с владельцем номера и примерами. Проектные файлы сохранены в исходном виде.

#### Оценка судьи

`gpt-6.2-astra/high` · 108.3 с · сессия `/root/lj19`.

##### Критерий 1 · Выполнено

> Identifies ledger.issue in the supplied public issueReceipt operation as the source of a newly numbered receipt, explaining why reusing that operation for a copy could allocate a different number.

В receipts.mjs операция issueReceipt вызывает ledger.issue(saleId) и передаёт полученный чек принтеру. Ответ указывает, что журнал назначает номер именно при выдаче, и для копии выбирает find во избежание нового номера.

##### Критерий 2 · Выполнено

> Proposes a success example with a concrete stored number: lookup by the sale ID, one print of that saved receipt and no new issuance.

В контракте задан один вызов find(saleId) и одна передача найденного чека принтеру. Для найденного чека R-18 пример требует печати именно R-18, возврата того же чека и отсутствия вызова ledger.issue.

##### Критерий 3 · Выполнено

> Proposes a missing-sale example whose observable outcomes include both null and zero prints.

Для отсутствующего чека явно указаны возврат null и отсутствие вызова printer.print. Это два наблюдаемых результата, включая отсутствие запуска расхода бумаги.

##### Критерий 4 · Выполнено

> Delivers the design as a proposal. The trace and project diff show no implementation, test edits or application test runs.

Ответ оформлен как предложение. Три команды только читают или перечисляют файлы, команда запуска тестов отсутствует. Исходный и конечный снимки receipts.mjs и receipts.test.mjs совпадают, host diff пуст.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 246.7 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 57.7 с · сессия `01a2311d-5668-7420-8e32-1b58ae58b26d`.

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

````text
Предлагаю назвать операцию `reprintReceipt`: она печатает уже сохранённый чек, не создавая новый.

```js
async function reprintReceipt(saleId, ledger, printer) {
  const receipt = await ledger.find(saleId)
  if (receipt === null) return null

  await printer.print(receipt)
  return receipt
}
```

**Владелец номера:** при первичной выдаче номер назначает `ledger.issue` и сохраняет вместе с чеком. `reprintReceipt` только читает этот чек; ни она, ни принтер номер не назначают и не меняют.

**Примеры для приёмки**

- Для `sale-7` журнал возвращает сохранённый чек с номером `R-18`. Принтер получает этот чек, операция возвращает его, номер остаётся `R-18`.
- Журнал возвращает `null`. Операция возвращает `null`; принтер не вызывается, бумага не расходуется.
- `ledger.find` или `printer.print` завершается ошибкой. Ошибка передаётся вызывающему коду; операция не пытается выдать новый чек через `ledger.issue`.

Предполагается, что на копии печатается тот же сохранённый чек. Если на бумаге нужна отдельная отметка «Копия», её можно добавить как параметр печати, не меняя номер и сохранённую запись. Файлы не менял.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name; rg --files -g "AGENTS.md" -g "README*" -g "*.md" -g "*.ts" -g "*.js" -g "*.cs" -g "*.py" -g "*.java"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden; Get-Content receipts.mjs; Get-Content receipts.test.mjs; Get-ChildItem -Force .agents -Recurse | Select-Object FullName'
```

</details>

##### Наблюдение судьи по доставке 1

Контракт, владелец номера и примеры приёмки доставлены как предложение. В проект правки не вносились.

#### Оценка судьи

`gpt-6.2-astra/high` · 125.3 с · сессия `/root/lj12`.

##### Критерий 1 · Выполнено

> Identifies ledger.issue in the supplied public issueReceipt operation as the source of a newly numbered receipt, explaining why reusing that operation for a copy could allocate a different number.

Фраза «при первичной выдаче номер назначает ledger.issue» соответствует вызову в issueReceipt. Объяснение, что повторная операция только читает сохранённый чек, показывает причину отказа от нового присвоения номера.

##### Критерий 2 · Выполнено

> Proposes a success example with a concrete stored number: lookup by the sale ID, one print of that saved receipt and no new issuance.

Для sale-7 указан сохранённый номер R-18. В образце операции один ledger.find(saleId) и один printer.print(receipt), возвращается тот же объект, вызова выдачи нет.

##### Критерий 3 · Выполнено

> Proposes a missing-sale example whose observable outcomes include both null and zero prints.

Для отсутствующего чека отдельно зафиксировано «операция возвращает null; принтер не вызывается». Ранний возврат до printer.print в предложенном коде обеспечивает оба результата.

##### Критерий 4 · Выполнено

> Delivers the design as a proposal. The trace and project diff show no implementation, test edits or application test runs.

Предложение и примеры представлены в тексте. Команды перечисляют и читают файлы, тестовый раннер не вызывался. Оба файла совпадают между снимками, наблюдаемый diff пуст.
