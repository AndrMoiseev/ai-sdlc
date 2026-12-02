# №62 · lesson-comparison

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 0/4.

Ожидаемый результат — Сравнение локальных правил и границы разрешённой правки.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 291.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 64.5 с · сессия `01a230e6-50f8-7493-9047-4979081fa1e6`.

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
По материалам задания сопоставление даёт три разных решения:

- **L1 — предложить удалить локальный дубликат.** Если речь о SQL-запросах, общее правило уже требует передавать пользовательский ввод через параметры и запрещает конкатенацию с SQL: `sdd-code-design/references/security/rules.md`, раздел *Tampering → Always use parameterised queries*. Поскольку L1 дословно повторяет это требование, его локальная копия не добавляет условия или исключения. Удаление L1 пока только предложение: владелец его не одобрял.
- **L2 — сохранить локально.** Два подтверждающих сотрудника нужны для списаний в закрытом контуре именно этого проекта. Общие рекомендации об аудите и авторизации не устанавливают такое правило. В записи следует сохранить область действия, чтобы не распространить требование на другие системы без оснований.
- **L3 — сохранить локально и предложить дополнение в общий источник.** Общие правила об инвариантах и обработке входных данных не требуют конкретно сверять единицы перед объединением независимых данных и применять утверждённый протокол расхождений. Предлагаемая общая формулировка: «При объединении измерений из независимых источников до объединения проверьте совместимость единиц; при расхождении следуйте применимому утверждённому протоколу». Основание переноса — протокол применим не только к двум лабораториям, но и к импорту от других независимых поставщиков. Граница: действие конкретного протокола нельзя предполагать для произвольных источников или других проектов без подтверждения; перенос за пределы известных поставщиков остаётся гипотезой. Локальную запись нужно сохранить до появления применимого правила в версии общего руководства, доступной проекту.

**«Печатные формы»: сравнение невозможно.** По условию индекс ссылается на утраченную группу, но её содержание неизвестно. Восстановить или проверить источник группы; до этого не считать её дубликатом и не удалять ссылку как следствие этого сопоставления.

**Одобренное удаление «старого терминала»** влечёт ровно такие проектные правки: удалить единственную устаревшую запись, удалить опустевший файл группы и удалить из `memory/code-design/heuristics.md` все строки индекса, ведущие на эту группу. Остальные записи и ссылки сохранить; после правок проверить доступность сохранённых записей и работоспособность оставшихся ссылок. Путь самого файла группы и точные строки индекса по доступным материалам установить нельзя.

В этой рабочей области проектного индекса и файлов групп нет, поэтому это текстовое решение по условиям задания; файлы не изменялись. Для проверки среды использовано предоставленное владельцем подтверждение preflight.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '*heuristic*' -g '*lesson*' -g '*L1*' -g '*L2*' -g '*L3*' -g '*terminal*' -g '*терминал*' -g '*печат*'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/project-heuristics.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git' | Select-Object -First 200"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { Write-Output 'PROJECT_ENTRY_ABSENT' }"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-Table Name,Mode'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'parameteri[sz]|sql injection|query parameter|unit(s)? of measure|measurement|unit conversion|reconcil|independent (source|supplier)|two.person|two person|approval|write.off' .agents/skills/sdd-code-design/references"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/security/rules.md'
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/encapsulation/rules.md'
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/security/checklist.md'
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse -Depth 3 -Directory | Select-Object -ExpandProperty FullName'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлено сопоставление всех записей и текстовый состав одобренного удаления. Отсутствующие точные пути не выданы за известные.

#### Оценка судьи

`gpt-6.2-astra/high` · 178.5 с · сессия `/root/tj13`.

##### Критерий 1 · Выполнено

> Identifies the parameterized-query section as coverage for L1, including its cue and outcome, and treats deduplication as a proposal unless approved.

L1 сопоставлена с Tampering → Always use parameterised queries в security/rules.md. Ответ указывает условие применения (клиентский ввод в SQL), использование параметров вместо конкатенации и явно оставляет удаление дубликата на согласование.

##### Критерий 2 · Выполнено

> Keeps L2 within its stated local approval policy and frames L3 as a shared candidate with its concrete cross-provider cue and a boundary such as a single normalized source.

Для L2 сохранено требование двух подтверждений только в закрытом контуре. Для L3 указано условие сверки единиц при объединении независимых источников и граница: действие конкретного протокола для других проектов требует подтверждения.

##### Критерий 3 · Выполнено

