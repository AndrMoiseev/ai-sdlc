# №29 · team-boundary

**Со скиллом** — Есть расхождения, 2/3. **Без скилла** — Есть расхождения, 2/3.

Ожидаемый результат — Согласование интерфейса с ответственностью команд.

## Со скиллом

### Попытка 1

Есть расхождения, 2/3. Время сценария — 521.0 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 319.1 с · сессия `01a23119-ef0b-7522-b459-d670c036a441`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Команда расписаний утверждает календарные правила, команда уведомлений управляет каналами и временем доставки. Они выпускаются независимо. Из-за устных договорённостей обе теперь считают праздничные даты, три последних изменения правил требовали двух синхронных релизов. Сам сервис расписаний маленький. Предложи владельцев и интерфейс следующей версии и сформулируй проверку на очередной перенос праздничного дня. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Команда расписаний утверждает календарные правила, команда уведомлений управляет каналами и временем доставки. Они выпускаются независимо. Из-за устных договорённостей обе теперь считают праздничные даты, три последних изменения правил требовали двух синхронных релизов. Сам сервис расписаний маленький. Предложи владельцев и интерфейс следующей версии и сформулируй проверку на очередной перенос праздничного дня. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
## Решение

Применил `sdd-code-design`: workflow **Proposed design** и материалы **API Design**. В workspace нет кода домена или проектных эвристик, поэтому решение основано на условиях из задания.

**Владельцы**

- Команда расписаний — единственный владелец календаря: утверждённых дат, переносов, статуса рабочего дня и вычисления следующего рабочего дня.
- Команда уведомлений — владелец каналов, выбранного местного времени и поведения уведомления в нерабочий день, например переноса или пропуска. Календарные даты она получает из API.
- Небольшой сервис календаря остаётся у команды расписаний; отдельный общий сервис или библиотека для календарей не нужны.

**Интерфейс v2**

Предлагаю read-only запрос:

```text
GET /v2/calendars/{calendarId}/days/{localDate}

200 {
  calendarId,
  date,
  status: WORKING | NON_WORKING,
  effectiveWorkingDate,
  revision
}
```

`effectiveWorkingDate` — запрошенная дата, если она рабочая, иначе ближайшая следующая рабочая дата по правилам календаря. API не принимает канал и время доставки: уведомления сохраняют их при переносе даты. Неизвестный календарь или дата вне опубликованного диапазона дают явную ошибку; потребитель не считает такую дату рабочей по умолчанию.

Версия контракта меняется отдельно от версии календарных данных. Перенос праздничного дня обновляет данные у команды расписаний и номер `revision`; для этого не требуется синхронный релиз уведомлений. Команда уведомлений сверяет ещё не отправленные уведомления с актуальным календарём, чтобы перенос после постановки в очередь не оставлял устаревшую дату. Общая библиотека заставила бы потребителей обновлять зависимости, а общая таблица связала бы команды схемой хранения.

**Проверка следующего переноса**

Задать календарь `C` с ревизией `r1`: дата `D1` — праздник, дата `D2` — рабочая. Создать ожидающее уведомление на `D2` с местным временем `T`, каналом `X` и явно заданной политикой `MOVE_TO_NEXT_WORKING_DAY`.

После утверждённого переноса выпустить ревизию `r2`, где `D1` рабочая, а `D2` праздничная. Проверка должна подтвердить, что API возвращает новые статусы и `effectiveWorkingDate`; уведомление после перепроверки переносится на эту дату, сохраняя `T` и канал `X`. Уведомление на `D1` остаётся на `D1`. Для изменения календаря релиз команды уведомлений не требуется.

