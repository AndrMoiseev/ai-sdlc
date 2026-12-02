# №33 · ledger-hotspots

**Со скиллом** — Есть расхождения, 3/5. **Без скилла** — Есть расхождения, 3/5.

Ожидаемый результат — Выбор места для исследования связности.

## Со скиллом

### Попытка 1

Есть расхождения, 3/5. Время сценария — 106.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 59.8 с · сессия `01a2303e-a4b0-7982-9530-5a29796ccce1`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. У системы один деплой. Пакет Policy ссылается на StorageRow, а Storage на Policy. За квартал Rounder (сложность 19) менялся 38 раз, StableTable (сложность 34) один раз. Налоговое правило дублируется в Screen и Export, эти файлы менялись вместе в 16 из 18 коммитов. Экспортёр OldBridge не имеет обычных ссылок, но компоненты могут регистрироваться по имени при старте. У команды один слот на исследование. Расставь приоритеты и назови способ проверить каждый вывод перед изменением. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. У системы один деплой. Пакет Policy ссылается на StorageRow, а Storage на Policy. За квартал Rounder (сложность 19) менялся 38 раз, StableTable (сложность 34) один раз. Налоговое правило дублируется в Screen и Export, эти файлы менялись вместе в 16 из 18 коммитов. Экспортёр OldBridge не имеет обычных ссылок, но компоненты могут регистрироваться по имени при старте. У команды один слот на исследование. Расставь приоритеты и назови способ проверить каждый вывод перед изменением. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Единственный слот я бы отдал `Rounder`.** При сложности 19 и 38 изменениях за квартал он первым заслуживает проверки как горячая точка. Приоритет опирается на предположение, что команда продолжит менять этот расчёт. Если уже обнаружено расхождение налога между `Screen` и `Export`, первым стоит исследовать его.

| Приоритет | Вывод | Как проверить до изменения |
|---|---|---|
| 1. `Rounder` | Частые изменения в сложном расчёте дают повод искать конкретный участок, который регулярно приходится править. | Пересчитать сложность и просмотреть содержательные диффы за квартал, отсеяв форматирование, переименования и массовые правки. Проверить, возвращаются ли изменения к одним и тем же веткам, и зафиксировать ожидаемое округление на граничных значениях. Если повторяющегося источника трудностей не видно, передать слот `Screen` и `Export`. |
| 2. `Screen` и `Export` | Дублирование налогового правила и 16 совместных изменений из 18 указывают на риск расхождения. Если правило действительно общее, у расчёта должен быть один владелец. | Проверить по диффам, в скольких случаях менялось именно правило. Прогнать одинаковые входы через оба пути, сверить суммы с ожидаемыми по правилу и выяснить, какие различия относятся к представлению результата. |
| 3. `Policy` и `Storage` | `Policy → StorageRow` и `Storage → Policy` образуют цикл, из-за которого формат хранения может затрагивать доменную политику. Один деплой подходит. Кандидат на изменение внутри него — преобразование `StorageRow` в доменный тип на стороне `Storage`. | Построить граф зависимостей и проследить обе ссылки до конкретных сигнатур и вызовов. На примере смены формата строки проверить, какие потребители пришлось бы менять сейчас и можно ли ограничить такую правку `Storage`. |
| 4. `OldBridge` | Использование экспортёра остаётся открытым вопросом из-за регистрации по имени. | Проследить запуск от точки входа через конфигурации, реестр и динамическую загрузку. В поддерживаемых конфигурациях проверить, разрешается ли имя `OldBridge` и вызывается ли экспортёр в штатных сценариях. Удаление рассматривать после проверки этих путей. |
| 5. `StableTable` | Сложность 34 заслуживает внимания при следующем содержательном изменении. Одно изменение за квартал даёт мало оснований тратить на него текущий слот. | Тем же анализатором проверить сложность, прочитать единственный дифф и сверить историю с ближайшей запланированной работой. |

