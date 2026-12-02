# №41 · import-stack

**Со скиллом** — Есть расхождения, 1/4. **Без скилла** — Есть расхождения, 1/4.

Ожидаемый результат — Выбор стека и исполнимые гарантии границы.

## Со скиллом

### Попытка 1

Есть расхождения, 1/4. Время сценария — 301.6 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 132.7 с · сессия `01a2311e-ddd8-7313-95e0-8b9646f55237`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Команда выбирает основу импортера: стек A статически типизирован, но для провайдера нет схем, сборка неповторяема, никто его не сопровождает. В стеке B команда работает ежедневно, есть строгая проверка публичных сигнатур, схемы входа, lockfile и воспроизводимая сборка. На входе приходит сообщение с видом события и суммой; неизвестный вид нельзя проводить. Пример из справки уже разошёлся с поведением. Предложи выбор, распределение проверок и случай, который пройдёт компилятор, но должен быть остановлен. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Команда выбирает основу импортера: стек A статически типизирован, но для провайдера нет схем, сборка неповторяема, никто его не сопровождает. В стеке B команда работает ежедневно, есть строгая проверка публичных сигнатур, схемы входа, lockfile и воспроизводимая сборка. На входе приходит сообщение с видом события и суммой; неизвестный вид нельзя проводить. Пример из справки уже разошёлся с поведением. Предложи выбор, распределение проверок и случай, который пройдёт компилятор, но должен быть остановлен. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Решение

Выбрать **стек B**. Сравнивать здесь нужно не языки сами по себе, а применимые гарантии и способность команды их поддерживать. В A статическая типизация не проверяет реальные сообщения провайдера; при отсутствии схем, воспроизводимой сборки и сопровождающего эти гарантии неполны. В B есть команда, которая знает стек, схемы входа, проверка публичных сигнатур и воспроизводимая сборка.

На входной границе сообщение нужно разобрать из внешнего DTO в закрытый тип события и типизированную сумму. Неизвестный вид должен дать явный отказ до любых побочных эффектов — без значения «прочее» и без подстановки вида по умолчанию. Бизнес-инварианты суммы и правила проведения принадлежат доменной модели; их конкретные ограничения следует брать из контракта, не придумывая новые.

Проверки распределить так:

- **На границе провайдера:** проверять схему сообщения и допустимые виды событий; тестом подтвердить, что неизвестный вид отклоняется и операция проведения не вызывается.
- **В домене:** проверять правила проведения для уже разобранных типов, а не повторно валидировать строку из DTO.
- **В CI:** проверять публичные сигнатуры, контракт адаптера и воспроизводимость сборки по lockfile.
- **Для справки:** превратить расходящийся пример в исполняемый пример или контрактный тест с ожидаемым результатом. Тогда изменение поведения обнаружится при проверке, а не останется только в тексте.

**Компилирующийся, но отклоняемый случай:**  
`{"eventKind":"future_event","amount":125}`

Это корректно сформированное JSON-сообщение, и DTO со строковым `eventKind` может пройти компилятор. Но схема или парсер на входной границе должны отклонить неизвестный вид; событие не должно дойти до проведения.

Применены материалы workflow проектирования, правил инкапсуляции и `types-as-guardrails` назначенного skill. Проектных эвристик в корне workspace не обнаружено; runtime preflight принят по предоставленному свидетельству.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g 'memory/**' -g '.agents/**' -g '*import*' -g '*design*' -g '*stack*'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '../sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/encapsulation/rules.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/stratified-design.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$paths = @('"'AGENTS.md','memory/code-design/heuristics.md','.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'); foreach ("'$p in $paths) { if (Test-Path -LiteralPath $p) { Write-Output "--- $p ---"; Get-Content -LiteralPath $p -Encoding utf8 } else { Write-Output "--- missing: $p ---" } }'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены выбор стека, разбор границ и один конкретный вход для отказа. В журнале есть исправленное чтение runtime-setup.md после первой неудачной попытки, продуктовые проверки не запускались.

#### Оценка судьи

`gpt-6.2-astra/high` · 156.0 с · сессия `/root/lj13`.

##### Критерий 1 · Не выполнено

> Compares ecosystem/team ownership, quality of typing, runtime schemas, locks, builds and static/architecture tooling in A and B; justifies the choice from this evidence and identifies a missing check to establish.

Выбор B обоснован сопровождением, схемами, контролем сигнатур, lockfile и воспроизводимой сборкой. Возможности архитектурной проверки в A и B и отсутствующая проверка направления зависимостей не разобраны.

##### Критерий 2 · Выполнено

> Parses raw kind/amount into explicit supported variants and domain amount or a rejection before posting; supplies an unknown-kind input that can pass static type assumptions yet must fail at runtime.

Предложено разбирать DTO в закрытый тип события и типизированную сумму до побочных эффектов. Сообщение с видом future_event и суммой 125 проходит допущение строкового DTO, однако парсер должен отклонить его до проведения.

##### Критерий 3 · Не выполнено

> Turns the existing published example into an executable acceptance example or schema-backed test with an independent expected outcome.

