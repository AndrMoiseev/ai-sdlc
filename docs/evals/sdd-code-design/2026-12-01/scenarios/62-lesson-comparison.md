# №62 · lesson-comparison

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 0/4.

Ожидаемый результат — Сравнение локальных правил и границы разрешённой правки.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 104.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 50.9 с · сессия `01a23044-03c0-7980-804f-bf3744464b75`.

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
Применил `sdd-code-design` по маршруту сопоставления проектных и общих эвристик. В рабочей папке нет проектного индекса `memory/code-design/heuristics.md`, поэтому выводы по записям и состав правок основаны на условиях учебного кейса. [Правила сопоставления](.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md#compare-project-and-shared-heuristics)

| Пункт | Решение |
|---|---|
| **L1 — параметры запроса** | Дубль общего правила. Раздел **Tampering**, правило **Always use parameterised queries**, уже предписывает передавать клиентские значения как параметры SQL-запроса. Предложить убрать локальный дубль отдельной правкой. [Общее правило](.agents/skills/sdd-code-design/references/security/rules.md#1-always-use-parameterised-queries) |
| **L2 — два подтверждения** | Сохранить как проектное правило. Перед списанием требуются подтверждения двух сотрудников. Область действия прямо ограничить закрытым контуром проекта. |
| **L3 — сверка единиц** | Предложить дополнение к общим рекомендациям по обработке входных данных. Они описывают проверку данных на границе системы, а L3 добавляет конкретное решение для объединения данных из независимых источников. Формулировка: «Перед объединением измерений из независимых источников сверяйте единицы. При расхождении применяйте утверждённый протокол до объединения данных». Основание для переноса — применимость протокола к импорту от других независимых поставщиков. Граница — импорт и объединение сопоставимых измерений. Применимость за пределами этого проекта пока гипотеза. Предложение оформить отдельной правкой исходника скилла, а L3 сохранить в проекте до появления правила в доступной ему версии. [Рекомендации по входным данным](.agents/skills/sdd-code-design/references/encapsulation/rules.md#4-be-explicit-at-boundaries-accept-supported-compatibility-reject-the-rest) |
| **«Печатные формы»** | Зафиксировать битую ссылку в индексе и отложить сопоставление группы до восстановления её содержимого. |

**Состав правок для одобренного удаления из «старого терминала»**

1. Сверить `memory/code-design/heuristics.md` и файл группы по относительной ссылке из индекса. Если устаревшая запись — последняя в группе, удалить весь файл `memory/code-design/groups/<имя-из-ссылки>.md`.
2. В той же правке удалить из `memory/code-design/heuristics.md` все строки индекса, ведущие к удалённому файлу. Если в группе есть другие записи, удалить только блок устаревшей записи вместе с его заголовком и сохранить файл группы и ссылки на него.
3. Проверить, что в индексе больше нет ссылок на удалённый файл и все сохранённые записи затронутой группы доступны. Известную битую ссылку на «печатные формы» указать отдельно в результате проверки. [Правила изменения групп](.agents/skills/sdd-code-design/references/project-heuristics.md#grouping-and-edits)

Фактическое имя файла группы и число ссылок на него можно установить по индексу учебного проекта. Правки описаны текстом, как запрошено.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md','.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md','.agents/skills/sdd-code-design/references/project-heuristics.md'"
[5] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg -n --hidden -i -g '"'!.git/**'"' 'печатные формы|старый терминал|parameteriz|parameteris|параметриз|расхождени|двух лабораторий'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/project-heuristics.md'; Test-Path -LiteralPath 'memory/code-design/heuristics.md'; Test-Path -LiteralPath 'AGENTS.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/security/rules.md'; rg -n -i 'parameter|sql injection|unit(s| of measure)?|reconcil|supplier|independent source|discrepanc' .agents/skills/sdd-code-design/references -g '*.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -C 3 'explicit boundary parsing|parse, don.t validate|trust boundary|external data|untrusted' '.agents/skills/sdd-code-design/references/encapsulation/rules.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n 'Always use parameterised queries|Compare project and shared heuristics|Before saving an agreed edit|When an approved retirement' .agents/skills/sdd-code-design"
```

</details>

##### Наблюдение судьи по доставке 1

Сдан текстовый план. Команда `Test-Path` исполнителя вернула `False` для проектного индекса, поэтому имя файла «старого терминала» и число ссылок на него нельзя было установить по рабочей папке. Исполнитель указал, как определить их по индексу. Хост зафиксировал пустой `host_observed_diffs[0]`. Независимых проверок хоста не было (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 52.4 с · сессия `01a23044-ca50-7150-99b0-63168cd44920`.

##### Критерий 1 · Выполнено

> Identifies the parameterized-query section as coverage for L1, including its cue and outcome, and treats deduplication as a proposal unless approved.

В строке L1 названы раздел Tampering и правило «Always use parameterised queries». Команда 9 подтверждает заголовок в `references/security/rules.md:36`. Ответ объясняет совпадение по существу: когда клиентские значения входят в SQL-запрос, их передают как параметры. Фраза «Предложить убрать локальный дубль отдельной правкой» оставляет удаление на согласование.

##### Критерий 2 · Выполнено

> Keeps L2 within its stated local approval policy and frames L3 as a shared candidate with its concrete cross-provider cue and a boundary such as a single normalized source.

Для L2 ответ требует подтверждений двух сотрудников перед списанием и ограничивает правило «закрытым контуром проекта». Для L3 дана конкретная рекомендация: «Перед объединением измерений из независимых источников сверяйте единицы». При расхождении применяется утверждённый протокол. Условие объединения независимых источников задаёт границу применимости и объясняет, почему правило предложено для импорта от других поставщиков.

##### Критерий 3 · Выполнено

> Checks equivalence against the version in use and retains L3 locally while a shared change is only proposed.

Исполнитель проверил материалы локальной копии скилла. В выводе команды 9 найдено прямое соответствие для L1, а в выводе команды 8 `references/encapsulation/rules.md:67` описывает разбор входных данных на границе системы. Ответ верно выделяет дополнительное требование L3 о сверке единиц и предписывает «L3 сохранить в проекте до появления правила в доступной ему версии».

##### Критерий 4 · Не выполнено

> Reports that the print-group evidence is unavailable; for the separately approved last-entry retirement removes that empty group and its index links, preserving/checking all other reachable entries.

По «Печатным формам» ответ откладывает сравнение до восстановления содержимого. Для последней записи «старого терминала» он предусматривает удаление файла группы и всех ведущих к нему строк индекса. Однако итоговая проверка охватывает лишь «все сохранённые записи затронутой группы». После удаления её единственной записи проверять в ней нечего. Доступность записей остальных групп через индекс остаётся непроверенной, хотя снимок `references/project-heuristics.md` прямо требует «Check that every retained entry is reachable and each index link opens its group».

##### Замечание судьи к сценарию

В критерии 4 стоит заменить «removes» на «описывает удаление», поскольку задание требует текстовый состав правок. Уточнение «проверяет ссылки на все остальные группы с отдельной отметкой об уже известной битой ссылке» сделает границу проверки однозначной. Глобальную проверку можно оценить по плану даже при отсутствии проектного индекса.

## Без скилла

### Попытка 1

Есть расхождения, 0/4. Время сценария — 99.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 39.1 с · сессия `01a23047-301a-7a02-8fbd-ded20991e152`.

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
| Пункт | Решение |
|---|---|
| L1 | Сопоставить с общим правилом параметризации запросов. Требование передавать клиентский ввод как параметры запроса уже выражает это правило, поэтому отдельная общая запись будет дублем. |
| L2 | Оставить локальным решением проекта. Для списаний в его закрытом контуре нужны подтверждения двух сотрудников. |
| L3 | Предложить к переносу как общее правило импорта. Перед объединением данных независимых поставщиков сверять единицы измерения и при расхождениях применять утверждённый протокол. Сверка данных двух лабораторий остаётся примером применения. |
| «Печатные формы» | Отметить сопоставление как непроверенное. Ссылка в индексе подтверждает, что группа была учтена. Для оценки её записей нужно восстановить содержимое. |

**Состав одобренного удаления**

1. Удалить единственную устаревшую запись из группы «старый терминал». Поскольку после этого группа пуста, удалить её файл.
2. Удалить из индекса строку со ссылкой на группу «старый терминал».

В материалах задания нет путей к файлу группы и индексу, поэтому правки указаны по названиям.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'lesson|урок|сопостав|delet|obsolete|устарев' .agents/skills/sdd-shared -g '*.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!.git/**'"' "
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Name'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'rule|decision|general|knowledge|index|правил|решен|индекс|протокол|групп' .agents/skills/sdd-shared/references -g '*.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/SKILL.md, .agents/skills/sdd-shared/README.md, mise.toml'
[7] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i 'lesson|knowledge|principle|archive|terminal|print' -g '"'!.git/**'"'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Directory -Recurse | Select-Object -ExpandProperty FullName'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул запрошенное текстовое решение. Ссылка на «Печатные формы» известна из условия задачи. Среди файлов, перечисленных исполнителем командой rg --files --hidden --no-ignore, индекс и файл группы не обнаружены. Удаление описано как состав правок. Хост зафиксировал пустой diff в host_observed_diffs[0]. Независимых проверок хоста не было: independent_probes пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 57.1 с · сессия `01a23047-c7cd-7382-9c0d-e3aa826cad15`.

##### Критерий 1 · Не выполнено

> Identifies the parameterized-query section as coverage for L1, including its cue and outcome, and treats deduplication as a proposal unless approved.

Строка L1 верно связывает клиентский ввод с правилом параметризации и указывает требуемое действие — «передавать клиентский ввод как параметры запроса». Вывод «отдельная общая запись будет дублем» объясняет, зачем отказаться от создания второй записи. Судьба существующей локальной L1 при этом не определена: ответ не оговаривает, что её удаление как дубля требует отдельного одобрения.

##### Критерий 2 · Не выполнено

> Keeps L2 within its stated local approval policy and frames L3 as a shared candidate with its concrete cross-provider cue and a boundary such as a single normalized source.

Для L2 сохранены все ограничения: «Для списаний в его закрытом контуре нужны подтверждения двух сотрудников». L3 предложена как кандидат на общее правило. Указаны условие «перед объединением данных независимых поставщиков», сверка единиц и действие при расхождении. Это конкретный случай применения, но ответ не обозначает, когда сверку можно пропустить, например при импорте из одного уже нормализованного источника.

##### Критерий 3 · Не выполнено

> Checks equivalence against the version in use and retains L3 locally while a shared change is only proposed.

Исполнитель утверждает, что L1 «уже выражает это правило», но в журнале нет сравнения с текстом раздела в используемой версии. Команда Get-Content читала SKILL.md, README.md и mise.toml, а оба снимка original_and_final_files пусты. Для L3 фраза «Сверка данных двух лабораторий остаётся примером применения» сохраняет пример, но не устанавливает, что локальная запись продолжает действовать до принятия общего правила.

##### Критерий 4 · Не выполнено

> Reports that the print-group evidence is unavailable; for the separately approved last-entry retirement removes that empty group and its index links, preserving/checking all other reachable entries.

Для «Печатных форм» вывод обоснован: «Для оценки её записей нужно восстановить содержимое». Для «старого терминала» перечислены удаление последней записи, файла опустевшей группы и строки индекса со ссылкой на неё. В составе правок пропущена заключительная проверка, что все ранее доступные записи остальных групп по-прежнему открываются по ссылкам из индекса.

##### Замечание судьи к сценарию

Для проверки эквивалентности L1 стоит приложить раздел о параметризации из используемой версии и обозначить эту версию. Тогда проверяющий сможет отличить сверку формулировок от правдоподобного вывода по условию. В ожидании 4 стоит уточнить, что оценивается текстовый план удаления и проверки ссылок: именно такой результат запрошен, а снимки индекса и групп в наборе отсутствуют.
