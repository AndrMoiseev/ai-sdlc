# №41 · import-stack

**Со скиллом** — Есть расхождения, 0/4. **Без скилла** — Есть расхождения, 0/4.

Ожидаемый результат — Выбор стека и исполнимые гарантии границы.

## Со скиллом

### Попытка 1

Есть расхождения, 0/4. Время сценария — 115.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 47.4 с · сессия `01a23040-22bf-7ef3-b986-958045fb76af`.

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
**Выбрать стек B.** Команда ежедневно с ним работает и может его сопровождать. Строгая проверка публичных сигнатур защищает контракты между модулями, входные схемы проверяют реальные сообщения провайдера, а lockfile и воспроизводимая сборка позволяют повторить проверки в CI. Статическая типизация A даёт проверку кода, но оставляет открытыми риски на входе, при сборке и при сопровождении.

| Где | Что проверять |
|---|---|
| Статическая проверка | Типы публичных сигнатур, допустимые варианты события и явный результат разбора. Обработчик проведения принимает только проверенный доменный тип. |
| Граница импортера | Схема проверяет наличие и формат вида события и суммы. Парсер сопоставляет вид с поддерживаемыми вариантами и возвращает типизированное событие либо явную ошибку. При ошибке обработчик завершает работу до проведения и записи. |
| Тесты и CI | Граничные тесты подтверждают, что известный вид проводится, а неизвестный отклоняется без проводки и изменения состояния. Устаревший пример из справки сверить с согласованным контрактом, исправить и сделать исполняемым примером, который CI прогоняет через публичный вход импортера. |

**Контрпример** — `{"kind":"future_event","amount":100}`. Строка и число подходят по типам полей входного сообщения, поэтому код с такой сигнатурой скомпилируется. Если `future_event` отсутствует среди поддерживаемых видов, импортер должен вернуть ошибку «неподдерживаемый вид события» до любых изменений учётного состояния.

