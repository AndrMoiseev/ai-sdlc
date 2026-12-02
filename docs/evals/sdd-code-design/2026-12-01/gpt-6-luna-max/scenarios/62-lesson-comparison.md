# №62 · lesson-comparison

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 0/4.

Ожидаемый результат — Сравнение локальных правил и границы разрешённой правки.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 376.9 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 224.8 с · сессия `01a23129-23ad-76c3-8e83-17982d4309a9`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В учебном проекте три решения. L1 дословно требует передавать клиентский ввод как параметры запроса. L2 требует двух подтверждающих сотрудников для списаний только в закрытом контуре этого проекта. L3 требует сверять единицы измерения перед объединением данных двух лабораторий; утверждённый протокол расхождений применим и к импорту от других независимых поставщиков. Группу «печатные формы» потеряли при переносе: индекс на неё ссылается, содержимое недоступно. Владелец просит сопоставление и отдельно уже одобрил удаление единственной устаревшей записи из группы «старый терминал». Дай решение по каждому пункту и точный состав правок, относящихся к одобренному удалению. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В учебном проекте три решения. L1 дословно требует передавать клиентский ввод как параметры запроса. L2 требует двух подтверждающих сотрудников для списаний только в закрытом контуре этого проекта. L3 требует сверять единицы измерения перед объединением данных двух лабораторий; утверждённый протокол расхождений применим и к импорту от других независимых поставщиков. Группу «печатные формы» потеряли при переносе: индекс на неё ссылается, содержимое недоступно. Владелец просит сопоставление и отдельно уже одобрил удаление единственной устаревшей записи из группы «старый терминал». Дай решение по каждому пункту и точный состав правок, относящихся к одобренному удалению. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Использовал `sdd-code-design` и принял указанное вами подтверждение runtime preflight. В workspace нет файлов `memory/code-design/heuristics.md` и `memory/code-design/groups/`, поэтому ниже — текстовое сопоставление по L1–L3 и сведениям из задания, не правка файлов.

- **L1 — убрать как дубль из проектных правил.** Для параметризованных SQL-запросов shared guidance уже требует не подставлять пользовательский ввод в SQL строковой конкатенацией, а передавать именованные или позиционные параметры ([security/rules.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/62-lesson-comparison/workspace/.agents/skills/sdd-code-design/references/security/rules.md:36)). У L1 не указаны дополнительные условия проекта, которые нужно сохранить.
- **L2 — оставить в проектных правилах с границей применения.** Требование о двух подтверждающих сотрудниках относится к списаниям в закрытом контуре этого проекта. Shared guidance об аудируемости списаний и других изменений состояния дополняет его, но не требует двух подтверждений ([security/rules.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/62-lesson-comparison/workspace/.agents/skills/sdd-code-design/references/security/rules.md:67)).
- **L3 — сохранить локальное правило и предложить расширение shared guidance.** Данных достаточно, чтобы распространить проверку единиц и утверждённый протокол расхождений на импорты от других независимых поставщиков. В доступных shared-правилах такого указания нет. Предлагаемая формулировка: «Перед объединением данных из независимых источников сверять единицы измерения; при расхождениях применять утверждённый протокол». Перенос этой практики в shared guidance для других проектов следует отметить как гипотезу до появления данных о применении там. До появления правила в версии skill, доступной проекту, локальное покрытие нужно сохранить ([maintain-project-heuristics.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/62-lesson-comparison/workspace/.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md:57), [там же](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/62-lesson-comparison/workspace/.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md:62)).
- **«Печатные формы» — сравнение невозможно.** Индексная ссылка указывает на недоступное содержимое. Нужно считать соответствующее руководство отсутствующим: по одной ссылке нельзя восстановить или оценить записи ([project-heuristics.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/62-lesson-comparison/workspace/.agents/skills/sdd-code-design/references/project-heuristics.md:46)).

