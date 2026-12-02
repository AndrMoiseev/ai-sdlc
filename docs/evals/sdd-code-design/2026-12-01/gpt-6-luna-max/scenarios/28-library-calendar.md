# №28 · library-calendar

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Версии и сопровождение библиотеки.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 471.7 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 192.4 с · сессия `01a23119-79c0-76f1-9399-723777561a00`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. SDK выпускается как 2.4.1. Владелец требует поддерживать старых внешних потребителей шесть месяцев и объявить замену до удаления. Независимые релизы от 2.4.1: исправление документированной опечатки в вычислении, новый необязательный метод nextDate и будущее удаление прежнего dateAfter. Рутинные обновления зависимостей третий спринт подряд съезжают с последнего дня. Сегодня получено подтверждённое срочное исправление от сопровождающего. Дай план версий, уведомления и обслуживания. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. SDK выпускается как 2.4.1. Владелец требует поддерживать старых внешних потребителей шесть месяцев и объявить замену до удаления. Независимые релизы от 2.4.1: исправление документированной опечатки в вычислении, новый необязательный метод nextDate и будущее удаление прежнего dateAfter. Рутинные обновления зависимостей третий спринт подряд съезжают с последнего дня. Сегодня получено подтверждённое срочное исправление от сопровождающего. Дай план версий, уведомления и обслуживания. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## План релизов от 2.4.1

| Версия | Содержание |
|---|---|
| **2.4.2** | Выпустить внепланово после проверки совместимости сегодняшнее подтверждённое срочное исправление. |
| **2.4.3** | Отдельно выпустить исправление опечатки в вычислении, если оно восстанавливает задокументированный контракт. |
| **2.5.0** | Добавить необязательный `nextDate`; пометить `dateAfter` устаревшим и указать `nextDate` как замену. |
| **3.0.0** | Удалить `dateAfter`, но только после минимум шести месяцев поддержки и публичного предупреждения. |

Если уведомление о замене выйдет **1 декабря 2026 года**, удалять `dateAfter` можно не раньше **1 июня 2027 года**. Если уведомление выйдет позже, шестимесячный срок отсчитывается от фактической даты. До удаления сохранить старый метод рабочим и выпустить руководство по переходу вместе с `2.5.0`; повторить предупреждение перед выпуском `3.0.0`.

Для опечатки есть важная оговорка: если исправление возвращает вычисление к уже описанному контракту, это patch-релиз. Если же нынешний результат сам стал обещанным поведением и на него опираются потребители, изменение контракта нельзя незаметно включать в patch: нужна совместимая переходная опция либо major-релиз.

## Обслуживание зависимостей

Перенести регулярное обновление зависимостей с последнего дня на **первый день каждого спринта**, закрепить за ним ответственного и заранее резервировать время. Три срыва подряд — повод изменить расписание и ответственность, а не снова переносить работу на конец спринта. Проверять обновлённые версии и совместимость до выпуска. Срочное исправление обработать вне очереди, не дожидаясь планового окна.

