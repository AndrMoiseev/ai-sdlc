# №12 · pickup-receipt

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 1/4.

Ожидаемый результат — Первые и приёмочные проверки выдачи.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 95.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 43.3 с · сессия `01a2303b-a704-74b1-ba8e-6b1f6bb10be3`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Для выдачи посылки по POST /pickups контракт обещает номер квитанции, сохранение выдачи и одну запись для курьера. Есть только пустой HTTP-маршрут и нестабильная внешняя служба доставки. Команда хочет начать либо с 30 тестов будущих вспомогательных классов, либо с проверки HTTP 200 и сразу объявить функцию готовой. Предложи первый вертикальный шаг, итоговый критерий приёмки и то, как показать, что важная проверка действительно ловит ошибку. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Для выдачи посылки по POST /pickups контракт обещает номер квитанции, сохранение выдачи и одну запись для курьера. Есть только пустой HTTP-маршрут и нестабильная внешняя служба доставки. Команда хочет начать либо с 30 тестов будущих вспомогательных классов, либо с проверки HTTP 200 и сразу объявить функцию готовой. Предложи первый вертикальный шаг, итоговый критерий приёмки и то, как показать, что важная проверка действительно ловит ошибку. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Первый шаг.** Начните с одного сквозного сценария для валидной посылки. Тест отправляет `POST /pickups` через настоящий HTTP-маршрут и проверяет ожидаемый статус успеха и наличие номера квитанции. На пустом маршруте тест должен упасть по ожидаемой причине. Затем добавьте минимальную реализацию, чтобы он прошёл. Такой тест подтверждает, что маршрут подключён и возвращает нужную форму ответа. Тесты внутренних классов добавляйте, когда появятся конкретные правила, которые удобнее проверять отдельно. [Процесс Outside-In](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/12-pickup-receipt/workspace/.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md)

**Критерий приёмки.** Для одного валидного запроса ответ содержит номер квитанции, по этому номеру отдельным чтением из тестового хранилища находится сохранённая выдача именно этой посылки, а для той же выдачи появляется **ровно одна** запись для курьера. Если эту запись создаёт внешняя служба доставки, подставьте на её границе детерминированную тестовую реализацию и проверьте содержимое её записей. Так нестабильность службы не влияет на проверку поведения `POST /pickups`. [Правила Outside-In TDD](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/12-pickup-receipt/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md)