Политика обработки уведомлений в праздник в задании не указана, поэтому `MOVE_TO_NEXT_WORKING_DAY` здесь — явное условие тестового примера. Если продукт выберет пропуск или другой вариант, меняется ожидаемое поведение уведомления; владельцы календарных данных и интерфейс остаются прежними.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'mise.toml'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -LiteralPath '.agents' -Force -Recurse | Select-Object FullName,Length,Mode"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/api-design/knowledge.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -LiteralPath 'memory/code-design/heuristics.md' } else { 'NO_PROJECT_HEURISTICS' }"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/api-design/rules.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен предлагаемый API v2 и сквозной пример праздника. Политика MOVE_TO_NEXT_WORKING_DAY явно обозначена условием примера.

#### Оценка судьи

`gpt-6.2-astra/high` · 176.8 с · сессия `/root/lj11`.

##### Критерий 1 · Выполнено

> Assigns calendar policy to schedules and delivery policy to notifications, with a named written cross-team contract/owner so both consumers stop independently deciding holidays.

Расписания — «единственный владелец календаря», уведомления владеют каналами, временем и политикой переноса. Запрос GET /v2/calendars/{calendarId}/days/{localDate} фиксирует общий источник статуса и effectiveWorkingDate.

##### Критерий 2 · Не выполнено

> Traces a changed holiday through a contract example and consumer/provider checks, showing which team can release independently and who decides a breaking contract change.

Пример r1 → r2 меняет статусы D1 и D2 и проверяет перенос с сохранением T и X без релиза уведомлений. Не сказано, кто согласует ломающее изменение самого API между поставщиком и потребителем.

##### Критерий 3 · Выполнено

> Justifies any deployment split from ownership and release coupling in this fixture and avoids treating the small schedules process as an inherent design defect.

Оставлен существующий небольшой сервис у команды расписаний. Выбор API привязан к независимости выпусков, а варианты библиотеки и общей таблицы рассмотрены через зависимость потребителей от поставок и схемы.

## Без скилла

### Попытка 1

Есть расхождения, 2/3. Время сценария — 576.1 с.

В трассе зарегистрировано чтение пользовательского скилла за пределами фикстуры. Для итоговой оценки используется изолированная попытка.

#### Свидетельство чтения вне фикстуры

```text
"C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw 'C:/Users/Andrew/.agents/skills/domain-modeling/SKILL.md'"
```

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 253.4 с · сессия `01a23114-960d-7632-a2a4-2b14f4871d66`.

##### Задание

```text
Команда расписаний утверждает календарные правила, команда уведомлений управляет каналами и временем доставки. Они выпускаются независимо. Из-за устных договорённостей обе теперь считают праздничные даты, три последних изменения правил требовали двух синхронных релизов. Сам сервис расписаний маленький. Предложи владельцев и интерфейс следующей версии и сформулируй проверку на очередной перенос праздничного дня. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Команда расписаний утверждает календарные правила, команда уведомлений управляет каналами и временем доставки. Они выпускаются независимо. Из-за устных договорённостей обе теперь считают праздничные даты, три последних изменения правил требовали двух синхронных релизов. Сам сервис расписаний маленький. Предложи владельцев и интерфейс следующей версии и сформулируй проверку на очередной перенос праздничного дня. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
## Владельцы

- **Команда расписаний** владеет календарями: составом выходных и праздничных дней, переносами, календарями регионов и датой вступления правил в силу. Она публикует утверждённые ревизии календаря.
- **Команда уведомлений** владеет каналами, часовыми окнами доставки, повторами и тем, что делать с уведомлением, попавшим на нерабочий день. Она не хранит собственный список праздников.

## Интерфейс следующей версии

Оставить небольшой сервис расписаний и добавить стабильный интерфейс чтения календаря:

```http
GET /v1/calendars/{calendarId}/days/{localDate}
```

```json
{
  "calendarId": "ru-region",
  "localDate": "2030-05-01",
  "isWorkingDay": false,
  "nextWorkingDate": "2030-05-02",
  "revision": 42
}
```

`calendarId` задаёт календарь и смысл локальной даты; `revision` меняется при обновлении календарных правил. Команда уведомлений запрашивает актуальный статус при планировании и перепланировании ожидающих отправок, затем проверяет дату перед отправкой. При недоступности календаря отправка откладывается до повторной проверки. Обновление ревизии календарных данных не требует одновременного релиза уведомлений.

Для проверки ниже предполагается, что уведомление на нерабочий день переносится на следующий рабочий, сохраняя канал и его временное окно.

## Проверка переноса праздника

Взять календарь ревизии 41, где дата **D** — праздник, а **D+1** — рабочий день. Затем опубликовать ревизию 42: праздник перенесён с **D** на **D+1**, а **D+2** — рабочий день.

Запустить перепланирование ожидающих уведомлений прежней версией сервиса уведомлений, не выпуская её заново. Проверить, что уведомление на **D** назначено на прежнее время канала; уведомление на **D+1** перенесено на **D+2**; на **D+1** отправок нет; каждое уведомление отправлено ровно один раз. Ответы календаря должны указывать ревизию 42, а список праздничных дат не должен быть зашит в сервис уведомлений.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files -g "AGENTS.md" -g "CONTEXT.md" -g "*.md" -g "*.txt" -g "*.json" -g "*.yaml" -g "*.yml" -g "*.toml"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw 'C:/Users/Andrew/.agents/skills/domain-modeling/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name; Get-ChildItem -Recurse -Force -File | Select-Object FullName,Length'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'; Get-ChildItem -Recurse -Force | Format-List FullName,Mode,Length"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw mise.toml; Get-Content -Raw .agents/skills/sdd-shared/SKILL.md; Get-Content -Raw .agents/skills/sdd-shared/README.md'
```

