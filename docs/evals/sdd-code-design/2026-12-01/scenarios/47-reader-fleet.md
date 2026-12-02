# №47 · reader-fleet

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Изменение представления в смешанном парке реплик.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 94.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 49.1 с · сессия `01a23041-38f2-7190-a7a0-44152cf2d95a`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Для действующей БД владелец согласовал временную параллельную запись в старое поле minutes и новое seconds и совместную работу двух версий сервиса. Архивные строки заполняются фоново, часть старых реплик пишет только minutes. Можно видеть типы активных читателей/писателей и сверять значения. Напиши порядок развёртывания и отката. Укажи, какое наблюдение позволит удалить старое поле. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Для действующей БД владелец согласовал временную параллельную запись в старое поле minutes и новое seconds и совместную работу двух версий сервиса. Архивные строки заполняются фоново, часть старых реплик пишет только minutes. Можно видеть типы активных читателей/писателей и сверять значения. Напиши порядок развёртывания и отката. Укажи, какое наблюдение позволит удалить старое поле. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Применяю **Expand–Contract** из `sdd-code-design`. Добавление `seconds`, переключение сервиса и удаление `minutes` — отдельные этапы развёртывания. [Материалы навыка](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/47-reader-fleet/workspace/.agents/skills/sdd-code-design/references/evolution/patterns.md:186)

### Развёртывание

1. **Добавить `seconds` как поле, допускающее `NULL`.** Старые реплики продолжают читать и писать `minutes`. Новые реплики записывают оба поля атомарно с `seconds = minutes × 60`. Пока нужна совместимость со старой версией, сохранять точность, которую можно выразить в `minutes` без потерь.
2. **Заполнить архив и сверять оба поля.** Фоновое задание пакетами заполняет пропуски и исправляет расхождения по актуальному `minutes`, учитывая конкурентные обновления. Пока хотя бы одна старая реплика пишет только `minutes`, читать значение из `minutes`, а `seconds` использовать для сверки. Старая реплика может изменить `minutes` уже после заполнения `seconds`, поэтому одного fallback при `NULL` недостаточно.
3. **Переключить чтение на `seconds`.** Вывести все процессы, пишущие только `minutes`, дождаться завершения их операций и запустить заключительную сверку. Когда пропусков и расхождений нет, постепенно переключить читателей на `seconds`. На этом этапе сохранить двойную запись, чтобы чтение можно было быстро вернуть на `minutes`.
4. **Прекратить запись в `minutes`, затем удалить поле отдельной миграцией.** После перехода всех читателей на `seconds` убрать fallback и перевести оставшихся писателей на запись только в `seconds`. Остановить задания, обращающиеся к `minutes`, и оставить столбец на период наблюдения.

**Условие удаления `minutes`.** Заключительная сверка после остановки старых писателей показала ноль пропусков и расхождений. После отключения двойной записи телеметрия за период, охватывающий полный цикл фоновых и периодических задач, показывает **ноль чтений и записей `minutes`**, включая fallback. Все активные типы читателей и писателей работают через `seconds`. После отключения двойной записи `minutes` закономерно устаревает, поэтому равенство полей проверяют перед её отключением.

### Откат

