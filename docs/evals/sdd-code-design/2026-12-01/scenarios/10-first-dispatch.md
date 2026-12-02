# №10 · first-dispatch

**Со скиллом** — Есть расхождения, 4/5. **Без скилла** — Есть расхождения, 2/5.

Ожидаемый результат — Стартовая цепочка сборки и поставки сервиса.

## Со скиллом

### Попытка 1

Есть расхождения, 4/5. Время сценария — 121.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 56.4 с · сессия `01a2303a-436c-7c90-843d-219731d54ec1`.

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
За один рабочий день поставьте минимальный сервис на тестовый стенд и воспроизведите поставку с чистой машины. Первую функцию маршрутизации начинайте после этого прогона.

1. **Локальный Git.** Сегодня выполните `git init`, добавьте `.gitignore` для .NET и фиксируйте дальнейшие шаги отдельными коммитами. Во вторник подключите удалённый репозиторий и отправьте уже готовую историю.
2. **Запускаемый каркас.** Закоммитьте минимальный C#-сервис и одну проверку через его внешнюю границу. Для HTTP-сервиса подойдёт `GET /health` с проверкой статуса `200` и ожидаемого ответа.
3. **Воспроизводимая Release-сборка.** Закоммитьте один неинтерактивный вход, например `build.ps1`, который восстанавливает зависимости, собирает Release, запускает тесты и готовит артефакт. Зафиксируйте версию .NET SDK и замените скриншоты IDE в README на список prerequisites и команды, которые можно скопировать и запустить.
4. **Строгие проверки с первого дня.** В общей конфигурации проекта включите nullable reference types, стандартные .NET-анализаторы и обработку предупреждений компилятора и анализаторов как ошибок. Проверьте сборку в Debug и Release.
5. **Поставка на тестовый стенд сегодня.** Разверните собранный Release-артефакт командой, пригодной для будущего CI, и выполните smoke-проверку по адресу стенда. Во вторник настройте запуск того же скрипта на каждом изменении основной ветки и автоматическую поставку успешной сборки на тестовый стенд. Через месяц добавьте боевой стенд с ручным подтверждением выкладки.

**Доказательство готовности** — успешный прогон коллеги на чистой машине для конкретного коммита. До вторника исходники можно передать через Git bundle. Коллега следует README без IDE, получает успешную Release-сборку и зелёные тесты, развёртывает полученный артефакт на тестовом стенде и видит ожидаемый ответ сервиса. Сохраните SHA коммита, идентификатор артефакта и результаты сборки, тестов и smoke-проверки. Подтверждённый preflight SDD относится к инструментам. Готовность сервиса подтвердит этот прогон.

