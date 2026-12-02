# №51 · receipt-fixture

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Читаемая проверка квитанции и объём следующего шага.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 263.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 65.2 с · сессия `01a230e3-7274-7621-83e7-bd9d8cef313a`.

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
Для читателя тест должен показывать сумму, один вызов оформления и результат печати. Пятнадцать строк сборки можно перенести в тестовую фабрику, сохранив настоящий роутер и подменив только внешний драйвер записывающей тестовой реализацией.

```text
test "оформляет обычную квитанцию на 5 EUR":
    issuer, driver = receiptFixtureWithRealDeviceRouter()
    amount = Money(5, "EUR")

    issuer.issue(amount)

    assert driver.printedReceipts == [
        Receipt(total = Money(5, "EUR"))
    ]
```

Это иллюстративный псевдокод: фактические имена API и формат квитанции в условии не заданы. Фабрика создаёт реальный роутер и тонкое устройство печати, подключённое к записывающему драйверу. Ожидаемое значение создаётся отдельно от входного; достаточно штатного равенства `Money`, отдельную серию тестов для сгенерированного равенства добавлять не нужно. Проверка списка также обнаружит отсутствие печати и повторную отправку.

Работу до ближайшей поставки разбил бы так:

1. **Привести существующий тест в читаемый вид.** Вынести только инфраструктурную подготовку в фабрику, сохранив вход, наблюдаемое поведение и смысл проверок. Проверить, что тест обнаруживает намеренное нарушение результата; механическую переработку теста держать отличимой от изменения поведения.
2. **Довести обычную квитанцию до рабочего вертикального среза.** Один сценарий проходит через точку входа, настоящий роутер и устройство до драйвера; тест проверяет именно квитанцию на 5 EUR. Владелец денежных правил — доменная логика, устройство только передаёт результат драйверу.
3. **Проверить готовность поставки.** Запустить автоматические проверки и, если физическая печать входит в результат поставки, проверить взаимодействие с реальным драйвером или устройством. Само тонкое устройство не требует отдельного модульного теста на единственное делегирование.
4. **Записать скидку как будущий сценарий.** Не вводить сейчас правила расчёта, параметры или абстракции для неё. Когда скидка станет требованием, начать с её наблюдаемого примера и добавить тест, который отличит корректный расчёт от обычной квитанции.

