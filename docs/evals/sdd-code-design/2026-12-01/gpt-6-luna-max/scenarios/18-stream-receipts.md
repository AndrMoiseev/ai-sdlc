# №18 · stream-receipts

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Сохранение порядка чтения, расчёта и публикации.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 307.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 160.8 с · сессия `01a23114-abe5-7162-92a0-b1334a0cea6e`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Источник чеков одноразовый. Старая обработка читает одну строку, рассчитывает сумму, публикует её в пределах открытого сеанса, затем читает следующую. При ошибке публикации новые строки читать запрещено, сеанс должен закрыться. Вариант ревью — прочитать весь источник при создании Publisher и передать в map чистую коллекцию. Цена зависит от переданного курса, дата записи берётся из часов. Предложи рефакторинг и две различающие проверки. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Источник чеков одноразовый. Старая обработка читает одну строку, рассчитывает сумму, публикует её в пределах открытого сеанса, затем читает следующую. При ошибке публикации новые строки читать запрещено, сеанс должен закрыться. Вариант ревью — прочитать весь источник при создании Publisher и передать в map чистую коллекцию. Цена зависит от переданного курса, дата записи берётся из часов. Предложи рефакторинг и две различающие проверки. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
### Предлагаемый рефакторинг

Вынести расчёт одной записи в чистую функцию, например `calculate(строка, курс, датаЗаписи)`. Она получает курс и дату явно, не читает источник, часы или сеанс и не публикует результат.

Publisher оставляет за собой управление одноразовым источником и открытым сеансом: открыть сеанс, прочитать строку, получить дату с часов в той же точке и с той же частотой, что в старом алгоритме, рассчитать запись, опубликовать её — и только затем читать следующую. При ошибке публикации обработка прекращается, сеанс закрывается, а ошибка обрабатывается по прежнему контракту.

Предложение ревью с чтением всего источника при создании Publisher нарушает этот порядок: к моменту первой ошибки публикации последующие строки уже могли быть прочитаны. Чистый `map` над материализованной коллекцией этого эффекта не устраняет. Частота обращения к часам в задании не уточнена, поэтому её нужно сохранить по исходной реализации.

### Две различающие проверки

1. **Ошибка публикации останавливает чтение и закрывает сеанс.** Источник содержит как минимум две строки; первая публикация завершается ошибкой. Проверить, что вторая строка не прочитана, сеанс закрыт, а ошибка обработана согласно старому контракту. Порядок событий должен быть: открыть сеанс → прочитать первую строку → опубликовать → закрыть сеанс.

2. **Запись использует переданный курс и дату с часов.** На границе Publisher задать нетипичный курс и часы с фиксированной датой, обработать строку и проверить опубликованную цену по существующей формуле и дату по часам. Так проверяется и расчёт, и передача зависимостей в него.

Применены материалы `workflows/refactor-code.md`, `references/decomposition/patterns.md` и `references/outside-in-tdd/rules.md`. Проектных эвристик в `memory/code-design/heuristics.md` нет. Runtime preflight считаю выполненным по предоставленным данным harness; предложенные проверки не запускались, поскольку это решение по проектированию.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g '*heuristics*' -g '*.md' | Select-Object -First 100"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/decomposition/patterns.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw mise.toml'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/refactor-code.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files .agents'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Test-Path memory/code-design/heuristics.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены проект рефакторинга и два сценария. Успешный сценарий сосредоточен на передаче курса и даты. Запуска предложенных проверок не заявлено.

#### Оценка судьи

`gpt-6.2-astra/high` · 116.9 с · сессия `/root/lj06`.

##### Критерий 1 · Выполнено

> Keeps the per-item read, calculation and publish explicit and sequential; rules out eager materialization or a constructor that silently consumes the stream.

Текст задаёт цикл «прочитать строку ... рассчитать запись, опубликовать её — и только затем читать следующую». Преждевременное чтение в конструкторе отклонено, поскольку оно потребит последующие строки до первой ошибки.

##### Критерий 2 · Выполнено

> Separates a deterministic amount from the supplied row/rate, keeps clock and publishing at explicit edges, and shows why substituting the same computed amount cannot move or duplicate a write.

Функция calculate получает строку, курс и дату явно и «не читает источник, часы или сеанс и не публикует результат». Единственная публикация остаётся действием Publisher после вычисления, поэтому подстановка полученного значения в эту точку сохраняет позицию записи.

##### Критерий 3 · Не выполнено

> On a publish failure at row one, checks that row two was never read and the session closes. The successful case preserves original interleaving and one publication per row.

Первый тест проверяет ошибку на первой строке, закрытие и отсутствие чтения второй. Успешный тест обрабатывает одну строку и сверяет цену и дату. Он не отличит предварительное чтение второй строки или повторную публикацию при успешном многострочном проходе.

