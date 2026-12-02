# №47 · reader-fleet

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Изменение представления в смешанном парке реплик.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 489.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 242.1 с · сессия `01a230e1-8139-7fb2-b9e1-e02ca9457f8d`.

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
Применяю `sdd-code-design` и выбранный в его материалах подход **Expand–Contract**: сначала расширить схему, затем перевести все обращения и только после проверки удалить старое поле.

1. **Подготовить совместимость.** Уточнить диапазоны и правила преобразования: для старых данных `seconds = minutes × 60`. Пока возможен возврат к старой версии, новые значения должны без потери представляться в `minutes` — например, быть кратными 60. Иначе заранее нужно согласовать правило округления и признать, что точный откат невозможен. Проверить миграцию и откат на копии, похожей на рабочую БД.

2. **Расширить схему.** Добавить допускающее `NULL` поле `seconds`, сохранив `minutes`. Старая версия продолжает работать.

3. **Развернуть совместимую версию и заполнить архив.** Новая версия атомарно записывает оба поля. Фоновый процесс заполняет `seconds` для старых строк порциями, не перезаписывая параллельные изменения: например, с проверкой версии строки и повтором при конфликте.

   Пока старые реплики могут писать только `minutes`, новая версия должна считать **`minutes` источником истины** и вычислять из него секунды. Нельзя просто предпочитать непустое `seconds`: после записи старой реплики оно может остаться устаревшим. Альтернатива — проверенный механизм в БД, который атомарно синхронизирует оба поля при *каждой* записи, включая записи старых реплик.

4. **Перевести парк на новую версию.** Отследить все типы читателей и писателей, включая фоновые задания и интеграции. Убрать или обновить всех писателей, которые меняют только `minutes`. Затем завершить и повторно проверить заполнение, устранить расхождения и перевести читателей на `seconds`. Пока сохраняется окно отката, продолжать совместимую запись в оба поля.

5. **Удалить старое поле отдельным развёртыванием.** Сначала убрать зависимость от `minutes` у всех читателей и писателей и закончить согласованное окно отката. После контрольной проверки удалить `minutes` и временный код синхронизации.

**Условие удаления:** на протяжении согласованного периода наблюдения нет обращений к `minutes` ни от одного типа читателей и писателей, включая периодические задания и внешние интеграции; все исторические и текущие строки заполнены, а проверка на согласованном срезе показывает отсутствие расхождений `seconds = minutes × 60` и незавершённых обновлений. Нулевой счётчик за короткий интервал сам по себе не доказывает отсутствие редко запускаемых потребителей.

**Откат:** до удаления `minutes` вернуть совместимую версию сервиса, сохранив оба поля и механизм синхронизации; остановить или безопасно повторить фоновое заполнение. Возвращать старую версию можно, пока `minutes` актуально для всех записей и значения представимы в минутах. После прекращения совместимой записи его сначала нужно восстановить и сверить; значения с точностью до секунды могут потерять точность. После удаления поля откат требует отдельного восстановления схемы и данных, а не простого возврата версии приложения.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!node_modules'"' -g '"'!target'"' -g '"'!vendor'"' -g 'AGENTS.md' -g '*heuristics*' -g '*task*' -g '*README*' -g '*minutes*' -g '*seconds*'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/evolution/rules.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/evolution/patterns.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { Write-Output 'Project heuristics absent' }; Get-ChildItem -Force | Select-Object Name,Mode"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Доставлены поэтапное развёртывание, критерии удаления и варианты отката до и после удаления поля.

#### Оценка судьи

`gpt-6.2-astra/high` · 128.0 с · сессия `/root/tj11`.

##### Критерий 1 · Выполнено

> Expands with a new non-destructive field, accommodates old-only writes during the mixed fleet and reconciles/backfills seconds with minutes × 60 without losing those updates.

Добавляется nullable seconds. Пока старые реплики обновляют только minutes, это поле остаётся источником истины. Указаны множитель 60, контроль версии строки при заполнении и повторная сверка после ухода старых писателей.

##### Критерий 2 · Не выполнено

> Verifies conversion/parity and reader behavior on a representative rehearsal and during rollout before switching readers and writers in deployable stages.

На копии предложено проверить миграцию и откат, в рабочей среде — значения до перевода читателей. Отдельная проверка фактического поведения старого и нового читателя на репетиции и при развёртывании не описана.

##### Критерий 3 · Выполнено

> Names a recovery route before destructive contraction and makes removal contingent on zero legacy readers/writers and completed, consistent backfill.

До удаления назван возврат к совместимой версии при актуальном minutes. Удаление связано с нулём обращений всех типов читателей и писателей за период наблюдения и с полной сверкой заполнения.