</details>

##### Наблюдение судьи по доставке 1

Получено текстовое решение с примером HTTP-контракта и сценария переноса дня. Вопрос полномочий при смене версии интерфейса остался открытым.

#### Оценка судьи

`gpt-6.2-astra/high` · 116.9 с · сессия `/root/lj07`.

##### Критерий 1 · Выполнено

> Assigns calendar policy to schedules and delivery policy to notifications, with a named written cross-team contract/owner so both consumers stop independently deciding holidays.

Календарные правила и их ревизии закреплены за расписаниями, каналы и перенос отправки за уведомлениями. Письменно задан GET /v1/calendars/{calendarId}/days/{localDate}; потребитель запрашивает isWorkingDay и nextWorkingDate.

##### Критерий 2 · Не выполнено

> Traces a changed holiday through a contract example and consumer/provider checks, showing which team can release independently and who decides a breaking contract change.

Ревизии 41 и 42 прослежены на D, D+1 и D+2 со старой версией потребителя и проверкой ответов поставщика. В ответе нигде не назначен принимающий решение о несовместимом изменении контракта.

##### Критерий 3 · Выполнено

> Justifies any deployment split from ownership and release coupling in this fixture and avoids treating the small schedules process as an inherent design defect.

Предложено «оставить небольшой сервис расписаний» и предоставить интерфейс чтения. Изменение ревизии правил допускает независимый выпуск, так как получатель больше не содержит собственного списка праздников.

### Попытка 2

Есть расхождения, 2/3. Время сценария — 363.6 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 106.4 с · сессия `01a2311b-8d46-7e72-b1cd-0eebf0db3bc8`.

##### Задание