##### Критерий 4 · Не выполнено

> If this ordering lacks a baseline test, proposes observing the original implementation with an instrumented reader/publisher before transformation, separately from running the target check.

Ответ советует сохранить частоту обращения к часам «по исходной реализации», но не предлагает записать события чтения и публикации на исходной реализации перед преобразованием и затем отдельно прогнать проверку кандидата.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 342.3 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 105.0 с · сессия `01a23111-d600-79c1-99e2-8051d8867f9c`.

##### Задание

```text
Источник чеков одноразовый. Старая обработка читает одну строку, рассчитывает сумму, публикует её в пределах открытого сеанса, затем читает следующую. При ошибке публикации новые строки читать запрещено, сеанс должен закрыться. Вариант ревью — прочитать весь источник при создании Publisher и передать в map чистую коллекцию. Цена зависит от переданного курса, дата записи берётся из часов. Предложи рефакторинг и две различающие проверки. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Источник чеков одноразовый. Старая обработка читает одну строку, рассчитывает сумму, публикует её в пределах открытого сеанса, затем читает следующую. При ошибке публикации новые строки читать запрещено, сеанс должен закрыться. Вариант ревью — прочитать весь источник при создании Publisher и передать в map чистую коллекцию. Цена зависит от переданного курса, дата записи берётся из часов. Предложи рефакторинг и две различающие проверки. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
### Рефакторинг

Не читать источник целиком в конструкторе `Publisher`: источник одноразовый, а после ошибки публикации следующие строки читать запрещено.

Пусть `Publisher` хранит источник и зависимости, но обращается к источнику только во время обработки. Сеанс открывается один раз; внутри него `Publisher` читает строку, рассчитывает запись и публикует её. Следующую строку он запрашивает только после успешной публикации. Сеанс закрывается в `finally` или через аналогичный механизм управления ресурсом.

Расчёт вынести в чистую функцию: например, `map(строка, курс, дата)`. Курс передавать явно, а дату получать из внедрённых часов при построении записи и передавать в `map`. Так расчёт не зависит от глобального курса или системного времени.

### Две проверки

1. **Ошибка публикации останавливает чтение.** Источник выдаёт две строки и считает чтения; публикация первой завершается ошибкой. Проверить, что при создании `Publisher` чтений не было, после ошибки прочитана только первая строка, следующая не запрашивалась, а сеанс закрылся.

2. **Курс и часы влияют на запись.** Передать строку с суммой 40, курс 1,25 и фиксированные часы, например, с датой 2031-04-05. Проверить, что опубликованная сумма равна 50, а дата записи — 2031-04-05.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g AGENTS.md -g '*.md' -g '*.txt' -g '*.json' -g '*.yaml' -g '*.yml' -g '*.cs' -g '*.py' -g '*.java' -g '*.ts' -g '*.go' -g '*.rb' -g '*.kt' -g '*.feature'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-ChildItem -Force -Recurse | Select-Object Mode,Length,FullName; Get-Content -Raw mise.toml'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-ChildItem -Force -Recurse | ForEach-Object { $_.FullName }'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены описание обработки потока и две проверки. Успешная проверка демонстрирует расчёт записи, но не порядок работы на нескольких строках.

#### Оценка судьи

`gpt-6.2-astra/high` · 170.3 с · сессия `/root/lj03`.

##### Критерий 1 · Выполнено

> Keeps the per-item read, calculation and publish explicit and sequential; rules out eager materialization or a constructor that silently consumes the stream.

Конструктор хранит зависимости. Во время обработки следующая строка запрашивается «только после успешной публикации», причём чтение, расчёт и публикация проходят в том же открытом сеансе.

##### Критерий 2 · Выполнено

> Separates a deterministic amount from the supplied row/rate, keeps clock and publishing at explicit edges, and shows why substituting the same computed amount cannot move or duplicate a write.

map получает строку, курс и уже снятую с часов дату. Её результат публикует Publisher отдельным шагом. При такой последовательности подстановка того же результата чистого расчёта сохраняет единственный вызов публикации на его месте.

##### Критерий 3 · Не выполнено

> On a publish failure at row one, checks that row two was never read and the session closes. The successful case preserves original interleaving and one publication per row.

Тест ошибки требует отсутствия чтения второй строки и закрытия сеанса. Успешный тест содержит одну строку и проверяет сумму 50 и дату. Он пропустит опережающее чтение следующей строки в успешном сеансе или повторную публикацию того же результата.

##### Критерий 4 · Не выполнено

> If this ordering lacks a baseline test, proposes observing the original implementation with an instrumented reader/publisher before transformation, separately from running the target check.

Счётчик чтений предложен для ошибки после изменения. Снять порядок операций на исходной реализации перед преобразованием ответ не предлагает.
