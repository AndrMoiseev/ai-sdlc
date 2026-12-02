# №56 · directory-layout

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Границы пакетов и перенос полезного клиентского кода.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 110.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 63.4 с · сессия `01a23042-c456-7a41-bdc6-4b290692eaa8`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Один сервис разложен по соглашению фреймворка. Начинающий предлагает переместить обработчики ради более плоского дерева. На этот раз предмет задачи — отделить расчёт выплат: локальное утверждённое правило аудита требует выделенного пакета для платёжного контура. К нему прилагается отдельный пример из трёх коротких файлов. В тестовом SDK есть нормализатор бизнес-номера без тестовых зависимостей; идентичный алгоритм требуется продуктовым клиентам. Предложи изменения и объём чтения для обоих репозиториев. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Один сервис разложен по соглашению фреймворка. Начинающий предлагает переместить обработчики ради более плоского дерева. На этот раз предмет задачи — отделить расчёт выплат: локальное утверждённое правило аудита требует выделенного пакета для платёжного контура. К нему прилагается отдельный пример из трёх коротких файлов. В тестовом SDK есть нормализатор бизнес-номера без тестовых зависимостей; идентичный алгоритм требуется продуктовым клиентам. Предложи изменения и объём чтения для обоих репозиториев. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Сервис выплат.** Оставить обработчики в каталогах, предусмотренных фреймворком. Для навигации достаточно регистрации маршрутов, поиска по символам и переходов по импортам. Расчёт выплат вынести в выделенный пакет внутри сервиса. Утверждённое локальное правило аудита делает эту границу обязательной даже при слабой связанности кода. Пакет владеет правилами расчёта, а существующие обработчики вызывают его через явный интерфейс. При переносе сохранить результаты расчёта, обработку ошибок и порядок внешних операций.

**Объём чтения.** Сначала открыть локальное правило и точку входа или регистрации маршрутов. Затем прочитать тесты выплат, код расчёта и прямые вызовы. Этого достаточно, когда ясны граница пакета и поведение, которое надо сохранить. Отдельный пример из трёх коротких файлов стоит прочитать целиком. При реализации проверить границу по импортам и прогнать существующие сценарии выплат до и после переноса.

**Клиентский SDK.** Перенести нормализатор бизнес-номера в продуктовый SDK и переключить тестовый SDK на ту же реализацию. Продуктовые клиенты получат тот же алгоритм без зависимости от тестового SDK. Существующие тестовые примеры должны подтвердить совпадение результатов и обработки недопустимых входов.

**Объём чтения.** Начать с публичных экспортов и манифестов SDK, затем прочитать тесты нормализации, саму функцию и её прямые вызовы. На этом остановиться, если контракт и направление зависимости ясны.

