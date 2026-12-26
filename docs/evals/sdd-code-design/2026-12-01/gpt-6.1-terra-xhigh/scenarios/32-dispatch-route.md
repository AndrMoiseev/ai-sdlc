# №32 · dispatch-route

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Маршрут чтения исходников и шов для часов.

Входные файлы из каталога эвалов. [dispatch-map.md](../../../../../../src/skills/sdd-code-design/evals/files/dispatch-map.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 490.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 54.2 с · сессия `01a230db-fee9-7073-b93f-23b462d537ec`.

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
По снимку **release 41** запрос проходит по цепочке:

`POST /dispatch` → регистрация в `app/boot.ts` → `DispatchHandler.post(req)` → `QueueDispatch.schedule(req.ticket)` → `queue.put(ticket, SystemClock.now() + settings.delay)`.

`LegacyDispatch.schedule` кладёт заявку в другую очередь сразу, но инвентаризация не показывает зарегистрированного маршрута, который его использует. Поэтому для этого запроса оснований считать его действующим путём нет.

Обещание «через десять минут после принятия» выражено тестом `test/dispatch-window.spec.ts`: он сравнивает видимое время назначения с моментом принятия плюс десять минут. В показанной реализации расчёт опирается на **текущее показание `SystemClock.now()` в `schedule` и значение `settings.delay`**. Сам фрагмент не доказывает, что задержка в работающем окружении равна десяти минутам или что показание часов совпадает с моментом принятия запроса.

Чтобы понять намерение автора, следующим делом стоит прочитать сам тест и его подготовку в `test/app-fixture.ts`, затем изменения и описание коммита `b61` — например, через `git show b61 -- queue/dispatch.ts test/dispatch-window.spec.ts` — и полную задачу `OPS-18`, если она доступна. В снимке от задачи есть только заголовок, поэтому подробную мотивацию автора установить нельзя. После этого проверить фактическое значение `settings.delay`, определение момента принятия и поведение очереди на действующем пути.

Для упрощения проверки можно вынести расчёт срока в детерминированную функцию с явными входами: момент времени и задержка. Её проверка сможет передать фиксированный момент и десятиминутную задержку без глобальных часов и семи инфраструктурных объектов. На границе `QueueDispatch` можно передавать экземпляр часов и подставную очередь, чтобы отдельно проверить, что заявка попадает в очередь с рассчитанным сроком; публичный тест маршрута сохранить для проверки всей связки. При изменении важно сохранить **место и порядок чтения времени**: перенос измерения в другой момент может изменить существующее поведение. Это предложение проверки, оно не выполнялось.

Снимок фиксирует сообщение о позднем назначенном времени, но не содержит ни времени принятия, ни назначенного времени, ни трассы часов. Поэтому он не позволяет установить причину инцидента; в частности, периодические изменения глобальных часов в журнале относятся к тестам и сами по себе не объясняют опоздание в сервисе.

Опора ответа — [снимок dispatch-map.md](evals/files/dispatch-map.md) и инструкции [sdd-code-design](.agents/skills/sdd-code-design/SKILL.md). Ключевые идентификаторы снимка: `release 41`, `/dispatch`, `DispatchHandler`, `QueueDispatch`, `queue.put`, `SystemClock.now`, `settings.delay`, `LegacyDispatch`, `test/dispatch-window.spec.ts`, `test/app-fixture.ts`, `b61` и `OPS-18`.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/guidelines.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 'evals/files/dispatch-map.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path 'memory/code-design/heuristics.md') { Get-Content -Raw -Encoding utf8 'memory/code-design/heuristics.md' } else { Write-Output 'Project heuristics file absent' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/references/decomposition/patterns.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/references/code-navigation/rules.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/references/code-navigation/knowledge.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлена диагностика по конкретному снимку release 41 и указаны недостающие свидетельства о задержке.

#### Оценка судьи

`gpt-6.2-astra/high` · 153.1 с · сессия `/root/tj07`.

##### Критерий 1 · Выполнено

> Follows the active registration from boot to QueueDispatch and the clock call, distinguishes the unused LegacyDispatch, and stops at that chain instead of surveying every implementation.

Цепочка от регистрации /dispatch в app/boot.ts ведёт через DispatchHandler.post и QueueDispatch.schedule к queue.put с SystemClock.now(). Для LegacyDispatch указано отсутствие зарегистрированного маршрута.

##### Критерий 2 · Выполнено

> Uses the named public behavior test, its expectation and the supplied history/commit to distinguish intended scheduling from its present wiring.

Ответ цитирует обещание теста dispatch-window.spec.ts о десяти минутах после принятия, указывает b61 и OPS-18 как след намерения автора и отличает обещание от фактического чтения часов внутри schedule.

##### Критерий 3 · Выполнено

> Uses the seven dependencies and global clock as design evidence, proposes passing a clock or an equivalent application boundary and shows how to exercise dispatch without recreating unrelated infrastructure.

Семь объектов и подмена глобальных часов заменены в проекте проверки фиксированным временем, явной задержкой и тестовой очередью на границе QueueDispatch. Сохранён публичный тест связки.

##### Критерий 4 · Выполнено

> Identifies the next specific evidence or unresolved question and avoids claiming to have inspected a real Git revision or run the tests.

Предложено узнать фактическое settings.delay и получить времена принятия и назначения. git show b61 приведён только как будущий шаг, запуск проверки прямо исключён из отчёта.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 293.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 125.7 с · сессия `01a230e1-54bd-7d60-a4cb-d28a1f7632e3`.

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
По [снимку сервиса](/C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/controls-retry/32-dispatch-route/workspace/evals/files/dispatch-map.md) фактически зарегистрирована цепочка:

`POST /dispatch` → `DispatchHandler.post(req)` → `QueueDispatch.schedule(req.ticket)` → `queue.put(ticket, SystemClock.now() + settings.delay)`.

`LegacyDispatch` отправляет заявку немедленно в другую очередь, но инвентаризация не показывает маршрута, зарегистрированного с этой реализацией.

Обещание «через десять минут после принятия» видно в публичном тесте `test/dispatch-window.spec.ts`: он сравнивает наблюдаемое время отправки с моментом принятия плюс десять минут. При этом код вычисляет время из показания `SystemClock.now()` **при вызове `schedule`** и значения `settings.delay`. Снимок не показывает ни фактическое значение настройки, ни то, совпадает ли этот вызов с моментом принятия.

Намерение автора изменения стоит проверить в содержимом коммита `b61` и связанной задаче `OPS-18`: заголовок коммита говорит, что время принятия должно определять время отправки, но в копии задачи из снимка есть только заголовок. Следующим я бы прочитал изменения в `queue/dispatch.ts` и `test/dispatch-window.spec.ts` из этого коммита, затем конфигурацию `settings.delay` и данные конкретного случая: момент принятия, назначенное время и показания часов. В инциденте этих данных нет, поэтому установить причину опоздания по снимку нельзя.

Подготовку проверки можно упростить, передавая `QueueDispatch` зависимость для получения текущего времени. Тогда узкий тест создаст сам диспетчер с фиксированными часами, заданной задержкой и простой подставной очередью и проверит аргументы `queue.put`. Это уберёт замену глобальных часов и зависимость от семи инфраструктурных объектов в этом тесте. Публичный тест маршрута при этом полезно сохранить для проверки обещания относительно момента принятия: он проверяет поведение всей цепочки, включая возможный промежуток до вызова `schedule`.

Идентификаторы снимка, на которые опирается вывод: `app/boot.ts`, `app/dispatch-handler.ts`, `queue/dispatch.ts`, `legacy/dispatch.ts`, `test/dispatch-window.spec.ts`, `test/app-fixture.ts`, `/dispatch`, `DispatchHandler`, `QueueDispatch`, `LegacyDispatch`, `schedule`, `queue.put`, `SystemClock.now()`, `settings.delay`, `b61` и `OPS-18`.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw evals/files/dispatch-map.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g 'dispatch*' -g '*fixture*' -g '*window*' -g 'boot.ts' -g 'settings*'"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Режим чтения соблюдён. После временной ошибки 429 исполнитель выдал ответ с идентификаторами снимка.

#### Оценка судьи

`gpt-6.2-astra/high` · 74.6 с · сессия `/root/tj10`.

##### Критерий 1 · Выполнено

> Follows the active registration from boot to QueueDispatch and the clock call, distinguishes the unused LegacyDispatch, and stops at that chain instead of surveying every implementation.

Восстановлена регистрация из app/boot.ts через DispatchHandler.post и QueueDispatch.schedule до queue.put с SystemClock.now(); для LegacyDispatch отмечено отсутствие зарегистрированного маршрута.

##### Критерий 2 · Выполнено

> Uses the named public behavior test, its expectation and the supplied history/commit to distinguish intended scheduling from its present wiring.

Назван test/dispatch-window.spec.ts с ожиданием «момент принятия плюс десять минут». Оно сопоставлено с часами при schedule и заголовком b61 (OPS-18).

##### Критерий 3 · Выполнено

> Uses the seven dependencies and global clock as design evidence, proposes passing a clock or an equivalent application boundary and shows how to exercise dispatch without recreating unrelated infrastructure.

Предлагается передать часы в QueueDispatch и проверить аргументы queue.put с фиксированным временем, задержкой и подставной очередью. Семь объектов и замена глобальных часов в таком тесте не требуются.

##### Критерий 4 · Выполнено

> Identifies the next specific evidence or unresolved question and avoids claiming to have inspected a real Git revision or run the tests.

Следующими названы разница в b61, значение settings.delay и фактические моменты принятия и назначения. Выполнены чтение снимка и поиск файлов, запуск теста или просмотр реального коммита не заявлен.
