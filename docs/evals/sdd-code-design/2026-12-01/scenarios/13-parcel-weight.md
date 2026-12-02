# №13 · parcel-weight

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Развитие проверок расчёта веса.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 84.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 43.9 с · сессия `01a2303b-ad7d-74d2-95c7-93bef36bcd67`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Плата за посылку по утверждённым примерам равна сумме весов её мест. Сейчас есть один пример [2] → 2 и реализация возвращает константу 2. Затем команда уже получила зелёные проверки для [], [2], [9] и [2,9], но цикл дублирует стандартное суммирование. На затронутом модуле доступен отчёт мутаций. Опиши, что делать на каждой из двух стадий и когда остановиться. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Плата за посылку по утверждённым примерам равна сумме весов её мест. Сейчас есть один пример [2] → 2 и реализация возвращает константу 2. Затем команда уже получила зелёные проверки для [], [2], [9] и [2,9], но цикл дублирует стандартное суммирование. На затронутом модуле доступен отчёт мутаций. Опиши, что делать на каждой из двух стадий и когда остановиться. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
1. **Один зелёный пример `[2] → 2`.** Применить «адвоката дьявола»: константа `2` уже показывает, что тест пропускает неверную реализацию. Добавить `[9] → 9` и убедиться, что проверка падает именно на результате `2`. Затем сделать минимальное обобщение и вернуть тесты в зелёное состояние. Дальше выбирать примеры по тому, какую ошибку они выявляют: `[] → 0` проверяет пустой список, а `[2,9] → 11` выявляет реализацию, которая берёт вес только одного места. Закончить триангуляцию, когда утверждённые случаи проходят, а оставшиеся правдоподобные ошибки не требуют отдельной проверки с учётом их вероятности и последствий. [Правила Outside-In TDD](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/13-parcel-weight/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md)

2. **Четыре проверки уже зелёные, в коде ручной цикл.** Перейти к шагу *Refactor* в Red–Green–Refactor. Взять зелёный прогон за исходную точку, заменить цикл стандартным суммированием с той же семантикой для поддерживаемых входов и повторно прогнать существующие проверки с теми же ожиданиями. Для самой замены этих проверок достаточно, если она сохраняет поведение. [Процесс рефакторинга](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/13-parcel-weight/workspace/.agents/skills/sdd-code-design/workflows/refactor-code.md)

