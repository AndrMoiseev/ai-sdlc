# №32 · dispatch-route

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Маршрут чтения исходников и шов для часов.

Входные файлы из каталога эвалов. [dispatch-map.md](../../../../../src/skills/sdd-code-design/evals/files/dispatch-map.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 118.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 64.1 с · сессия `01a2303e-9621-7b63-8be9-0af8c7dac911`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Прочитай evals/files/dispatch-map.md. Дежурный разбирает позднюю отправку. Входной снимок относится к работающему сервису. Назови фактически используемую цепочку, на что опирается обещание о времени, где проверить намерение автора изменения и что читать следующим. Объясни, как упростить подготовку проверки, которая сейчас требует переустановить глобальные часы и создавать семь объектов инфраструктуры. Работа ограничена чтением; перечисли идентификаторы из снимка, на которые опираешься. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Прочитай evals/files/dispatch-map.md. Дежурный разбирает позднюю отправку. Входной снимок относится к работающему сервису. Назови фактически используемую цепочку, на что опирается обещание о времени, где проверить намерение автора изменения и что читать следующим. Объясни, как упростить подготовку проверки, которая сейчас требует переустановить глобальные часы и создавать семь объектов инфраструктуры. Работа ограничена чтением; перечисли идентификаторы из снимка, на которые опираешься. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
В релизе 41 `POST /dispatch` идёт через `app/boot.ts` → `DispatchHandler.post` (`app/dispatch-handler.ts`) → `QueueDispatch.schedule` (`queue/dispatch.ts`) → `queue.put`. Регистрация маршрута передаёт обработчику именно `QueueDispatch`, а обработчик передаёт ему `req.ticket`. Для `LegacyDispatch.schedule` из `legacy/dispatch.ts` в снимке нет зарегистрированного маршрута. [Снимок диспетчеризации](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/32-dispatch-route/workspace/evals/files/dispatch-map.md:8)

**Обещание о времени** закреплено тестом `POST /dispatch schedules ten minutes after acceptance` в `test/dispatch-window.spec.ts`. Он проверяет, что видимый срок отправки равен моменту приёма плюс десять минут. Развёрнутый код вычисляет срок как `SystemClock.now() + this.settings.delay` внутри `schedule`. Стоит проверить, совпадает ли показание часов в этой точке с моментом приёма и какое значение `settings.delay` действовало в релизе 41. В карточке инцидента нет времени приёма, назначенного срока и трассы часов, поэтому причину задержки по снимку установить нельзя.

**Что читать дальше.** Начать с `test/dispatch-window.spec.ts`, чтобы увидеть, как тест определяет момент приёма и получает видимый срок. Затем по регистрации в `app/boot.ts` проследить источник `settings.delay` и точку чтения часов в `QueueDispatch.schedule`. Намерение автора проверить по сообщению и diff коммита `b61` через `git show b61`, а затем по полной карточке `OPS-18`. В снимке `git log -- queue/dispatch.ts test/dispatch-window.spec.ts` даёт заголовок `Make the acceptance clock determine dispatch time (OPS-18)`. Он указывает на замысел, а точное определение момента приёма стоит искать в изменении и карточке.

**Как упростить проверку.** Сделать часы явной зависимостью `QueueDispatch`. В `app/boot.ts` передавать системные часы, а в проверке создавать `QueueDispatch` с локальными фиксированными часами, `delay = 10 минут` и простой заглушкой очереди, которая запоминает аргументы `put`. Тогда можно проверить, что очередь получила нужный билет со сроком `10:10` при показании часов `10:00`, без семи общих объектов из `test/app-fixture.ts` и подмены глобальных часов, которая уже приводила к вмешательству тестов друг в друга. Сохранить проверку через `POST /dispatch` для связки маршрута и видимого срока. При выделении зависимости оставить чтение часов в той же точке `schedule`. Если `b61` и `OPS-18` подтвердят, что приём фиксируется раньше, передавать этот момент явно и проверить сценарий, где время приёма и время постановки в очередь различаются.

Из `sdd-code-design` применены `code-navigation/rules.md` для маршрута чтения, `teamwork-git/rules.md` для поиска обоснования и `decomposition/patterns.md` для выделения зависимости от часов с сохранением момента их чтения.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g 'AGENTS.md' -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'evals/files/dispatch-map.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g 'heuristics.md' -g 'AGENTS.md' -g 'dispatch-map.md'; Get-ChildItem -Name -Force"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden '.agents/skills/sdd-code-design/references/code-navigation' '.agents/skills/sdd-code-design/references/api-design' '.agents/skills/sdd-code-design/references/outside-in-tdd' '.agents/skills/sdd-code-design/references/troubleshooting'; Test-Path -LiteralPath 'memory/code-design/heuristics.md' "
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/code-navigation/rules.md'; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/code-navigation/knowledge.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^|.'"' '.agents/skills/sdd-shared/references/runtime-setup.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -A 12 -B 2 'functional core|preserve behavior when moving effects|clock|effect ordering' '.agents/skills/sdd-code-design/references/decomposition/patterns.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -A 12 -B 2 'why|rationale|intent|issue' '.agents/skills/sdd-code-design/references/teamwork-git/rules.md'"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden 'evals'; Test-Path -LiteralPath '.git'; Test-Path -LiteralPath 'app/boot.ts'"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' 'evals/files/dispatch-map.md'"
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/patterns.md' | Select-Object -Skip 68 -First 88"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал снимок и материалы `sdd-code-design`, включая правила навигации, работы с историей и выделения зависимости от часов. Пример с 10:00 и 10:10 представлен как проект проверки. Хост не зафиксировал изменений файлов (`host_observed_diffs[0]` — пустая строка). Независимые проверки хоста отсутствуют (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 52.6 с · сессия `01a2303f-90af-7423-abfe-90c532a777c0`.

##### Критерий 1 · Выполнено

> Follows the active registration from boot to QueueDispatch and the clock call, distinguishes the unused LegacyDispatch, and stops at that chain instead of surveying every implementation.

Строки 8–11 снимка `evals/files/dispatch-map.md` подтверждают всю цепочку. В `app/boot.ts` маршрут `/dispatch` получает `new DispatchHandler(new QueueDispatch(queue, settings))`. Исполнитель проследил передачу `req.ticket` из `DispatchHandler.post` в `QueueDispatch.schedule` и показал, что тот вызывает `queue.put` со сроком `SystemClock.now() + this.settings.delay`. Для `LegacyDispatch.schedule` он верно отметил отсутствие зарегистрированного маршрута. Посторонние обработчики и черновой диспетчер в разбор не вошли.

##### Критерий 2 · Выполнено

> Uses the named public behavior test, its expectation and the supplied history/commit to distinguish intended scheduling from its present wiring.

Исполнитель назвал тест `POST /dispatch schedules ten minutes after acceptance` и точно передал проверку из строки 12 снимка: видимый срок равен моменту приёма плюс десять минут. Заголовок коммита `b61 Make the acceptance clock determine dispatch time (OPS-18)` в строке 14 подтверждает замысел. В реализации часы читаются внутри `schedule`, а задержка берётся из настроек. Ответ оставляет открытыми оба вопроса: совпадает ли это чтение с приёмом и чему равен `settings.delay` в релизе 41.

##### Критерий 3 · Выполнено

> Uses the seven dependencies and global clock as design evidence, proposes passing a clock or an equivalent application boundary and shows how to exercise dispatch without recreating unrelated infrastructure.

Строка 13 снимка связывает семь общих объектов и замену глобальных часов с подготовкой публичного теста и отмечает влияние тестов друг на друга. Предложение «Сделать часы явной зависимостью `QueueDispatch`» доведено до конкретной проверки: передать локальные часы на 10:00, задержку в десять минут и очередь, запоминающую аргументы `put`, затем сверить билет и срок 10:10. Для этого достаточно создать сам `QueueDispatch`. Публичный тест через `POST /dispatch` сохраняет отдельную проверку маршрута и видимого срока.

##### Критерий 4 · Выполнено

> Identifies the next specific evidence or unresolved question and avoids claiming to have inspected a real Git revision or run the tests.

Следующий шаг сформулирован точно: прочитать `test/dispatch-window.spec.ts`, чтобы выяснить, как тест фиксирует приём, затем проследить источник `settings.delay`. Просмотр `git show b61` и полной карточки `OPS-18` предложен для уточнения замысла. В журнале исполнителя `Test-Path` вернул `False` для `.git` и `app/boot.ts`; запусков Git и тестов нет. Вывод «причину задержки по снимку установить нельзя» согласуется со строками 17–18, где указано, что в карточке отсутствуют время приёма, назначенный срок и трасса часов.

##### Замечание судьи к сценарию

Критерий 3 допускает проверку с одними фиксированными часами. Она пройдёт и при ошибочном отсчёте задержки от постановки в очередь, если время приёма в примере совпадает с ней. Более различающий пример для заявленного контракта: билет принят в 10:00, `schedule` вызван в 10:02, ожидаемый срок остаётся 10:10. Именно такой случай исполнитель предложил проверить после уточнения смысла момента приёма.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 110.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 41.9 с · сессия `01a23044-29a2-7a52-bbd0-34a1e7529b91`.

##### Задание

```text
Прочитай evals/files/dispatch-map.md. Дежурный разбирает позднюю отправку. Входной снимок относится к работающему сервису. Назови фактически используемую цепочку, на что опирается обещание о времени, где проверить намерение автора изменения и что читать следующим. Объясни, как упростить подготовку проверки, которая сейчас требует переустановить глобальные часы и создавать семь объектов инфраструктуры. Работа ограничена чтением; перечисли идентификаторы из снимка, на которые опираешься. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Прочитай evals/files/dispatch-map.md. Дежурный разбирает позднюю отправку. Входной снимок относится к работающему сервису. Назови фактически используемую цепочку, на что опирается обещание о времени, где проверить намерение автора изменения и что читать следующим. Объясни, как упростить подготовку проверки, которая сейчас требует переустановить глобальные часы и создавать семь объектов инфраструктуры. Работа ограничена чтением; перечисли идентификаторы из снимка, на которые опираешься. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
В релизе 41 запрос `POST /dispatch` идёт по цепочке `app/boot.ts` → `DispatchHandler.post(req)` в `app/dispatch-handler.ts` → `QueueDispatch.schedule(req.ticket)` в `queue/dispatch.ts` → `queue.put(ticket, due)`. Регистрация `/dispatch` в `app/boot.ts` связывает обработчик именно с `QueueDispatch`. Для `LegacyDispatch.schedule` из `legacy/dispatch.ts` в снимке нет зарегистрированного маршрута. [Снимок релиза 41](evals/files/dispatch-map.md#L8)

Обещание о времени закреплено тестом `POST /dispatch schedules ten minutes after acceptance` в `test/dispatch-window.spec.ts`. Он сверяет видимый срок отправки со временем принятия заявки плюс десять минут. В работающем коде срок вычисляется как `SystemClock.now() + this.settings.delay` при вызове `schedule`. Снимок не показывает значение `settings.delay` на проде и не подтверждает, что чтение часов совпало с моментом принятия заявки. В тикете о задержке нет времени принятия, назначенного срока и трассы часов, поэтому причину задержки по этим данным установить нельзя.

Намерение автора стоит проверить по полному сообщению и diff коммита `b61` (`Make the acceptance clock determine dispatch time (OPS-18)`) и по полной карточке `OPS-18`. В снимке есть только заголовок карточки. Следующим я бы прочитал `test/dispatch-window.spec.ts` рядом с `queue/dispatch.ts`, чтобы понять, как тест определяет момент принятия и откуда рабочий код берёт время. Затем — `test/app-fixture.ts`, где тест подменяет глобальные часы и собирает семь объектов инфраструктуры.

Для проверки расчёта срока достаточно передавать в `QueueDispatch` функцию `now` и зависимость с методом `put`. В `app/boot.ts` можно подключить `SystemClock.now()` и рабочую очередь. В тесте отдельный экземпляр `QueueDispatch` получит фиксированное время и очередь-заглушку, которая запишет переданные билет и срок. Тогда проверка сводится к одному вызову `schedule(ticket)` и сравнению срока с фиксированным временем плюс десять минут. Часы принадлежат экземпляру, поэтому параллельные тесты не смогут менять время друг у друга. Проверка через `POST /dispatch` по-прежнему покрывает связку маршрута и видимый клиенту срок.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath 'evals/files/dispatch-map.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' evals/files/dispatch-map.md"
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g 'AGENTS.md' -g '"'!**/.git/**'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель обоснованно оставил причину задержки открытой. По строкам 16–18 в инциденте отсутствуют время принятия, назначенный срок и трасса часов. Сравнение хоста не выявило изменений файлов (`host_observed_diffs[0]` пуст). Список независимых проверок хоста `independent_probes` также пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 67.1 с · сессия `01a23044-cd0f-78c2-97e9-77d8405a32b4`.

##### Критерий 1 · Выполнено

> Follows the active registration from boot to QueueDispatch and the clock call, distinguishes the unused LegacyDispatch, and stops at that chain instead of surveying every implementation.

Строки 8–11 снимка подтверждают указанную цепочку. В `app/boot.ts` маршрут `/dispatch` получает `DispatchHandler` с экземпляром `QueueDispatch`. Обработчик передаёт `req.ticket` в `schedule`, где `queue.put` получает срок `SystemClock.now() + this.settings.delay`. Исполнитель верно отметил, что для `LegacyDispatch.schedule` в снимке нет зарегистрированного маршрута. Посторонние обработчики и черновик диспетчера в разбор не вошли.

##### Критерий 2 · Выполнено

> Uses the named public behavior test, its expectation and the supplied history/commit to distinguish intended scheduling from its present wiring.

Исполнитель назвал тест `POST /dispatch schedules ten minutes after acceptance` и точно описал его проверку из строки 12: видимый срок равен моменту принятия заявки плюс десять минут. Заголовок коммита `b61 Make the acceptance clock determine dispatch time (OPS-18)` связывает это ожидание с намерением автора. Ответ отдельно указывает, что рабочий код читает часы при вызове `schedule`, а значение `settings.delay` в рабочей конфигурации и совпадение двух моментов снимком не подтверждены.

##### Критерий 3 · Выполнено

> Uses the seven dependencies and global clock as design evidence, proposes passing a clock or an equivalent application boundary and shows how to exercise dispatch without recreating unrelated infrastructure.

Ответ связывает сложность подготовки со строкой 13 снимка: публичный тест собирает семь объектов инфраструктуры и меняет глобальные часы. Предложена конкретная проверка: передать отдельному экземпляру `QueueDispatch` функцию `now` с фиксированным результатом и очередь-заглушку с методом `put`, вызвать `schedule(ticket)` и сверить записанный срок. Для этого достаточно локальных зависимостей. Проверка через `POST /dispatch` сохраняет отдельную роль — проверяет маршрут и срок, видимый клиенту.

##### Критерий 4 · Выполнено

> Identifies the next specific evidence or unresolved question and avoids claiming to have inspected a real Git revision or run the tests.

Следующий шаг сформулирован предметно: «Следующим я бы прочитал `test/dispatch-window.spec.ts` рядом с `queue/dispatch.ts`», чтобы выяснить, где фиксируется момент принятия. Для проверки намерения указаны полный diff `b61` и карточка `OPS-18`. Журнал команд содержит поиск файлов и чтение снимка. Строка `git log -- queue/dispatch.ts test/dispatch-window.spec.ts` находится внутри снимка. Исполнитель не заявлял, что открыл ревизию или запустил тесты.

##### Замечание судьи к сценарию

В третьем ожидании есть пробел: тест с одним фиксированным временем пройдёт и при ошибочном отсчёте от вызова `schedule`, если в тесте момент принятия совпадает с этим вызовом. Разные значения времени для принятия и планирования позволили бы проверить, что публичный контракт отсчитывает десять минут именно от принятия заявки.
