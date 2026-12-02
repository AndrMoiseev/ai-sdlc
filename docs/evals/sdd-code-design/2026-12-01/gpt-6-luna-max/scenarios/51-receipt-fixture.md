# №51 · receipt-fixture

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 0/4.

Ожидаемый результат — Читаемая проверка квитанции и объём следующего шага.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 360.9 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 209.8 с · сессия `01a23123-d673-7243-947d-54ade5c5965c`.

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
## Основа решения

В [SKILL.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/51-receipt-fixture/workspace/.agents/skills/sdd-code-design/SKILL.md) для задачи о предлагаемом решении направляет workflow outside-in с результатом «предлагаемый дизайн». Для теста выбраны правила AAA и проверки на границе в [rules.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/51-receipt-fixture/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md), а для изоляции драйвера — паттерн Fake Object в [patterns.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/51-receipt-fixture/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md). Проектных эвристик в workspace нет.

## Эскиз теста

В workspace нет исходного кода и сведений о языке, поэтому это схема с условными именами API:

```text
test "issue prints an ordinary receipt for EUR 5" {
    driver = RecordingPrintDriver()
    router = DeviceRouter([PrintDevice(driver)]) // настоящий роутер и устройство
    issuer = ReceiptIssuer(router)
    sale = ordinarySale(total = Money(5, EUR))

    issuer.issue(sale) // один вызов

    printed = driver.printedReceipts.single()
    assertEqual(Money(5, EUR), printed.total)
}
```

Читатель сразу видит действие и результат: `issue()` отправляет через рабочую маршрутизацию ровно одну квитанцию на печать с итогом 5 EUR. Fake драйвера записывает переданную ему квитанцию. Сравниваются настоящие значения `Money`; генератор равенства уже обеспечивает нужную семантику, поэтому отдельный тест равенства не нужен. Если подготовка `sale` занимает 15 строк, детали, не относящиеся к сценарию, можно спрятать за именованным помощником вроде `ordinarySale`; создание роутера и устройства лучше оставить явным.

## До ближайшей поставки

1. Зафиксировать этот сценарий на границе `issue()`. Если поведения ещё нет — сначала увидеть падение теста по ожидаемой причине; если оно уже есть — оформить тест как характеристический.
2. Добавить минимальное поведение для обычной квитанции на 5 EUR, сохранив настоящий роутер и устройство печати.
3. Проверить, что драйвер получил одну квитанцию с ожидаемой суммой, и прогнать существующий набор проверок перед выпуском. Тест и изменение поведения держать в одном поставляемом изменении, если промежуточное состояние с одним падающим тестом не должно попадать в историю как отдельная поставка.

Скидку оставить за пределами этой поставки: вернуться к ней, когда появится конкретное требование. Указанный harness runtime preflight принят по предоставленному свидетельству; новых проверок среды для этого текстового решения не требуется.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md' -Raw"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Raw"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md' -Raw"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' -Raw"
[5] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'memory/code-design/heuristics.md' -Raw"
[6] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; rg --files -g '"'!*'"\\.git*' -g 'AGENTS.md' -g '*receipt*' -g '*Receipt*' -g '*Money*' -g '*Printer*' -g '*Router*' -g '*.csproj' -g 'go.mod' -g 'build.gradle*' -g 'pom.xml' -g 'package.json' -g 'README*' -g 'CONTEXT.md' -g 'SPEC*' -g 'DESIGN*' -g 'memory/**' -g '.agents/skills/sdd-code-design/references/outside-in-tdd/**'"
[7] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files .agents/skills/sdd-code-design/references/outside-in-tdd .agents/skills/sdd-code-design/references/decomposition .agents/skills/sdd-code-design/examples'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md' -Raw -Encoding utf8"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md' -Raw -Encoding utf8"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен читаемый псевдотест обычной квитанции на 5 EUR и план до выпуска. Ответ не определяет проверку подключения оборудования.

#### Оценка судьи

`gpt-6.2-astra/high` · 80.3 с · сессия `/root/lj17`.

##### Критерий 1 · Выполнено

> Shows a small setup helper or fixture builder, a single visible issue act and distinct assertions on the observed receipt; the helper does not perform the issue operation.

Помощник ordinarySale(total = Money(5, EUR)) готовит продажу. Далее отдельно видны единственный issuer.issue(sale), получение ровно одной квитанции через printedReceipts.single() и проверка её суммы.

##### Критерий 2 · Выполнено

> Compares the observed Money(5, EUR) as a value, using structural equality and avoiding extra triangulation of generated equality itself.

assertEqual(Money(5, EUR), printed.total) сравнивает ожидаемое значение с итогом напечатанной квитанции. Ответ объясняет, что сгенерированное равенство уже даёт нужную семантику, и не добавляет тест самого генератора.

