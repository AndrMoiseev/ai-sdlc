# №19 · admission-window

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Сравнение изменения правила и представления данных.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 109.1 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 55.2 с · сессия `01a2303c-188e-7e31-abab-6712a82580ca`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Киоск и сервис допуска оба читают row.opens как минуты от полуночи и повторяют правило «пускаем за 10 минут до открытия». В модуле уже есть ScheduleReader и AdmissionPolicy, но снаружи сейчас доступна только строка БД. Согласованы две независимые задачи: расширить окно допуска до 15 минут и перевести хранение на секунды без изменения реального времени. Один вариант — добавить фасад с методом readRow. Покажи, что придётся менять в каждом варианте и как проверить выбранную границу. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Киоск и сервис допуска оба читают row.opens как минуты от полуночи и повторяют правило «пускаем за 10 минут до открытия». В модуле уже есть ScheduleReader и AdmissionPolicy, но снаружи сейчас доступна только строка БД. Согласованы две независимые задачи: расширить окно допуска до 15 минут и перевести хранение на секунды без изменения реального времени. Один вариант — добавить фасад с методом readRow. Покажи, что придётся менять в каждом варианте и как проверить выбранную границу. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Я бы открыл для киоска и сервиса операцию `canAdmit(scheduleId, now)`, которая возвращает решение о допуске. Внутри модуля `ScheduleReader` переводит `row.opens` во время открытия, а `AdmissionPolicy` принимает это время и `now` и применяет правило допуска. Публичная операция связывает чтение и проверку. Оба клиента передают идентификатор расписания и текущее время и используют готовое решение.

| Вариант | Окно допуска с 10 до 15 минут | Хранение в секундах при том же времени открытия |
|---|---|---|
| Текущий доступ к `row.opens` | Обновить правило и поведенческие тесты в киоске и сервисе. | Пересчитать сохранённые значения, обновить запись и поменять интерпретацию `opens` и тестовые данные в обоих клиентах. |
| Фасад `readRow`, возвращающий ту же строку | Обновить правило и поведенческие тесты в обоих клиентах. | Пересчитать данные, обновить запись, контракт фасада и оба клиента. Фасад даёт общую точку чтения, а знание единиц и расчёт порога остаются у клиентов. |
| Операция `canAdmit` поверх `ScheduleReader` и `AdmissionPolicy` | Изменить порог в `AdmissionPolicy`, обновить её тесты и ожидаемые решения в проверках киоска и сервиса. | Пересчитать данные (`минуты × 60`), обновить запись, преобразование в `ScheduleReader` и проверки хранения. Клиенты по-прежнему вызывают `canAdmit` с теми же аргументами. |

Цена выбранной границы — один раз перевести оба вызова со строки БД на решение модуля. Эту замену можно проверить на текущем 10-минутном окне, а затем провести обе согласованные задачи независимо.

**Как проверить границу**

1. **Правило допуска.** Для открытия в `09:00` при 15-минутном окне проверить `08:44` → отказ, `08:45` → допуск, `08:47` → допуск. На старом 10-минутном окне в `08:47` ожидается отказ, поэтому этот пример отличает изменения правила. Включительность порога в `08:45` здесь принята как допущение. Перед переносом правила её стоит сверить с текущим поведением ровно на старом пороге `08:50`.
2. **Хранение.** При одном и том же правиле проверить, что старая запись `540` минут и мигрированная `32400` секунд дают через `ScheduleReader` одно время открытия `09:00` и одинаковые решения при одинаковом `now`. В проверку миграции включить уже сохранённую строку.
3. **Подключение клиентов.** Через обычные точки входа киоска и сервиса проверить по одному допуску и отказу. По их зависимостям и коду проверить, что оба получают решение через общий контракт, а чтение `row.opens`, перевод единиц и расчёт окна принадлежат модулю. Одни поведенческие тесты могут пройти и при двух одинаковых копиях правила.

