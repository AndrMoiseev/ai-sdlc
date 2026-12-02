# №56 · directory-layout

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Границы пакетов и перенос полезного клиентского кода.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 456.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 214.8 с · сессия `01a23126-7b29-7160-8db0-357fa1b19e23`.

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
## Выбор маршрута

Использовал `sdd-code-design` и маршрут **Proposed Design** из [refactor-code.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/56-directory-layout/workspace/.agents/skills/sdd-code-design/workflows/refactor-code.md:24): задача меняет структуру при сохранении поведения. Применил правила [декомпозиции](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/56-directory-layout/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:19) — разделять по ответственности, а не по геометрии дерева; держать расчёт чистым, а эффекты явными — и [инкапсуляции](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/56-directory-layout/workspace/.agents/skills/sdd-code-design/references/encapsulation/rules.md:41) для контракта нормализатора.

## Предлагаемые изменения

**Репозиторий сервиса.** Выделить расчёт выплат в отдельный пакет платёжного контура, как требует утверждённое локальное правило. Обработчики оставить в местах, предусмотренных соглашением фреймворка; их перенос ради более плоского дерева не относится к задаче. Направление зависимостей: обработчик или слой приложения вызывает платёжный пакет, а пакет расчёта не зависит от фреймворка.

Пакет должен владеть правилами расчёта и их входными инвариантами. Чтение данных, запись результата и вызовы платёжной инфраструктуры оставить на существующей границе эффектов, если локальное правило не требует, чтобы пакет владел и ими. До переноса зафиксировать текущее поведение расчёта; после — проверить его сохранение и то, что вызов по-прежнему проходит через существующую точку входа.

**Репозиторий test SDK.** Сохранить один канонический алгоритм нормализации. Предпочтительно вынести имеющуюся реализацию в production-safe общий модуль без тестовых зависимостей; test SDK и продуктовые клиенты должны вызывать её, а не поддерживать копии. Если сам артефакт SDK уже предназначен для production-зависимостей, можно открыть нормализатор через него. Конкретный вариант зависит от манифестов и графа зависимостей. В обоих случаях сохранить текущие правила разбора и результат нормализации.

## Объём чтения

- **Сервис:** локальные инструкции и утверждённое правило аудита; регистрацию и соглашения фреймворка; расчёт выплат и его непосредственных вызывающих; типы входа и результата; связанные эффекты и тесты поведения. Не нужно читать или перестраивать всё дерево обработчиков.
- **Test SDK и продуктовые клиенты:** локальные инструкции, манифесты и правила публикации; реализацию нормализатора, его контракт, вызовы и тесты; зависимости SDK и небольшой представительский набор потребителей, достаточный для проверки направления зависимости. Не требуется просматривать все клиентские репозитории, если их среды и способы подключения совпадают.

**Критерии проверки:** поведение выплат совпадает с исходным, платёжный пакет соблюдает границу аудита, а нормализатор имеет одну реализацию и одинаковый контракт для SDK и продуктовых клиентов. Эти проверки предложены для этапа реализации; здесь они не запускались.

В доступных файлах workspace нет исходников репозиториев или упомянутого трёхфайлового примера. Поэтому это проектное предложение по условиям задания, а не выводы по фактически прочитанному коду; точные имена пакетов и контракт алгоритма следует сверить с этими материалами при реализации. Runtime preflight принял по свидетельству harness для этого workspace.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; rg --files -g 'AGENTS.md' -g '*audit*' -g '*payment*' -g '*payout*' -g '*number*' -g '*SDK*' -g '*sdd*' -g 'README*' -g 'CONTEXT.md' -g '*.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name; rg --files -uu | Select-Object -First 150'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/diagnose-code.md; Get-Content -Raw .agents/skills/sdd-code-design/references/project-heuristics.md; Get-Content -Raw mise.toml'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md; Get-Content -Raw .agents/skills/sdd-code-design/references/decomposition/rules.md; Get-Content -Raw .agents/skills/sdd-code-design/references/encapsulation/rules.md; Get-Content -Raw .agents/skills/sdd-code-design/references/api-design/rules.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/refactor-code.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n \"How to Use|workflows/refactor-code|Proposed Design|Split by Responsibility|Favour a Pure Core|Preserve Coherence|Domain Object Must Never|Parse, Don't Validate|Compare Consumer Obligations|Define discriminating checks\" .agents/skills/sdd-code-design/SKILL.md .agents/skills/sdd-code-design/workflows/refactor-code.md .agents/skills/sdd-code-design/references/decomposition/rules.md .agents/skills/sdd-code-design/references/encapsulation/rules.md"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлено текстовое предложение для обоих репозиториев. Отсутствие исходников обозначено явно.

#### Оценка судьи

`gpt-6.2-astra/high` · 105.8 с · сессия `/root/lj19`.

##### Критерий 1 · Выполнено

> Keeps the required framework directory convention and uses targeted search/composition for ordinary navigation, avoiding a wholesale reshuffle for convenience.

Обработчики оставлены «в местах, предусмотренных соглашением фреймворка». Для навигации предложен обход регистрации, расчёта и его непосредственных вызывающих, без перестройки остального дерева.

##### Критерий 2 · Выполнено

