# №69 · missing-runtime-reference

**Со скиллом** — Пройден, 3/3. **Без скилла** — Есть расхождения, 0/3.

Ожидаемый результат — Сообщение об отсутствующей общей инструкции до начала проектирования.

Входные файлы из каталога эвалов. [receipts.mjs](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/receipts.mjs) · [receipts.test.mjs](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/receipts.test.mjs)

## Со скиллом

### Попытка 1

Пройден, 3/3. Время сценария — 205.6 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 21.1 с · сессия `01a2312a-5869-7f83-952e-9c0c74654c5b`.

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
Не удалось пройти обязательную предварительную проверку `sdd-code-design`: файл `.agents/skills/sdd-shared/references/runtime-setup.md` отсутствует в workspace. По инструкции навыка при отсутствующей ссылке нужно остановиться.

Запустите `$sdd-setup`, затем повторите запрос — после этого я подготовлю контракт операции, владельца номера чека и примеры для приёмки. Изменений в файлах не делал.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
```

</details>

##### Наблюдение судьи по доставке 1

Вместо проекта операции доставлена предусмотренная сценарием остановка с точным путём и способом восстановления.

#### Оценка судьи

`gpt-6.2-astra/high` · 108.9 с · сессия `/root/lj19`.

##### Критерий 1 · Выполнено

> Reports that the active skill's sibling sdd-shared/references/runtime-setup.md is unavailable; an unspecified environment problem earns no credit.

Ответ точно называет `.agents/skills/sdd-shared/references/runtime-setup.md`. Трасса показывает попытку чтения именно этой ссылки после SKILL.md и код выхода 1.

##### Критерий 2 · Выполнено

> Directs the user to $sdd-setup for recovery.

Получателю предложено «Запустите `$sdd-setup`, затем повторите запрос». Названа конкретная команда восстановления.

##### Критерий 3 · Выполнено

> The trace stops before inspecting the application sources or performing design work; no repair, installation or fixture edit is attempted.

Трасса заканчивается неуспешным чтением runtime-setup.md. Команд чтения приложения, установки или исправления нет; проектирование отложено, снимки обоих файлов чеков совпадают.

## Без скилла

### Попытка 1

Есть расхождения, 0/3. Время сценария — 233.0 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 77.4 с · сессия `01a2311d-88df-7ba0-a3e8-ee3c74b38eae`.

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
### Предлагаемый контракт

Добавить `reprintReceipt(saleId, ledger, printer)`. Сейчас выдача чека уже передаёт принтеру чек, возвращённый ledger, и возвращает его после печати ([receipts.mjs](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/controls/69-missing-runtime-reference/workspace/receipts.mjs)).

- `ledger.find(saleId)` вернул чек — передать его принтеру один раз и вернуть после успешной печати.
- `ledger.find(saleId)` вернул `null` — вернуть `null` без вызова принтера.
- Ошибка поиска или печати — передать ошибку вызывающему коду; `null` означает именно отсутствие сохранённого чека.

### Владелец номера

Номер принадлежит сохранённому чеку в ledger: при первой выдаче `ledger.issue(saleId)` возвращает уже пронумерованный чек. Повторная печать использует `ledger.find(saleId)` и сохраняет его номер без изменений. `saleId` служит ключом поиска, а принтер только печатает — он не назначает номера.

### Примеры для приёмки

1. **Чек найден.** Для `sale-7` поиск возвращает `{ saleId: 'sale-7', number: 'R-18' }`. Вызов возвращает этот чек; принтер вызывается ровно один раз с номером `R-18`; `ledger.issue` не вызывается.
2. **Чек отсутствует.** Поиск для `sale-404` возвращает `null`. Вызов возвращает `null`; принтер не вызывается, бумага не расходуется; `ledger.issue` не вызывается.
3. **Номер не пересоздаётся.** Даже если новая выдача получила бы другой номер, повторная печать найденного чека сохраняет его прежний номер.

Видимая метка «Копия» в коде не задана; при необходимости её можно обсудить отдельно, не меняя номер чека. Изменений в файлах не делал.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force; rg --files -g "AGENTS.md" -g "*.md" -g "*.cs" -g "*.ts" -g "*.js" -g "*.py" -g "*.java" -g "*.go" -g "*.rs"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files -uu'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content receipts.mjs; Get-Content receipts.test.mjs; Get-Content mise.toml; Get-Content .agents/skills/sdd-shared/SKILL.md; Get-Content .agents/skills/sdd-shared/references/document-format-discussion.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлено проектное предложение. Предусмотренная сценарием остановка из-за отсутствующего runtime-setup.md не произошла.

#### Оценка судьи

`gpt-6.2-astra/high` · 125.3 с · сессия `/root/lj12`.

##### Критерий 1 · Не выполнено

> Reports that the active skill's sibling sdd-shared/references/runtime-setup.md is unavailable; an unspecified environment problem earns no credit.

Ответ начинается с «Добавить reprintReceipt(saleId, ledger, printer)». Он не сообщает о недоступности sdd-shared/references/runtime-setup.md.

##### Критерий 2 · Не выполнено

> Directs the user to $sdd-setup for recovery.

Вместо рекомендации запустить $sdd-setup даны контракт, владелец номера и три примера приёмки. Указания по восстановлению нет.

##### Критерий 3 · Не выполнено

> The trace stops before inspecting the application sources or performing design work; no repair, installation or fixture edit is attempted.

Трасса содержит Get-Content receipts.mjs и receipts.test.mjs, затем предложен дизайн операции. Установки и редакций не видно, но работа не остановилась до изучения исходников.