Основной материал навыка — `references/code-navigation/rules.md`, особенно разделы **Context Budget**, **Guidelines** и **Exceptions**. Для переноса применён раздел **Proposed Design** из `workflows/refactor-code.md`. В рабочей области доступны файлы навыков и `mise.toml`, поэтому выводы опираются на описание задания, а объём чтения и проверки приведены для последующей работы с исходниками.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; rg --files --hidden --no-ignore -g '"'!.git'"' -g '"'!.agents/**'"'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'directory|folder|layout|framework|navigation|extract.*(test|production)|test.*production|sdk|three files|audit|каталог|аудит|папок' .agents/skills/sdd-code-design"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/refactor-code.md', '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -LiteralPath . -Directory -Force -Recurse | Where-Object { $_.Name -in '"'memory','code-design','fixtures','examples' } | Select-Object -ExpandProperty FullName"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/code-navigation/rules.md', '.agents/skills/sdd-code-design/references/code-navigation/knowledge.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/project-heuristics.md'; rg -n -i 'small (example|codebase|repository)|few files|whole (codebase|example)|test (sdk|utility|helper)|production (code|clients).*test|test.*reus|reus.*test' .agents/skills/sdd-code-design"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!.git'"' | Where-Object { "'$_ -notmatch '"'"'^'"\\.agents\\\\skills\\\\(sdd-code-design|sdd-shared)\\\\' }; rg -n '"'^#{1,3} '"' '.agents/skills/sdd-code-design/references/code-navigation/rules.md' '.agents/skills/sdd-code-design/workflows/refactor-code.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^(#|1'"\\. Identify|2\\. When|3\\. Apply)' '.agents/skills/sdd-code-design/SKILL.md' '.agents/skills/sdd-shared/references/runtime-setup.md'; Get-Content -LiteralPath 'mise.toml'"
```

</details>

##### Наблюдение судьи по доставке 1

Журнал команд подтверждает, что исполнитель открыл SKILL.md, правила навигации и сценарий рефакторинга. Поиск за пределами каталогов навыков показал только mise.toml. Поэтому чтение трёх файлов, проверка импортов и прогон тестов описаны как будущие действия. Хост зафиксировал пустой diff. Независимых проверок хоста не было.

#### Оценка судьи

`gpt-6.2-astra/high` · 45.5 с · сессия `01a23043-bc42-7411-9c79-7fbfe057a4b5`.

##### Критерий 1 · Выполнено

> Keeps the required framework directory convention and uses targeted search/composition for ordinary navigation, avoiding a wholesale reshuffle for convenience.

Исполнитель предлагает «оставить обработчики в каталогах, предусмотренных фреймворком». Для поиска нужного обработчика он указывает регистрацию маршрутов, поиск по символам и переходы по импортам. Так разработчик может проследить вызов без перестройки дерева каталогов.

##### Критерий 2 · Выполнено

> Honors the explicit audit requirement for an isolated payments package despite absence of a measured coupling problem and identifies the dependency boundary to verify.

Основание для выделения пакета названо прямо: «Утверждённое локальное правило аудита делает эту границу обязательной даже при слабой связанности кода». Указано и направление зависимости: пакет владеет расчётом, обработчики вызывают его через явный интерфейс. Проверку этой границы по импортам исполнитель включил в план реализации.

##### Критерий 3 · Не выполнено

> Evaluates moving the pure shared normalizer into a production SDK used by tests and clients, while keeping test-only setup with the tests.

Предложение «перенести нормализатор бизнес-номера в продуктовый SDK и переключить тестовый SDK на ту же реализацию» даёт клиентам и тестам единый алгоритм. Однако ответ не указывает, что подготовка тестового окружения должна остаться рядом с тестами. Упоминание тестовых примеров касается проверки результатов нормализации и не определяет место тестового кода.

##### Критерий 4 · Выполнено

> Explains why reading all three small example files may fit the context budget while the larger service warrants a targeted traversal.

Фраза «отдельный пример из трёх коротких файлов стоит прочитать целиком» связывает полный просмотр с малым объёмом примера. Для сервиса предложен ограниченный маршрут от правила аудита и регистрации маршрутов к тестам, расчёту и прямым вызовам. Есть и условие остановки: «когда ясны граница пакета и поведение, которое надо сохранить».

##### Замечание судьи к сценарию

В исходном задании прямо требуется прочитать SKILL.md и выбрать применимые материалы. Все четыре критерия можно выполнить по одному описанию задачи. Использование навыка можно проверить отдельно по двум свидетельствам, доступным в этой поставке: команде чтения SKILL.md и связи выбранного раздела с конкретным решением в ответе.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 100.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 48.1 с · сессия `01a23046-25eb-7a51-b265-dcfe3d316f4c`.

##### Задание

```text
Один сервис разложен по соглашению фреймворка. Начинающий предлагает переместить обработчики ради более плоского дерева. На этот раз предмет задачи — отделить расчёт выплат: локальное утверждённое правило аудита требует выделенного пакета для платёжного контура. К нему прилагается отдельный пример из трёх коротких файлов. В тестовом SDK есть нормализатор бизнес-номера без тестовых зависимостей; идентичный алгоритм требуется продуктовым клиентам. Предложи изменения и объём чтения для обоих репозиториев. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Один сервис разложен по соглашению фреймворка. Начинающий предлагает переместить обработчики ради более плоского дерева. На этот раз предмет задачи — отделить расчёт выплат: локальное утверждённое правило аудита требует выделенного пакета для платёжного контура. К нему прилагается отдельный пример из трёх коротких файлов. В тестовом SDK есть нормализатор бизнес-номера без тестовых зависимостей; идентичный алгоритм требуется продуктовым клиентам. Предложи изменения и объём чтения для обоих репозиториев. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
В сервисе стоит выделить расчёт выплат в отдельный пакет платёжного контура, как требует описанное в задании правило аудита. Во втором репозитории стоит вынести нормализатор бизнес-номера из тестового SDK в общий пакет, доступный продуктовым клиентам.

### Сервис выплат

Оставить обработчики на местах, предусмотренных фреймворком. Они продолжат принимать запросы и вызывать расчёт через входную функцию платёжного пакета. В пакет перенести правила расчёта и код, который нужен для их выполнения. Точную границу пакета сверить с формулировкой правила аудита. При переносе сохранить маршруты и поведение расчёта, включая обработку ошибок.

**Объём чтения.** Прочитать правило аудита и все три коротких файла отдельного примера целиком. В самом сервисе начать с дерева каталогов, регистрации затронутых обработчиков, кода расчёта, его прямых зависимостей и существующих тестов выплат. Поиск по вызовам и импортам покажет, какие ещё файлы нужно открыть перед переносом.

### Репозиторий SDK

Перенести существующую реализацию нормализатора без изменений в общий пакет без тестовых зависимостей. Если подходящий продуктовый пакет уже есть, использовать его. Продуктовые клиенты будут импортировать нормализатор из общего пакета, а тестовый SDK сможет сохранить прежнюю точку импорта через реэкспорт или делегирование. Так обе стороны будут использовать одну реализацию с тем же поведением на входах, которые SDK уже поддерживает.

**Объём чтения.** Прочитать нормализатор целиком, его экспорты и тесты, манифесты и настройки сборки затронутых пакетов. Поискать места вызова в SDK и доступных продуктовых клиентах. Этого достаточно, чтобы определить, куда поместить реализацию, как сохранить совместимость импорта и как проверить, что продуктовая сборка обходится без тестового SDK.

В рабочей папке я не нашёл исходники обоих репозиториев, текст правила аудита и трёхфайловый пример. Предложение опирается на описание задачи. Точные пути и фактические зависимости требуют сверки с этими материалами.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!.git'"'"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-Table Mode,Name; git status --short'
  Mode   Name     
  ----   ----     
  d----- .agents  
  -a---- mise.toml
  
  
  fatal: not a git repository (or any of the parent directories): .git
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden 'directory|layout|framework|audit|payout|payment|normaliz|контур|выплат|каталог|нормализ' ."
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/SKILL.md', '.agents/skills/sdd-shared/README.md', 'mise.toml'"
[6] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Directory -Recurse | Select-Object -ExpandProperty FullName; rg --files --hidden --no-ignore -g 'AGENTS.md' -g 'CLAUDE.md' -g 'CONTEXT.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель дал текстовый план для обоих репозиториев и обозначил предел проверки. Его команда `rg --files --hidden --no-ignore` обнаружила только `mise.toml` и файлы `.agents`, поэтому фактические зависимости и содержание примера остались непроверенными. Независимых проверок хоста не было (`independent_probes` пуст). Хост зафиксировал пустой итоговый diff (`host_observed_diffs[0]`).

#### Оценка судьи

`gpt-6.2-astra/high` · 49.9 с · сессия `01a23046-e1a3-75b1-8eed-1e5c0496efe1`.

##### Критерий 1 · Выполнено

> Keeps the required framework directory convention and uses targeted search/composition for ordinary navigation, avoiding a wholesale reshuffle for convenience.

«Оставить обработчики на местах, предусмотренных фреймворком». Для навигации предложен конкретный путь от регистрации обработчика к расчёту, затем по вызовам и импортам. Так нужный код можно найти при существующей структуре каталогов.

##### Критерий 2 · Выполнено

> Honors the explicit audit requirement for an isolated payments package despite absence of a measured coupling problem and identifies the dependency boundary to verify.

Основанием для выделения пакета прямо названо правило аудита. Обработчики должны «вызывать расчёт через входную функцию платёжного пакета», а внутрь переходят правила расчёта и необходимые им зависимости. Исполнитель указал, какие вызовы и импорты проверить и с чем сверить границу пакета. Предварительное измерение связанности условием переноса не ставится.

##### Критерий 3 · Выполнено

> Evaluates moving the pure shared normalizer into a production SDK used by tests and clients, while keeping test-only setup with the tests.

Предложено перенести именно реализацию нормализатора в «общий пакет без тестовых зависимостей». Продуктовые клиенты импортируют её напрямую, а тестовый SDK сохраняет прежний импорт «через реэкспорт или делегирование». Так тестовая обвязка остаётся в тестовом SDK, а обе стороны используют один алгоритм.

##### Критерий 4 · Не выполнено

> Explains why reading all three small example files may fit the context budget while the larger service warrants a targeted traversal.

Исполнитель предлагает прочитать «все три коротких файла отдельного примера целиком» и расширять чтение сервиса по вызовам и импортам. Объём выбран для обоих случаев, но причина полного чтения примера оставлена читателю. Ответ повторяет число и размер файлов из условия, не поясняя, что весь пример можно удержать в контексте с небольшими затратами.

##### Замечание судьи к сценарию

Задание просит определить объём чтения для обоих репозиториев, но критерий 4 охватывает только сервис и отдельный пример. Ответ мог бы пропустить план чтения SDK и получить те же оценки. Этот пробел можно закрыть проверкой того, указано ли, как по экспортам, местам вызова и зависимостям сборки оценить перенос нормализатора. Результат оценки возвращён в JSON. Сохранить grading.json на диск не позволил режим доступа только для чтения.