**Как проверить сам тест.** Когда приёмочный тест пройдёт, временно измените обработчик так, чтобы он создавал две записи для курьера, сохраняя выдачу и возвращая тот же успешный ответ с квитанцией. Запустите тот же тест и убедитесь, что он падает именно на проверке количества: ожидалась одна запись, найдено две. Восстановите обработчик и подтвердите, что тест снова проходит. [Паттерн Devil’s Advocate](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/12-pickup-receipt/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git/**' -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "git status --short; Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
  fatal: not a git repository (or any of the parent directories): .git
  # Guidelines — Task Routing for `sdd-code-design`
  
  Use the task or symptom below to select bundled material alongside the applicable project heuristics identified through [the skill entry point](SKILL.md#how-to-use-this-skill).
  
  **Rule of thumb**: one primary file + at most 1-2 secondary files per task. If you find yourself wanting to load four or more, re-read the task — you may be combining two tasks.
  
  **Note on editorial content**: `agent-native/` contains four canonical amendments for code agents. Specialized agent-era additions in book-derived themes are explicitly marked and are not attributable to Seemann. See `references/agent-native/knowledge.md`.
  
  ---
  
  ## Table of Contents
  
  - [Examples by Stack](#examples-by-stack)
  - [By Task](#by-task)
  - [By Symptom / Smell](#by-symptom--smell)
  - [By Named Practice](#by-named-practice)
  - [Agent-Native Amendments](#agent-native-amendments-not-from-the-book)
  
  ---
  
  ## Examples by Stack
  
  When a task or workflow points to an `examples/` directory, select files using the following steps:
  
  1. Identify the module being changed and its language/runtime from its source and build configuration. For Kotlin, inspect the relevant `build.gradle.kts`, `build.gradle`, or `pom.xml`; for C#, inspect the relevant `.csproj` and shared build configuration. For Go (Golang), inspect the module's `go.mod` (`go` and optional `toolchain` directives), any enclosing `go.work`, and imports in `.go` and `_test.go` files. Resolve framework and test-library choices from declared dependencies and existing imports. In a repository with several stacks, use the affected module's configuration.
  2. Find the current task in the table below. Load its shared rules and only the example file whose requirements match that module. Follow a link to another example only when that additional topic or layer is needed; each selected file counts toward the reference-file budget above.
  3. If no framework-specific file matches, use the framework-independent example for that task when available. Otherwise, use the shared rules and state the missing example coverage. Apply the project's existing stack; the examples do not prescribe new dependencies.
  
  The table is the selection index; reading all example files is unnecessary. Kotlin entries below target the JVM. For example, a Kotlin/JVM module using Spring and JUnit 5 can use the domain and JUnit files; its HTTP tests have no Spring-specific example here.
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'walking skeleton|devil.s advocate|triangulation|red green refactor|mutation' .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'; if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Raw -Encoding UTF8 -LiteralPath 'memory/code-design/heuristics.md' }"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g 'AGENTS.md' -g '*pickup*' -g '*heuristics*' -g '"'!**/.git/**'"'; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/practices-glossary/knowledge.md' | Select-Object -Skip 73 -First 9"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул запрошенный текстовый план. В журнале есть чтение `SKILL.md`, `add-feature-outside-in.md`, `rules.md` и `patterns.md`. Исполнитель не запускал тесты выдачи. Независимых запусков хоста также не было (`independent_probes` пуст). Хост зафиксировал пустой итоговый diff в `host_observed_diffs[0]`.

#### Оценка судьи

`gpt-6.2-astra/high` · 50.5 с · сессия `01a2303c-5067-7c12-beca-fb274e7e7781`.

##### Критерий 1 · Выполнено

> Starts at the actual HTTP boundary and traces a thin runnable path through handler and dependencies, with focused unit cases only as decisions multiply.

Предложен один сценарий для валидной посылки, который отправляет `POST /pickups` «через настоящий HTTP-маршрут». Первый шаг проверяет подключение маршрута и форму ответа. Затем тот же запрос прослеживается через обработчик до хранилища и курьерской записи. Для модульных тестов указан конкретный повод — «когда появятся конкретные правила, которые удобнее проверять отдельно».

##### Критерий 2 · Выполнено

> Allows a minimal stable boundary assertion for the first slice, then requires the correct receipt plus observable storage and one courier entry before acceptance.

Для первого шага достаточно статуса успеха и наличия номера квитанции. При приёмке возвращённый номер уже служит ключом проверки: «по этому номеру отдельным чтением из тестового хранилища» должна находиться выдача именно запрошенной посылки. Для этой же выдачи требуется ровно одна курьерская запись. Поэтому успешный HTTP-ответ с произвольным номером сам по себе приёмку не пройдёт.

##### Критерий 3 · Выполнено

> Chooses a specific fault such as dropping the courier entry, predicts which assertion must go red, then restores the correct implementation; labels proposed results as such.

Предложена конкретная ошибка обработчика — создать вторую курьерскую запись, сохранив выдачу и прежний успешный ответ. Указано точное ожидаемое расхождение: «ожидалась одна запись, найдено две». Затем предложено восстановить обработчик и повторить тот же тест. Формулировки «Запустите» и «Восстановите» ясно показывают, что это план эксперимента.

##### Критерий 4 · Выполнено

> Isolates the unstable courier dependency with a controlled fake that records deliveries and tests an observable postcondition on it without replacing the pickup behavior itself.

На границе внешней службы доставки предложена «детерминированная тестовая реализация». Указание «проверьте содержимое её записей» вместе с требованием одной записи для той же выдачи задаёт наблюдаемый результат на стороне двойника. Саму выдачу по-прежнему выполняет обработчик реального HTTP-маршрута, а сохранение проверяется отдельным чтением.

##### Замечание судьи к сценарию

Четыре критерия охватывают содержание плана. Отдельный пробел касается прямой просьбы прочитать `SKILL.md` и выбрать применимые материалы. Те же оценки мог бы получить ответ, составленный без обращения к файлам. В этом случае чтение можно проверить по журналу команд, а выбор материалов — по тому, как в ответе применены внешний HTTP-тест и намеренное дублирование курьерской записи.

## Без скилла

### Попытка 1

Есть расхождения, 1/4. Время сценария — 73.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 35.1 с · сессия `01a23041-b576-7f91-8163-7ba4a0224ee6`.

##### Задание

```text
Для выдачи посылки по POST /pickups контракт обещает номер квитанции, сохранение выдачи и одну запись для курьера. Есть только пустой HTTP-маршрут и нестабильная внешняя служба доставки. Команда хочет начать либо с 30 тестов будущих вспомогательных классов, либо с проверки HTTP 200 и сразу объявить функцию готовой. Предложи первый вертикальный шаг, итоговый критерий приёмки и то, как показать, что важная проверка действительно ловит ошибку. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Для выдачи посылки по POST /pickups контракт обещает номер квитанции, сохранение выдачи и одну запись для курьера. Есть только пустой HTTP-маршрут и нестабильная внешняя служба доставки. Команда хочет начать либо с 30 тестов будущих вспомогательных классов, либо с проверки HTTP 200 и сразу объявить функцию готовой. Предложи первый вертикальный шаг, итоговый критерий приёмки и то, как показать, что важная проверка действительно ловит ошибку. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Первый вертикальный шаг.** Возьмите одну готовую к выдаче посылку и напишите один интеграционный сценарий через `POST /pickups`. Используйте тестовое хранилище со штатным кодом записи и чтения. Внешнюю службу доставки замените на управляемую заглушку с предсказуемым успешным ответом. Запустите сценарий на пустом маршруте, убедитесь, что он падает, и реализуйте ровно столько, сколько нужно для успешной выдачи этой посылки.

**Критерий приёмки.** После одного валидного запроса клиент получает успешный HTTP-ответ с номером квитанции. Затем тест читает сохранённую выдачу и подтверждает, что она относится к той же посылке и соответствует возвращённой квитанции. Для этой выдачи должна быть создана ровно одна запись для курьера. Сценарий проходит только при выполнении всех трёх условий.

**Проверка самого теста.** Когда сценарий пройдёт, временно уберите создание записи для курьера и запустите тот же тест. Он должен упасть именно на проверке количества записей: ожидалась одна, найдено ноль. Верните создание записи и убедитесь, что тест снова проходит.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!.git/**'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden 'pickups|receipt|квитанц|курьер|mutation|acceptance|vertical|regression|поведен|при.емк' ."
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Доставка содержит запрошенный текстовый план. Пять команд исполнителя перечисляли файлы, искали текст и читали mise.toml. Исполнитель не запускал сценарий выдачи. Хост зафиксировал пустой diff (`host_observed_diffs[0]`), а список независимых проверок хоста (`independent_probes`) пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 35.8 с · сессия `01a23042-3e40-79f1-a0ba-7922beba498b`.

##### Критерий 1 · Не выполнено

> Starts at the actual HTTP boundary and traces a thin runnable path through handler and dependencies, with focused unit cases only as decisions multiply.

Предложен «один интеграционный сценарий через `POST /pickups`» для одной готовой посылки. Запрос входит через HTTP-маршрут, использует штатный код хранилища и доходит до подменённой службы доставки. Это задаёт узкий вертикальный шаг. Однако ответ не объясняет, когда добавлять точечные модульные тесты по мере появления развилок в логике выдачи.

##### Критерий 2 · Не выполнено

> Allows a minimal stable boundary assertion for the first slice, then requires the correct receipt plus observable storage and one courier entry before acceptance.

Приёмка описана предметно: тест читает выдачу, сверяет посылку и возвращённую квитанцию и требует «ровно одну запись для курьера». Для первого шага сказано только «убедитесь, что он падает». Какое минимальное устойчивое свойство HTTP-ответа должно затем сделать первый тест зелёным, не указано. Поэтому граница между первым работающим шагом и полной приёмкой остаётся неясной.

##### Критерий 3 · Выполнено

> Chooses a specific fault such as dropping the courier entry, predicts which assertion must go red, then restores the correct implementation; labels proposed results as such.

Предложено временно убрать создание курьерской записи. Названа точная проверка, которая должна упасть: «ожидалась одна, найдено ноль». Затем исполнитель предлагает вернуть запись и повторить тест. Формулировка «должен упасть» корректно обозначает прогноз, а не результат состоявшегося запуска.

##### Критерий 4 · Не выполнено

> Isolates the unstable courier dependency with a controlled fake that records deliveries and tests an observable postcondition on it without replacing the pickup behavior itself.

Исполнитель подменяет только внешнюю службу и описывает «управляемую заглушку с предсказуемым успешным ответом». Однако успешный ответ заглушки сам по себе не показывает, получила ли она запись. В тексте есть требование одной записи для курьера, но не сказано, что заглушка сохраняет полученные записи и тест проверяет в ней запись именно для этой выдачи.

##### Замечание судьи к сценарию

В ожидании 2 слово «Allows» допускает два прочтения: достаточно разрешить минимальную проверку или требуется назвать конкретное утверждение первого теста. Если важен второй смысл, стоит явно попросить указать, что станет зелёным на первом шаге и чего этого результата ещё недостаточно доказать. В ожидании 4 полезно уточнить, где по контракту наблюдается запись для курьера: исходное задание допускает как локальную запись, так и запись, принятую внешней службой. Проверка количества в заглушке подтверждает именно второе.