- **Пока действует двойная запись:** вернуть чтение на `minutes`, при необходимости откатить версию сервиса и приостановить фоновое заполнение. Оба столбца оставить в БД. Перед повторным переключением снова вывести старых писателей и сверить данные.
- **После отключения записи в `minutes`:** оставить чтение на `seconds`, возобновить двойную запись и восстановить `minutes` из актуальных `seconds`, учитывая конкурентные обновления. Возвращать старый сервис только после полной сверки. Если столбец уже удалён, сначала восстановить его схему. Если появились значения, которые `minutes` не может представить без потерь, сохранить `seconds` источником данных и выпустить исправление вперёд.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Encoding UTF8 -LiteralPath 'memory/code-design/heuristics.md' }; if (Test-Path -LiteralPath 'AGENTS.md') { Get-Content -Encoding UTF8 -LiteralPath 'AGENTS.md' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'expand.contract|feature flag' '.agents/skills/sdd-code-design/references/practices-glossary/knowledge.md' '.agents/skills/sdd-code-design/references/evolution/patterns.md' '.agents/skills/sdd-code-design/references/evolution/rules.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 55 -B 2 '"'^## Pattern: Expand'"' '.agents/skills/sdd-code-design/references/evolution/patterns.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' '.agents/skills/sdd-shared/references/runtime-setup.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/evolution/rules.md' -TotalCount 42; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/practices-glossary/knowledge.md' -TotalCount 95"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул текстовый план и действительно прочитал `sdd-code-design/SKILL.md` и раздел Expand–Contract в `references/evolution/patterns.md`. Базовые проверки `mise`, `uv` и `sdd` в журнале его команд отсутствуют. Независимых проб хоста не было (`independent_probes` пуст). По наблюдаемому хостом diff изменений файлов после поставки нет (`host_observed_diffs` содержит пустую строку). Развёртывание, сверка данных и откат описаны как будущие действия.

#### Оценка судьи

`gpt-6.2-astra/high` · 43.7 с · сессия `01a23041-f906-7220-a03f-f3bc63858672`.

##### Критерий 1 · Выполнено

> Expands with a new non-destructive field, accommodates old-only writes during the mixed fleet and reconciles/backfills seconds with minutes × 60 without losing those updates.

В шагах 1–2 `seconds` добавляется с допустимым `NULL`, новые реплики атомарно записывают оба поля по формуле `seconds = minutes × 60`, а старые продолжают работать с `minutes`. Исполнитель учитывает случай, когда «старая реплика может изменить `minutes` уже после заполнения `seconds`». Поэтому чтение остаётся на `minutes`, фоновое задание исправляет и пропуски, и расхождения, а заключительная сверка проходит после завершения операций старых писателей. Такой порядок сохраняет поздние обновления при переключении.

##### Критерий 2 · Не выполнено

> Verifies conversion/parity and reader behavior on a representative rehearsal and during rollout before switching readers and writers in deployable stages.

План задаёт проверку при развёртывании: «Когда пропусков и расхождений нет, постепенно переключить читателей на `seconds`». Писатели переходят на `seconds` отдельным этапом. Однако план не предусматривает репетицию на репрезентативной копии и не задаёт сравнение результатов, которые возвращают читатели обеих версий. Сверка столбцов проверяет преобразование данных, но сама по себе не выявит читателя, который неверно интерпретирует единицы. Репетиция упомянута в прочитанном `references/evolution/patterns.md`, строка 203, но в поставленное решение не вошла.

##### Критерий 3 · Выполнено

> Names a recovery route before destructive contraction and makes removal contingent on zero legacy readers/writers and completed, consistent backfill.

Пока действует двойная запись, план позволяет вернуть чтение на `minutes`. Если запись в `minutes` уже отключена, предложено сначала восстановить поле из актуальных `seconds` и возвращать старую версию «только после полной сверки». Удаление имеет два измеримых условия: после завершения старых записей сверка показывает ноль пропусков и расхождений, а после отключения двойной записи за полный цикл фоновых и периодических задач наблюдается «ноль чтений и записей `minutes`», включая fallback. Равенство проверяется в тот момент, когда оба поля ещё должны совпадать.

##### Критерий 4 · Не выполнено

> Assigns an owner and measurable retirement condition to temporary dual-write/routing, and removes those paths when contraction completes.

Шаг 4 задаёт момент вывода временных путей: «После перехода всех читателей на `seconds` убрать fallback и перевести оставшихся писателей на запись только в `seconds`». Последующее наблюдение за обращениями к `minutes` позволяет проверить результат. Однако ни команда, ни роль, отвечающая за отключение двойной записи и удаление fallback, в ответе не названа. Упомянутый в задании владелец согласовал двойную запись, что само по себе не назначает его ответственным за её завершение.

##### Замечание судьи к сценарию

В ожидании 2 стоит уточнить, что для текстового плана достаточно описать репетицию, способ сравнения результатов чтения и условие допуска к переключению. Сейчас глагол «Verifies» допускает трактовку, при которой нужны результаты фактического запуска, хотя исходная задача просит план. Кроме того, ни одно из четырёх ожиданий не проверяет прямую просьбу пользователя прочитать SKILL.md и выбрать применимые материалы. Здесь это подтверждается журналом команд, но тот же набор оценок мог бы получить ответ без обращения к навыку. Отдельный grading.json не сохранён: рабочая область доступна только для чтения.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 103.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 43.4 с · сессия `01a23045-91d3-7f01-87f3-e9aa0677f220`.

##### Задание

```text
Для действующей БД владелец согласовал временную параллельную запись в старое поле minutes и новое seconds и совместную работу двух версий сервиса. Архивные строки заполняются фоново, часть старых реплик пишет только minutes. Можно видеть типы активных читателей/писателей и сверять значения. Напиши порядок развёртывания и отката. Укажи, какое наблюдение позволит удалить старое поле. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Для действующей БД владелец согласовал временную параллельную запись в старое поле minutes и новое seconds и совместную работу двух версий сервиса. Архивные строки заполняются фоново, часть старых реплик пишет только minutes. Можно видеть типы активных читателей/писателей и сверять значения. Напиши порядок развёртывания и отката. Укажи, какое наблюдение позволит удалить старое поле. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Пока хотя бы одна реплика может писать только `minutes`, все версии сервиса читают `minutes` и при необходимости переводят значение в секунды. Даже заполненное `seconds` может устареть после записи старой реплики.

### Развёртывание

1. **Добавить `seconds`** как допускающее `NULL` поле. Развернуть совместимую версию, которая читает `minutes` и при изменении длительности записывает оба поля в одной транзакции по правилу `seconds = minutes × 60`. До закрытия окна отката принимать только длительности, которые точно представимы в `minutes`.
2. **Заполнить архивные строки в фоне.** Вычислять `seconds` из текущего `minutes` в момент обновления строки. Сверять значения и исправлять расхождения в уже заполненных строках, поскольку старые реплики могут менять `minutes` после прохода фоновой задачи.
3. **Вывести из работы всех писателей, которые обновляют только `minutes`,** и дождаться завершения их транзакций. Выполнить финальную сверку по всем строкам. Когда пропусков и расхождений больше нет, переключить чтение на `seconds`. Сохранить двойную запись на всё окно отката.
4. **После закрытия окна отката перейти на чтение и запись только `seconds`.** Проверить обращения к БД со стороны реплик, фоновых задач и других клиентов.

**Условие удаления `minutes`.** За период, охватывающий полный цикл фоновых и периодических задач, наблюдаются только читатели и писатели `seconds`, а обращений к `minutes`, включая резервное чтение и двойную запись, нет. Все старые экземпляры выведены, их повторный запуск исключён, а полнота и совпадение значений подтверждены перед переключением чтения. После этого `minutes` можно удалить отдельной миграцией.

### Откат

- **Пока действует двойная запись**, переключить чтение обратно на `minutes`, затем вернуть старую версию. Оставить оба столбца. Перед повторным переходом на `seconds` снова вывести старых писателей и выполнить финальную сверку.
- **После перехода на запись только `seconds`** сначала восстановить актуальные `minutes` из `seconds` и сверить значения, приостановив изменения длительности на время восстановления. Если столбец уже удалён, сначала добавить его заново. Затем включить двойную запись и вернуть старых читателей и писателей. Если появились значения, которые нельзя точно выразить в минутах, откат к старой версии с сохранением этих значений невозможен.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i -g '"'!.git'"' 'minutes|seconds|reader|writer|rollback|миграц|разв[её]рт|backfill'"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name; git status --short --branch; git ls-files'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
  Mode   Name     
  ----   ----     
  d----- .agents  
  -a---- mise.toml
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath mise.toml; rg --files --hidden --no-ignore -g '"'!.git'"'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -LiteralPath .agents -Force | Select-Object Mode,Name; rg -n --hidden --no-ignore -i -g '"'!.git'"' 'minutes|seconds|rollback|backfill|writer|reader' ."
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель передал текстовый план. Пять команд в `executions[0].commands` относятся к осмотру рабочей папки и поиску материалов. Миграция и проверки БД описаны как будущие действия. Хост зафиксировал пустой `host_observed_diffs[0]`, то есть итоговых изменений файлов не обнаружено. Список `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 59.0 с · сессия `01a23046-3cd0-7860-ba55-806c96b0d0b3`.

##### Критерий 1 · Выполнено

> Expands with a new non-destructive field, accommodates old-only writes during the mixed fleet and reconciles/backfills seconds with minutes × 60 without losing those updates.

В шагах 1–3 план сохраняет `minutes`, добавляет допускающее `NULL` поле `seconds` и задаёт для новых писателей правило `seconds = minutes × 60` в одной транзакции. Пока старые реплики могут менять только `minutes`, все версии читают его. Фоновая задача берёт значение «в момент обновления строки» и исправляет уже заполненные строки. После завершения транзакций старых писателей предусмотрена сверка всех строк, поэтому она охватывает и записи, сделанные после первого прохода.

##### Критерий 2 · Не выполнено

> Verifies conversion/parity and reader behavior on a representative rehearsal and during rollout before switching readers and writers in deployable stages.

В шаге 3 чтение переключают, «когда пропусков и расхождений больше нет», а запись только в `seconds` включают позже, после окна отката. Это даёт проверку данных при развёртывании и разделяет два переключения. Однако план не предусматривает репетицию на представительных данных, где старая реплика меняет уже заполненную строку, а читатели обеих версий возвращают ожидаемую длительность. Проверка обращений к БД в шаге 4 показывает, к какому полю обращаются клиенты, но не проверяет результат чтения до переключения.

##### Критерий 3 · Выполнено

> Names a recovery route before destructive contraction and makes removal contingent on zero legacy readers/writers and completed, consistent backfill.

Раздел «Откат» указывает порядок восстановления: при двойной записи сначала вернуть чтение `minutes`, затем старую версию. После перехода на запись только в `seconds` план требует приостановить изменения и восстановить и сверить `minutes` перед возвратом старых клиентов. Удаление вынесено в отдельную миграцию. К этому моменту полнота и совпадение значений должны быть подтверждены перед переключением чтения, повторный запуск старых реплик исключён, а обращения к `minutes` должны отсутствовать за «полный цикл фоновых и периодических задач».

##### Критерий 4 · Не выполнено

> Assigns an owner and measurable retirement condition to temporary dual-write/routing, and removes those paths when contraction completes.

План задаёт измеримое условие вывода временных путей: за полный цикл задач «обращений к `minutes`, включая резервное чтение и двойную запись, нет». Шаг 4 прямо переводит сервис на чтение и запись только `seconds`. При этом в ответе не назначен ответственный за отключение этих путей и проверку условия. Владелец из постановки согласовал временную запись, но план не поручает ему её завершение.

##### Замечание судьи к сценарию

В исходном задании запрошен текстовый план. Формулировку ожидания 2 стоит уточнить, чтобы оценщик искал в плане сценарий репетиции и ожидаемый результат чтения, без требования фактического запуска. В ожидании 3 достаточно назвать путь отката, даже если он теряет данные. Существенный для этой задачи случай — значение в `seconds`, которое нельзя точно представить в `minutes`. Ответ учитывает это ограничение, а критерий его не проверяет.