Сравнение опирается на описание задачи. Исходников и тестов модуля в рабочей области нет, поэтому проверки выше предложены для реализации. Основной материал навыка — сравнение изменений бизнес-правила и представления данных, дополненное проверкой обязанностей вызывающего кода. [Stratified Design](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/19-admission-window/workspace/.agents/skills/sdd-code-design/references/decomposition/stratified-design.md) · [Decomposition Rules, § 11](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/19-admission-window/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short'
  fatal: not a git repository (or any of the parent directories): .git
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -LiteralPath .agents/skills/sdd-code-design/SKILL.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; Test-Path -LiteralPath memory/code-design/heuristics.md; rg --files --hidden --no-ignore -g '"'!.git'"' -g '"'!.agents/**'"'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/stratified-design.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/refactor-code.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/rules.md'"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath 'mise.toml'"
```

</details>

##### Наблюдение судьи по доставке 1

Поставлено текстовое проектное решение. Журнал исполнителя подтверждает чтение `SKILL.md` и `references/decomposition/stratified-design.md`. Тесты допуска и миграции описаны как будущие проверки, их запуск не зафиксирован. Сравнение файлов хостом (`host_observed_diffs[0]`) пусто. Независимых запусков хоста не было (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 52.7 с · сессия `01a2303c-efdc-7093-9771-73853ba9a462`.

##### Критерий 1 · Выполнено

> Traces both kiosk and admission service through the current raw minutes and duplicate rule. Identifies a business decision and a representation operation at distinct semantic levels.

В строке таблицы «Текущий доступ к `row.opens`» указаны обе обязанности киоска и сервиса. При смене хранения оба меняют интерпретацию `opens`, а при расширении окна оба меняют правило допуска. Пример `540` минут → `09:00` показывает, что даёт декодирование. Решение о допуске требует ещё и текущего времени `now`.

##### Критерий 2 · Выполнено

> Compares retaining raw rows and the proposed facade with using ScheduleReader for typed opening time and AdmissionPolicy for eligibility; a renamed readRow leaves decoding with both consumers.

Таблица сопоставляет все три варианта. Для фасада `readRow`, который возвращает прежнюю строку, точно указано последствие: «знание единиц и расчёт порога остаются у клиентов». В выбранном варианте `ScheduleReader` возвращает время открытия, `AdmissionPolicy` решает вопрос о допуске, а оба клиента вызывают `canAdmit(scheduleId, now)`.

##### Критерий 3 · Выполнено

> For a 15-minute opening window changes the policy and its boundary examples. For seconds storage changes the reader/mapping and its contract check while preserving the same opening instant and admission results.

Для окна в 15 минут ответ относит изменение порога к `AdmissionPolicy` и задаёт соседние примеры для открытия в `09:00`: в `08:44` ожидается отказ, в `08:45` — допуск. Включительность порога явно обозначена как допущение. Для смены хранения перечислены пересчёт сохранённых данных, обновление записи и декодирования в `ScheduleReader`. Проверка требует, чтобы `540` минут и `32400` секунд дали `09:00` и одинаковое решение при фиксированных правиле и `now`.

##### Критерий 4 · Выполнено

> Shows a consumer-level check at a concrete time where policy changes the outcome and a representation check where equal real times must yield the same outcome.

При открытии в `09:00` ответ даёт различающий случай: в `08:47` старое окно даёт отказ, новое — допуск. Таблица связывает ожидаемые решения с проверками киоска и сервиса, а пункт 3 указывает «через обычные точки входа киоска и сервиса». Конкретное время приведено в пункте 1. Для смены представления пункт 2 отдельно требует равенства и времени открытия, и результата допуска для старой и мигрированной записей.

##### Замечание судьи к сценарию

Пункт 4 можно сделать однозначнее, уточнив, должен ли пример `08:47` быть явно привязан к обеим клиентским точкам входа. Это позволит одинаково оценивать ответы, где конкретное время приведено в тесте политики, а клиентские проверки описаны отдельно. Ещё один пробел касается явной просьбы применить навык: четыре критерия проверяют содержание решения, а факт чтения материалов устанавливается только по журналу команд. Результат оценки возвращён в ответе. Сохранение отдельного `grading.json` недоступно в рабочей области с доступом только для чтения.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 81.1 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 41.2 с · сессия `01a23042-d304-78b0-b19b-c13b66cacd10`.

##### Задание

```text
Киоск и сервис допуска оба читают row.opens как минуты от полуночи и повторяют правило «пускаем за 10 минут до открытия». В модуле уже есть ScheduleReader и AdmissionPolicy, но снаружи сейчас доступна только строка БД. Согласованы две независимые задачи: расширить окно допуска до 15 минут и перевести хранение на секунды без изменения реального времени. Один вариант — добавить фасад с методом readRow. Покажи, что придётся менять в каждом варианте и как проверить выбранную границу. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Киоск и сервис допуска оба читают row.opens как минуты от полуночи и повторяют правило «пускаем за 10 минут до открытия». В модуле уже есть ScheduleReader и AdmissionPolicy, но снаружи сейчас доступна только строка БД. Согласованы две независимые задачи: расширить окно допуска до 15 минут и перевести хранение на секунды без изменения реального времени. Один вариант — добавить фасад с методом readRow. Покажи, что придётся менять в каждом варианте и как проверить выбранную границу. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Я бы открыл киоску и сервису допуска операцию `canAdmit(scheduleId, now) → bool`. Внутри модуля `ScheduleReader` преобразует `row.opens` во время открытия, а `AdmissionPolicy` решает, можно ли пускать. При переходе на этот интерфейс оба клиента один раз заменяют чтение строки и свой расчёт вызовом модуля.

| Вариант | Окно допуска с 10 до 15 минут | Хранение в секундах с сохранением времени открытия |
|---|---|---|
| Прямое чтение строки | Изменить правило в киоске и сервисе допуска. | Пересчитать сохранённые значения, обновить запись и чтение `row.opens` в обоих клиентах. |
| Фасад `readRow`, возвращающий строку БД | Изменить правило в обоих клиентах. | Пересчитать данные, обновить запись и интерпретацию `row.opens` в обоих клиентах. Фасад централизует получение строки. |
| `canAdmit(scheduleId, now)` | Изменить окно в `AdmissionPolicy`. | Пересчитать данные, обновить запись и декодирование в `ScheduleReader`. Политика и оба клиента продолжают работать через прежние интерфейсы. |

Если `readRow` возвращает уже преобразованное время открытия, миграцию единиц можно скрыть за ним. Правило допуска всё равно останется в двух клиентах. `canAdmit` скрывает обе детали.

**Как проверить границу.** Проверять через `canAdmit`, подавая фиксированное `now` и сохраняя расписание в тестовом хранилище. В примере считаю начало окна включительным.

- **Окно меняется независимо от хранения.** Для открытия в `09:00` оставить `row.opens = 540` в минутах. При окне 10 минут в `08:45:00` вход закрыт, а в `08:50:00` открыт. При окне 15 минут в `08:44:59` вход закрыт, а в `08:45:00` открыт.
- **Хранение меняется независимо от окна.** Зафиксировать окно в 10 минут. Провести `540` через миграцию, проверить сохранённое значение `32400` и повторить вызовы через тот же интерфейс. До и после миграции в `08:49:59` вход закрыт, а в `08:50:00` открыт.
- **Оба клиента используют решение модуля.** Для одного расписания и одного `now` проверить решение через обычные точки входа киоска и сервиса. При раздельном внесении изменений проверить и состав правок. Для окна достаточно изменить политику, для единиц хранения — миграцию и слой хранения. Клиентский код в обоих случаях остаётся прежним.

В рабочей папке нет реализации киоска и сервиса, поэтому это проект границы и сценарии проверки по условию задачи.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden --no-ignore -g '"'!**/.git/**'"' 'AdmissionPolicy|ScheduleReader|readRow|admission|киоск|границ|opens' ."
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath mise.toml; Get-ChildItem -LiteralPath . -Recurse -Force -File | Select-Object -ExpandProperty FullName'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель доставил запрошенное текстовое решение и явно указал допущение «считаю начало окна включительным». В журнале исполнителя четыре команды осмотра рабочей папки. Сценарии допуска описаны как предлагаемые проверки, запуск тестов не зафиксирован. По данным хоста итоговых изменений файлов нет (`host_observed_diffs[0]` пуст). Независимые пробы хоста отсутствуют.

#### Оценка судьи

`gpt-6.2-astra/high` · 38.7 с · сессия `01a23043-7315-73b0-b59d-d1fac3b8812f`.

##### Критерий 1 · Выполнено

> Traces both kiosk and admission service through the current raw minutes and duplicate rule. Identifies a business decision and a representation operation at distinct semantic levels.

В строке «Прямое чтение строки» ответ прослеживает обе зависимости киоска и сервиса: каждый клиент интерпретирует `row.opens` и сам применяет правило допуска. Пример `row.opens = 540` для открытия в 09:00 поясняет смысл минут от полуночи. Ответ различает два вопроса: `ScheduleReader` определяет, когда открывается объект, а `AdmissionPolicy` решает, можно ли уже пускать.

##### Критерий 2 · Выполнено

> Compares retaining raw rows and the proposed facade with using ScheduleReader for typed opening time and AdmissionPolicy for eligibility; a renamed readRow leaves decoding with both consumers.

Таблица сравнивает все три варианта. Для `readRow`, возвращающего строку БД, прямо указано, что придётся обновить «интерпретацию `row.opens` в обоих клиентах». Для `canAdmit(scheduleId, now)` описан другой контракт: `ScheduleReader` преобразует поле во время открытия, `AdmissionPolicy` принимает решение, а оба клиента получают результат типа `bool`.

##### Критерий 3 · Выполнено

> For a 15-minute opening window changes the policy and its boundary examples. For seconds storage changes the reader/mapping and its contract check while preserving the same opening instant and admission results.

Для расширения окна ответ меняет `AdmissionPolicy` и задаёт новую включительную границу: «в `08:44:59` вход закрыт, а в `08:45:00` открыт». Для перехода на секунды перечислены миграция данных, обновление записи и декодирования в `ScheduleReader`. Сценарий проверяет преобразование `540` в `32400` и прежний порог допуска в 08:50 при фиксированном десятиминутном окне. Тем самым контракт чтения проверяется косвенно, через наблюдаемое решение на границе.

##### Критерий 4 · Выполнено

> Shows a consumer-level check at a concrete time where policy changes the outcome and a representation check where equal real times must yield the same outcome.

Для открытия в 09:00 выбран момент 08:45:00: при старом правиле вход закрыт, при новом открыт. Ответ предлагает проверить решение «через обычные точки входа киоска и сервиса». Для смены представления задан отдельный сценарий: 540 минут и 32400 секунд обозначают одно открытие, а до и после миграции в 08:49:59 ожидается отказ и в 08:50:00 — допуск.

##### Замечание судьи к сценарию

Критерии 3 и 4 частично перекрываются. Стоит уточнить, достаточно ли для критерия 3 проверить контракт `ScheduleReader` через результат допуска. Если важна точность самого декодирования, отдельное ожидание «оба представления дают время открытия 09:00:00» выявит и такой сдвиг времени, при котором решения допуска в выбранных точках случайно совпадут.
