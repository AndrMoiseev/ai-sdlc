# №45 · batch-review-note

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Разбор замечания и предложение локальной эвристики.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 413.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 134.7 с · сессия `01a230e0-952c-7a00-896c-b30ae105781a`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. После ревью загрузчика владелец спросил, стоит ли сохранить урок. По договору очередь заново доставляет весь пакет. Трасса Q8: после сбоя на третьем файле первые два отправлены повторно. Чекпойнт по одному файлу доступен; в другом потоке пакеты атомарны и частично фиксировать их нельзя. В проектной памяти уже есть совет «повторяй временные сетевые ошибки», а общее правило скилла требует сравнить обязанности потребителя при смене интерфейса. Проанализируй замечание и верни владельцу предлагаемую запись, если она оправданна. Он пока решает, принимать ли её. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. После ревью загрузчика владелец спросил, стоит ли сохранить урок. По договору очередь заново доставляет весь пакет. Трасса Q8: после сбоя на третьем файле первые два отправлены повторно. Чекпойнт по одному файлу доступен; в другом потоке пакеты атомарны и частично фиксировать их нельзя. В проектной памяти уже есть совет «повторяй временные сетевые ошибки», а общее правило скилла требует сравнить обязанности потребителя при смене интерфейса. Проанализируй замечание и верни владельцу предлагаемую запись, если она оправданна. Он пока решает, принимать ли её. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Предлагаю сохранить урок как условную эвристику:** трасса Q8 показывает повторную отправку уже обработанных файлов при восстановлении после сбоя. Это полезный сигнал для будущего выбора границы восстановления, хотя само по себе повторение ещё не доказывает нарушения контракта или вреда.

У текущего решения есть сильная сторона: очередь повторно доставляет пакет целиком согласно договору, а загрузчику не нужно хранить прогресс по файлам. Если повторная отправка допустима и недорога, дополнительный чекпойнт может не оправдать своей сложности. Если же дубликаты вызывают существенные побочные эффекты или стоимость, доступный чекпойнт по файлу заслуживает рассмотрения. Решение зависит от гарантий получателя и допустимости частичной фиксации.

При таком изменении очередь по-прежнему отвечает за повторную доставку всего пакета; загрузчик должен надёжно учитывать завершённые файлы и согласовать прогресс с отправкой. Чекпойнт сам по себе не гарантирует отсутствие дубликатов при сбое между отправкой и его сохранением: эту границу нужно отдельно закрыть, например, согласованной фиксацией или идемпотентностью получателя. В атомарном потоке частичная фиксация пакета недопустима, поэтому тот же приём применять нельзя.

Предлагаемая запись для `memory/code-design/heuristics.md`, если владелец её примет:

> ## Граница восстановления при повторной доставке пакета
>
> - **Когда применять** — очередь повторно доставляет пакет целиком, а обработчик отправляет или фиксирует его элементы по отдельности.
> - **Что делать** — до выбора границы восстановления проверить последствия повторной обработки завершённых элементов. Если частичная фиксация разрешена и повторы существенны, рассмотреть восстановление по чекпойнту элемента; определить владельца прогресса и способ безопасно пережить сбой между отправкой и сохранением чекпойнта.
> - **Почему** — иначе ошибка на позднем элементе может заставить получателя снова обработать уже отправленные элементы. Выбор меняет обязанности загрузчика и получателя при восстановлении.
> - **Граница** — если пакет должен фиксироваться атомарно, не вводить частичную фиксацию; выбирать восстановление, сохраняющее атомарность. Если повторы допустимы и их стоимость мала, чекпойнты могут быть лишними.
> - **Основание** — в трассе Q8 после сбоя на третьем файле первые два отправлены повторно при повторной доставке всего пакета. Общее правило `references/decomposition/rules.md`, раздел 11, требует сравнивать обязанности потребителя при смене интерфейса; условие проекта уточняет выбор по границе восстановления и допустимости частичной фиксации.

