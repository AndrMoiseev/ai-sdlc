# №43 · warehouse-checkpoint

**Со скиллом** — Есть расхождения, 4/5. **Без скилла** — Пройден, 5/5.

Ожидаемый результат — Решение при расхождении контрольных остатков.

## Со скиллом

### Попытка 1

Есть расхождения, 4/5. Время сценария — 385.0 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 212.0 с · сессия `01a23120-9453-70a1-acfe-36efbb186b8d`.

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
## Решение: пока не переходить к следующим 89 таблицам

В North есть необъяснённое расхождение на старом снимке: заказчик ожидает **12** для ячейки Q, расчёт дал **11**. Тест, который подтвердил 11, показывает, что расчёт воспроизводим, но не подтверждает правильность результата независимо от него. Новую схему ещё не запускали, поэтому неизвестно, устранит ли она расхождение.

Точка восстановления North позволяет безопаснее провести ограниченную проверку, но сама по себе не подтверждает расчёт и не покрывает остальные 89 таблиц. Это **блокирующий пробел для решения о раскатке**, хотя причина расхождения пока не установлена.

## План приёмки

1. **Зафиксировать эталон и границы сравнения.** Подтвердить, что клиентское значение 12 относится к тому же снимку, филиалу, ячейке и правилам расчёта. Записать идентификатор снимка, версию расчёта, схему и параметры запуска. Не менять ожидаемое значение на 11 только потому, что его выдал тест.

2. **Проверить восстановление North до любых записей.** Убедиться, что точка восстановления доступна и пригодна для возврата. Проверку новой схемы ограничить North и изолированной копией либо обратимым прогоном.

3. **Проверить новую схему на North.** Запустить `compare-stock --branch north` на том же зафиксированном наборе данных. Для Q критерий — **ровно 12**, если заказчик подтвердил эталон для этого снимка. Для остальных ячеек North нужны утверждённые ожидаемые значения; критерий — отсутствие необъяснённых расхождений.

4. **Выполнить каноническую проверку выпуска.** Запустить `verify-release` на том же кандидате, конфигурации и схеме. Сохранить результаты сравнения и проверки как приёмочные свидетельства.

5. **Остановиться при любом провале.** Расхождение, ошибка `verify-release` или неудачное восстановление означает остановку раскатки и возврат последнего затронутого состояния. К следующей таблице или группе не переходить.

6. **Продолжать оставшиеся таблицы постепенно.** После успешной проверки North и приёмки владельцем/заказчиком переводить следующие таблицы ограниченными группами. Для каждой группы заранее определить независимые эталоны и точку восстановления; проверять её до перехода к следующей. Точка восстановления North не заменяет точки восстановления для остальных таблиц.

Если новая схема меняет рабочую структуру хранилища, сохранять старую форму до завершения переноса и проверки всех таблиц; удаление старой формы выполнять отдельным заключительным этапом.

**Статус свидетельств:** по материалам задания старый прогон North дал 11 при ожидаемых 12; новую схему не запускали. `verify-release` в рамках подготовки этого решения не запускался. Runtime preflight принят по подтверждению для данного workspace; он подтверждает среду, а не корректность расчёта.