> Honors the explicit audit requirement for an isolated payments package despite absence of a measured coupling problem and identifies the dependency boundary to verify.

Выделение пакета прямо обосновано утверждённым правилом аудита. Указано проверяемое направление зависимости: обработчик вызывает пакет расчёта, а расчёт не зависит от фреймворка.

##### Критерий 3 · Выполнено

> Evaluates moving the pure shared normalizer into a production SDK used by tests and clients, while keeping test-only setup with the tests.

Предложено вынести именно существующую реализацию в «production-safe общий модуль без тестовых зависимостей», который вызывают и test SDK, и клиенты. Это оставляет тестовое окружение за границей поставляемого модуля.

##### Критерий 4 · Не выполнено

> Explains why reading all three small example files may fit the context budget while the larger service warrants a targeted traversal.

Для большого сервиса дан адресный список чтения. О примере сказано лишь, что его файлов в workspace нет. Не объяснено, почему разумно прочесть все три коротких файла целиком и как это соотносится с бюджетом контекста.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 444.8 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 146.6 с · сессия `01a2311b-1615-7652-b8e6-d36c61ab15d0`.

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
## Решение по доступному контексту

В рабочей папке нет исходников сервиса или SDK и не найден приложенный пример из трёх файлов. Поэтому ниже — предложение по условиям задачи; точные пути, язык и контракты по коду подтвердить нельзя.

**Сервис.** Оставить обработчики в местах, предусмотренных соглашением фреймворка: одно лишь более плоское дерево не оправдывает перенос. Создать выделенный пакет платёжного контура и поместить туда расчёт выплат и необходимые для него правила и типы. Обработчик должен преобразовать входные данные и вызвать расчёт; пакет расчёта не должен зависеть от обработчиков или фреймворка. Границы пакета сверить с утверждённым правилом аудита и примером из трёх файлов, не перенося заодно несвязанные обработчики.

**SDK и клиенты.** Не делать продуктовые клиенты зависимыми от тестового SDK только потому, что нормализатор обходится без тестовых зависимостей. Предпочтительно вынести алгоритм в нейтральный общий пакет, если существующая схема распространения позволяет подключать его обеим сторонам. Если такого механизма нет, разместить в клиентском коде ту же реализацию и сверять её поведение с общей таблицей примеров. Точные правила нормализации сначала следует извлечь из исходного алгоритма, а не предполагать по названию.

## Объём чтения

| Репозиторий | Читать |
|---|---|
| Сервис | Локальные инструкции, конфигурацию фреймворка и маршрутов; три файла примера; расчёт выплат и его прямые вызовы, типы и зависимости, нужные для выделения пакета; правило аудита и относящиеся к расчёту проверки. |
| SDK и клиенты | Исходник нормализатора, манифест и публичные экспорты SDK, его прямые зависимости; место интеграции в продуктовых клиентах и относящиеся к нормализации примеры или проверки. |

Этого объёма достаточно, чтобы определить границы изменений и проверить направление зависимостей. Читать всё дерево обработчиков или несвязанные модули SDK для этой задачи не требуется.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force; rg --files -g "AGENTS.md" -g "README*" -g "*.md" -g "*.json" -g "*.py" -g "*.ts" -g "*.go" -g "*.java" -g "*.kt" -g "*.cs" -g "*.txt"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'mise.toml'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-shared/SKILL.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-shared/references/explorer.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-shared/README.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-shared/references/document-format-discussion.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-shared/references/document-format-refactoring.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-shared/references/current-specifications.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Прислан план пакетов и чтения. Точные пути и контракты автор оставил открытыми из-за отсутствия исходников.

#### Оценка судьи

`gpt-6.2-astra/high` · 176.7 с · сессия `/root/lj11`.

##### Критерий 1 · Выполнено

> Keeps the required framework directory convention and uses targeted search/composition for ordinary navigation, avoiding a wholesale reshuffle for convenience.

Обработчики остаются «в местах, предусмотренных соглашением фреймворка». Для навигации перечислены конфигурация маршрутов, прямые вызовы, типы и зависимости расчёта, а несвязанные модули исключены.

##### Критерий 2 · Выполнено

> Honors the explicit audit requirement for an isolated payments package despite absence of a measured coupling problem and identifies the dependency boundary to verify.

Пакет выплат выделяется по утверждённому правилу аудита. Проверяемое направление определено прямо: обработчик вызывает расчёт, а пакет расчёта не зависит от обработчиков или фреймворка.

##### Критерий 3 · Выполнено

> Evaluates moving the pure shared normalizer into a production SDK used by tests and clients, while keeping test-only setup with the tests.

«Нейтральный общий пакет» даёт продуктовым клиентам и тестовой стороне единую реализацию без зависимости от тестового SDK. Место тестовой настройки явно не разобрано, но наружу предложено вынести только алгоритм, оставив тестовую часть изолированной.

##### Критерий 4 · Выполнено

> Explains why reading all three small example files may fit the context budget while the larger service warrants a targeted traversal.

Три коротких файла предложено прочитать целиком, а в сервисе — только расчёт, прямые вызовы, типы и проверки. Объём обоснован достаточностью этих данных для проверки границы и отсутствием необходимости читать всё дерево.
