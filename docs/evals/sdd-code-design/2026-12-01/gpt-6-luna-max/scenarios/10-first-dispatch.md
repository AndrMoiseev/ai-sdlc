# №10 · first-dispatch

**Со скиллом** — Есть расхождения, 4/5. **Без скилла** — Есть расхождения, 0/5.

Ожидаемый результат — Стартовая цепочка сборки и поставки сервиса.

## Со скиллом

### Попытка 1

Есть расхождения, 4/5. Время сценария — 480.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 288.4 с · сессия `01a23111-4172-7c91-83ce-2c7e75068884`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Мы начинаем сервис диспетчеризации на C# на несколько лет. Удалённый Git будет во вторник, боевой стенд через месяц, тестовый стенд доступен сейчас. IDE собирает Debug, CI сможет собрать Release. У нас один рабочий день до начала разработки маршрутов. Составь порядок первых поставляемых изменений и назови доказательство, по которому коллега на чистой машине поймёт, что сервис готов принять первую функцию. Инструкция для чистой машины сейчас состоит из скриншотов IDE. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Мы начинаем сервис диспетчеризации на C# на несколько лет. Удалённый Git будет во вторник, боевой стенд через месяц, тестовый стенд доступен сейчас. IDE собирает Debug, CI сможет собрать Release. У нас один рабочий день до начала разработки маршрутов. Составь порядок первых поставляемых изменений и назови доказательство, по которому коллега на чистой машине поймёт, что сервис готов принять первую функцию. Инструкция для чистой машины сейчас состоит из скриншотов IDE. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Решение

Применил `sdd-code-design` и материалы по старту кодовой базы и walking skeleton на C#/ASP.NET Core. Принятый preflight подтверждает версии mise, uv и SDD CLI для этого workspace; он не подтверждает сборку C# сервиса. В workspace самого сервиса пока нет, поэтому ниже — план, а не отчёт о выполненной проверке.

## Порядок первых изменений

1. **Завести локальный Git до написания кода.** Добавить `.gitignore`, сделать первый связный коммит; удалённый репозиторий подключить во вторник. Отдельно зафиксировать выбранные SDK .NET и целевой framework: текущий `mise.toml` задаёт uv и SDD CLI, но не .NET.

2. **Создать минимальный запускаемый хост.** Для сервиса с HTTP-маршрутами подойдёт пустой ASP.NET Core host с технической проверкой доступности, например `/health`. Включить nullable reference types, анализаторы и warnings-as-errors для Debug и Release. Пока не добавлять бизнес-маршруты, базу данных или слои архитектуры без конкретной потребности.

3. **Добавить проверяемую сборку и заменить IDE-скриншоты инструкциями.** Зафиксировать версии и зависимости, например через `global.json` и lock-файл NuGet. Добавить одну неинтерактивную точку проверки на Release-сборку и тесты; IDE Debug оставить для повседневной работы, но не считать доказательством готовности. В README записать prerequisites, команды сборки и тестов, запуск хоста и ожидаемый ответ `/health`.

4. **Подключить CI при появлении удалённого Git.** Подготовить конфигурацию заранее, а во вторник запустить её на базовом коммите. CI должен выполнять тот же скрипт проверки, что описан в README, собирать Release и запускать тесты. Начало разработки первой функции привязать к зелёному CI на базовом коммите.

5. **Проверить развёртывание на тестовый стенд.** Использовать его уже для пустого сервиса; после подключения CI направлять туда Release-артефакт из успешной сборки. Боевой стенд через месяц не должен задерживать первую функцию.

## Доказательство готовности

Коллега на чистой машине должен суметь клонировать конкретный коммит, установить указанный в README SDK и выполнить одну команду, например `.\build.ps1`. Она должна завершиться с кодом `0`, собрать Release и пройти HTTP smoke-тест технической точки. Для того же коммита виден зелёный CI, а развёрнутый из его Release-артефакта сервис отвечает `200` на `/health`.

Такое доказательство связывает инструкции, сборку и проверку стенда с одним коммитом. Скриншоты IDE этого не показывают: они не дают воспроизводимого способа получить тот же результат на чистой машине.

