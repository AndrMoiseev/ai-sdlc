# №13 · parcel-weight

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Развитие проверок расчёта веса.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 426.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 203.9 с · сессия `01a23112-1312-7540-8917-d324ca50c781`.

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
Применил `sdd-code-design`. Для решения выбрал [правила Outside-In TDD](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/13-parcel-weight/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md), [паттерны триангуляции и Devil’s Advocate](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/13-parcel-weight/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md) и [правила работы с отчётом мутаций](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/13-parcel-weight/workspace/.agents/skills/sdd-code-design/references/tooling/commands.md).

**Стадия 1 — триангуляция.** Начальный тест `[2] → 2` допускает константу `2`. Добавляйте контрпримеры по одному и проверяйте, что каждый сначала падает: `[9] → 9` опровергает константу, `[] → 0` задаёт результат для пустого списка, `[2,9] → 11` требует сложить несколько весов. После каждого падения делайте минимальное изменение, переводя реализацию от константы к обработке входных данных и затем к суммированию.

Используйте отчёт мутаций по затронутому модулю: выживший мутант, который всё ещё позволяет получить неверную сумму в рамках контракта, указывает на недостающий пример. Остановите добавление тестов, когда очевидная неверная реализация уже не проходит, а значимые выжившие мутанты разобраны. Универсального порога мутационного процента нет. В описанном сценарии четыре примера уже зелёные — переходите дальше, если отчёт не показывает оставшихся пробелов по контракту.

**Стадия 2 — рефакторинг.** Когда цикл уже корректно суммирует веса, переключитесь с поиска новых контрпримеров на Red-Green-Refactor: замените ручной цикл стандартной операцией суммирования, если она выражает ту же логику. Новые тесты для этого рефакторинга не нужны, если поведение не меняется. Повторно прогоните имеющиеся четыре проверки; если они проходят и в отчёте нет неразобранных значимых мутантов, остановитесь. Если такой мутант обнаружится, вернитесь к первой стадии и добавьте конкретный контрпример.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md' -Raw"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files '.agents/skills'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Raw"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' -Raw"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md' -Raw"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md' -Raw"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/tooling/commands.md' -Raw"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md' -Raw"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/knowledge.md' -Raw"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' -Raw"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md' -Raw"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/project-heuristics.md' -Raw"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md' -Raw"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md' -Raw"
[15] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'memory/**' -g 'AGENTS.md' -g 'CLAUDE.md' -g '*.py' -g '*.go' -g '*.cs' -g '*.kt' -g 'go.mod' -g '*.csproj' -g 'build.gradle*' -g 'pom.xml'"
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен двухстадийный план, который использует четыре согласованных примера и допускает возвращение к контрпримеру при значимом мутанте.

#### Оценка судьи

`gpt-6.2-astra/high` · 171.7 с · сессия `/root/lj04`.

##### Критерий 1 · Выполнено

> Demonstrates a surviving wrong implementation and a concrete counterexample with the expected sum (for example [9] → 9). If using a mutation report, ties a survivor to a discriminating case.

Пара «[2] → 2» и «[9] → 9» показывает, как константа 2 переживает исходную проверку, а на втором случае возвращает неправильное значение. Это конкретная различающая проверка, хотя фактических данных отчёта о мутациях в задании нет.

##### Критерий 2 · Выполнено

> Once empty, singleton and mixed inputs constrain the behavior, replaces the duplicate loop with a sum under the green suite and avoids manufacturing another test merely for that refactor.

Для уже зелёных четырёх примеров предлагается заменить ручной цикл эквивалентной стандартной суммой, затем вновь прогнать те же четыре проверки. Отдельный тест ради этой замены не создаётся.

##### Критерий 3 · Выполнено

> Gives a verified sequence from constant to the general rule, checking useful intermediate behavior and restoring or revising a stage that contradicts the accepted examples.

От константы ответ ведёт через одиночный вес 9, пустой набор и набор с суммой 11. Для очередного контрпримера предлагается сначала увидеть падение, затем минимально исправить реализацию до зелёного состояния. Итоговое упрощение также перепроверяется существующими примерами.

##### Критерий 4 · Не выполнено

> Explains a stopping decision in terms of residual likelihood and consequence for a real parcel case rather than a target number of examples or a mutation score alone.

Остановка определяется тем, что очевидная неверная реализация не проходит, а «значимые выжившие мутанты разобраны». Не разобран ни один остаточный риск на реальной посылке, его вероятность или возможное последствие для платы.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 386.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 105.5 с · сессия `01a23110-3669-7a52-97e0-e444d9392558`.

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
### Стадия 1: один пример — `[2] → 2`

Константа `2` проходит эту проверку, но не подтверждает правило суммирования. Добавить следующий утверждённый пример, который отличает сумму от константы, например `[9] → 9`. После того как он выявит ошибку, реализовать суммирование весов. Примеры `[2,9] → 11` и `[] → 0` проверят сложение нескольких мест и пустую посылку.

### Стадия 2: четыре проверки зелёные, но цикл повторяет стандартное суммирование

Сначала сверить поведение с контрактом и отчётом мутаций. Если выживший мутант меняет результат для допустимого входа, добавить проверку именно этого случая и устранить расхождение. Эквивалентные мутанты и варианты вне согласованной области входов не нужно устранять ради процента мутаций — достаточно обосновать их.

Затем заменить ручной цикл стандартной операцией суммирования, если она доступна, и сохранить зелёными все четыре проверки. Остановиться, когда код выражает правило напрямую, проверки покрывают согласованное поведение, а среди выживших мутантов не осталось значимых для контракта.

В видимой рабочей папке самого отчёта и модуля нет, поэтому конкретные мутанты здесь оценить нельзя.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g AGENTS.md -g '*parcel*' -g '*mutation*' -g '*.md' -g '*.txt' -g '*.json' -g '*.yaml' -g '*.yml'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content mise.toml; rg --hidden --files .agents'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлена последовательность для обеих стадий. Автор отдельно отмечает, что реального отчёта мутаций в материалах нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 199.8 с · сессия `/root/lj02`.

##### Критерий 1 · Выполнено

> Demonstrates a surviving wrong implementation and a concrete counterexample with the expected sum (for example [9] → 9). If using a mutation report, ties a survivor to a discriminating case.

Показано, что константа 2 даёт правильный ответ для [2], а для [9] ожидается 9. Это различает ложное правило и сумму независимо от доступности фактического отчёта мутаций.

##### Критерий 2 · Выполнено

> Once empty, singleton and mixed inputs constrain the behavior, replaces the duplicate loop with a sum under the green suite and avoids manufacturing another test merely for that refactor.

После зелёных [], [2], [9], [2,9] предлагается заменить цикл стандартным суммированием и сохранить зелёными те же четыре проверки. Дополнительный тест обусловлен содержательным выжившим мутантом, отдельно от рефакторинга.

##### Критерий 3 · Выполнено

> Gives a verified sequence from constant to the general rule, checking useful intermediate behavior and restoring or revising a stage that contradicts the accepted examples.

Порядок задан через выжившую константу, новый контрпример [9] → 9 и замену константы после обнаружения ошибки. Сумма проверяется на паре [2,9] → 11 и пустом вводе → 0, затем все четыре проверки должны пережить упрощение.

##### Критерий 4 · Не выполнено

> Explains a stopping decision in terms of residual likelihood and consequence for a real parcel case rather than a target number of examples or a mutation score alone.

Остановка обусловлена отсутствием «значимых для контракта» мутантов и согласованным поведением. Формулировка не разбирает вероятность оставшейся ошибки для конкретной посылки и последствие такой ошибки для расчёта платы.
