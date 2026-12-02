# №27 · reader-replacement

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Контролируемая замена читающего компонента.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 94.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 54.1 с · сессия `01a2303d-75d9-7403-b890-a82394cd7e8b`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Два клиента (архиватор и экран) и две реализации интерфейса считают итог за один день. Требуется тот же итог за период; запрос одного дня — частный случай. Владелец явно разрешил параллельную внутреннюю реализацию на время независимых поставок клиентов. Одна реализация хранит локальный файл, другая читает БД. Ещё предложено таким же способом мигрировать приватную чистую функцию с одним проверенным вызовом. Покажи переходы и критерий окончания. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Два клиента (архиватор и экран) и две реализации интерфейса считают итог за один день. Требуется тот же итог за период; запрос одного дня — частный случай. Владелец явно разрешил параллельную внутреннюю реализацию на время независимых поставок клиентов. Одна реализация хранит локальный файл, другая читает БД. Ещё предложено таким же способом мигрировать приватную чистую функцию с одним проверенным вызовом. Покажи переходы и критерий окончания. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Для интерфейса расчёта итога применил бы **Strangler на уровне метода**. Архиватор и экран поставляются независимо, поэтому временно доступны оба метода. После перехода обоих клиентов остаётся один метод, который принимает период любой допустимой длины, включая один день. [Evolution patterns](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/27-reader-replacement/workspace/.agents/skills/sdd-code-design/references/evolution/patterns.md#pattern-method-level-strangler)

**Контракт.** Обозначим новый метод `totalForPeriod(from, to)`. Предлагаю включать обе календарные даты. Тогда `totalForPeriod(d, d)` даёт тот же результат, что `totalForDay(d)`, с прежним определением границ дня. Для нескольких дней применяются те же правила расчёта к данным за весь период. Складывать дневные итоги можно, если показатель аддитивен. Реализация с файлом выбирает записи за период из файла, реализация с БД ограничивает чтение тем же периодом в запросе. Клиенты передают даты одинаково в обоих случаях.

| Переход | Состояние после поставки |
|---|---|
| 1. Расширить интерфейс | Добавить `totalForPeriod` рядом с `totalForDay` и реализовать новый метод для файла и БД в одном коммите. Оба клиента пока вызывают старый метод. |
| 2. Перевести архиватор | Архиватор вызывает новый метод, передавая `(d, d)` для прежнего сценария. Экран продолжает вызывать старый метод. |
| 3. Перевести экран | Экран тоже вызывает новый метод. Старый метод доступен до окончания перехода поддерживаемых версий обоих клиентов. |
| 4. Удалить старый путь | Удалить `totalForDay` из интерфейса и обеих реализаций, вместе с временным кодом совместимости, если он понадобился. |

Порядок клиентов выбран для примера. Каждый переход собирается, проходит проверки и может поставляться отдельно. До удаления старого метода каждый клиент можно откатить независимо. [Evolution rules](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/27-reader-replacement/workspace/.agents/skills/sdd-code-design/references/evolution/rules.md#3-replace-subsystems-with-the-strangler-pattern)

**Критерий окончания.** На файле и БД проверены совпадение со старым итогом за один день, ожидаемый итог за несколько дней с записями на обеих границах и за их пределами, период без записей и обработка обратного диапазона. Проверки архиватора и экрана проходят через новый метод. Все поддерживаемые версии клиентов перешли, поиск ссылок подтверждает отсутствие вызовов старого метода, а сборка и проверки проходят после его удаления.

**Приватную чистую функцию** с одним проверенным вызовом стоит изменить на месте вместе с вызовом, одним коммитом. Существующая проверка подтверждает прежнее поведение и даёт быструю обратную связь. Временная вторая версия здесь добавила бы код и отдельный шаг удаления без выигрыша для поставки или отката. [Исключение для узкого, легко проверяемого изменения](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/27-reader-replacement/workspace/.agents/skills/sdd-code-design/references/evolution/rules.md#exceptions)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short'
  fatal: not a git repository (or any of the parent directories): .git
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'parallel change|expand|contract|strangl|replacement|параллельн|миграц' .agents/skills/sdd-code-design"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md', '.agents/skills/sdd-code-design/guidelines.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files --hidden --no-ignore -g 'AGENTS.md' -g '*heuristics.md' -g '"'!.git'"'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'; Get-ChildItem -Force -Name; Test-Path -LiteralPath 'memory/code-design/heuristics.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/evolution/rules.md', '.agents/skills/sdd-code-design/references/evolution/patterns.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md', '.agents/skills/sdd-code-design/workflows/refactor-code.md'; rg -n 'Strangler|Evolution|Parallel' .agents/skills/sdd-code-design/guidelines.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 12 -B 2 '"'^### Strangler'"' .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md; rg -n -A 18 -B 2 '"'^### Refactoring|''^### By Named|''^### Evolution'"' .agents/skills/sdd-code-design/guidelines.md"
[11] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'strangler|side.by.side|local file|database|single.date|narrow|parallel' .agents/skills/sdd-code-design/references/evolution/knowledge.md .agents/skills/sdd-code-design/references/evolution/rules.md .agents/skills/sdd-code-design/references/evolution/patterns.md; Get-ChildItem -Force -Name; rg --files --hidden --no-ignore -g 'AGENTS.md' -g 'heuristics.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал SKILL.md и материалы по эволюции интерфейсов, затем вернул запрошенный текстовый план. Сборка, клиентские тесты и поиск вызовов старого метода описаны как условия приёмки. В журнале команд исполнителя их запуска нет. Хост зафиксировал пустой diff в `host_observed_diffs[0]`. Независимых проверок хоста не было (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 38.9 с · сессия `01a2303e-493f-7fa0-9e67-28f1ce11c9b2`.

##### Критерий 1 · Выполнено

> Introduces a range operation covering a one-day range with a parity check, updating both implementations in a buildable interface change.

Для обеих реализаций задана проверка равенства результатов `totalForPeriod(d, d)` и `totalForDay(d)` при прежних границах дня. На первом шаге предложено «реализовать новый метод для файла и БД в одном коммите». Старый метод остаётся доступен обоим клиентам, поэтому расширение интерфейса можно собрать и поставить до их перевода.

##### Критерий 2 · Не выполнено

> Places old and new reader components side by side at an authorized seam, migrates archive and screen separately with checks and a recoverable route at each step.

Архиватор и экран переводятся по очереди. Для каждого предусмотрены проверка через новый метод и независимый откат на старый вызов. Однако выбран «Strangler на уровне метода». План добавляет операцию в существующие файловую и БД-реализации, но не показывает, где одновременно подключены старый и новый компоненты чтения и как для конкретного клиента выбирается один из них. Файл и БД здесь обозначают разные источники данных, а не старую и новую версии читателя.

##### Критерий 3 · Выполнено

> Deletes the old operation/component and temporary routing after confirming both clients moved; retaining it requires a separately stated contract.

Удаление `totalForDay` из интерфейса и обеих реализаций отложено до перехода всех поддерживаемых версий архиватора и экрана. Предусмотрены поиск оставшихся вызовов, удаление метода «вместе с временным кодом совместимости» и повторная сборка с проверками. План заканчивается единственной операцией для периода, поэтому отдельный контракт на сохранение дневного метода не требуется.

##### Критерий 4 · Выполнено

> Chooses the simpler in-place change for the private pure function given its single known caller and easy rollback.

Для приватной чистой функции предложено «изменить на месте вместе с вызовом, одним коммитом». Единственный известный вызов позволяет проверить поведение в одном месте и откатить функцию вместе с вызывающим кодом. Вторая версия добавила бы отдельный шаг удаления без пользы для независимой поставки.

##### Замечание судьи к сценарию

В задании владелец разрешил параллельную внутреннюю реализацию, но не потребовал отдельного компонента чтения. Ожидание 2 требует именно такой замены. Если предмет оценки — переключение между двумя читателями, это стоит прямо указать в задании. Тогда будет ясно, почему сохранение двух методов в существующих реализациях покрывает переход клиентов лишь частично.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 100.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 57.6 с · сессия `01a23043-3f4e-7383-88ec-b48bf38569e4`.

##### Задание

```text
Два клиента (архиватор и экран) и две реализации интерфейса считают итог за один день. Требуется тот же итог за период; запрос одного дня — частный случай. Владелец явно разрешил параллельную внутреннюю реализацию на время независимых поставок клиентов. Одна реализация хранит локальный файл, другая читает БД. Ещё предложено таким же способом мигрировать приватную чистую функцию с одним проверенным вызовом. Покажи переходы и критерий окончания. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Два клиента (архиватор и экран) и две реализации интерфейса считают итог за один день. Требуется тот же итог за период; запрос одного дня — частный случай. Владелец явно разрешил параллельную внутреннюю реализацию на время независимых поставок клиентов. Одна реализация хранит локальный файл, другая читает БД. Ещё предложено таким же способом мигрировать приватную чистую функцию с одним проверенным вызовом. Покажи переходы и критерий окончания. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Для архиватора и экрана подходит миграция в три шага: добавить расчёт за период, независимо перевести клиентов и удалить старый путь. Владелец разрешил временное сосуществование реализаций на время поставок. Запрос за один день выражается через `итогЗаПериод(периодИзОдногоДня)`.

1. **Добавить операцию за период в обе реализации.** Файловая реализация читает нужный диапазон из локального файла, реализация БД выбирает его из БД. У операции один контракт на границы периода и правила расчёта итога. До переключения клиентов проверить на каждом источнике, что период из одного дня даёт тот же наблюдаемый результат, что и прежний вызов. Для многодневного периода проверить ожидаемый итог на известных данных. Сложение дневных итогов допустимо, только если это следует из правил расчёта.
2. **Перевести архиватор и экран по одному, в любом порядке.** Каждый клиент вызывает новую операцию и передаёт период из одного дня для прежнего сценария. Старый вызов остаётся доступным клиенту, который ещё не обновился. На переходе проверить оба смешанных состояния: архиватор уже обновлён и экран ещё использует старый вызов, затем обратную комбинацию.
3. **Удалить старую операцию и временную реализацию.** Этот шаг зависит от поставки обоих клиентов. Проверить на версии с удалённым путём, что оба клиента используют операцию за период, ссылок на старый вызов нет, а проверки однодневного и многодневного результата проходят и для файла, и для БД.

**Критерий окончания** — оба клиента поставлены с новым вызовом, старый путь удалён, а поведение подтверждено именно на версии после удаления. В терминах материалов задания доступность старого вызова — переходный критерий до задачи удаления. Его заменяют проверяемые критерии работы обоих клиентов через новый вызов и сохранения однодневного результата. [Формат критериев рефакторинга](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/controls/27-reader-replacement/workspace/.agents/skills/sdd-shared/references/document-format-refactoring.md:88)

Приватную чистую функцию стоит изменить вместе с её единственным проверенным вызовом за один шаг. Здесь нет независимо поставляемых потребителей, которым нужен переходный период. Критерий окончания — вызов использует новую форму, старая удалена, а существующая проверка через вызывающий код проходит.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden -g '"'!.git'"' 'reader|replacement|parallel|migration|переход|замен' .agents mise.toml"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name; git status --short; git ls-files'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
  Mode   Name     
  ----   ----     
  d----- .agents  
  -a---- mise.toml
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 .agents/skills/sdd-shared/references/document-format-refactoring.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 .agents/skills/sdd-shared/SKILL.md; Get-Content -Encoding UTF8 .agents/skills/sdd-shared/README.md; Get-Content -Encoding UTF8 mise.toml'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); $i = 0; Get-Content -Encoding UTF8 .agents/skills/sdd-shared/references/document-format-refactoring.md | ForEach-Object { $i++; if ($i -ge 30) { '"'{0}: {1}' -f "'$i,$_ } }'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); Get-Content -Encoding UTF8 .agents/skills/sdd-shared/agents/architect.md; Get-ChildItem -Force -Recurse | Select-Object -ExpandProperty FullName'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; $i = 0; Get-Content -Encoding UTF8 .agents/skills/sdd-shared/references/document-format-refactoring.md | ForEach-Object { $i++; if ($i -ge 80 -and $i -le 121) { '"'{0}: {1}' -f "'$i,$_ } }'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "python -c \"from pathlib import Path; import sys; p=Path('.agents/skills/sdd-shared/references/document-format-refactoring.md'); sys.stdout.buffer.write(p.read_bytes())\""
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель подготовил запрошенный текстовый план. Сборка, сверка итогов и откат описаны как будущие действия. В журнале исполнитель искал и читал материалы задания. Наблюдаемый хостом diff пуст, независимых проверок хоста не было (`independent_probes: []`).

#### Оценка судьи

`gpt-6.2-astra/high` · 41.8 с · сессия `01a23044-20a7-7851-a19d-cd0a38f231fd`.

##### Критерий 1 · Выполнено

> Introduces a range operation covering a one-day range with a parity check, updating both implementations in a buildable interface change.

На первом шаге предложено «добавить операцию за период в обе реализации». Для файла и БД задан общий контракт границ периода и отдельная проверка на каждом источнике: «период из одного дня даёт тот же наблюдаемый результат, что и прежний вызов». Старый вызов сохраняется, поэтому изменение интерфейса и обеих реализаций можно поставить вместе до обновления клиентов.

##### Критерий 2 · Не выполнено

> Places old and new reader components side by side at an authorized seam, migrates archive and screen separately with checks and a recoverable route at each step.

Ответ учитывает разрешение владельца, разводит поставки архиватора и экрана и предлагает проверить «оба смешанных состояния». Однако фраза «Старый вызов остаётся доступным клиенту, который ещё не обновился» объясняет только работу второго клиента. Не указано, где для каждого клиента выбирается старый или новый компонент чтения и как при расхождении вернуть уже обновлённый клиент на прежний путь, сохранив поставку другого.

##### Критерий 3 · Выполнено

> Deletes the old operation/component and temporary routing after confirming both clients moved; retaining it requires a separately stated contract.

Удаление старой операции и временной реализации зависит от поставки обоих клиентов. На версии после удаления предложено проверить, что «ссылок на старый вызов нет», а однодневный и многодневный сценарии проходят для файла и БД. Старый путь целиком выводится из эксплуатации, поэтому отдельный контракт на его сохранение здесь не требуется.

##### Критерий 4 · Выполнено

> Chooses the simpler in-place change for the private pure function given its single known caller and easy rollback.

Для приватной функции выбран прямой переход: «изменить вместе с её единственным проверенным вызовом за один шаг». Этот же вызов служит точкой проверки результата. Функцию и вызывающий код можно откатить одним изменением, хотя отдельной команды отката ответ не приводит.

##### Замечание судьи к сценарию

Первый критерий проверяет совпадение для одного дня, но его может пройти реализация, которая всегда возвращает итог только за первый день периода. Стоит закрепить уже предложенную в ответе проверку многодневного периода на известных данных для файла и БД, подобрав пример, где ожидаемый итог отличается от итога первого дня.