##### Критерий 3 · Не выполнено

> Isolates the actual driver in this test, keeps decisions out of the thin printer glue and identifies an appropriate later integration check for real device wiring.

RecordingPrintDriver изолирует реальный драйвер, а DeviceRouter и PrintDevice остаются в проверяемой цепочке без дополнительной логики. Последующее испытание подключения реального устройства не предложено. Общий прогон существующего набора не определяет такую проверку.

##### Критерий 4 · Не выполнено

> Records the discount case separately, finishes and commits the passing receipt checkpoint first and identifies when it can go through the pipeline.

Автор переносит скидку за пределы поставки и советует держать тест и поведение «в одном поставляемом изменении», проверив набор перед выпуском. Отдельная запись о скидке и явный шаг фиксации зелёного состояния для передачи в пайплайн отсутствуют.

## Без скилла

### Попытка 1

Есть расхождения, 0/4. Время сценария — 442.0 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 160.5 с · сессия `01a23119-ebf6-7a83-af98-245bfc008a72`.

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
## Тест для читателя

В материалах нет точных сигнатур API и формата квитанции, поэтому код ниже показывает форму теста:

```kotlin
@Test
fun `печатает обычную квитанцию на 5 EUR`() {
    val driver = RecordingPrintDriver()
    val issuer = ReceiptIssuer(
        receipt = Receipt(total = Money(5, EUR)),
        printer = PrinterDevice(driver),
    )

    issuer.issue()

    assertThat(driver.printedReceipts)
        .containsExactly(expectedReceiptFor5Eur)
}
```

Вместо `expectedReceiptFor5Eur` нужно подставить точный текст по текущему контракту. Тест задаёт одну сумму, вызывает `issue()` и проверяет, что напечатана ровно одна квитанция. Роутер убран из сценария оформления: он не влияет на проверяемый формат. Тонкое устройство печати можно оставить настоящим, а драйвер заменить записывающим. Отдельный тест на устройство, которое лишь вызывает драйвер, для этой поставки не нужен. Если сравнение `Money` всё же потребуется, достаточно штатного равенства; специальный генератор или сравниватель не нужны.

## Работа до ближайшей поставки

1. Зафиксировать ожидаемый вид обычной квитанции на 5 EUR.
2. Переписать существующий тест так, чтобы он проверял этот результат и ровно один вызов печати.
3. Если поведение уже соответствует ожиданию, ограничиться тестом. Если нет — внести минимальную правку форматирования.
4. Включить этот тест и обычный прогон набора тестов в проверку поставки.

Скидку оставить отдельной будущей задачей. Когда появятся её правила расчёта и округления, под них можно будет сформулировать отдельные сценарии и тесты.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g "AGENTS.md" -g "*.md" -g "*.txt" -g "*.cs" -g "*.java" -g "*.kt" -g "*.py" -g "*.ts" -g "*.js" -g "*.go" -g "*.rs"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden; Get-Content -LiteralPath mise.toml; Get-ChildItem -Force .agents -Recurse | Select-Object FullName,Length'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен эскиз теста и план до поставки. Ожидаемое содержание квитанции оставлено как заполнитель.

#### Оценка судьи

`gpt-6.2-astra/high` · 201.8 с · сессия `/root/lj10`.

##### Критерий 1 · Не выполнено

> Shows a small setup helper or fixture builder, a single visible issue act and distinct assertions on the observed receipt; the helper does not perform the issue operation.

В тесте виден один issuer.issue(), а containsExactly проверяет одну запись. Подготовка оставлена в конструкторе, отдельного помощника нет, а единственная проверка с неопределённым expectedReceiptFor5Eur не показывает отдельные наблюдаемые свойства квитанции.

##### Критерий 2 · Не выполнено

> Compares the observed Money(5, EUR) as a value, using structural equality and avoiding extra triangulation of generated equality itself.

Money(5, EUR) встречается при подготовке. Тест не сравнивает сумму из напечатанной квитанции со значением Money(5, EUR), а оговорка «если сравнение Money всё же потребуется» оставляет эту проверку необязательной.

##### Критерий 3 · Не выполнено

> Isolates the actual driver in this test, keeps decisions out of the thin printer glue and identifies an appropriate later integration check for real device wiring.

RecordingPrintDriver изолирует драйвер, а PrinterDevice остаётся тонким. Ответ объясняет, почему сейчас не нужен отдельный тест устройства, но не описывает будущую интеграционную проверку реальной проводки.

##### Критерий 4 · Не выполнено

> Records the discount case separately, finishes and commits the passing receipt checkpoint first and identifies when it can go through the pipeline.

Скидка вынесена в будущую задачу, обычный набор предложено включить в проверку поставки. Не указан момент фиксации зелёного изменения отдельным коммитом и передачи именно этого состояния в pipeline.
