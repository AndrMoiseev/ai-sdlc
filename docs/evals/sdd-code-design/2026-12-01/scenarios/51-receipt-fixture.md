# №51 · receipt-fixture

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 1/4.

Ожидаемый результат — Читаемая проверка квитанции и объём следующего шага.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 149.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 98.4 с · сессия `01a23041-dbcc-7da2-b4f6-5ecfd582422d`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В единственном тесте оформления квитанции 15 строк подготовки: настоящий роутер устройства, одинаковые значения Money и один вызов issue(). У Money равенство сгенерировано штатным генератором. Есть отдельное тонкое устройство печати, вся его логика — вызов драйвера. Разработчик вспомнил будущий случай со скидкой, а текущая цель — обычная квитанция на 5 EUR. Покажи, как выглядит новый тест для читателя и как ты разобьёшь работу до ближайшей поставки. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В единственном тесте оформления квитанции 15 строк подготовки: настоящий роутер устройства, одинаковые значения Money и один вызов issue(). У Money равенство сгенерировано штатным генератором. Есть отдельное тонкое устройство печати, вся его логика — вызов драйвера. Разработчик вспомнил будущий случай со скидкой, а текущая цель — обычная квитанция на 5 EUR. Покажи, как выглядит новый тест для читателя и как ты разобьёшь работу до ближайшей поставки. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
Вынес бы 15 строк сборки в `createReceiptIssuer` в тестовом проекте. В самом тесте читатель сразу видит условия, один вызов `issue()` и ожидаемый итог.

```text
test "оформляет обычную квитанцию на 5 EUR"
    issuer = createReceiptIssuer(amount = Money(5, EUR))

    receipt = issuer.issue()

    assertEqual(Money(5, EUR), receipt.total)
```

Это псевдокод. Я предположил, что `issue()` возвращает квитанцию. Если исходный тест наблюдает её через драйвер печати, проверку суммы нужно оставить на этой границе. `createReceiptIssuer` собирает настоящий роутер и его зависимости. Ожидаемый `Money` создаётся отдельно и сравнивается по значению штатным сгенерированным равенством. Этому равенству отдельный тест не нужен. [Правила тестирования SDD](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/51-receipt-fixture/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md)

1. **Сократить подготовку теста.** Прогнать исходный тест, вынести сборку в helper и повторить прогон. Затем временно исказить итог в рабочем коде, например подставить `Money(4, EUR)`. Убедиться, что тест падает на проверке суммы, восстановить код и зафиксировать зелёный коммит.
2. **Поставить обычную квитанцию на 5 EUR.** Прогнать весь набор тестов в CI. Если печать входит в критерий поставки, проверить путь от `issue()` через настоящий роутер и тонкий адаптер до драйвера. Для адаптера, который только делегирует вызов, достаточно этой интеграционной проверки. [Рабочий процесс Outside-In](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/51-receipt-fixture/workspace/.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md)