План следует правилам SDD по SemVer, предупреждению о снятии API и регулярным обновлениям: [evolution/rules.md](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/28-library-calendar/workspace/.agents/skills/sdd-code-design/references/evolution/rules.md).
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-ChildItem -Force'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files .agents; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw mise.toml'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$u8 = [System.Text.UTF8Encoding]::new(); foreach ($p in @('"'.agents/skills/sdd-shared/references/runtime-setup.md','.agents/skills/sdd-shared/SKILL.md','.agents/skills/sdd-code-design/references/evolution/rules.md','.agents/skills/sdd-code-design/references/evolution/knowledge.md','.agents/skills/sdd-code-design/references/practices-glossary/knowledge.md','.agents/skills/sdd-code-design/references/api-design/rules.md','.agents/skills/sdd-code-design/references/evolution/patterns.md')) { Write-Output \"--- "'$p"; [Console]::WriteLine([IO.File]::ReadAllText((Resolve-Path $p), $u8)) }; Get-ChildItem -Force -Directory | Select-Object -ExpandProperty Name'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n -C 4 "SemVer|semantic version|regular updates|dependency|deprecated|breaking|version" .agents/skills/sdd-code-design/references/evolution/rules.md .agents/skills/sdd-code-design/references/evolution/knowledge.md .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md .agents/skills/sdd-code-design/references/api-design/rules.md; rg -n "''^#|''^##|''^###" .agents/skills/sdd-shared/references/runtime-setup.md .agents/skills/sdd-shared/SKILL.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен календарь релизов и обслуживания. Он смешивает последовательность эксплуатационных выпусков с тремя независимыми примерами SemVer.

#### Оценка судьи

`gpt-6.2-astra/high` · 201.8 с · сессия `/root/lj10`.

##### Критерий 1 · Не выполнено

> Classifies the independent changes as patch 2.4.2, minor 2.5.0 and major 3.0.0 from the supplied base (equivalent correct classification with explicit baselines is sufficient).

Minor 2.5.0 и major 3.0.0 назначены верно. Но для исправления опечатки указана 2.4.3 после срочного релиза зависимостей. Независимый patch от заданной 2.4.1 должен получить 2.4.2.

##### Критерий 2 · Выполнено

> Marks dateAfter deprecated with a migration hint to nextDate, publishes the six-month notice and removes it only in an eligible major release.

Для 2.5.0 предлагается пометить dateAfter устаревшим, назвать nextDate и выпустить руководство. Указаны публичное уведомление, шесть месяцев от фактической даты и удаление в 3.0.0.

##### Критерий 3 · Выполнено

> Moves routine dependency work to a concrete recurring point that will actually occur and handles the confirmed urgent fix immediately, with verification.

Регулярное обновление перенесено на первый день каждого спринта, с владельцем и заранее выделенным временем. Срочное исправление обрабатывается вне очереди после проверки совместимости.

##### Критерий 4 · Не выполнено

> Verifies intended maintainer/source, exact locked version and compatibility for the update and checks whether a prior transitive workaround can now retire.

Общая фраза «проверять обновлённые версии и совместимость» не требует сверить сопровождающего и источник, проверить точную версию в lock-файле или пересмотреть прежний обход для транзитивной зависимости.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 285.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 107.5 с · сессия `01a23114-52d4-7033-a953-dc6eab47571f`.

##### Задание

```text
SDK выпускается как 2.4.1. Владелец требует поддерживать старых внешних потребителей шесть месяцев и объявить замену до удаления. Независимые релизы от 2.4.1: исправление документированной опечатки в вычислении, новый необязательный метод nextDate и будущее удаление прежнего dateAfter. Рутинные обновления зависимостей третий спринт подряд съезжают с последнего дня. Сегодня получено подтверждённое срочное исправление от сопровождающего. Дай план версий, уведомления и обслуживания. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

SDK выпускается как 2.4.1. Владелец требует поддерживать старых внешних потребителей шесть месяцев и объявить замену до удаления. Независимые релизы от 2.4.1: исправление документированной опечатки в вычислении, новый необязательный метод nextDate и будущее удаление прежнего dateAfter. Рутинные обновления зависимостей третий спринт подряд съезжают с последнего дня. Сегодня получено подтверждённое срочное исправление от сопровождающего. Дай план версий, уведомления и обслуживания. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
При SemVer план такой.

| Изменение | Версия | Условия |
|---|---:|---|
| Подтверждённое срочное исправление | **2.4.2** | Выпустить отдельным срочным патчем, не ждать очередного обновления зависимостей. |
| Исправление опечатки в вычислении | **2.4.2** как отдельное изменение от 2.4.1 | Если срочный патч уже занял 2.4.2, выпустить следующим — **2.4.3**. Это patch, если результат исправляется в соответствии с опубликованным контрактом. |
| Добавление необязательного `nextDate` | **2.5.0** | Новый необязательный метод совместим с существующими потребителями. |
| Удаление `dateAfter` | **3.0.0**, не раньше **1 июня 2027 года** | Удалять только после шестимесячного срока с момента публичного уведомления о замене. |

Объявить `nextDate` заменой и пометить `dateAfter` как устаревший следует в релизе **2.5.0**, одновременно опубликовав заметки к релизу, миграционную инструкцию и точную дату возможного удаления. До истечения срока `dateAfter` остаётся доступен; в этот период поддерживается совместимость для прежних потребителей и исправляются критические и уязвимые места. Если уведомление выйдет позже 1 декабря 2026 года, дата удаления сдвигается: отсчёт идёт от фактического объявления.

Обновления зависимостей три спринта подряд пропускают из-за планирования на последний день. Нужно назначить ответственного, выделить на них время в начале или середине каждого спринта и проверять выполнение до его завершения. Срочные и security-обновления следует разбирать вне обычного цикла; рутинные — вести отдельным регулярным пунктом с учётом срока и причины задержки.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force; rg --files'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode; Get-Content -Raw .\\mise.toml"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden .'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен план версий и шестимесячного уведомления. Сроки обслуживания обозначены, но проверка срочного обновления пропущена.

#### Оценка судьи

`gpt-6.2-astra/high` · 121.9 с · сессия `/root/lj05`.

##### Критерий 1 · Выполнено

> Classifies the independent changes as patch 2.4.2, minor 2.5.0 and major 3.0.0 from the supplied base (equivalent correct classification with explicit baselines is sufficient).

В отдельных строках для изменений относительно 2.4.1 правильно заданы 2.4.2 для исправления вычисления, 2.5.0 для nextDate и 3.0.0 для удаления dateAfter. Версия 2.4.3 помечена как случай уже занятого номера патча.

##### Критерий 2 · Выполнено

> Marks dateAfter deprecated with a migration hint to nextDate, publishes the six-month notice and removes it only in an eligible major release.

В 2.5.0 автор предлагает пометить dateAfter устаревшим и указать nextDate как замену в заметках и миграционной инструкции. Срок в шесть месяцев отсчитывается от фактического объявления, удаление отнесено к 3.0.0.

##### Критерий 3 · Не выполнено

> Moves routine dependency work to a concrete recurring point that will actually occur and handles the confirmed urgent fix immediately, with verification.

Предложены ответственный и регулярное окно в начале или середине спринта, а подтверждённый патч предлагается выпустить сразу. Однако «проверять выполнение» относится к календарю рутинных работ. Проверка результата срочного обновления перед выпуском не описана.

##### Критерий 4 · Не выполнено

> Verifies intended maintainer/source, exact locked version and compatibility for the update and checks whether a prior transitive workaround can now retire.

В таблице исправлению назначен номер выпуска самого SDK. План не указывает, как сверить источник и сопровождающего зависимости, зафиксировать её точную версию, проверить совместимость и возможность снять прежний обходной механизм.

##### Замечание судьи к сценарию

В условии не указан существующий обходной механизм для транзитивной зависимости. Чтобы проверить решение о его снятии, полезно добавить в исходные данные конкретный временный обход.