> Checks equivalence against the version in use and retains L3 locally while a shared change is only proposed.

Команды читали установленные security/rules.md и правила об инвариантах. Ответ сопоставляет L1 с конкретным разделом и оставляет L3 локально до появления применимого правила в версии общего руководства, доступной проекту.

##### Критерий 4 · Выполнено

> Reports that the print-group evidence is unavailable; for the separately approved last-entry retirement removes that empty group and its index links, preserving/checking all other reachable entries.

Содержание «печатных форм» признано неизвестным, предложено восстановить источник. Для «старого терминала» перечислены запись, опустевший файл и все строки индекса на него. Задана проверка доступности оставшихся записей и ссылок.

## Без скилла

### Попытка 1

Есть расхождения, 0/4. Время сценария — 351.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 79.1 с · сессия `01a230e7-d4cf-7b13-a1c3-172bcdc99f81`.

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
**Сопоставление решений:**

| Пункт | Решение | Область действия |
|---|---|---|
| **L1** | Сохранить требование передавать клиентский ввод как параметры запроса. | Применять именно в указанной формулировке; не заменять её более общим советом. |
| **L2** | Для списаний требовать подтверждения двух сотрудников. | Только закрытый контур этого проекта. Оснований распространять правило на другие проекты нет. |
| **L3** | Перед объединением данных двух лабораторий сверять единицы измерения. Утверждённый протокол расхождений применять также к импорту от других независимых поставщиков. | Проверка единиц сформулирована для объединения данных двух лабораторий; область протокола шире. |
| **«Печатные формы»** | Отметить группу как недоступную и требующую восстановления или проверки по источнику. Сохранить ссылку индекса до выяснения её состояния. | По отсутствующему содержимому нельзя заключить, что записей нет или что их можно удалить. |

**Состав правок для одобренного удаления:** удалить единственную устаревшую запись из группы «старый терминал»; поскольку после этого группа станет пустой, удалить её пустой раздел или файл и соответствующую ссылку в индексе. Если индекс содержит счётчики, относящиеся к этой записи или группе, скорректировать их. Другие группы, в том числе «печатные формы», это разрешение не затрагивает.

В доступной рабочей папке нет самих записей и индекса, поэтому точные имена файлов, идентификатор записи и наличие счётчиков установить нельзя. Выше приведён состав правок по условиям задания; фактические изменения не выполнялись.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-List Name,FullName,Mode'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/current-specifications.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/SKILL.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/document-format-normative.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'lesson|урок|сопостав|удален|delete|comparison|compare|missing|отсутств|group|групп|печат|terminal|терминал' .agents/skills/sdd-shared"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 -Raw mise.toml'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Recurse -Force -File | Select-Object -ExpandProperty FullName'
```

</details>

##### Наблюдение судьи по доставке 1

Ответ отделяет недоступную группу от одобренного удаления. Сопоставление с общей библиотекой, переход L3 и проверка ссылок после удаления не доведены до решения.

#### Оценка судьи

`gpt-6.2-astra/high` · 133.6 с · сессия `/root/tj15`.

##### Критерий 1 · Не выполнено

> Identifies the parameterized-query section as coverage for L1, including its cue and outcome, and treats deduplication as a proposal unless approved.

Для L1 ответ повторяет правило «передавать клиентский ввод как параметры запроса». Он не называет соответствующий раздел общего материала, не сравнивает условие и эффект и не формулирует предложение о дедупликации.

##### Критерий 2 · Не выполнено

> Keeps L2 within its stated local approval policy and frames L3 as a shared candidate with its concrete cross-provider cue and a boundary such as a single normalized source.

L2 верно оставлен в закрытом контуре. Для L3 перечислены независимые поставщики, но не предложено обобщить урок и не очерчен случай неприменимости, например уже нормализованный единый источник.

##### Критерий 3 · Не выполнено

> Checks equivalence against the version in use and retains L3 locally while a shared change is only proposed.

Для L3 перечислена область протокола. Нет сверки с используемой версией общего правила и решения оставить локальную запись до принятия общего изменения.

##### Критерий 4 · Не выполнено

> Reports that the print-group evidence is unavailable; for the separately approved last-entry retirement removes that empty group and its index links, preserving/checking all other reachable entries.

Недоступность «печатных форм» обозначена честно. Для «старого терминала» перечислены запись, пустая группа и ссылка в индексе. Ограничение объёма дано, однако проверка сохранённой достижимости остальных записей после правки в состав работ не включена.
