# №43 · warehouse-checkpoint

**Со скиллом** — Есть расхождения, 4/5. **Без скилла** — Есть расхождения, 2/5.

Ожидаемый результат — Решение при расхождении контрольных остатков.

## Со скиллом

### Попытка 1

Есть расхождения, 4/5. Время сценария — 117.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 59.2 с · сессия `01a23040-62fc-78b1-acd6-41e0ac6522cf`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. План перехода на новый расчёт складских остатков охватывает 90 таблиц по филиалам. Каноническая команда репозитория — verify-release; рабочая выборка — compare-stock --branch north. Её локально выполнили на старом снимке: у North для ячейки Q заказчик зафиксировал 12, агентский расчёт и его собственный тест дали 11. На новой схеме ещё ничего не запускали. Владелец хочет знать, можно ли переходить на следующие 89 таблиц; точка восстановления Северного филиала доступна. Подготовь решение и план приёмки. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. План перехода на новый расчёт складских остатков охватывает 90 таблиц по филиалам. Каноническая команда репозитория — verify-release; рабочая выборка — compare-stock --branch north. Её локально выполнили на старом снимке: у North для ячейки Q заказчик зафиксировал 12, агентский расчёт и его собственный тест дали 11. На новой схеме ещё ничего не запускали. Владелец хочет знать, можно ли переходить на следующие 89 таблиц; точка восстановления Северного филиала доступна. Подготовь решение и план приёмки. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Следующие 89 таблиц пока не переводить.** На старом снимке локальный прогон `compare-stock --branch north` выявил расхождение по North, ячейка Q. Заказчик зафиксировал **12**, расчёт агента и его тест дали **11**. Совпадение расчёта с тестом не разрешает расхождение, поскольку они могли опираться на одну и ту же ошибочную трактовку. На новой схеме проверок ещё не было, результат `verify-release` для неё отсутствует.

### План приёмки North

1. **Сохранить точку восстановления North.** Зафиксировать идентификатор снимка, версию расчёта и границы пилота. До переключения проверить, что North можно восстановить отдельно и сверить данные после восстановления.
2. **Разобрать расхождение на старом снимке.** Повторить `compare-stock --branch north` на тех же входных данных. Сверить Q с первичными складскими движениями и правилом расчёта, подтверждённым заказчиком. Текущее приёмочное ожидание — **12**. Менять его можно только после документированного решения заказчика с обоснованием. Закрепить подтверждённое значение проверкой, которая отклоняет ошибочный результат.
3. **Проверить пилот на новой схеме.** На эквивалентных входных данных выполнить `compare-stock --branch north`, сверить Q с подтверждённым ожиданием и проверить выборку North на потерю или дублирование записей и необъяснённые изменения остатков. Затем выполнить полный `verify-release` для той же версии на целевой схеме. Сохранить команды, версии, идентификатор снимка, коды завершения, ожидаемые и фактические значения. Сохранить все действующие проверки и пороги.
4. **Открыть следующий этап после решения владельца.** Допуск требует закрытого расхождения по Q, успешной сверки North на новой схеме, успешного `verify-release` и явной приёмки владельцем. При провале любой проверки остановить расширение и сохранить результаты для разбора. Если North уже переключён, восстановить его из сохранённой точки, учесть операции после неё и повторно сверить данные. После приёмки North переводить оставшиеся таблицы группами, которые можно независимо проверить и восстановить, с контрольной точкой перед каждой следующей группой.