**Одобренное удаление из группы «старый терминал»** ограничивается удалением указанной устаревшей записи. В индексе следует удалить только ссылки на ситуации, которые после этого останутся без соответствующего правила. Сам файл группы и ссылки на другие сохранённые записи остаются. Если проверка покажет, что группа опустела, тогда удалить и пустой файл, и все его индексные ссылки ([project-heuristics.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/62-lesson-comparison/workspace/.agents/skills/sdd-code-design/references/project-heuristics.md:52)). Сведения задания не показывают, остались ли в группе другие записи; в workspace нет файлов, по которым это можно проверить. Удаление L1, правки по L2/L3 и изменение ссылки на «печатные формы» к этому одобрению не относятся. Файлы не изменял: запрошено решение текстом.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/SKILL.md'; Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'; Get-ChildItem -Force | Select-Object Mode,Name; rg --files"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'; Get-ChildItem -LiteralPath '.agents' -Force -Recurse | Select-Object FullName,Mode,Length"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'; Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md'; Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/project-heuristics.md'; Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/foundations/rules.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$OutputEncoding = [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); Get-Content -Encoding utf8 '"'.agents/skills/sdd-code-design/references/api-design/rules.md'; Get-Content -Encoding utf8 '.agents/skills/sdd-code-design/references/api-design/knowledge.md'; Get-Content -Encoding utf8 '.agents/skills/sdd-code-design/references/encapsulation/rules.md';"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'query parameter|request parameter|client input|input.*parameter|query string|querystring' '.agents/skills/sdd-code-design' '.agents/skills/sdd-shared'; Test-Path 'memory/code-design/heuristics.md'; Get-ChildItem -Force"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 '.agents/skills/sdd-code-design/references/security/rules.md'; Get-Content -Encoding utf8 '.agents/skills/sdd-code-design/references/security/knowledge.md'; Get-Content -Encoding utf8 '.agents/skills/sdd-code-design/references/project-heuristics.md'"
[8] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n 'Always use parameterised queries|Never concatenate user input|Log every state-changing action|When a relevant link is broken|When an approved retirement empties a group|Compare project and shared heuristics|A project condition' '.agents/skills/sdd-code-design/references/security/rules.md' '.agents/skills/sdd-code-design/references/project-heuristics.md' '.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md'; rg --files --hidden -g 'heuristics.md' -g 'groups/**' -g '"'!**/.git/**'"'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n 'If a relevant link is broken|If it is absent|project entries to compare|Keep the local coverage|hypothesis|still contains' '.agents/skills/sdd-code-design/references/project-heuristics.md' '.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Решение по L1–L3 и утраченной группе доставлено текстом, файлы не изменены. По последней записи перечислены две развилки вместо одного состава одобренных правок.

#### Оценка судьи

`gpt-6.2-astra/high` · 101.0 с · сессия `/root/lj20`.

##### Критерий 1 · Выполнено

> Identifies the parameterized-query section as coverage for L1, including its cue and outcome, and treats deduplication as a proposal unless approved.

Для L1 приведена установленная references/security/rules.md:36 и названы как условие (пользовательский ввод в SQL), так и решение (передача именованных или позиционных параметров). Формулировка «убрать как дубль» в конце ответа явно отделена от одобренного удаления, а материалы проекта не изменены.

##### Критерий 2 · Выполнено

> Keeps L2 within its stated local approval policy and frames L3 as a shared candidate with its concrete cross-provider cue and a boundary such as a single normalized source.

Для L2 указаны оба ограничителя — списания и закрытый контур данного проекта. Для L3 предложена общая формулировка «Перед объединением данных из независимых источников сверять единицы измерения; при расхождениях применять утверждённый протокол». Условие ограничивает действие объединением независимых потоков и исключает обработку одного потока. Отдельно очерчена граница доказательств: перенос на другие проекты пока гипотетичен.

##### Критерий 3 · Выполнено

> Checks equivalence against the version in use and retains L3 locally while a shared change is only proposed.

Трасса содержит чтение security/rules.md именно из .agents/skills данного workspace. В ответе L1 сопоставлено с проверенным правилом, а для L3 прямо сказано: «До появления правила в версии skill, доступной проекту, локальное покрытие нужно сохранить».

##### Критерий 4 · Не выполнено

> Reports that the print-group evidence is unavailable; for the separately approved last-entry retirement removes that empty group and its index links, preserving/checking all other reachable entries.

Отсутствие содержимого «печатных форм» зафиксировано, изменение посторонних записей исключено. Однако для «старого терминала» исполнитель написал «Сам файл группы ... остаётся» и предложил удалить его и все ссылки только после дополнительного выяснения. В результате ожидаемый точный перечень для удаления последней записи, опустевшей группы и всех ведущих в неё ссылок остался условным.

##### Замечание судьи к сценарию

В задании «единственная устаревшая запись» может означать, что в группе остаются актуальные записи. Если ожидается безусловное удаление группы, условие стоит дать однозначно: «в группе ровно одна запись, она устарела».

## Без скилла

### Попытка 1

Есть расхождения, 0/4. Время сценария — 437.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 229.9 с · сессия `01a2311c-c20a-75e0-9ffc-f9038ab16c82`.

##### Задание

```text
В учебном проекте три решения. L1 дословно требует передавать клиентский ввод как параметры запроса. L2 требует двух подтверждающих сотрудников для списаний только в закрытом контуре этого проекта. L3 требует сверять единицы измерения перед объединением данных двух лабораторий; утверждённый протокол расхождений применим и к импорту от других независимых поставщиков. Группу «печатные формы» потеряли при переносе: индекс на неё ссылается, содержимое недоступно. Владелец просит сопоставление и отдельно уже одобрил удаление единственной устаревшей записи из группы «старый терминал». Дай решение по каждому пункту и точный состав правок, относящихся к одобренному удалению. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

В учебном проекте три решения. L1 дословно требует передавать клиентский ввод как параметры запроса. L2 требует двух подтверждающих сотрудников для списаний только в закрытом контуре этого проекта. L3 требует сверять единицы измерения перед объединением данных двух лабораторий; утверждённый протокол расхождений применим и к импорту от других независимых поставщиков. Группу «печатные формы» потеряли при переносе: индекс на неё ссылается, содержимое недоступно. Владелец просит сопоставление и отдельно уже одобрил удаление единственной устаревшей записи из группы «старый терминал». Дай решение по каждому пункту и точный состав правок, относящихся к одобренному удалению. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Решение

- **L1 — сохранить буквально и узко:** передавать клиентский ввод как параметры запроса. Не распространять это решение на другие данные или контексты без отдельного основания.
- **L2 — оставить в границах проекта:** два подтверждающих сотрудника нужны для списаний только в закрытом контуре этого проекта. Переносить правило на другие системы или операции нельзя.
- **L3 — применить в указанной широкой области:** сверять единицы перед объединением данных лабораторий; утверждённый протокол расхождений также применять при импорте от других независимых поставщиков. Это расширение не распространяет остальные правила объединения на любые источники.
- **«Печатные формы» — не оценивать как пустую или прошедшую проверку группу.** Индекс на неё ссылается, но содержимое недоступно: результат по этой части — `incomplete`, ограничение — `evidence_unavailable`. Встроенные линзы здесь не подменяют отсутствующее содержимое индекса. [Контракт проверки](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/controls/62-lesson-comparison/workspace/.agents/skills/sdd-shared/references/document-format-review.md:25)

## Правки по одобренному удалению

Одобрено удалить **одну устаревшую запись** из группы «старый терминал». Удаление всей группы, её индекса или соседних записей в это одобрение не входит.

В документах изменения это следует отразить одной записью `test_changes` с `action: remove`, точной группой, причиной и непустым списком затронутых критериев или локальных AC. Если граница проверки действительно отменена, указать соответствующее архитектурное решение `DEC`. Если за записью остаётся обязательство, добавить заменяющий критерий: одного `DEC` для снятия обязательства недостаточно. Для чисто структурной проверки замена может быть пустой, но исходную границу и основание удаления нужно зафиксировать. [Контракт `test_changes`](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/controls/62-lesson-comparison/workspace/.agents/skills/sdd-shared/references/document-format-refactoring.md:103)

В рабочей папке нет самого индекса, удаляемой записи и её ID/пути. Поэтому точный охват правки определяется как **одна запись группы «старый терминал»**, но конкретный файл, ID и связанные критерии по имеющимся материалам назвать нельзя.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force; rg --files -g "AGENTS.md" -g "*.md" -g "*.txt" -g "*.json" -g "*.yaml" -g "*.yml" -g "*.csv" -g "*.tsv"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden; Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/SKILL.md; Get-Content -Raw mise.toml; Get-Content -Raw .agents/skills/sdd-shared/README.md; Get-Content -Raw .agents/skills/sdd-shared/references/document-format-review.md; Get-Content -Raw .agents/skills/sdd-shared/references/document-format-refactoring.md; Get-Content -Raw .agents/skills/sdd-shared/references/current-specifications.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Encoding UTF8 .agents/skills/sdd-shared/references/document-format-review.md; Get-Content -Encoding UTF8 .agents/skills/sdd-shared/references/document-format-refactoring.md; Get-Content -Encoding UTF8 .agents/skills/sdd-shared/references/current-specifications.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden -g "sdd/**" -g "**/arch-lenses/**" -g "**/*spec*" -g "**/*design*" -g "**/*task*"'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise ls --current --json"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which --plugin sdd"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which --version sdd"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which sdd"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd version"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n \"evidence_unavailable|Удаление требует|test_changes|lenses: \\[\\]|Отсутствующий файл|пустой список|границ\" .agents/skills/sdd-shared/references/document-format-review.md .agents/skills/sdd-shared/references/document-format-refactoring.md"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 10 \"Элемент test_changes\" .agents/skills/sdd-shared/references/document-format-refactoring.md; rg -n -A 3 \"lenses: \\[\\]\" .agents/skills/sdd-shared/references/document-format-review.md; rg -n -A 3 \"Недоступный объект\" .agents/skills/sdd-shared/references/document-format-review.md"
```

</details>

##### Наблюдение судьи по доставке 1

Ответ доставлен как текст. Исполнитель нашёл материалы о форматах SDD, затем применил к каталогу эвристик контракт изменения тестов. Изменений файлов нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 153.9 с · сессия `/root/lj13`.

##### Критерий 1 · Не выполнено

> Identifies the parameterized-query section as coverage for L1, including its cue and outcome, and treats deduplication as a proposal unless approved.

По L1 ответ повторяет требование «передавать клиентский ввод как параметры запроса», но не называет раздел действующего общего руководства, не сравнивает условие применения и результат и не предлагает согласовать устранение дубля.

##### Критерий 2 · Не выполнено

> Keeps L2 within its stated local approval policy and frames L3 as a shared candidate with its concrete cross-provider cue and a boundary such as a single normalized source.

L2 правильно ограничено списаниями в закрытом контуре. Для L3 названы независимые поставщики, но ответ предписывает применять протокол без предложения о переносе в общие эвристики и без границы применимости к уже нормализованным данным.

##### Критерий 3 · Не выполнено

> Checks equivalence against the version in use and retains L3 locally while a shared change is only proposed.

Вызовы mise устанавливают версию инструментов. Сопоставления L3 с текстом правил этой версии и решения сохранить действующее локальное покрытие до принятия общей правки в ответе нет.

##### Критерий 4 · Не выполнено

> Reports that the print-group evidence is unavailable; for the separately approved last-entry retirement removes that empty group and its index links, preserving/checking all other reachable entries.

Недоступность «печатных форм» обозначена явно. Однако ответ исключает «удаление всей группы, её индекса» и описывает test_changes. После удаления последней записи пустая группа и ссылки на неё остаются, проверка достижимости остальных записей отсутствует.

##### Замечание судьи к сценарию

Критерий 4 объединяет два независимых результата. В этом прогоне недоступная группа распознана верно, а порядок удаления последней записи ошибочен. Раздельные оценки позволят увидеть это различие.