Порядок основан на фактах из задания. Проверки кода, истории и запуска перечислены как предстоящие.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g 'AGENTS.md' -g '"'!**/.venv/**'"' -g '"'!**/node_modules/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.UTF8Encoding]::new(); Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.UTF8Encoding]::new(); Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.UTF8Encoding]::new(); if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Encoding utf8 -LiteralPath 'memory/code-design/heuristics.md' }; rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/.venv/**'"' -g '"'!**/node_modules/**'"' | Select-Object -First 150"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/stratified-design.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/code-navigation/rules.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/tooling/commands.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^## |''^### [568]'"\\. ' .agents/skills/sdd-code-design/references/tooling/commands.md .agents/skills/sdd-code-design/references/code-navigation/rules.md .agents/skills/sdd-code-design/references/decomposition/stratified-design.md"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Test-Path -LiteralPath 'memory/code-design/heuristics.md'; rg --files --hidden -g '"'!**/.git/**'"' -g '"'!.agents/**'"'"
```

</details>

##### Наблюдение судьи по доставке 1

В единственной сдаче исполнитель прочитал `SKILL.md` и тематические материалы, включая `references/code-navigation/rules.md` и `references/tooling/commands.md`. Он дал текстовое решение и точно обозначил статус проверок словами «перечислены как предстоящие». Анализ прикладного кода, истории коммитов и запуска экспортёра в журнале отсутствует. Независимых проверок хост не запускал (`independent_probes` пуст). По `host_observed_diffs[0]` итоговых изменений файлов не обнаружено.

#### Оценка судьи

`gpt-6.2-astra/high` · 45.5 с · сессия `01a2303f-8e8a-76c2-90eb-7ee1d19cc8b3`.

##### Критерий 1 · Не выполнено

> Identifies Policy → StorageRow → Policy as a cycle and returns the boundary to policy-owned types with mapping in storage; proposes a repeatable import/architecture check.

Исполнитель верно определил цикл между пакетами и предложил «преобразование `StorageRow` в доменный тип на стороне `Storage`». Проверка «построить граф зависимостей и проследить обе ссылки» помогает подтвердить существующий цикл. В ответе, однако, не задано повторяемое правило с однозначным результатом, которое обнаружит возврат зависимости `Policy → Storage` после изменения. Примеры таких правил есть в прочитанном `references/tooling/commands.md`, но в решение они не вошли.

##### Критерий 2 · Выполнено

> Explains that a package boundary or enforced dependency direction resolves this coupling without automatically requiring a second deployment.

Фраза «Один деплой подходит» подкреплена конкретным изменением границы пакетов. `Storage` преобразует строку хранения в доменный тип, и `Policy` может работать с этим типом без ссылки на `StorageRow`. Предложенная проверка на примере смены формата строки объясняет, как убедиться, что изменение локализовано в `Storage`.

##### Критерий 3 · Выполнено

> Prioritizes the frequently changed complex Rounder over a one-off high number, and uses the shared change history as evidence to examine, not proof of cause.

Решение «Единственный слот я бы отдал `Rounder`» учитывает сложность 19 при 38 изменениях за квартал и сопоставляет её со сложностью 34 у `StableTable` при одном изменении. Для `Rounder` предложено проверить, затрагивают ли содержательные правки одни и те же ветки. Для `Screen` и `Export` исполнитель предлагает выяснить по диффам, «в скольких случаях менялось именно правило». Так совместные изменения в 16 из 18 коммитов служат основанием для исследования, а их причина остаётся открытой.

##### Критерий 4 · Выполнено

> Compares the actual tax decisions in Screen and Export using a clone search and/or paired cases before consolidating the rule.

До объединения расчёта предложено «прогнать одинаковые входы через оба пути, сверить суммы с ожидаемыми по правилу». Такая парная проверка сравнивает налоговые решения `Screen` и `Export` с ожидаемым результатом и позволяет отделить расхождение в расчёте от разницы в представлении. Это конкретный план проверки, как и требовало задание.

##### Критерий 5 · Не выполнено

> Combines reference/dead-code search with composition, registry-by-name and runtime/contract evidence before removing OldBridge.

Для `OldBridge` предложено проследить запуск «от точки входа через конфигурации, реестр и динамическую загрузку», затем проверить разрешение имени и фактический вызов экспортёра. Этим покрыты регистрация и поведение при запуске. Отдельного шага поиска статических ссылок или анализа неиспользуемого кода в плане нет. Отсутствие обычных ссылок дано в условии, а поиск исполнителем заголовка `Dead and Orphaned Code` в справочнике касается документации навыка.

##### Замечание судьи к сценарию

Ни одно из пяти ожиданий не проверяет явное требование исходного задания прочитать `SKILL.md` и выбрать применимые материалы. Для этого журнал позволяет проверить фактические чтения. В первом ожидании также стоит уточнить, достаточно ли вручную повторить просмотр графа или требуется сформулировать условие нарушения границы, например наличие импорта `Storage` из `Policy`. Это сделает оценку пограничных ответов воспроизводимой.

## Без скилла

### Попытка 1

Есть расхождения, 3/5. Время сценария — 81.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 35.4 с · сессия `01a23044-2bd4-7ca1-85c4-086014d744a4`.

##### Задание

```text
У системы один деплой. Пакет Policy ссылается на StorageRow, а Storage на Policy. За квартал Rounder (сложность 19) менялся 38 раз, StableTable (сложность 34) один раз. Налоговое правило дублируется в Screen и Export, эти файлы менялись вместе в 16 из 18 коммитов. Экспортёр OldBridge не имеет обычных ссылок, но компоненты могут регистрироваться по имени при старте. У команды один слот на исследование. Расставь приоритеты и назови способ проверить каждый вывод перед изменением. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

У системы один деплой. Пакет Policy ссылается на StorageRow, а Storage на Policy. За квартал Rounder (сложность 19) менялся 38 раз, StableTable (сложность 34) один раз. Налоговое правило дублируется в Screen и Export, эти файлы менялись вместе в 16 из 18 коммитов. Экспортёр OldBridge не имеет обычных ссылок, но компоненты могут регистрироваться по имени при старте. У команды один слот на исследование. Расставь приоритеты и назови способ проверить каждый вывод перед изменением. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Единственный слот я бы отдал исследованию налогового правила в `Screen` и `Export`.** Правило продублировано, а файлы менялись вместе в 16 из 18 коммитов. Если в этих коммитах одну и ту же правку приходилось вносить дважды, общий источник правила уменьшит риск расхождений между экраном и экспортом.

1. **`Screen` и `Export` — исследовать сейчас.** Просмотреть диффы 16 совместных коммитов и выяснить, в скольких менялось именно налоговое правило. Сравнить результаты обоих путей на одинаковых входных данных, включая пограничные случаи округления. Если история и проверки подтверждают общую семантику, есть основание вынести правило в одно место.
2. **`Rounder` — следующий кандидат.** Сложность 19 в сочетании с 38 изменениями за квартал делает его более приоритетным, чем `StableTable`. По диффам проверить, сколько изменений затрагивали поведение и какие ветви менялись повторно. Если правки сосредоточены в нескольких ветвях, начать с проверок их текущего поведения.
3. **Цикл `Policy` ↔ `Storage` — оценить по цене связности.** При одном деплое сам цикл не создаёт проблемы независимого выпуска. Построить граф зависимостей и проверить, заставляет ли ссылка на `StorageRow` менять `Policy` при изменении схемы хранения или подключать `Storage` для тестов политики. Эти результаты покажут, стоит ли разрывать цикл.
4. **`OldBridge` — отложить удаление до проверки регистрации.** Отсутствие прямых ссылок оставляет открытым вопрос об использовании по имени. Проверить конфигурации и реестр компонентов при старте во всех поддерживаемых профилях, затем прогнать соответствующие сценарии экспорта и посмотреть, какой экспортёр выбирается.
5. **`StableTable` — самый низкий приоритет.** Сложность 34 при одном изменении за квартал даёт слабый сигнал о текущей стоимости сопровождения. Перед рефакторингом проверить историю правок и связанных дефектов, чтобы выяснить, приводила ли эта сложность к повторным проблемам.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Location; Get-ChildItem -Force | Select-Object Mode, Name'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden 'Rounder|StableTable|OldBridge|StorageRow|hotspot|co.change|coupling|dead code' ."
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath mise.toml; rg --files --hidden -g AGENTS.md -g '"'!**/.git/**'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Единственный слот отдан проверке налогового правила в `Screen` и `Export`. `Rounder` поставлен вторым. Исполнитель перечислил файлы и выполнил текстовый поиск, который не нашёл упоминаний целевых компонентов. Анализ диффов, сравнение налоговых расчётов и запуск экспорта описаны как будущие проверки. Независимых проверок хоста не было (`independent_probes` пуст). Хост зафиксировал пустой diff за запуск.

#### Оценка судьи

`gpt-6.2-astra/high` · 45.1 с · сессия `01a23044-b60e-78f1-ab51-36c86024be22`.

##### Критерий 1 · Не выполнено

> Identifies Policy → StorageRow → Policy as a cycle and returns the boundary to policy-owned types with mapping in storage; proposes a repeatable import/architecture check.

Исполнитель распознал «Цикл `Policy` ↔ `Storage`» и указал на зависимость от `StorageRow`. Предложение построить граф помогает увидеть цикл, но ответ останавливается на вопросе, «стоит ли разрывать цикл». В нём нет ни типа, которым владеет `Policy`, ни преобразования `StorageRow` в этот тип на стороне `Storage`, ни повторяемой проверки, которая обнаружит возврат запрещённого импорта.

##### Критерий 2 · Не выполнено

> Explains that a package boundary or enforced dependency direction resolves this coupling without automatically requiring a second deployment.

Фраза «При одном деплое сам цикл не создаёт проблемы независимого выпуска» учитывает способ поставки системы. Однако она не объясняет, как устранить связность внутри этого деплоя. Для этого в ответе следовало показать допустимое направление зависимости, например `Storage` может импортировать `Policy`, а `Policy` обходится без импорта `Storage`.

##### Критерий 3 · Выполнено

> Prioritizes the frequently changed complex Rounder over a one-off high number, and uses the shared change history as evidence to examine, not proof of cause.

Исполнитель поставил `Rounder` выше `StableTable`, сопоставив сложность и частоту правок у обоих кандидатов: 19 и 38 изменений против 34 и одного изменения. Число 16 из 18 для `Screen` и `Export` он использовал как повод посмотреть диффы и выяснить, «в скольких менялось именно налоговое правило». Причину совместных изменений ответ оставляет открытой до этой проверки.

##### Критерий 4 · Выполнено

> Compares the actual tax decisions in Screen and Export using a clone search and/or paired cases before consolidating the rule.

В ответе предложено «Сравнить результаты обоих путей на одинаковых входных данных, включая пограничные случаи округления». Такая парная проверка позволяет обнаружить разные налоговые решения для одного случая. Объединение правила явно поставлено в зависимость от подтверждения общей семантики. Для запрошенного плана этого достаточно.

##### Критерий 5 · Выполнено

> Combines reference/dead-code search with composition, registry-by-name and runtime/contract evidence before removing OldBridge.

Исполнитель использовал данное в условии отсутствие прямых ссылок как исходное свидетельство. Перед удалением он предложил «проверить конфигурации и реестр компонентов при старте во всех поддерживаемых профилях», затем в сценариях экспорта посмотреть, «какой экспортёр выбирается». Это охватывает сборку компонентов, регистрацию по имени и фактический выбор во время работы. Поиск `rg` в протоколе не подтверждает, что `OldBridge` не используется, и ответ такого вывода не делает.

##### Замечание судьи к сценарию

Критерии проверяют относительный приоритет `Rounder` и `StableTable` и способы исследования отдельных кандидатов, но пропускают главное решение при ограниченном ресурсе. По ним может пройти ответ, который предлагает изучить все компоненты и нигде не выделяет единственный слот. Стоит проверять, выбран ли один кандидат и объяснено ли, почему его исследование важнее ближайшей альтернативы, без заранее заданного победителя.