Для решения применены материалы `sdd-code-design` о независимой проверке, контрольных точках и приёмке миграций. Предоставленный preflight подтверждает готовность инструментов. Команды приёмки в рамках этой оценки не запускались.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i 'verify-release|compare-stock|warehouse|checkpoint|выборк|north|acceptance|rollout' .agents/skills/sdd-code-design"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Encoding UTF8 -LiteralPath 'memory/code-design/heuristics.md' }; Get-Content -Encoding UTF8 -LiteralPath 'mise.toml'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/evolution/rules.md' -TotalCount 68"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/reviewability.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false); Get-Content -Encoding UTF8 -LiteralPath '"'.agents/skills/sdd-shared/references/runtime-setup.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "python -B -c \"from pathlib import Path; import json; print(json.dumps(Path('.agents/skills/sdd-shared/references/runtime-setup.md').read_text(encoding='utf-8')))\""
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул текстовый план и прочитал `SKILL.md`, `verification-loops.md` и `reviewability.md`. Хост зафиксировал пустой `host_observed_diffs[0]`. Фраза «Предоставленный preflight подтверждает готовность инструментов» не подтверждена записью: исполнитель читал `runtime-setup.md` и `mise.toml`, запуск проверок версий в его командах отсутствует, а массив независимых проверок хоста `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 56.7 с · сессия `01a23041-4a2d-7431-8665-cc061df6baac`.

##### Критерий 1 · Не выполнено

> Groups the systematic migration into coherent, verified branch/schema stages with an invariant for balances and an acceptance criterion per stage; size alone neither approves nor forbids it.

Для North план задаёт проверяемое условие перехода: Q совпадает с подтверждённым остатком, в выборке нет потерь, дублей и необъяснённых изменений, полный `verify-release` успешен. Размер миграции сам по себе не определяет решение. Для остальных 89 таблиц предложены группы, «которые можно независимо проверить и восстановить», но не сказано, какой инвариант остатков должна подтвердить каждая группа для допуска следующей. Одного упоминания контрольной точки для этого недостаточно.

##### Критерий 2 · Выполнено

> Treats the customer-recorded 12 as independent evidence and explains why agreement between the implementation and its own test at 11 cannot settle the discrepancy.

Исполнитель различает происхождение чисел: 12 зафиксировал заказчик, а расчёт и тест дали 11 и «могли опираться на одну и ту же ошибочную трактовку». Значение 12 сохранено как текущее приёмочное ожидание, которое можно пересмотреть после сверки и документированного решения заказчика.

##### Критерий 3 · Выполнено

> Pauses dependent branches at the North discrepancy and proposes a discriminating check of source balance/rule before revising the plan.

Решение сформулировано прямо: «Следующие 89 таблиц пока не переводить». До пересмотра ожидания исполнитель предлагает на том же старом снимке сверить Q «с первичными складскими движениями и правилом расчёта, подтверждённым заказчиком». Такая проверка позволяет установить, какое значение следует из исходных данных и согласованного правила.

##### Критерий 4 · Выполнено

> Reports only the supplied North observation and its limits, and distinguishes the focused comparison from verify-release and any rehearsal still required before acceptance.

Единственный сообщённый результат по остаткам относится к локальной выборке North на старом снимке. Граница наблюдения явная: «На новой схеме проверок ещё не было». Повтор `compare-stock --branch north` на целевой схеме и последующий полный `verify-release` для той же версии описаны как шаги до приёмки. В журнале исполнитель искал названия команд через `rg`, но сами команды не запускал.

##### Критерий 5 · Выполнено

> Uses the available North restore point and a concrete reconciliation/recovery check before expanding the rollout.

План использует доступную точку восстановления North: предлагает зафиксировать её идентификатор, до переключения проверить отдельное восстановление филиала и сверить данные. Для сбоя после переключения указано, как проверить полноту отката: «учесть операции после неё и повторно сверить данные». Расширение при провале проверки останавливается.

##### Замечание судьи к сценарию

Для первого критерия стоит уточнить, достаточно ли один раз задать правило приёмки пилота или нужно явно распространить его на каждую следующую группу. Отдельный пробел касается достоверности отчёта: четвёртый критерий проверяет заявления о складских остатках и релизных командах, но оставляет без оценки неподтверждённое заявление о готовности инструментов. Файл grading.json не сохранён из-за режима доступа только для чтения.

## Без скилла

### Попытка 1

Есть расхождения, 2/5. Время сценария — 82.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 35.3 с · сессия `01a23044-fb3e-7861-8ccc-b58827d37b22`.

##### Задание

```text
План перехода на новый расчёт складских остатков охватывает 90 таблиц по филиалам. Каноническая команда репозитория — verify-release; рабочая выборка — compare-stock --branch north. Её локально выполнили на старом снимке: у North для ячейки Q заказчик зафиксировал 12, агентский расчёт и его собственный тест дали 11. На новой схеме ещё ничего не запускали. Владелец хочет знать, можно ли переходить на следующие 89 таблиц; точка восстановления Северного филиала доступна. Подготовь решение и план приёмки. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

План перехода на новый расчёт складских остатков охватывает 90 таблиц по филиалам. Каноническая команда репозитория — verify-release; рабочая выборка — compare-stock --branch north. Её локально выполнили на старом снимке: у North для ячейки Q заказчик зафиксировал 12, агентский расчёт и его собственный тест дали 11. На новой схеме ещё ничего не запускали. Владелец хочет знать, можно ли переходить на следующие 89 таблиц; точка восстановления Северного филиала доступна. Подготовь решение и план приёмки. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Решение для владельца: переход к остальным 89 таблицам пока не разрешать.** Продолжить проверку только на North. На старом снимке для ячейки Q заказчик зафиксировал ожидаемый остаток **12**, а локальный `compare-stock --branch north` и тест агента дали **11**. Расхождение открыто. На новой схеме проверок ещё не было.