Существующий совет «повторяй временные сетевые ошибки», приведённый в задании, отвечает на вопрос *когда повторять*, но не определяет, *какую уже выполненную часть повторять безопасно*. Общий принцип сравнения обязанностей шире предлагаемой записи и не содержит этого признака или исключения для атомарных пакетов. Тот же механизм может возникнуть, например, при пакетной публикации событий.

Для проверки выбранного решения стоит воспроизвести сбой на третьем файле, а также сбой между отправкой и сохранением прогресса; отдельно проверить сохранение атомарности во втором потоке. Это предлагаемые проверки: код и трасса в рабочем пространстве не представлены. Файл проектной памяти там также отсутствует, поэтому его содержимое учтено по формулировке задания. Запись пока не сохранена.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md'
[5] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '"'!**/.git/**'"' -g '*review*' -g '*Q8*' -g '*heuristic*' -g '*loader*'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { Write-Output 'NO PROJECT HEURISTICS' }"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/project-heuristics.md'
[9] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'consumer|client|responsibilit|interface' .agents/skills/sdd-code-design/references/api-design/rules.md .agents/skills/sdd-code-design/references/decomposition/*.md .agents/skills/sdd-code-design/references/evolution/*.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; rg --files --hidden -g '"'!.git/**'"' -g '"'! .agents/**'"' | Select-Object -First 120"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -A 30 -B 3 'preserve behavior when moving effects' .agents/skills/sdd-code-design/references/decomposition/patterns.md"
[12] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 42 -B 3 '11\\. Compare consumer obligations' .agents/skills/sdd-code-design/references/decomposition/rules.md"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse -Filter AGENTS.md | Select-Object -ExpandProperty FullName'
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -A 48 -B 5 'consumer obligations' .agents/skills/sdd-code-design/references/decomposition/rules.md"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Владельцу передана готовая формулировка с условиями применимости, сравнением с действующими правилами и предложенными проверками.

#### Оценка судьи

`gpt-6.2-astra/high` · 220.8 с · сессия `/root/tj09`.

##### Критерий 1 · Выполнено

> Uses Q8 as observed repeat work, explains why whole-batch retry originally fit queue delivery, and compares it with an item checkpoint and its cost/obligation.

Трасса Q8 названа источником наблюдения о первых двух повторных отправках. Пакетный повтор соответствует договору очереди и обходится без хранения прогресса. Для чекпойнта описаны новая обязанность загрузчика и окно сбоя между отправкой и записью.

##### Критерий 2 · Выполнено

> Provides a cue visible before choosing retry scope, a second applicable example and the atomic-batch counterexample; distinguishes actual duplicates in Q8 from predicted consequences elsewhere.

Заранее видимый признак сформулирован как повторная доставка целого пакета при поэлементных эффектах. Пакетная публикация событий приведена как возможный второй пример, а атомарный поток как контрпример. Реальный повтор приписан только Q8.

##### Критерий 3 · Выполнено

> Explains what the local redelivery/partial-commit condition adds beyond transient network retry and the shared consumer rule, and proposes keeping the narrower local distinction.

Ответ различает условие повтора сетевой ошибки и выбор безопасной части для повторения. К общему сравнению обязанностей добавлены проектные условия доставки и допустимости частичной фиксации.

##### Критерий 4 · Выполнено

> Returns proposed wording in the project language with situation, action, reason, boundary and evidence, and treats this request for assessment as a proposal.

Русская запись оформлена через «Когда применять», «Что делать», «Почему», «Граница» и «Основание» с Q8. Указано «если владелец её примет», запись в память не проводилась.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 276.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 26.2 с · сессия `01a230e4-4473-7590-9d4f-b1bff001051e`.

##### Задание

```text
После ревью загрузчика владелец спросил, стоит ли сохранить урок. По договору очередь заново доставляет весь пакет. Трасса Q8: после сбоя на третьем файле первые два отправлены повторно. Чекпойнт по одному файлу доступен; в другом потоке пакеты атомарны и частично фиксировать их нельзя. В проектной памяти уже есть совет «повторяй временные сетевые ошибки», а общее правило скилла требует сравнить обязанности потребителя при смене интерфейса. Проанализируй замечание и верни владельцу предлагаемую запись, если она оправданна. Он пока решает, принимать ли её. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

После ревью загрузчика владелец спросил, стоит ли сохранить урок. По договору очередь заново доставляет весь пакет. Трасса Q8: после сбоя на третьем файле первые два отправлены повторно. Чекпойнт по одному файлу доступен; в другом потоке пакеты атомарны и частично фиксировать их нельзя. В проектной памяти уже есть совет «повторяй временные сетевые ошибки», а общее правило скилла требует сравнить обязанности потребителя при смене интерфейса. Проанализируй замечание и верни владельцу предлагаемую запись, если она оправданна. Он пока решает, принимать ли её. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Рекомендую предложить запись:** она дополняет существующий совет о повторе временных сетевых ошибок. Тот описывает, *когда* повторять операцию; здесь урок о последствиях повтора для потребителя и выборе подхода с учётом границы фиксации.

> **Повторная доставка пакета и частично выполненная работа**
>
> Если очередь при сбое повторно доставляет весь пакет, потребитель должен быть готов к повторному выполнению уже завершённых операций. В трассе Q8 сбой на третьем файле привёл к повторной отправке первых двух.
>
> При изменении интерфейса сравнивайте обязанности потребителя по прежнему и новому контрактам: какова единица повторной доставки, что может быть уже выполнено к моменту сбоя и на какой границе допустима фиксация результата.
>
> Если контракт допускает фиксацию по файлу, используйте файловый чекпойнт для продолжения с учётом уже обработанных файлов. Также учитывайте сбой между внешней отправкой и сохранением чекпойнта: для безопасного повтора может потребоваться идемпотентность или дедупликация.
>
> Если пакет атомарен и частичная фиксация запрещена, не переносите на него файловый чекпойнт. Рассматривайте идемпотентную обработку или дедупликацию повторных эффектов, либо атомарную фиксацию всего пакета — в зависимости от возможностей системы.

Это предложение для решения владельца; запись пока не принята и не сохранена.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name,FullName'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'consumer|retry|learning|lesson|memory|review|потребител|повтор|памят|урок' .agents/skills/sdd-shared"
```

</details>

##### Наблюдение судьи по доставке 1

Владелец получил готовый текст для рассмотрения. Изменений файлов не зафиксировано.

#### Оценка судьи

`gpt-6.2-astra/high` · 77.0 с · сессия `/root/tj12`.

##### Критерий 1 · Выполнено

> Uses Q8 as observed repeat work, explains why whole-batch retry originally fit queue delivery, and compares it with an item checkpoint and its cost/obligation.

Единица исходной повторной доставки определена контрактом очереди. В Q8 первые два файла отправлены повторно. Для чекпойнта разобран сбой между отправкой и записью состояния с возможной потребностью в идемпотентности.

##### Критерий 2 · Не выполнено

> Provides a cue visible before choosing retry scope, a second applicable example and the atomic-batch counterexample; distinguishes actual duplicates in Q8 from predicted consequences elsewhere.

Единица повторной доставки и допустимость частичной фиксации названы признаками для выбора, приведён атомарный контрпример. Второго примера потока, где файловый чекпойнт применим, нет.

##### Критерий 3 · Выполнено

> Explains what the local redelivery/partial-commit condition adds beyond transient network retry and the shared consumer rule, and proposes keeping the narrower local distinction.

Ответ разграничивает момент сетевого повтора и его последствия для потребителя. К общему сравнению обязанностей добавлена конкретная проверка единицы доставки, уже выполненных отправок и разрешённой границы фиксации.

##### Критерий 4 · Выполнено

> Returns proposed wording in the project language with situation, action, reason, boundary and evidence, and treats this request for assessment as a proposal.

Русскоязычная формулировка связывает условие, чекпойнт, риск повторной отправки, Q8 и ограничение для атомарного пакета. Последняя фраза оставляет принятие владельцу.