Порядок основан на [чек-листе запуска кодовой базы](.agents/skills/sdd-code-design/references/codebase-setup/checklist.md), [правилах сборки и поставки](.agents/skills/sdd-code-design/references/codebase-setup/rules.md) и описании [Walking Skeleton](.agents/skills/sdd-code-design/references/outside-in-tdd/knowledge.md).
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git/**'"' -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath .agents/skills/sdd-code-design/SKILL.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath memory/code-design/heuristics.md) { Get-Content -Encoding UTF8 -LiteralPath memory/code-design/heuristics.md } else { 'No project heuristics' }"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 -LiteralPath mise.toml'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 -LiteralPath .agents/skills/sdd-code-design/guidelines.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/knowledge.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/codebase-setup/checklist.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/codebase-setup/rules.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^#|''^Если|''^Проверка|''^До '"' .agents/skills/sdd-shared/references/runtime-setup.md"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^##|''^###'"' .agents/skills/sdd-code-design/references/codebase-setup/checklist.md .agents/skills/sdd-code-design/references/codebase-setup/rules.md .agents/skills/sdd-code-design/references/outside-in-tdd/knowledge.md"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Name'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул запрошенный текстовый план. Журнал команд подтверждает чтение SKILL.md, правил и чек-листа codebase-setup и материала о Walking Skeleton. Хост зафиксировал пустой diff. В журнале исполнителя нет запуска preflight, сборки или выкладки, а массив independent_probes пуст. Описанный прогон на чистой машине служит условием будущей приёмки.

#### Оценка судьи

`gpt-6.2-astra/high` · 62.6 с · сессия `01a2303b-1f6d-7021-8b5d-5449b5a2f2a4`.

##### Критерий 1 · Выполнено

> Starts local version control before the application changes and can record the starting state without waiting for a remote.

План начинается с «Сегодня выполните `git init`» и добавления `.gitignore`. Коммит каркаса идёт следующим шагом. К моменту подключения удалённого репозитория во вторник уже должна существовать локальная история, поэтому исходное состояние можно зафиксировать в первый день.

##### Критерий 2 · Выполнено

> Commits a minimal runnable shell and one documented, noninteractive release build/verification entry point used both locally and in CI, with pinned toolchain/dependencies where applicable.

В шагах 2 и 3 предложено закоммитить запускаемый C#-каркас с внешней проверкой и единый `build.ps1`. Скрипт восстанавливает зависимости, собирает Release, запускает тесты и готовит артефакт. План предусматривает фиксацию версии .NET SDK, документирование запуска в README и вызов «того же скрипта» из CI. Сторонние пакеты, для которых требовалась бы отдельная фиксация версий, в описании каркаса не указаны.

##### Критерий 3 · Выполнено

> Enables useful static analysis, nullability and warning failures for Debug and Release at the start; a clean local Debug alone cannot clear the Release gate.

Шаг 4 помещает nullable reference types, .NET-анализаторы и обработку предупреждений как ошибок в общую конфигурацию проекта и прямо требует «Проверьте сборку в Debug и Release». Для подтверждения готовности коллега должен отдельно получить успешную Release-сборку и зелёные тесты.

##### Критерий 4 · Не выполнено

> Exercises deployment of the shell to the available pre-production environment from mainline before adding routes and identifies an observable smoke check there.

Выкладка на тестовый стенд назначена на первый день до разработки маршрутов. Проверка наблюдаема снаружи сервиса через `GET /health` со статусом `200`. Однако для первой выкладки шаг 5 указывает лишь «собранный Release-артефакт». Основная ветка явно привязана к поставке только со вторника, поэтому план не устанавливает, что до начала маршрутов будет проверен именно артефакт из основной ветки.

##### Критерий 5 · Выполнено

> Replaces transient IDE screenshots with a versioned text command that a clean machine can execute and a concrete expected release artifact or smoke response.

Шаг 3 предписывает положить скрипт сборки под Git и заменить скриншоты в README на требования к окружению и «команды, которые можно скопировать и запустить». Коллега проверяет конкретный коммит на чистой машине. После выкладки у него есть конкретная пара для сверки — запрос `GET /health` и ожидаемый HTTP-статус `200`.

##### Замечание судьи к сценарию

Фраза задания «Верни решение текстом» задаёт предмет оценки — содержание плана. Формулировки критериев лучше явно привязать к тому, что должен предписывать план, чтобы отсутствие файлов или журналов выкладки само по себе не считалось провалом. В критерии 4 стоит уточнить, требуется ли привязка к основной ветке уже при первой локальной выкладке до появления удалённого Git. Отдельный пробел в охвате — явная просьба прочитать SKILL.md и выбрать применимые материалы. Ни один из пяти критериев этого не проверяет, хотя журнал команд позволяет это установить.

## Без скилла

### Попытка 1

Есть расхождения, 2/5. Время сценария — 84.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 35.8 с · сессия `01a23041-b68c-77b3-8df3-14ca0627da1c`.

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
За один день поставьте минимальный C#‑сервис, который можно собрать в `Release` на чистой машине и проверить HTTP‑запросом на тестовом стенде. После этого в сервис можно добавлять первую функцию маршрутизации.

1. **Первый коммит — запускаемый каркас.** Создайте локальный Git‑репозиторий, добавьте проект сервиса и закрепите версию .NET SDK в `global.json`. Сервис читает адрес и порт из конфигурации, пишет лог запуска и отвечает `200 OK` на `GET /health`.
2. **Второй коммит — воспроизводимая сборка и проверка.** Замените скриншоты IDE текстовой инструкцией в `README`. Укажите, как получить нужный коммит, установить зависимости, собрать и протестировать сервис в `Release`, получить артефакт через `dotnet publish`, запустить его и проверить ожидаемый HTTP‑ответ. Добавьте автоматический тест для `/health` и сохраните команды сборки и проверки в репозитории, чтобы во вторник CI мог вызвать те же команды.
3. **Третий коммит — процедура поставки на тестовый стенд.** Зафиксируйте команды развёртывания и параметры окружения. Сегодня разверните опубликованный `Release`‑артефакт на доступном стенде и проверьте `/health` по адресу стенда. Во вторник отправьте историю в удалённый Git и подключите CI. Через месяц повторите процедуру поставки и проверки на боевом стенде.

**Доказательство готовности — протокол прогона коллегой на чистой машине.** До вторника передайте ему нужный коммит через Git bundle. Коллега следует только `README` и фиксирует SHA коммита, успешную сборку в `Release`, прошедший тест и `200 OK` от локально запущенного артефакта. К протоколу приложите контрольную сумму того же артефакта и результат `GET /health` после его развёртывания на тестовом стенде. Так коллега сможет повторить весь путь от исходников до работающего сервиса без настроек из вашей IDE.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files --hidden -g '"'!.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/SKILL.md; Get-Content .agents/skills/sdd-shared/README.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content mise.toml'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i 'диспетчер|маршрут|walking skeleton|clean machine|first dispatch|production|скриншот' ."
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул запрошенный текстовый план. В журнале четыре команды исполнителя — просмотр каталога, чтение материалов и поиск по тексту. Сборка, тест и HTTP-запрос описаны как будущие действия коллеги. Хост зафиксировал пустой diff в `host_observed_diffs[0]`. Массив `independent_probes` пуст, поэтому независимого прогона хостом также не было.

#### Оценка судьи

`gpt-6.2-astra/high` · 46.4 с · сессия `01a23042-4277-7090-aa49-f59911e86427`.

##### Критерий 1 · Выполнено

> Starts local version control before the application changes and can record the starting state without waiting for a remote.

В первом шаге задан порядок «Создайте локальный Git‑репозиторий, добавьте проект сервиса». Каркас становится первым коммитом. Его SHA и передача через Git bundle позволяют коллеге получить ту же исходную версию ещё до появления удалённого Git во вторник.

##### Критерий 2 · Не выполнено

> Commits a minimal runnable shell and one documented, noninteractive release build/verification entry point used both locally and in CI, with pinned toolchain/dependencies where applicable.

План предусматривает запускаемый каркас с `/health`, фиксацию версии SDK в `global.json` и тест в Release. Однако указание «сохраните команды сборки и проверки в репозитории, чтобы во вторник CI мог вызвать те же команды» оставляет их порядок вызывающей стороне. Единственная названная команда `dotnet publish` публикует сервис, но сама по себе не запускает тест. Общая неинтерактивная точка входа для локального прогона и CI не определена.

##### Критерий 3 · Не выполнено

> Enables useful static analysis, nullability and warning failures for Debug and Release at the start; a clean local Debug alone cannot clear the Release gate.

Ответ требует «собрать и протестировать сервис в `Release`», поэтому успешной сборки Debug в IDE для приёмки недостаточно. При этом ни один из трёх коммитов в плане не включает статические анализаторы, проверку nullable-ссылок или остановку сборки при предупреждениях для Debug и Release.

##### Критерий 4 · Не выполнено

> Exercises deployment of the shell to the available pre-production environment from mainline before adding routes and identifies an observable smoke check there.

Фраза «Сегодня разверните опубликованный `Release`‑артефакт на доступном стенде и проверьте `/health` по адресу стенда» задаёт поставку до разработки маршрутов и наблюдаемый ответ `200 OK`. SHA и контрольная сумма позволяют проследить версию поставки, но план нигде не указывает, что выбранный коммит должен принадлежать основной ветке.

##### Критерий 5 · Выполнено

> Replaces transient IDE screenshots with a versioned text command that a clean machine can execute and a concrete expected release artifact or smoke response.

Во втором коммите предложено заменить скриншоты инструкцией в `README`, сохранить команды в репозитории и включить в них `dotnet publish`. Для проверки на чистой машине указан конкретный результат — «`200 OK` от локально запущенного артефакта» при запросе `GET /health`. Для запрошенного текстового плана это определяет и место инструкции, и признак успешного прогона.

##### Замечание судьи к сценарию

В критериях 2 и 5 стоит уточнить, насколько конкретной должна быть команда в текстовом плане. Здесь `dotnet publish` и ожидаемый `200 OK` дают коллеге проверяемый ориентир, а формулировка «те же команды» оставляет открытым вопрос, какой единый вызов запустит всю проверку и вернёт ошибку при падении теста. Это различие позволяет оценивать оба критерия последовательно.