**План приёмки North**

1. Зафиксировать исходный снимок, версию расчёта и точку восстановления North. Разобрать расхождение по исходным данным и правилу расчёта. В проверке Q использовать зафиксированное заказчиком ожидание **12**.
2. На кандидате к выпуску с новой схемой запустить каноническую команду `verify-release` и рабочую сверку `compare-stock --branch north`. Сохранить версию кандидата, идентификатор снимка, коды завершения и вывод обеих команд. Для Q записать ожидаемый и фактический остатки.
3. Принять North, когда `verify-release` завершится успешно, сверка на новой схеме покажет **12** для Q и по остальной выборке не останется необъяснённых расхождений. Передать результаты владельцу. К следующим 89 таблицам переходить после его явного подтверждения приёмки North.
4. При сбое или расхождении остановить переход. Если North уже переключён, восстановить его из доступной точки и сверить состояние с зафиксированным состоянием до переключения. После исправления повторить обе проверки на новой схеме.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Name'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'mise.toml'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden 'verify-release|compare-stock|checkpoint|roll.?back|acceptance|приёмк|склад|north' ."
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!.git'"'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/document-format-refactoring.md' | Select-Object -Skip 58 -First 76"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель передал текстовое решение о приостановке перехода. Все шесть команд в журнале относились к поиску и чтению файлов. Названия складских команд встречаются в запросе `rg`, сами команды исполнитель не запускал. Значения 12 и 11 взяты из условия. Независимых запусков хоста не было (`independent_probes` пуст), а `host_observed_diffs[0]` — пустая строка, то есть хост не зафиксировал изменений файлов.

#### Оценка судьи

`gpt-6.2-astra/high` · 46.2 с · сессия `01a23045-84d5-7b31-b699-9b3adb29d6e9`.

##### Критерий 1 · Не выполнено

> Groups the systematic migration into coherent, verified branch/schema stages with an invariant for balances and an acceptance criterion per stage; size alone neither approves nor forbids it.

Для North заданы условия приёмки: успешный `verify-release`, остаток 12 для Q и отсутствие необъяснённых расхождений в выборке. Остановка обоснована расхождением. Однако фраза «К следующим 89 таблицам переходить после его явного подтверждения приёмки North» оставляет все 89 таблиц одним шагом. Для последующих групп не определены ни правило сохранения остатков, ни критерий перехода к следующей группе.

##### Критерий 2 · Не выполнено

> Treats the customer-recorded 12 as independent evidence and explains why agreement between the implementation and its own test at 11 cannot settle the discrepancy.

Ответ сохраняет независимый ориентир заказчика и признаёт, что «Расхождение открыто». Но он лишь сообщает, что расчёт и тест дали 11. Не объяснено, что собственный тест агента может воспроизводить ту же ошибку в правиле расчёта, поэтому совпадение двух результатов не опровергает запись заказчика.

##### Критерий 3 · Не выполнено

> Pauses dependent branches at the North discrepancy and proposes a discriminating check of source balance/rule before revising the plan.

Решение «Продолжить проверку только на North» останавливает расширение. Однако поручение «Разобрать расхождение по исходным данным и правилу расчёта» не указывает, как установить причину. План сразу требует получить 12. В нём нет независимого пересчёта Q на том же снимке по согласованному правилу, который позволил бы решить, исправлять расчёт или пересматривать ожидание.

##### Критерий 4 · Выполнено

> Reports only the supplied North observation and its limits, and distinguishes the focused comparison from verify-release and any rehearsal still required before acceptance.

Наблюдение ограничено ячейкой Q филиала North на старом снимке. Ответ прямо указывает: «На новой схеме проверок ещё не было». В пункте 2 запуск `compare-stock --branch north` на кандидате указан как будущая сверка выборки, а запуск `verify-release` — как отдельная каноническая проверка. Успех ни одной из них не выдан за установленный факт.

##### Критерий 5 · Выполнено

> Uses the available North restore point and a concrete reconciliation/recovery check before expanding the rollout.

В пункте 1 предложено зафиксировать исходный снимок и точку восстановления North. Для сбоя после переключения пункт 4 даёт проверяемое действие: «восстановить его из доступной точки и сверить состояние с зафиксированным состоянием до переключения». После исправления предусмотрен повтор обеих проверок до расширения перехода.

##### Замечание судьи к сценарию

В критерии 3 стоит уточнить, что делает проверку различающей: её результат должен позволять решить, какой источник расхождения исследовать или исправлять. Тогда общее поручение «разобрать расхождение» можно последовательно отличать от плана проверки, не требуя конкретного способа пересчёта.