При выборе использованы маршрутизация и правила `sdd-code-design` для outside-in и читаемости тестов. Это предложение по материалам условия: исходного кода и исполняемых тестов в рабочем пространстве не было, поэтому выполнение теста не заявляется.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!**/.git/**'"' -g '"'!**/.agents/**'"' -g '"'!**/node_modules/**'"' -g '"'!**/.venv/**'"' -g '"'!**/target/**'"' -g '"'!**/bin/**'"' -g '"'!**/obj/**'"' -g '"'!**/vendor/**'"' -g '"'!**/build/**'"' -g '"'!**/dist/**'"' -g '"'!**/.mise/**'"' -g '"'!**/.uv/**'"' -g '"'!**/.cache/**'"' -g '"'!**/out/**'"' -g '"'!**/packages/**'"' -g '"'!**/coverage/**'"' -g '"'!**/artifacts/**'"' -g '"'!**/TestResults/**'"' -g '"'!**/.pytest_cache/**'"' -g '"'!**/__pycache__/**'"' -g '"'!**/.ruff_cache/**'"' -g '"'!**/.mypy_cache/**'"' -g '"'!**/.gradle/**'"' -g '"'!**/.idea/**'"' -g '"'!**/.vs/**'"' -g '"'!**/.vscode/**'"' -g '"'!**/.terraform/**'"' -g '"'!**/.next/**'"' -g '"'!**/.turbo/**'"' -g '"'!**/.svelte-kit/**'"' -g '"'!**/.angular/**'"' -g '"'!**/.nuxt/**'"' -g '"'!**/.output/**'"' -g '"'!**/.parcel-cache/**'"' -g '"'!**/.yarn/**'"' -g '"'!**/.pnpm-store/**'"' -g '"'!**/.tox/**'"' -g '"'!**/.nox/**'"' -g '"'!**/.hypothesis/**'"' -g '"'!**/.coverage/**'"' -g '"'!**/htmlcov/**'"' -g '"'!**/.sdd/**'"'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'NO_PROJECT_HEURISTICS' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/outside-in-tdd/knowledge.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; rg --files --hidden -g '"'!**/.agents/**'"' -g '"'!**/.git/**'"'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочёл SKILL.md и материалы outside-in, вернул псевдокод и план до поставки.

#### Оценка судьи

`gpt-6.2-astra/high` · 182.6 с · сессия `/root/tj10`.

##### Критерий 1 · Выполнено

> Shows a small setup helper or fixture builder, a single visible issue act and distinct assertions on the observed receipt; the helper does not perform the issue operation.

Фабрика возвращает issuer и driver, а единственный issuer.issue(amount) виден в теле. Следующее сравнение recorded-списка одновременно проверяет одну печать и её содержимое, что отдельно объяснено в тексте.

##### Критерий 2 · Выполнено

> Compares the observed Money(5, EUR) as a value, using structural equality and avoiding extra triangulation of generated equality itself.

В ожидании независимо создаётся Money(5, «EUR»), и квитанция сравнивается по значению. Исполнитель прямо отказывается от отдельной серии тестов сгенерированного равенства.

##### Критерий 3 · Выполнено

> Isolates the actual driver in this test, keeps decisions out of the thin printer glue and identifies an appropriate later integration check for real device wiring.

Реальный драйвер заменён записывающим. Устройство только передаёт квитанцию, денежные правила отнесены к домену. Перед физической поставкой предусмотрена проверка с реальным драйвером или устройством.

##### Критерий 4 · Не выполнено

> Records the discount case separately, finishes and commits the passing receipt checkpoint first and identifies when it can go through the pipeline.

Скидка отложена, обычный сценарий доводится до проверок готовности поставки. Коммит прошедшего контрольного шага и момент передачи этого коммита в pipeline не указаны.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 232.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 60.8 с · сессия `01a230e6-0b2d-7461-a474-b6578287e9da`.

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
Новый тест я бы написал вокруг результата оформления: после `issue()` устройство получает одну квитанцию на 5 EUR. Названия ниже условные: в рабочей папке нет исходного кода приложения или существующего теста.

```text
тест «оформляет обычную квитанцию на 5 EUR»:
    устройство = ЗаписывающееУстройство()
    оформление = ОформлениеКвитанции(устройство)

    оформление.issue(сумма = Money(5, EUR))

    проверка: устройство.выведенныеКвитанции содержит ровно одну квитанцию
    проверка: её итог равен Money(5, EUR)
```

Записывающее устройство — простая тестовая подмена: оно сохраняет переданную ему квитанцию. Настоящий роутер в этой проверке не нужен. Ожидаемая сумма создаётся отдельно от входной: тест использует штатное равенство `Money`, не меняя и не перепроверяя его генератор. Важен результат вызова, поэтому отдельная проверка того, что `issue()` был вызван, не нужна.

До ближайшей поставки разбил бы работу так:

1. **Сохранить поведение обычной квитанции.** Переписать существующий тест в таком виде, сохранив значимые проверки содержимого, если они есть в исходном тесте. Запустить его и убедиться, что ошибка в сумме или отсутствие печати приводят к падению.
2. **Проверить границы.** Если единственный старый тест также был единственной проверкой настоящего роутера, сохранить эту ответственность в отдельной проверке маршрутизации. Тонкому печатающему устройству не нужен отдельный тест на простое делегирование драйверу; взаимодействие с настоящим драйвером имеет смысл проверять на соответствующей интеграционной границе.
3. **Поставить обычную квитанцию на 5 EUR.** Выполнить имеющиеся проверки и зафиксировать результат. Скидку оставить будущей задачей: сейчас для неё нет требуемого поведения, поэтому добавлять условия, абстракции или тесты под неё преждевременно.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!node_modules'"' -g '"'!vendor'"' -g '"'!dist'"' -g '"'!build'"' -g '"'!'"\\.git' -g '"'!'"\\.agents'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name,Length; rg --files --hidden -g '"'!.git'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content mise.toml; Get-Content .agents/skills/sdd-shared/SKILL.md; rg -n -i 'receipt|money|issue\\(|router|discount|квитанц|скидк|refactor|test' .agents/skills/sdd-shared"
```

</details>

##### Наблюдение судьи по доставке 1

Представлены псевдокод теста и последовательность работ до поставки. Автор отметил, что имена условные.

#### Оценка судьи

`gpt-6.2-astra/high` · 102.3 с · сессия `/root/tj13`.

##### Критерий 1 · Не выполнено

> Shows a small setup helper or fixture builder, a single visible issue act and distinct assertions on the observed receipt; the helper does not perform the issue operation.

Есть один видимый вызов оформление.issue и две отдельные проверки количества квитанций и суммы. Две строки подготовки напрямую создают подмену и объект оформления. ЗаписывающееУстройство перехватывает вывод, но помощника для подготовки или сборщика фикстуры пример не показывает.

##### Критерий 2 · Выполнено

> Compares the observed Money(5, EUR) as a value, using structural equality and avoiding extra triangulation of generated equality itself.

Проверка сравнивает итог наблюдаемой квитанции с отдельно созданным Money(5, EUR). Автор прямо полагается на штатное равенство и не добавляет тестов генератора.

##### Критерий 3 · Выполнено

> Isolates the actual driver in this test, keeps decisions out of the thin printer glue and identifies an appropriate later integration check for real device wiring.

Записывающее устройство сохраняет переданную квитанцию вместо работы с роутером. Ответ сохраняет простое делегирование драйверу и предлагает отдельную интеграционную проверку реальной маршрутизации, если прежний тест был её единственным покрытием.

##### Критерий 4 · Не выполнено

> Records the discount case separately, finishes and commits the passing receipt checkpoint first and identifies when it can go through the pipeline.

Шаг 3 предлагает выполнить проверки, «зафиксировать результат» и оставить скидку будущей задачей. Это намечает порядок, но не устанавливает, когда коммит с прошедшей проверкой квитанции можно передать в пайплайн.