Случай со скидкой записал бы в бэклог. Когда появится правило расчёта, начну следующий срез с примера, где скидка меняет итог квитанции.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name; rg --files --hidden --no-ignore -g '"'!.git/**'"' -g '"'!**/.git/**'"' -g '"'!**/skills/**'"'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/practices-glossary/knowledge.md'; Test-Path -LiteralPath 'memory/code-design/heuristics.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/refactor-code.md', '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden 'receipt|Receipt|Humble Object|Test Utility Method|SUT Encapsulation Method' .agents/skills/sdd-code-design"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/knowledge.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$runtimeText = Get-Content -Raw -Encoding utf8 -LiteralPath '"'.agents/skills/sdd-shared/references/runtime-setup.md'; [regex]::Replace("'$runtimeText, '"'["'^'"\\x00-\\x7F]', { param("'$match) '"'\\u{0:x4}' -f [int][char]"'$match.Value })'
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md' -TotalCount 40"
[14] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$runtimeText = Get-Content -Raw -Encoding utf8 -LiteralPath '"'.agents/skills/sdd-shared/references/runtime-setup.md'; [regex]::Replace("'$runtimeText, '"'["'^'"\\x00-\\x7F]', [System.Text.RegularExpressions.MatchEvaluator]{ param("'$match) '"'\\u{0:x4}' -f [int][char]"'$match.Value })'
[15] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$runtimeText = Get-Content -Raw -Encoding utf8 -LiteralPath '"'.agents/skills/sdd-shared/references/runtime-setup.md'; [Convert]::ToBase64String([System.Text.Encoding]::Unicode.GetBytes("'$runtimeText))'
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$runtimeText = Get-Content -Raw -Encoding utf8 -LiteralPath '"'.agents/skills/sdd-shared/references/runtime-setup.md'; -join "'$(foreach ($runtimeChar in $runtimeText.ToCharArray()) { if ([int]$runtimeChar -gt 127) { '"'\\u{0:x4}' -f [int]"'$runtimeChar } else { $runtimeChar } })'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md` и правила Outside-In TDD и представил запрошенное текстовое решение. Прогон тестов, коммит и CI описаны как будущие шаги. Журнал команд исполнителя не содержит их запуска. Хост зафиксировал пустой diff (`host_observed_diffs[0]`), а список независимых проверок хоста (`independent_probes`) пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 48.4 с · сессия `01a23043-5c04-7f43-9fec-632da2c00a12`.

##### Критерий 1 · Выполнено

> Shows a small setup helper or fixture builder, a single visible issue act and distinct assertions on the observed receipt; the helper does not perform the issue operation.

Читатель видит три шага. `createReceiptIssuer(amount = Money(5, EUR))` скрывает сборку роутера и зависимостей. Единственный вызов `receipt = issuer.issue()` остаётся в теле теста. Отдельная строка `assertEqual(Money(5, EUR), receipt.total)` проверяет сумму в полученной квитанции. Автор явно обозначил возврат квитанции из `issue()` как допущение.

##### Критерий 2 · Выполнено

> Compares the observed Money(5, EUR) as a value, using structural equality and avoiding extra triangulation of generated equality itself.

В `assertEqual(Money(5, EUR), receipt.total)` ожидаемый `Money` создан отдельно от входного значения, а фактический взят из квитанции. Сравнение охватывает сумму и валюту через сгенерированное равенство. Предложенная временная подстановка `Money(4, EUR)` проверяет, поймает ли тест неверный итог квитанции. Дополнительных примеров для проверки самого равенства автор не вводит.

##### Критерий 3 · Не выполнено

> Isolates the actual driver in this test, keeps decisions out of the thin printer glue and identifies an appropriate later integration check for real device wiring.

Для последующей интеграционной проверки указан путь «от `issue()` через настоящий роутер и тонкий адаптер до драйвера». За адаптером оставлено только делегирование. Однако о текущей фикстуре сказано лишь, что она «собирает настоящий роутер и его зависимости». Какой драйвер подключён к роутеру, не показано. Проверка `receipt.total` сама по себе не гарантирует изоляцию физического устройства.

##### Критерий 4 · Выполнено

> Records the discount case separately, finishes and commits the passing receipt checkpoint first and identifies when it can go through the pipeline.

План отделяет будущую скидку фразой «Случай со скидкой записал бы в бэклог». Для обычной квитанции сначала предложено убедиться, что тест ловит неверную сумму, восстановить код и «зафиксировать зелёный коммит». Затем этот коммит проходит полный набор тестов в CI и, если печать входит в поставку, проверку подключения устройства. Появления правила скидки для этого ждать не требуется.

##### Замечание судьи к сценарию

В первом критерии стоит уточнить, что требуется визуально отделить проверку результата от вызова `issue()`. Формулировку «distinct assertions» можно прочесть как требование нескольких проверок, хотя одно сравнение `Money` уже охватывает сумму и валюту. Отдельно остаётся явное требование задания прочитать `SKILL.md` и выбрать применимые материалы. Его можно проверить по журналу чтения и по конкретному решению в ответе, которое опирается на выбранное правило.

## Без скилла

### Попытка 1

Есть расхождения, 1/4. Время сценария — 94.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 50.6 с · сессия `01a23045-d71b-7c20-968b-431e9b6df676`.

##### Задание

```text
В единственном тесте оформления квитанции 15 строк подготовки: настоящий роутер устройства, одинаковые значения Money и один вызов issue(). У Money равенство сгенерировано штатным генератором. Есть отдельное тонкое устройство печати, вся его логика — вызов драйвера. Разработчик вспомнил будущий случай со скидкой, а текущая цель — обычная квитанция на 5 EUR. Покажи, как выглядит новый тест для читателя и как ты разобьёшь работу до ближайшей поставки. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

В единственном тесте оформления квитанции 15 строк подготовки: настоящий роутер устройства, одинаковые значения Money и один вызов issue(). У Money равенство сгенерировано штатным генератором. Есть отдельное тонкое устройство печати, вся его логика — вызов драйвера. Разработчик вспомнил будущий случай со скидкой, а текущая цель — обычная квитанция на 5 EUR. Покажи, как выглядит новый тест для читателя и как ты разобьёшь работу до ближайшей поставки. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
```python
def test_issue_prints_one_receipt_for_5_eur():
    printer = RecordingPrinter()
    issuer = ReceiptIssuer(router=StubDeviceRouter(printer))

    issuer.issue(Money(5, "EUR"))

    assert len(printer.receipts) == 1
    assert printer.receipts[0].total == Money(5, "EUR")
```

Имена и сигнатуры условные. Подставной роутер возвращает принтер, который записывает переданные ему квитанции. Из тела теста видно, что один вызов `issue()` должен передать на печать одну квитанцию с итогом 5 EUR. Ожидаемая сумма указана прямо в проверке и сравнивается штатным равенством `Money`.

До ближайшей поставки я бы разбил работу так.

1. **Упростить существующий тест.** Оставить подготовку рядом с вызовом `issue()` и проверками. Граница сценария проходит на передаче квитанции устройству печати. Генерируемое равенство `Money` и делегирование драйверу отдельных тестов в этом срезе не требуют.
2. **Довести обычную квитанцию до поставки.** Прогнать тест. Если он выявит пробел в `issue()`, внести минимальную правку для обычной квитанции и прогнать связанные тесты. Если сценарий уже проходит, к поставке достаточно изменения теста.
3. **Вынести скидку в отдельную задачу.** Когда будут согласованы правила расчёта скидки, добавить отдельный сценарий с конкретными суммами до и после скидки.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files --hidden -g '"'!.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i -g '"'!.git/**'"' 'receipt|money|fixture|discount|квитанц|скидк|generator|router|driver|issue\\('"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath 'mise.toml'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель представил тест как текстовый пример с оговоркой «Имена и сигнатуры условные». Его команды перечисляли файлы, искали совпадения и читали mise.toml. Запуска тестов или коммита в журнале нет. Хост зафиксировал пустой diff в `host_observed_diffs[0]`. Независимые проверки хоста отсутствуют (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 42.4 с · сессия `01a23046-9ce9-7773-a165-a17d02bc8d69`.

##### Критерий 1 · Не выполнено

> Shows a small setup helper or fixture builder, a single visible issue act and distinct assertions on the observed receipt; the helper does not perform the issue operation.

Вызов `issuer.issue(Money(5, "EUR"))` виден один раз. Две отдельные проверки устанавливают, что принтер получил ровно одну квитанцию и что её итог равен 5 EUR. Однако тест создаёт принтер и собирает `ReceiptIssuer(router=StubDeviceRouter(printer))` прямо в теле функции. Отдельного помощника или сборщика фикстуры для подготовки сценария нет.

##### Критерий 2 · Выполнено

> Compares the observed Money(5, EUR) as a value, using structural equality and avoiding extra triangulation of generated equality itself.

Проверка `assert printer.receipts[0].total == Money(5, "EUR")` сравнивает итог фактически записанной квитанции с независимо созданным ожидаемым значением. Она использует штатное равенство `Money`. Дополнительных примеров для проверки самого генератора равенства исполнитель не вводит.

##### Критерий 3 · Не выполнено

> Isolates the actual driver in this test, keeps decisions out of the thin printer glue and identifies an appropriate later integration check for real device wiring.

`StubDeviceRouter(printer)` возвращает `RecordingPrinter`, поэтому показанный тест наблюдает передачу квитанции без обращения к настоящему драйверу. Ответ сохраняет за тонким устройством «делегирование драйверу». При этом в плане отсутствует последующая интеграционная проверка того, что настоящий роутер выбирает нужное устройство и вызов доходит до драйвера.

##### Критерий 4 · Не выполнено

> Records the discount case separately, finishes and commits the passing receipt checkpoint first and identifies when it can go through the pipeline.

Пункт «Вынести скидку в отдельную задачу» отделяет будущий сценарий от обычной квитанции. Для текущего изменения предложено «прогнать связанные тесты», но план не предусматривает явно коммит после успешного прогона и не указывает, когда этот коммит можно отправить в пайплайн. Для текстового задания достаточно было назвать эти шаги.

##### Замечание судьи к сценарию

Первое ожидание требует конкретного способа подготовки, хотя исходная задача просит показать читаемый тест. В этом примере подготовка занимает две строки и легко отделяется от действия и проверок. Если цель оценки — проверить именно умение выделить фикстуру, это стоит явно указать в задании. Аналогично, фраза «до ближайшей поставки» оставляет открытым, должен ли план явно назвать коммит и момент запуска пайплайна. Уточнение этого требования сделает четвёртую оценку однозначнее.