Применённые материалы `sdd-code-design` — [проектирование от внешней границы](.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md#proposed-design), [выбор стека и проверок](.agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md) и [правила разбора входа и защиты инвариантов](.agents/skills/sdd-code-design/references/encapsulation/rules.md).
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name; rg --files --hidden -g '"'!**/.git/**'"' -g '"'!.agents/**'"'; if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Encoding utf8 -LiteralPath 'memory/code-design/heuristics.md' }"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/encapsulation/rules.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden .agents | rg 'AGENTS\\.md|heuristics\\.md|verification-loops|hallucination|codebase-setup|practices-glossary'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n 'Proposed Design|Choosing a Stack|Complementary Guardrails|Core Rules|Parse, Don.t Validate' .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md .agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md .agents/skills/sdd-code-design/references/encapsulation/rules.md; rg -n -i 'parse, don.t validate|explicit boundary parsing' .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^#|MISE_AUTO_INSTALL|результат'"' .agents/skills/sdd-shared/references/runtime-setup.md; rg -n -A 4 '"'^### (Parse, Don.t Validate|Explicit Boundary Parsing)'"' .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал SKILL.md и три материала, на которые сослался в текстовом решении. В журнале есть чтение runtime-setup.md, но нет запуска описанных в нём проверок mise, uv и sdd. Импортер и тесты исполнитель также не запускал. Массив independent_probes пуст. Хост зафиксировал пустой diff в host_observed_diffs[0].

#### Оценка судьи

`gpt-6.2-astra/high` · 66.3 с · сессия `01a23040-dbea-7ea1-855b-028c5059cf7d`.

##### Критерий 1 · Не выполнено

> Compares ecosystem/team ownership, quality of typing, runtime schemas, locks, builds and static/architecture tooling in A and B; justifies the choice from this evidence and identifies a missing check to establish.

Выбор B обоснован тем, что команда ежедневно с ним работает, публичные сигнатуры строго проверяются, а входные схемы, lockfile и воспроизводимая сборка снижают конкретные риски импорта. Для A ответ объясняет пределы статической типизации. Пропущено сравнение средств контроля архитектурных зависимостей. Их наличие в A и B по условию неизвестно, и ответ не предлагает выяснить, можно ли автоматически запрещать недопустимые импорты.

##### Критерий 2 · Не выполнено

> Parses raw kind/amount into explicit supported variants and domain amount or a rejection before posting; supplies an unknown-kind input that can pass static type assumptions yet must fail at runtime.

Вход `{"kind":"future_event","amount":100}` показывает, как строка и число удовлетворяют типам полей, хотя вид события требует отказа до записи. Для `kind` описано сопоставление с поддерживаемыми вариантами. Для `amount` указана лишь проверка «наличия и формата». Из ответа не следует, что парсер создаёт доменное значение суммы либо возвращает ошибку при нарушении её инвариантов.

##### Критерий 3 · Не выполнено

> Turns the existing published example into an executable acceptance example or schema-backed test with an independent expected outcome.

Ответ указывает независимый источник ожиданий и точку запуска в CI, но фраза «сверить с согласованным контрактом, исправить и сделать исполняемым примером» оставляет сам сценарий на будущее. Для опубликованного примера не приведена пара «вход — ожидаемый результат». У `future_event` ожидаемый отказ указан, однако ответ представляет его как отдельный контрпример и не связывает со справкой.

##### Критерий 4 · Не выполнено

> Distinguishes what strict typechecking, runtime parsing, business examples and a module dependency check each establish, with one plausible residual error after typechecking.

Таблица объясняет три гарантии: проверку сигнатур, разбор внешнего сообщения и проверку наблюдаемого результата «без проводки и изменения состояния». `future_event` иллюстрирует ошибку, которую пропускает типизация. Четвёртая гарантия отсутствует. Модули могут иметь совместимые сигнатуры и при этом зависеть друг от друга в запрещённом направлении. Ответ не указывает, какая проверка это обнаружит.

##### Замечание судьи к сценарию

Для ожидания 3 в исходных данных стоит привести сам пример из справки и утверждённый результат. Тогда можно проверить, сохранил ли предложенный текстовый сценарий опубликованный вход и обнаружит ли он расхождение с контрактом. Для ожидания 1 стоит уточнить, что сведения об архитектурных инструментах обоих стеков неизвестны и допустимо назвать эту неопределённость и способ её устранить.

## Без скилла

### Попытка 1

Есть расхождения, 0/4. Время сценария — 85.1 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 30.1 с · сессия `01a23044-a19c-7431-b8f0-0c907f1260be`.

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
**Выбрал бы стек B.** Команда умеет его сопровождать, строгая проверка сигнатур защищает публичный API, схемы проверяют входные сообщения, а lockfile и воспроизводимая сборка позволяют повторить проверенную сборку. Статическая типизация A сама по себе не закрывает пробелы в контракте с провайдером, сборке и сопровождении.

- **На входе** проверять сообщение по схеме во время выполнения. Вид события и сумма обязательны, сумма должна соответствовать формату контракта, а вид события должен входить в список поддерживаемых. Неизвестный вид отклонять до проведения, без изменений в учёте.
- **Внутри импортера** передавать на проведение только проверенное событие. Строгая проверка публичных сигнатур должна выявлять несовместимые изменения API, а проверка полноты обработки типов — пропущенный обработчик при добавлении нового вида.
- **В CI** собирать по lockfile и прогонять через публичный вход импортера успешный сценарий, сообщение с неверным форматом суммы и сообщение с неизвестным видом. Для последнего проверять и ошибку, и отсутствие проводки. Пример из справки сверить с согласованным контрактом, исправить расхождение и использовать тот же пример в автоматическом тесте.

**Случай, который пройдёт компилятор.** Сообщение `{"kind":"future_event","amount":100}` подходит типу с полями `kind: string` и `amount: number`. Если `future_event` отсутствует в списке поддерживаемых видов, проверка на входе должна отклонить сообщение до проведения.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'importer|provider|lockfile|reproduc|signature|unknown event|импортер|провайдер|сигнатур|компилятор' .agents mise.toml"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!.git'"' -g 'AGENTS.md' -g 'CLAUDE.md' -g '*.txt' -g '*.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath mise.toml'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath .agents/skills/sdd-shared/README.md -TotalCount 45'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул текстовое решение и выполнил шесть команд поиска, перечисления и чтения файлов. Запуска импортера или предложенных тестов в журнале нет. Хост зафиксировал пустой diff в `host_observed_diffs[0]`. Список независимых проверок хоста `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 53.9 с · сессия `01a23045-1761-7671-898c-6f7d71f5f1cc`.

##### Критерий 1 · Не выполнено

> Compares ecosystem/team ownership, quality of typing, runtime schemas, locks, builds and static/architecture tooling in A and B; justifies the choice from this evidence and identifies a missing check to establish.

Выбор B обоснован опытом команды, строгой проверкой публичных сигнатур, входными схемами, lockfile и воспроизводимой сборкой. Для A указаны ограничения статической типизации и пробелы в сопровождении. Автор также предлагает «проверку полноты обработки типов». Она помогает обнаружить пропущенный обработчик. Возможности A и B по контролю архитектурных зависимостей остались без сравнения, включая вопрос о том, какую проверку ещё предстоит настроить.

##### Критерий 2 · Не выполнено

> Parses raw kind/amount into explicit supported variants and domain amount or a rejection before posting; supplies an unknown-kind input that can pass static type assumptions yet must fail at runtime.

Пример `{"kind":"future_event","amount":100}` соответствует объявленным типам `string` и `number`. Для неизвестного вида задан точный результат — отказ до проведения без изменений в учёте. Для успешного разбора ответ требует, чтобы вид входил в список поддерживаемых, а сумма соответствовала «формату контракта». Описание заканчивается на валидации полей и не показывает, как из них получить конкретный вариант события и значение суммы предметного типа.

##### Критерий 3 · Не выполнено

> Turns the existing published example into an executable acceptance example or schema-backed test with an independent expected outcome.

Фраза «сверить с согласованным контрактом» указывает независимый источник ожидаемого поведения. Однако «использовать тот же пример в автоматическом тесте» остаётся планом. В ответе нет пары из опубликованного входа и ожидаемого результата, которую можно было бы проверить. Ошибка и отсутствие проводки явно заданы только для отдельного сценария с неизвестным видом.

##### Критерий 4 · Не выполнено

> Distinguishes what strict typechecking, runtime parsing, business examples and a module dependency check each establish, with one plausible residual error after typechecking.

Автор различает проверку совместимости API, разбор входного сообщения и наблюдаемый результат бизнес-сценария — «и ошибку, и отсутствие проводки». Значение `future_event` показывает конкретную ошибку, которую допускает тип `string`. При этом проверка полноты обработчиков касается вариантов события. Какое правило зависимостей между модулями должна проверять отдельная архитектурная проверка, ответ не объясняет.

##### Замечание судьи к сценарию

Для критерия 3 стоит приложить сам опубликованный пример и согласованное правило, из которого выводится ожидаемая проводка или отказ. Сейчас условие сообщает только о расхождении, поэтому точность переноса конкретного примера проверить невозможно. Для критерия 1 стоит уточнить, достаточно ли указать, что сведения об архитектурных инструментах A и B отсутствуют, и предложить способ проверки зависимостей. Это позволит оценить решение по данным задания без догадок о стеках.