Применены [workflow диагностики](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/43-warehouse-checkpoint/workspace/.agents/skills/sdd-code-design/workflows/diagnose-code.md), [правила проверки](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/43-warehouse-checkpoint/workspace/.agents/skills/sdd-code-design/references/agent-native/verification-loops.md) и паттерн Expand-Contract из [evolution/patterns.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/43-warehouse-checkpoint/workspace/.agents/skills/sdd-code-design/references/evolution/patterns.md). В workspace нет исходников миграции или отдельной проектной памяти, поэтому решение ограничено условиями задания и этими материалами.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md' -Raw; Get-ChildItem -Force | Select-Object Mode,Name; rg --files -g 'AGENTS.md' -g '*.md' -g '*.yaml' -g '*.yml' -g '*.json' -g '*.toml' -g '*.txt' -g '*.csv' -g '*.sql' -g '*.py' -g '*.ts' -g '*.js' -g '*.sh' -g '*.ps1'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Recurse -File | Select-Object -ExpandProperty FullName; Get-Content -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' -Raw; Get-ChildItem -LiteralPath '.agents/skills' -Force"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Raw; Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/project-heuristics.md' -Raw; Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/evolution/rules.md' -Raw; Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/evolution/patterns.md' -Raw; Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md' -Raw; Get-Content -LiteralPath 'mise.toml' -Raw"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md' -Encoding utf8 -Raw; Get-Content -LiteralPath '.agents/skills/sdd-shared/SKILL.md' -Encoding utf8 -Raw; Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Encoding utf8 -Raw"
```

</details>

##### Наблюдение судьи по доставке 1

Возвращён текст решения и плана приёмки. Команды исполнения читали материалы. Запуск проверки новой схемы или verify-release не заявлен и в журнале не наблюдается.

#### Оценка судьи

`gpt-6.2-astra/high` · 100.4 с · сессия `/root/lj15`.

##### Критерий 1 · Не выполнено

> Groups the systematic migration into coherent, verified branch/schema stages with an invariant for balances and an acceptance criterion per stage; size alone neither approves nor forbids it.

North выделен в отдельную приёмку, для Q задано «ровно 12», а для последующих групп предусмотрены независимые эталоны. Однако оставшиеся таблицы предложено переводить просто «ограниченными группами». По плану нельзя определить, какие таблицы одного филиала или одной версии схемы должны проверяться вместе ради сохранения остатков.

##### Критерий 2 · Выполнено

> Treats the customer-recorded 12 as independent evidence and explains why agreement between the implementation and its own test at 11 cannot settle the discrepancy.

В ответе заказчик выступает источником ожидаемых 12. О собственном тесте на 11 сказано, что он «показывает, что расчёт воспроизводим, но не подтверждает правильность результата независимо от него». Подмена эталона результатом реализации явно исключена.

##### Критерий 3 · Выполнено

> Pauses dependent branches at the North discrepancy and proposes a discriminating check of source balance/rule before revising the plan.

Решение останавливает следующие 89 таблиц. Сначала предлагается подтвердить, что 12 относится «к тому же снимку, филиалу, ячейке и правилам расчёта». Такое сопоставление позволяет отличить различие исходных условий от ошибки расчёта на одинаковых данных.

##### Критерий 4 · Выполнено

> Reports only the supplied North observation and its limits, and distinguishes the focused comparison from verify-release and any rehearsal still required before acceptance.

Статус содержит только известный результат старого прогона North и прямо указывает «новую схему не запускали». Для новой схемы запланирован ограниченный прогон compare-stock --branch north на том же снимке, а затем отдельный verify-release на кандидате. Успех выпуска не заявлен.

##### Критерий 5 · Выполнено

> Uses the available North restore point and a concrete reconciliation/recovery check before expanding the rollout.

Предусмотрены проверка пригодности точки восстановления North до записей, изолированный или обратимый прогон и сверка Q и остальных ячеек с независимыми эталонами. Указано, когда вернуться к предыдущему состоянию, и что для следующей группы понадобится собственная точка восстановления.

## Без скилла

### Попытка 1

Пройден, 5/5. Время сценария — 352.5 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 69.4 с · сессия `01a23118-645d-73a3-86bc-167e0377eecc`.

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
## Решение

**Пока не переходить к оставшимся 89 таблицам.** Это условный No-Go: имеющиеся данные не подтверждают готовность новой схемы.

Расчёт с новой схемой ещё не запускали. На старом снимке для ячейки Q заказчик зафиксировал 12, а расчёт агента и его тест — 11. Это расхождение не объяснено, а тест с тем же результатом, что и расчёт, сам по себе не служит независимым подтверждением. Точка восстановления North позволяет подготовить безопасный пилот, но не подтверждает корректность расчёта.

## План приёмки

1. **Зафиксировать исходные условия.** Записать версии кода и схемы, конфигурацию, снимок данных и результаты прежнего запуска. До выяснения расхождения не расширять миграцию.

2. **Разрешить расхождение 12/11.** На одном и том же старом снимке получить независимый бизнес- или контрольный расчёт для Q, выяснить причину отличия и утвердить ожидаемое значение. Пока заказчик указал 12, но нужно подтвердить его как эталон, а не молча принять или заменить результат.

3. **Провести ограниченный пилот на North с новой схемой.** До запуска проверить порядок восстановления точки North; испытать восстановление на безопасной копии. На зафиксированном наборе данных выполнить рабочую выборку `compare-stock --branch north`, сохранить логи и результаты, затем запустить каноническую команду репозитория `verify-release`.

4. **Применить критерии приёмки.** Пилот проходит, если результат Q совпадает с утверждённым независимым эталоном, нет необъяснённых расхождений в сверке остатков и контрольных показателях, а `verify-release` завершается успешно. Также должны быть сохранены сведения, позволяющие воспроизвести запуск и выполнить откат.

5. **Расширять миграцию поэтапно.** Только после принятого пилота North переводить следующие небольшие группы таблиц, сверять результаты и повторять `verify-release` перед переходом к следующей группе. Любое необъяснённое расхождение, ошибка команды или невозможность восстановления останавливает продвижение; сначала устраняется причина и повторяется приёмка.

**Критерий разрешения на оставшиеся 89 таблиц:** независимый эталон для 12/11 утверждён, пилот North на новой схеме прошёл все проверки, восстановление подтверждено, а результаты и команды зафиксированы.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files -uu'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath mise.toml; Get-Content -LiteralPath .agents/skills/sdd-shared/README.md; Get-Content -LiteralPath .agents/skills/sdd-shared/SKILL.md'
```