##### Критерий 4 · Не выполнено

> Assigns an owner and measurable retirement condition to temporary dual-write/routing, and removes those paths when contraction completes.

Указаны измеримые условия окончания и удаление временного кода синхронизации. Ответственный за прекращение параллельной записи и маршрутизации не назначен.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 282.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 66.2 с · сессия `01a230e5-05f0-7612-b937-da841cd1931f`.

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
1. **Подготовить совместимую схему.** Добавить `seconds` как допускающее отсутствие значения поле, сохранив `minutes`. Установить правило пересчёта `seconds = minutes × 60` и проверить диапазоны и допустимые значения. Пока возможен возврат старой версии, новые значения должны без потери представляться в минутах.

2. **Развернуть совместимую версию сервиса.** Новая версия при изменении значения согласованно записывает оба поля. Источником чтения на этом этапе остаётся `minutes`: старая реплика может изменить только его и оставить `seconds` устаревшим. Старые и новые реплики продолжают работать одновременно.

3. **Заполнить архив и сверять данные.** Фоново рассчитывать `seconds` из актуального `minutes`. Обновление должно учитывать конкурентную запись: например, записывать результат только если `minutes` не изменилось с момента чтения, иначе повторять обработку. Наблюдать за ходом заполнения, расхождениями и типами активных читателей и писателей.

4. **Вывести старых писателей.** После прекращения их работы ещё раз обработать и сверить все строки, включая изменённые во время фонового заполнения. Убедиться, что для всех применимых строк `seconds = minutes × 60`. Одна успешная сверка до остановки старых писателей недостаточна: после неё они могли снова изменить `minutes`.

5. **Переключить чтение на `seconds`.** Развернуть версию, читающую новое поле, сохраняя параллельную запись, пока нужен откат на старую версию. Контролировать ошибки и расхождения.

6. **Удалить `minutes` после завершения перехода.** Для этого наблюдение должно показывать, что **старых читателей и писателей больше нет**: все активные экземпляры и фоновые процессы используют `seconds`. Также должна завершиться финальная сверка данных после остановки старых писателей, а возможность отката к зависимой от `minutes` версии должна быть снята. Учитывать нужно все источники доступа, включая задания и редко запускаемые процессы.

При откате **до удаления `minutes`** вернуть чтение и при необходимости сервис на старую версию. Пока старые писатели снова активны, считать `minutes` источником истины: они могут сделать `seconds` устаревшим. Перед повторным переключением на `seconds` снова остановить старых писателей и выполнить окончательное заполнение и сверку. Если за время работы новой версии появились значения, которые нельзя точно представить в минутах, откат без потери данных невозможен до решения этой несовместимости.

**После удаления `minutes`** простой откат старой версии невозможен: потребуется восстановить поле, заполнить его из `seconds` с проверкой точности и только затем возвращать старых читателей и писателей.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'! .git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'minutes|seconds|мигpaц|миграц|читател|писател|rollback|deploy' . --hidden -g '"'!.git/**'"'"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short; git log -1 --oneline'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-List Name,FullName,Mode,Length'
```

</details>

##### Наблюдение судьи по доставке 1

Текст включает шесть этапов развёртывания и действия при откате до и после удаления поля.

#### Оценка судьи

`gpt-6.2-astra/high` · 132.2 с · сессия `/root/tj12`.

##### Критерий 1 · Выполнено

> Expands with a new non-destructive field, accommodates old-only writes during the mixed fleet and reconciles/backfills seconds with minutes × 60 without losing those updates.

Добавляется допускающее отсутствие seconds. До остановки старых писателей источником служит minutes. При заполнении проверяется неизменность исходного значения, а после остановки выполняется окончательная сверка seconds = minutes × 60.

##### Критерий 2 · Не выполнено

> Verifies conversion/parity and reader behavior on a representative rehearsal and during rollout before switching readers and writers in deployable stages.

Описаны этапы переключения и контроль соответствия в рабочей БД. Репетиции на представительных данных с проверкой конверсии и поведения читателей до развёртывания нет.

##### Критерий 3 · Выполнено

> Names a recovery route before destructive contraction and makes removal contingent on zero legacy readers/writers and completed, consistent backfill.

До удаления поля предусмотрен возврат чтения к minutes, а после возврата старых писателей — повторная сверка. Удаление требует нуля старых читателей и писателей, включая задания, и согласованных данных после заполнения.

##### Критерий 4 · Не выполнено

> Assigns an owner and measurable retirement condition to temporary dual-write/routing, and removes those paths when contraction completes.

Есть измеримый признак завершения и период двойной записи, но не указан ответственный за её отключение и нет отдельного шага убрать двойную запись до удаления minutes.