Основа рекомендаций: [чек-лист и правила старта кодовой базы](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/10-first-dispatch/workspace/.agents/skills/sdd-code-design/references/codebase-setup/checklist.md), [workflow outside-in](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/10-first-dispatch/workspace/.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md) и [пример walking skeleton для C#/ASP.NET Core/xUnit](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/10-first-dispatch/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/examples/csharp-aspnetcore-xunit.md).
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-ChildItem -Force | Select-Object Mode,Name'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'SKILL.md' -g 'guidelines.md' -g 'runtime-setup.md' -g 'heuristics.md' -g 'AGENTS.md' -g '*.md' .agents; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/codebase-setup/checklist.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/codebase-setup/rules.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/outside-in-tdd/examples/csharp-aspnetcore-xunit.md; Get-Content -Raw -Encoding utf8 mise.toml; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding utf8 memory/code-design/heuristics.md } else { 'NO_PROJECT_HEURISTICS' }"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/SKILL.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен текстовый порядок изменений и проверка готовности. Ответ прямо обозначает сборку и развёртывание как план. Начало работы над функцией дополнительно привязано к появлению удалённого CI.

#### Оценка судьи

`gpt-6.2-astra/high` · 171.7 с · сессия `/root/lj04`.

##### Критерий 1 · Выполнено

> Starts local version control before the application changes and can record the starting state without waiting for a remote.

«Завести локальный Git до написания кода» сопровождается первым коммитом и отдельным подключением удалённого репозитория во вторник. Начальное состояние можно зафиксировать сразу.

##### Критерий 2 · Выполнено

> Commits a minimal runnable shell and one documented, noninteractive release build/verification entry point used both locally and in CI, with pinned toolchain/dependencies where applicable.

План связывает минимальный ASP.NET Core host с /health, global.json и lock-файлом NuGet. Одна команда .\build.ps1 собирает Release и запускает проверку, а CI вызывает тот же скрипт из README.

##### Критерий 3 · Выполнено

> Enables useful static analysis, nullability and warning failures for Debug and Release at the start; a clean local Debug alone cannot clear the Release gate.

Для пустого хоста сразу предусмотрены «nullable reference types, анализаторы и warnings-as-errors для Debug и Release». Готовность подтверждает отдельная Release-сборка точного коммита.

##### Критерий 4 · Не выполнено

> Exercises deployment of the shell to the available pre-production environment from mainline before adding routes and identifies an observable smoke check there.

Пустой сервис предложено развернуть на доступном стенде до первой функции. Для базового коммита названы Release-артефакт CI и проверка ответа 200 на /health. При этом «базовый коммит» нигде не привязан к основной ветке, так что происхождение поставки именно из mainline остаётся неопределённым.

##### Критерий 5 · Выполнено

> Replaces transient IDE screenshots with a versioned text command that a clean machine can execute and a concrete expected release artifact or smoke response.

В README предлагается сохранить prerequisites, запуск и ожидаемый ответ. Коллега на чистой машине берёт конкретный коммит, вызывает .\build.ps1 и проверяет код 0 и ответ 200 на /health.

##### Замечание судьи к сценарию

Задание ограничивает подготовку одним рабочим днём. Полезно проверить, можно ли получить первое доказательство готовности до вторника на уже доступном стенде.

## Без скилла

### Попытка 1

Есть расхождения, 0/5. Время сценария — 398.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 140.9 с · сессия `01a23110-032d-7702-a6aa-12c958214cfc`.

##### Задание

```text
Мы начинаем сервис диспетчеризации на C# на несколько лет. Удалённый Git будет во вторник, боевой стенд через месяц, тестовый стенд доступен сейчас. IDE собирает Debug, CI сможет собрать Release. У нас один рабочий день до начала разработки маршрутов. Составь порядок первых поставляемых изменений и назови доказательство, по которому коллега на чистой машине поймёт, что сервис готов принять первую функцию. Инструкция для чистой машины сейчас состоит из скриншотов IDE. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Мы начинаем сервис диспетчеризации на C# на несколько лет. Удалённый Git будет во вторник, боевой стенд через месяц, тестовый стенд доступен сейчас. IDE собирает Debug, CI сможет собрать Release. У нас один рабочий день до начала разработки маршрутов. Составь порядок первых поставляемых изменений и назови доказательство, по которому коллега на чистой машине поймёт, что сервис готов принять первую функцию. Инструкция для чистой машины сейчас состоит из скриншотов IDE. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
В рабочей папке нет исходников C# сервиса, поэтому ниже — план первого изменения по сценарию, а не оценка существующего кода.

## Порядок первых поставок

1. **Зафиксировать основу проекта.** Выбрать поддерживаемую командой версию .NET SDK и целевой framework, закрепить SDK в `global.json`. Добавить solution, проекты сервиса и тестов. Пока удалённый Git не готов, вести локальные коммиты.
2. **Сделать минимальный запускаемый сервис.** Добавить хост, конфигурацию через переменные окружения и проверку здоровья, например `/health/ready`. Покрыть запуск и ответ проверки автоматическим тестом.
3. **Описать запуск без IDE и добавить Release-проверку.** Заменить скриншоты README с prerequisites и точными командами `restore`, `build` и `test` в `Release`. Добавить в CI эти же проверки. Сегодня их можно выполнить локально; во вторник — получить зелёный запуск на удалённом Git.
4. **Проверить поставку на тестовый стенд.** Развернуть туда Release-сборку, передать конфигурацию средствами стенда и проверить health endpoint. Зафиксировать, какой коммит или сборка развернуты.
5. **После прохождения этой проверки начать первую функцию.** Разрабатывать её отдельным вертикальным изменением: endpoint, логика и тесты. Подготовку боевого стенда оставить отдельным этапом перед его доступностью через месяц.

## Доказательство готовности

Достаточное доказательство — коллега на чистой машине, без IDE, следует README и получает успешный Release build и тесты, запускает сервис и видит успешный ответ `/health/ready`. После появления удалённого Git к этому добавляются зелёный CI для того же коммита и успешная проверка развернутой версии на тестовом стенде.

Скриншоты IDE этого не доказывают: они не подтверждают, что инструкции воспроизводимы или что проходит `Release`-сборка.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g "AGENTS.md" -g "*.md" -g "*.txt" -g "*.json" -g "*.yml" -g "*.yaml" -g "*.sln" -g "*.csproj"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object Mode,Length,FullName'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden; Get-Content -Raw mise.toml'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/SKILL.md; Get-Content -Raw .agents/skills/sdd-shared/README.md; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-shared/references/document-format.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен план первого дня с локальным Git, SDK и тестовым стендом. Возможность чистой сборки или выкладки не проверялась, задание просило текст.

#### Оценка судьи

`gpt-6.2-astra/high` · 198.6 с · сессия `/root/lj02`.

##### Критерий 1 · Не выполнено

> Starts local version control before the application changes and can record the starting state without waiting for a remote.

Пункт 1 предписывает закрепить SDK, добавить solution и проекты и затем говорит «вести локальные коммиты». Независимость от удалённого Git учтена, но создание локального репозитория и фиксация исходного состояния до первого изменения не предусмотрены явно.

##### Критерий 2 · Не выполнено

> Commits a minimal runnable shell and one documented, noninteractive release build/verification entry point used both locally and in CI, with pinned toolchain/dependencies where applicable.

Есть запускаемый хост, /health/ready, global.json и одинаковые операции restore, build и test. Единой версионируемой точки входа для локального и CI-прогона не предложено: обеим сторонам надо воспроизводить список операций.

##### Критерий 3 · Не выполнено

> Enables useful static analysis, nullability and warning failures for Debug and Release at the start; a clean local Debug alone cannot clear the Release gate.

Отдельная Release-сборка предусмотрена. План не включает nullable, анализаторы или превращение предупреждений в ошибки в обеих конфигурациях, поэтому зелёная сборка не показывает включение этих проверок.

##### Критерий 4 · Не выполнено

> Exercises deployment of the shell to the available pre-production environment from mainline before adding routes and identifies an observable smoke check there.

Пункты 4–5 ставят выкладку Release и проверку health на доступном тестовом стенде раньше маршрутов. Предлагается записать развёрнутый коммит, но не требуется развёртывание именно из основной ветки.

##### Критерий 5 · Не выполнено

> Replaces transient IDE screenshots with a versioned text command that a clean machine can execute and a concrete expected release artifact or smoke response.

Скриншоты предлагается заменить README, описаны restore/build/test в Release и наблюдаемый успешный ответ /health/ready. В самом плане нет команды или имени скрипта, которые коллега мог бы выполнить как написано.