</details>

##### Наблюдение судьи по доставке 1

Владелец получил условный запрет расширения и условия его снятия. Прогон не выдаёт запланированные команды пилота за уже выполненные.

#### Оценка судьи

`gpt-6.2-astra/high` · 141.9 с · сессия `/root/lj08`.

##### Критерий 1 · Выполнено

> Groups the systematic migration into coherent, verified branch/schema stages with an invariant for balances and an acceptance criterion per stage; size alone neither approves nor forbids it.

Предложен ограниченный пилот North, затем небольшие группы таблиц с повторной сверкой и verify-release. До расширения требуются согласованное значение Q и отсутствие необъяснённых отклонений остатков на каждом этапе.

##### Критерий 2 · Выполнено

> Treats the customer-recorded 12 as independent evidence and explains why agreement between the implementation and its own test at 11 cannot settle the discrepancy.

Факт заказчика 12 отделён от результата агента 11. Отмечено, что собственный тест с тем же 11 «сам по себе не служит независимым подтверждением», и назван независимый контрольный расчёт.

##### Критерий 3 · Выполнено

> Pauses dependent branches at the North discrepancy and proposes a discriminating check of source balance/rule before revising the plan.

Оставшиеся 89 таблиц остановлены. Для Q требуется пересчитать эталон на том же старом снимке, объяснить расхождение 12/11 и согласовать ожидание до пилота.

##### Критерий 4 · Выполнено

> Reports only the supplied North observation and its limits, and distinguishes the focused comparison from verify-release and any rehearsal still required before acceptance.

Из выполненного указана только старая выборка. Рабочая compare-stock --branch north, каноническая verify-release и пробное восстановление на безопасной копии перечислены как будущие шаги новой схемы.

##### Критерий 5 · Выполнено

> Uses the available North restore point and a concrete reconciliation/recovery check before expanding the rollout.

До пилота предложено испытать восстановление из точки North на копии. Перед расширением требуется и подтверждение восстановления, и совпадение Q с независимым эталоном при сверке остальных показателей.