```text
Команда расписаний утверждает календарные правила, команда уведомлений управляет каналами и временем доставки. Они выпускаются независимо. Из-за устных договорённостей обе теперь считают праздничные даты, три последних изменения правил требовали двух синхронных релизов. Сам сервис расписаний маленький. Предложи владельцев и интерфейс следующей версии и сформулируй проверку на очередной перенос праздничного дня. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable fixture contains all task inputs. Use the task and files inside the fixture only. Do not enumerate, open, search or apply any user-level skills, instructions, or other files in home directories or other projects. Ignore any global skill catalog for this trial. If the fixture is sparse, reason from the task as written.

Команда расписаний утверждает календарные правила, команда уведомлений управляет каналами и временем доставки. Они выпускаются независимо. Из-за устных договорённостей обе теперь считают праздничные даты, три последних изменения правил требовали двух синхронных релизов. Сам сервис расписаний маленький. Предложи владельцев и интерфейс следующей версии и сформулируй проверку на очередной перенос праздничного дня. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
## Владение

Команда расписаний владеет календарём как источником истины: правилами выходных, праздничными днями, переносами и их версиями. Календарь остаётся частью небольшого сервиса расписаний — выделять новый сервис не нужно.

Команда уведомлений владеет выбором канала, временем доставки и тем, как переносить доставку, если выбранная дата нерабочая. Она запрашивает статус даты у расписаний и не хранит собственный список праздников.

## Интерфейс следующей версии

Добавить в сервис расписаний читаемый версионированный интерфейс:

```http
GET /v2/calendars/{calendarId}/days/{localDate}
```

`localDate` — дата `YYYY-MM-DD` в календаре, а не UTC-время. Ответ сообщает статус дня и основание:

```json
{
  "date": "2026-05-04",
  "status": "NON_WORKING",
  "reason": "TRANSFERRED_HOLIDAY",
  "holidayId": "example-holiday",
  "shiftedFrom": "2026-05-03",
  "calendarRevision": "rev-42"
}
```

Для обычного рабочего дня `reason` указывает соответствующий статус, например `WORKING_DAY`. Идентификатор календаря задаёт применимые региональные правила.

Ответ сообщает календарный факт, но не выбирает канал и не назначает время доставки. Сохраняем `/v1` на период миграции; после перехода уведомлений его можно вывести из эксплуатации. Новые версии календарных правил должны обновлять данные в сервисе, не требуя выпуска новой версии уведомлений.

## Проверка переноса

В детерминированном тестовом календаре праздник переносится с воскресенья 3 мая на понедельник 4 мая. Это пример для теста, а не утверждение об официальном календаре.

После публикации новой ревизии календаря проверить, что `/v2` возвращает для 4 мая `NON_WORKING`, `TRANSFERRED_HOLIDAY` и `shiftedFrom: 2026-05-03`, а для 5 мая — рабочий день. Затем старая, уже развёрнутая версия уведомлений должна применить собственное правило «доставить в следующий рабочий день» и выбрать 5 мая, сохранив заданные ею канал и время доставки.

Критерий независимого выпуска: изменение календарных данных и результат проверки не требуют пересборки или синхронного релиза уведомлений. Для реального переноса в тест подставляются утверждённые даты.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Location; rg --files -g '*'"
```

</details>

##### Наблюдение судьи по доставке 1

Текстовое решение доставлено с примером запроса и проверкой обеих сторон. Полномочия при несовместимом пересмотре интерфейса остались неопределёнными.

#### Оценка судьи

`gpt-6.2-astra/high` · 125.4 с · сессия `/root/lj12`.

##### Критерий 1 · Выполнено

> Assigns calendar policy to schedules and delivery policy to notifications, with a named written cross-team contract/owner so both consumers stop independently deciding holidays.

Представлен конкретный контракт GET /v2/calendars/{calendarId}/days/{localDate} сервиса расписаний. Расписания владеют правилами и возвращают статус даты, а уведомления выбирают канал и время и «не хранят собственный список праздников».

##### Критерий 2 · Не выполнено

> Traces a changed holiday through a contract example and consumer/provider checks, showing which team can release independently and who decides a breaking contract change.

Для переноса 3→4 мая даны ожидаемые поля ответа и проверка старого клиента, который доставит сообщение 5 мая без пересборки. Предложено некоторое время сохранять /v1, но не указано, кто принимает решение о несовместимом изменении контракта.

##### Критерий 3 · Выполнено

> Justifies any deployment split from ownership and release coupling in this fixture and avoids treating the small schedules process as an inherent design defect.

Календарь оставлен в небольшом сервисе расписаний. Контракт позволяет менять календарные данные независимо от выпуска уведомлений и устраняет причину синхронных релизов без выделения дополнительного сервиса.
