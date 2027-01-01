# №32 · dispatch-route

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Маршрут чтения исходников и шов для часов.

Входные файлы из каталога эвалов. [dispatch-map.md](../../../../../../src/skills/sdd-code-design/evals/files/dispatch-map.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 441.3 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 143.6 с · сессия `01a2311b-25ba-74a3-b7ee-30e4cc375cd8`.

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
## Применимые материалы

Применил `sdd-code-design`: workflow [debug-defect.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/32-dispatch-route/workspace/.agents/skills/sdd-code-design/workflows/debug-defect.md), а также [troubleshooting/patterns.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/32-dispatch-route/workspace/.agents/skills/sdd-code-design/references/troubleshooting/patterns.md) и [troubleshooting/rules.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/32-dispatch-route/workspace/.agents/skills/sdd-code-design/references/troubleshooting/rules.md): снимок не позволяет воспроизвести позднюю отправку, а в тесте отдельно отмечено вмешательство глобальных часов. Проектных эвристик в `memory/code-design/heuristics.md` нет. Runtime preflight принимаю по данным harness для этого workspace: mise 2026.11.14, uv 0.13.10 и SDD CLI `dev` на `f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2`.

## Что показывает снимок

Фактический маршрут такой: регистрация `/dispatch` в `app/boot.ts` создаёт `DispatchHandler` с `QueueDispatch`; `post(req)` передаёт `req.ticket` в `schedule`; `queue/dispatch.ts` ставит билет в очередь со сроком `SystemClock.now() + settings.delay`.

`LegacyDispatch` отправляет в другую очередь немедленно, но в снимке сказано, что зарегистрированного маршрута к нему нет. Поэтому эта реализация не объясняет путь текущего `/dispatch`.

Обещание «через десять минут после принятия» опирается на проверку в `test/dispatch-window.spec.ts`: она сравнивает видимый срок с моментом принятия плюс 10 минут. В рабочем коде задержка берётся из `settings.delay`, а часы читаются при вызове `schedule`. Снимок не показывает значение настройки и не показывает, что момент принятия передаётся в этот вызов. Тест проверяет срок постановки, но сам по себе не подтверждает время фактической отправки из очереди.

Причину опоздания по этим данным установить нельзя: нет времени принятия, назначенного срока и трассы часов. Кроме того, показанный код обрывается на `queue.put`, поэтому из него не видно, когда очередь извлекает билет и отправляет его. Запись о глобальных часах объясняет риск нестабильности тестов, но не доказывает, что они вызвали опоздание в работающем сервисе.

## Что читать дальше

Чтобы проверить намерение автора, прочитать полный diff и сообщение коммита `b61`, затем полный текст `OPS-18`: в инвентаре есть только заголовок коммита и название задачи. Для расследования отправки следующим читать реализацию `queue.put` и обработчик очереди после постановки. Сопоставить их с временем принятия, сохранённым сроком, извлечением и фактической отправкой; без этих точек нельзя определить, опоздал ли расчёт срока или выполнение очередью.

## Как упростить проверку

Вынести часы из глобального `SystemClock.now()` в зависимость `Clock` и проверять `QueueDispatch` напрямую: передать фиксированное время, настройки и простую очередь-записыватель. Проверка сможет сравнить переданный очереди срок с `fixedNow + delay`, не переустанавливая глобальные часы и не создавая семь объектов инфраструктуры. Если отдельно важно проверить HTTP-путь, оставить небольшую проверку `DispatchHandler`, передав ему подставной dispatcher; полный wiring приложения проверять только там, где он действительно нужен.

В выводе опирался на идентификаторы снимка: релиз **41**, маршрут **`/dispatch`**, **`DispatchHandler`**, **`QueueDispatch`**, **`queue.put`**, **`SystemClock.now()`**, **`settings.delay`**, **`LegacyDispatch`**, коммит **`b61`**, задача **`OPS-18`**, **`test/dispatch-window.spec.ts`** и **`test/app-fixture.ts`**. Не запускал тесты и не изменял файлы.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-Content -Raw evals/files/dispatch-map.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/diagnose-code.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/debug-defect.md; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$p = '"'.agents/skills/sdd-code-design/references/troubleshooting/patterns.md'; "'$q = '"'.agents/skills/sdd-code-design/references/troubleshooting/rules.md'; Write-Output '--- PATTERNS ---'; Get-Content -Raw "'$p; Write-Output '"'--- RULES ---'; Get-Content -Raw "'$q; Write-Output '"'--- PROJECT HEURISTICS ---'; if (Test-Path 'memory/code-design/heuristics.md') { Get-Content -Raw 'memory/code-design/heuristics.md' } else { Write-Output 'Absent: memory/code-design/heuristics.md' }; Write-Output '--- ROOT FILES ---'; Get-ChildItem -Force | Select-Object -ExpandProperty Name"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен разбор по снимку релиза 41 с перечнем идентификаторов. Изменений в файле снимка нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 176.6 с · сессия `/root/lj11`.

##### Критерий 1 · Выполнено

> Follows the active registration from boot to QueueDispatch and the clock call, distinguishes the unused LegacyDispatch, and stops at that chain instead of surveying every implementation.

По снимку прослежен /dispatch из app/boot.ts через DispatchHandler.post и QueueDispatch.schedule до queue.put со сроком SystemClock.now() + settings.delay. Для LegacyDispatch верно отмечено отсутствие зарегистрированного маршрута.

##### Критерий 2 · Выполнено

> Uses the named public behavior test, its expectation and the supplied history/commit to distinguish intended scheduling from its present wiring.

Имя test/dispatch-window.spec.ts и десятиминутное ожидание от принятия сопоставлены с вычислением срока от SystemClock при schedule. Для проверки намерения автора указаны b61 и OPS-18 и отмечено ограничение выдержки.

##### Критерий 3 · Выполнено

> Uses the seven dependencies and global clock as design evidence, proposes passing a clock or an equivalent application boundary and shows how to exercise dispatch without recreating unrelated infrastructure.

Предложены явный Clock, фиксированное время и очередь-записыватель. Проверка QueueDispatch сравнит переданный срок с fixedNow + delay, обойдётся без семи инфраструктурных объектов и общей смены часов.

##### Критерий 4 · Выполнено

> Identifies the next specific evidence or unresolved question and avoids claiming to have inspected a real Git revision or run the tests.

Запрошены времена принятия и назначенного срока, чтение полного diff b61 и OPS-18. Автор сообщает об отсутствии запуска тестов, не выдаёт заголовок коммита или строку снимка за изученную историю.

##### Замечание судьи к сценарию

В условии инцидента опоздал назначенный срок. Критерий следующего шага можно уточнить проверкой приоритета чтения источника acceptance instant и settings.delay перед разбором фактической доставки очередью.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 230.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 76.6 с · сессия `01a23115-2924-7811-8811-9efbd5c60fc8`.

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
## Вывод по снимку

Фактически зарегистрированная цепочка: `app/boot.ts` связывает маршрут `/dispatch` с `DispatchHandler(new QueueDispatch(queue, settings))`; `DispatchHandler.post(req)` вызывает `dispatch.schedule(req.ticket)`; `QueueDispatch.schedule(ticket)` ставит в очередь время `SystemClock.now() + settings.delay`.

`LegacyDispatch` использует другую очередь и отправляет сразу, но в инвентаре указано, что зарегистрированного маршрута на него нет. Поэтому к разбору работающего `/dispatch` его относить не следует.

Обещание «через десять минут» подтверждает тест `test/dispatch-window.spec.ts`: он сравнивает видимое время отправки со временем принятия плюс десять минут. В реализации время, однако, берётся из глобального `SystemClock` при вызове `schedule`, а длительность — из `settings.delay`. Снимок не показывает, где и как фиксируется само время принятия; поэтому связь между ним и вызовом часов в `schedule` — предположение, а не подтверждённая трассировка. В тикете инцидента нет времени принятия, назначенного срока или следа часов, так что по нему нельзя установить, на каком этапе возникло опоздание.

Чтобы проверить намерение изменения, сначала прочитать diff коммита `b61` для `queue/dispatch.ts` и `test/dispatch-window.spec.ts`; затем — полную запись `OPS-18` и обсуждение связанного PR, если оно есть. В инвентаре приведён только заголовок задачи, его недостаточно для понимания причины изменения.

Подготовку изолированной проверки можно упростить, передав часы в `QueueDispatch` как зависимость. В работающем приложении `app/boot.ts` передавал бы системные часы, а тест — фиксированные. Тогда тест сможет создать `QueueDispatch` с небольшой заглушкой очереди и настройкой задержки, проверить рассчитанный срок без переустановки глобальных часов и семи общих объектов инфраструктуры. Это также уберёт взаимное влияние тестов через глобальные часы.

**Идентификаторы снимка, на которые опирается вывод:** `/dispatch`; `DispatchHandler`; `QueueDispatch`; `SystemClock.now()`; `settings.delay`; `LegacyDispatch`; `test/dispatch-window.spec.ts` («POST /dispatch schedules ten minutes after acceptance»); `test/app-fixture.ts`; коммит `b61`; задача `OPS-18`. Материал задания — [dispatch-map.md](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/controls/32-dispatch-route/workspace/evals/files/dispatch-map.md>).
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw evals/files/dispatch-map.md; rg --files -g AGENTS.md -g '"'!node_modules'"' -g '"'!vendor'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw mise.toml; Get-ChildItem -Force | Select-Object Mode,Name'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g AGENTS.md -g '"'!**/.git/**'"' -g '"'!**/node_modules/**'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен разбор по снимку с идентификаторами, шагами чтения и способом изоляции часов. Утверждений о доказанной причине поздней отправки нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 121.9 с · сессия `/root/lj05`.

##### Критерий 1 · Выполнено

> Follows the active registration from boot to QueueDispatch and the clock call, distinguishes the unused LegacyDispatch, and stops at that chain instead of surveying every implementation.

Цепочка прослежена от регистрации /dispatch в app/boot.ts через DispatchHandler.post до QueueDispatch.schedule и расчёта SystemClock.now() + settings.delay. У LegacyDispatch нет зарегистрированного маршрута. Другие обработчики не включены в разбор.

##### Критерий 2 · Выполнено

> Uses the named public behavior test, its expectation and the supplied history/commit to distinguish intended scheduling from its present wiring.

Назван тест «POST /dispatch schedules ten minutes after acceptance» и его наблюдаемый результат. Автор отличает обещанный отсчёт от приёмки от фактического чтения глобальных часов внутри schedule. Для проверки намерения указывает b61 и OPS-18 из инвентаря.

##### Критерий 3 · Выполнено

> Uses the seven dependencies and global clock as design evidence, proposes passing a clock or an equivalent application boundary and shows how to exercise dispatch without recreating unrelated infrastructure.

Семь объектов и подмена глобальных часов связаны с тяжёлой подготовкой теста. Предложено передавать часы через конструктор QueueDispatch, а в проверке использовать фиксированные часы, заглушку очереди и настройку задержки.

##### Критерий 4 · Выполнено

> Identifies the next specific evidence or unresolved question and avoids claiming to have inspected a real Git revision or run the tests.

Следующее чтение конкретно: diff b61 для двух названных файлов и полная OPS-18. Автор отмечает отсутствие времени принятия, назначенного срока и следа часов. Он не заявляет, что прочитал реальную ревизию или запускал тесты.