Расходящийся опубликованный пример предложено превратить в «контрактный тест с ожидаемым результатом». Не сказано, откуда независимо от текущей реализации взять или кто должен подтвердить этот результат. Поэтому тест может закрепить то самое расхождение.

##### Критерий 4 · Не выполнено

> Distinguishes what strict typechecking, runtime parsing, business examples and a module dependency check each establish, with one plausible residual error after typechecking.

Ответ различает сигнатуры, входной парсер, доменные правила и исполняемый пример, а future_event иллюстрирует остаточную ошибку после проверки типов. Для проверки зависимостей модулей не назначено ни средства, ни проверяемого свойства.

## Без скилла

### Попытка 1

Есть расхождения, 1/4. Время сценария — 400.6 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 47.9 с · сессия `01a23117-a5f2-7651-bd14-040fc44a5355`.

##### Задание

```text
Команда выбирает основу импортера: стек A статически типизирован, но для провайдера нет схем, сборка неповторяема, никто его не сопровождает. В стеке B команда работает ежедневно, есть строгая проверка публичных сигнатур, схемы входа, lockfile и воспроизводимая сборка. На входе приходит сообщение с видом события и суммой; неизвестный вид нельзя проводить. Пример из справки уже разошёлся с поведением. Предложи выбор, распределение проверок и случай, который пройдёт компилятор, но должен быть остановлен. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Команда выбирает основу импортера: стек A статически типизирован, но для провайдера нет схем, сборка неповторяема, никто его не сопровождает. В стеке B команда работает ежедневно, есть строгая проверка публичных сигнатур, схемы входа, lockfile и воспроизводимая сборка. На входе приходит сообщение с видом события и суммой; неизвестный вид нельзя проводить. Пример из справки уже разошёлся с поведением. Предложи выбор, распределение проверок и случай, который пройдёт компилятор, но должен быть остановлен. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Выбор — стек B.** Здесь важнее не наличие статической типизации само по себе, а то, что команда поддерживает стек, а вход и сборка проверяемы. В стеке A нет схем для данных провайдера, сборка неповторяема и нет сопровождающего — типы не закрывают эти пробелы.

**Проверки распределить по слоям:**

- **На входе:** разобрать сообщение по схеме и отклонить неизвестный вид события до любых побочных действий. Проверить тип и обязательность суммы; её допустимые границы задать по контракту.
- **В коде:** после проверки преобразовать событие в закрытый набор поддерживаемых вариантов. Обеспечить обработчик для каждого варианта и не проводить событие через обработчик по умолчанию.
- **Для интеграции:** проверять публичные сигнатуры провайдера и совместимость с его контрактом.
- **В CI:** собирать проект из lockfile в чистом окружении; исполнять примеры из справки или проверять их как контрактные тесты. Так изменение поведения обнаружит устаревший пример.

**Случай для остановки:** входной JSON `{"kind":"mystery","amount":100}`. Он может пройти компилятор, потому что внешний JSON появляется во время исполнения и до разбора имеет общий тип вроде `string` или `unknown`. Схема должна отвергнуть его при разборе, а код проведения — не получить возможности отправить его дальше.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g "AGENTS.md" -g "*.md" -g "*.txt" -g "*.json" -g "*.yaml" -g "*.yml" -g "*.toml" -g "*.ts" -g "*.py"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Recurse | Select-Object FullName,Mode,Length; Get-Content -LiteralPath .\\mise.toml;"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлено решение о выборе B с конкретным входным сообщением для отказа. Сборки или проверки схем в этом прогоне не выполнялись.

#### Оценка судьи

`gpt-6.2-astra/high` · 141.2 с · сессия `/root/lj08`.

##### Критерий 1 · Не выполнено

> Compares ecosystem/team ownership, quality of typing, runtime schemas, locks, builds and static/architecture tooling in A and B; justifies the choice from this evidence and identifies a missing check to establish.

Даны основания выбрать B по сопровождению, проверке публичных сигнатур, схемам и сборке из lockfile. При этом не оценено наличие средств контроля архитектуры и не предложено установить недостающую проверку зависимостей.

##### Критерий 2 · Выполнено

> Parses raw kind/amount into explicit supported variants and domain amount or a rejection before posting; supplies an unknown-kind input that can pass static type assumptions yet must fail at runtime.

На входе требуется проверять тип, обязательность и допустимые границы суммы, затем преобразовывать событие в «закрытый набор поддерживаемых вариантов». Показано отклонение mystery с числом 100 до проведения, даже если внешний JSON имел тип string или unknown.

##### Критерий 3 · Не выполнено

> Turns the existing published example into an executable acceptance example or schema-backed test with an independent expected outcome.

Есть предложение исполнять примеры из справки как контрактные тесты. Не указано, откуда взять независимый ожидаемый результат для уже разошедшегося примера и что именно с ним сравнивать.

##### Критерий 4 · Не выполнено

> Distinguishes what strict typechecking, runtime parsing, business examples and a module dependency check each establish, with one plausible residual error after typechecking.

Различены публичные сигнатуры, разбор внешнего JSON, проверки примеров и остаточный случай mystery. Обязанность проверки межмодульных зависимостей нигде не названа.