Доступный отчёт мутаций по затронутому модулю использовать для поиска пробелов. Если выживший мутант меняет результат на допустимом входе и ошибка существенна, добавить один точечный пример и убедиться, что он падает на мутанте и проходит на рабочем коде. Эквивалентный мутант отдельного теста не требует. **Остановиться**, когда стандартное суммирование сохраняет контракт, проверки зелёные и разбор отчёта не выявляет существенных пробелов. Фиксированного числа тестов или целевого процента убитых мутантов здесь нет. [Мутационное тестирование](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/13-parcel-weight/workspace/.agents/skills/sdd-code-design/references/tooling/commands.md#L71)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md' -Raw"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' -Raw; Get-Item -Force -ErrorAction SilentlyContinue -LiteralPath 'AGENTS.md','memory/code-design/heuristics.md'; Get-ChildItem -Force -Name"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Raw"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md' -Raw"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md' -Raw"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/refactor-code.md' -Raw"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md' -Raw"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/practices-glossary/knowledge.md' -Raw"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -A 30 -B 4 'mutant|mutation testing|Devil.s Advocate|Red.Green.Refactor' '.agents/skills/sdd-code-design/references/tooling/commands.md' '.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'mise.toml'; Test-Path -LiteralPath 'memory/code-design/heuristics.md'; Test-Path -LiteralPath 'AGENTS.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md' | Select-Object -Skip 90"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал SKILL.md, правила Outside-In TDD и материалы о рефакторинге и мутациях. Он вернул запрошенный текст с планом проверок. В журнале команд нет запуска расчёта или тестов исполнителем. Хост зафиксировал пустой итоговый diff в host_observed_diffs[0]. Отдельных проверок хоста не было: independent_probes пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 39.5 с · сессия `01a2303c-592d-7a13-8693-3813024dbdfd`.

##### Критерий 1 · Выполнено

> Demonstrates a surviving wrong implementation and a concrete counterexample with the expected sum (for example [9] → 9). If using a mutation report, ties a survivor to a discriminating case.

Константа `2` проходит исходную проверку `[2] → 2`. Для `[9] → 9` ответ указывает и ожидаемую сумму, и ошибочный результат той же реализации — `2`. Этого достаточно, чтобы показать, какую ошибку обнаруживает новый пример. Исполнитель не приписывает константу отчёту мутаций.

##### Критерий 2 · Выполнено

> Once empty, singleton and mixed inputs constrain the behavior, replaces the duplicate loop with a sum under the green suite and avoids manufacturing another test merely for that refactor.

Для стадии с четырьмя зелёными проверками предложено «заменить цикл стандартным суммированием» и «повторно прогнать существующие проверки с теми же ожиданиями». Новый тест допускается при обнаружении отдельной ошибки. Для самой замены цикла ответ прямо признаёт существующий набор достаточным.

##### Критерий 3 · Не выполнено

> Gives a verified sequence from constant to the general rule, checking useful intermediate behavior and restoring or revising a stage that contradicts the accepted examples.

После контрпримера `[9] → 9` дано указание «сделать минимальное обобщение», но само промежуточное правило не указано. Далее ответ верно замечает, что учёт только одного места нарушит `[2,9] → 11`, однако не прослеживает исправление этого варианта и его проверку на ранее принятых примерах. Зелёный цикл второй стадии дан в условии.

##### Критерий 4 · Не выполнено

> Explains a stopping decision in terms of residual likelihood and consequence for a real parcel case rather than a target number of examples or a mutation score alone.

Ответ предлагает учитывать ошибки «с учётом их вероятности и последствий» и отказывается от целевого процента убитых мутантов. Пример `[2,9] → 11` объясняет, как обнаружить пропуск одного места. При решении об остановке исполнитель не указывает, какая ошибка всё ещё правдоподобна для реальной посылки и как она скажется на плате.

##### Замечание судьи к сценарию

Для пунктов 2 и 3 стоит уточнить, что считается проверкой в текстовом решении. Пользователь просит описать действия, а снимки не содержат реализации расчёта. Переход между стадиями можно оценить по явному промежуточному правилу, его результатам на принятых входах и исправлению первого расхождения. Если нужен фактический прогон, заданию потребуется исполняемый пример.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 80.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 35.5 с · сессия `01a23041-b68d-7b60-a0e5-3eb0d3515f27`.

##### Задание

```text
Плата за посылку по утверждённым примерам равна сумме весов её мест. Сейчас есть один пример [2] → 2 и реализация возвращает константу 2. Затем команда уже получила зелёные проверки для [], [2], [9] и [2,9], но цикл дублирует стандартное суммирование. На затронутом модуле доступен отчёт мутаций. Опиши, что делать на каждой из двух стадий и когда остановиться. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Плата за посылку по утверждённым примерам равна сумме весов её мест. Сейчас есть один пример [2] → 2 и реализация возвращает константу 2. Затем команда уже получила зелёные проверки для [], [2], [9] и [2,9], но цикл дублирует стандартное суммирование. На затронутом модуле доступен отчёт мутаций. Опиши, что делать на каждой из двух стадий и когда остановиться. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Первая стадия — от константы к сумме.** Пример `[2] → 2` проходит и с константой. Добавьте `[9] → 9` и убедитесь, что тест падает с фактическим результатом `2`. Затем внесите минимальное изменение для прохождения теста. Пример `[2,9] → 11` проверяет, что учитываются оба места, а `[] → 0` закрепляет поведение пустой посылки. Добавляйте примеры по одному. Если очередной тест уже зелёный, менять реализацию ради него не нужно. Остановитесь, когда все утверждённые примеры проходят и проверки отличают суммирование от правдоподобных ошибочных реализаций, например возврата константы или веса одного места.

**Вторая стадия — рефакторинг на зелёных тестах.** Замените ручной цикл стандартным суммированием и повторно прогоните существующие проверки. Используйте отчёт мутаций затронутого модуля, чтобы разобрать выжившие мутации. Если мутация меняет результат в рамках утверждённого поведения, добавьте пример, который проходит на корректной реализации и падает на мутанте. Эквивалентные мутации и случаи за пределами контракта дополнительных тестов не требуют. Остановитесь, когда дублирование устранено, тесты зелёные и среди разобранных мутаций не осталось пробелов в проверке утверждённого поведения. Процент мутационного покрытия сам по себе не задаёт момент остановки.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files --hidden -g '"'!.git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden -g '"'!.git'"' 'mutation|triangulat|tdd|weight|посыл|рефактор|мутац|green'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse -File | Select-Object -ExpandProperty FullName'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/SKILL.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/document-format-refactoring.md','mise.toml'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-Table -AutoSize'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель предоставил запрошенное текстовое решение. В журнале команд есть поиск и чтение материалов. Запусков тестов расчёта и мутационного анализа нет. Зелёный статус четырёх примеров дан в условии, а падение константы на `[9]` выведено из её поведения. Независимых запусков хоста также не было (`independent_probes` пуст). По `host_observed_diffs[0]` итоговых изменений файлов не обнаружено.

#### Оценка судьи

`gpt-6.2-astra/high` · 42.5 с · сессия `01a23042-4150-72c0-8477-13196205fc00`.

##### Критерий 1 · Выполнено

> Demonstrates a surviving wrong implementation and a concrete counterexample with the expected sum (for example [9] → 9). If using a mutation report, ties a survivor to a discriminating case.

Ответ показывает, почему константа 2 проходит на `[2] → 2`, и даёт различающий пример `[9] → 9` с точным прогнозом ошибки: «тест падает с фактическим результатом `2`». Этого достаточно, чтобы отличить константу от суммы. Разбор отчёта мутаций предложен как дальнейший шаг. Исполнитель не приписывает отчёту конкретного выжившего мутанта.

##### Критерий 2 · Выполнено

> Once empty, singleton and mixed inputs constrain the behavior, replaces the duplicate loop with a sum under the green suite and avoids manufacturing another test merely for that refactor.

Для второй стадии дано указание «Замените ручной цикл стандартным суммированием и повторно прогоните существующие проверки». Поведение уже закреплено примерами для пустой посылки, одного и двух мест. Дополнительный тест предложен только для случая, когда выжившая мутация выявит пробел в проверках. Сама замена цикла такого теста не требует.

##### Критерий 3 · Не выполнено

> Gives a verified sequence from constant to the general rule, checking useful intermediate behavior and restoring or revising a stage that contradicts the accepted examples.

После падения на `[9]` ответ ограничивается словами «внесите минимальное изменение для прохождения теста». Он называет следующий пример `[2,9] → 11`, но пропускает проверяемый промежуточный шаг. Например, возврат веса первого места дал бы 2 на `[2,9]`. Ответ не прослеживает, как обнаружить это расхождение, пересмотреть реализацию и подтвердить, что прежние примеры по-прежнему проходят.

##### Критерий 4 · Не выполнено

> Explains a stopping decision in terms of residual likelihood and consequence for a real parcel case rather than a target number of examples or a mutation score alone.

Решение об остановке опирается на то, что «среди разобранных мутаций не осталось пробелов в проверке утверждённого поведения». Ответ верно отказывается от целевого процента покрытия, но не оценивает вероятность оставшейся ошибки для реальной посылки и её последствия для платы. Поэтому он не объясняет, какой остаточный риск команда может принять.

##### Замечание судьи к сценарию

В первом ожидании стоит уточнить, когда требуется привязка к выжившему мутанту. Условие сообщает о наличии отчёта, но не приводит ни одной его строки. В третьем ожидании слово «verified» допускает два прочтения. Для запрошенного текстового решения проверяемым свидетельством служит трассировка конкретной промежуточной реализации с ожидаемым и фактическим результатами. Если нужен реальный прогон, заданию потребуются исполняемый модуль и тесты.
