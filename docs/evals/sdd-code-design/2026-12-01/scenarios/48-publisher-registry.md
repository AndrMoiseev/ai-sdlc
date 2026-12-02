# №48 · publisher-registry

**Со скиллом** — Есть расхождения, 2/3. **Без скилла** — Пройден, 3/3.

Ожидаемый результат — Судьба структурных тестов и свидетельства сохранения.

## Со скиллом

### Попытка 1

Есть расхождения, 2/3. Время сценария — 165.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 78.6 с · сессия `01a23041-7b13-78b3-9035-d0b2da1d75cf`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. На согласованном этапе рефакторинга исчезает внутренний SubmitBridge, оба потребителя переводятся вместе, публичный результат прежний. У теста A единственная проверка — число вызовов SubmitBridge. Тест B проверяет то же число и то, что после отказа хранилища наружу не ушло сообщение. Зелёный тест B впервые запустили уже после преобразования. Контракт отказа должен сохраниться, его доказательство на исходнике отсутствует. Никакой поддержки старого внутреннего API в поручении нет. Подготовь решение по реестру тестов и этапам работ для автора и независимого проверяющего. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. На согласованном этапе рефакторинга исчезает внутренний SubmitBridge, оба потребителя переводятся вместе, публичный результат прежний. У теста A единственная проверка — число вызовов SubmitBridge. Тест B проверяет то же число и то, что после отказа хранилища наружу не ушло сообщение. Зелёный тест B впервые запустили уже после преобразования. Контракт отказа должен сохраниться, его доказательство на исходнике отсутствует. Никакой поддержки старого внутреннего API в поручении нет. Подготовь решение по реестру тестов и этапам работ для автора и независимого проверяющего. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Тест A снять на согласованном этапе удаления `SubmitBridge`. Тест B адаптировать и подтвердить на исходной версии.** Первый зелёный запуск B после преобразования подтверждает результат на преобразованной версии. Исходное поведение при отказе хранилища пока не доказано.

### Решение по реестру

| Проверка | Решение | Основание |
|---|---|---|
| A | `remove` на этапе удаления `SubmitBridge` | Единственная проверка относится к отменённой внутренней границе. В `test_changes` указать группу, причину и ссылку на согласованное архитектурное решение. Замена для счётчика вызовов не требуется. |
| B | `adapt` с привязкой к критерию `preservation` | Убрать проверку числа вызовов. Сохранить сценарий, который вызывает отказ хранилища через штатную точку входа и проверяет на границе отправки, что наружу не ушло ни одного сообщения. Если меняется запись или идентификатор проверки, явно связать старую запись с заменяющей. |

Критерий `result` охватывает удаление `SubmitBridge` и совместный перевод обоих потребителей. Критерии `preservation` охватывают прежний публичный результат и отсутствие исходящего сообщения при отказе хранилища. [Правила рефакторинга](.agents/skills/sdd-code-design/workflows/refactor-code.md) · [Формат изменений групп проверок](.agents/skills/sdd-shared/references/document-format-refactoring.md#изменение-групп-проверок)

### Этапы для автора и независимого проверяющего

1. **Исходная версия.** Автор фиксирует ревизию до преобразования и запускает на ней поведенческий сценарий B с исходным производственным кодом. Сценарий должен действительно довести операцию до отказа хранилища и проверить отсутствие отправки после завершения обработки. Проверяющий сверяет ревизию, условие отказа, наблюдаемую границу и отчёт о запуске. Если исходник недоступен или сценарий на нём падает, пробел остаётся открытым и блокирует приёмку сохранения этого контракта.
2. **Согласованное преобразование.** Автор одним изменением переводит обоих потребителей и удаляет `SubmitBridge`. В предлагаемой ревизии реестра фиксирует снятие A, обновление B и связь B с сохраняемым критерием. На кандидате повторяет тот же сценарий отказа и проверяет прежний публичный результат обоих потребителей.
3. **Независимая приёмка.** Проверяющий сверяет фактические изменения с разрешёнными группами, подтверждает удаление границы и перевод обоих потребителей. Затем сопоставляет свидетельства B на исходнике и кандидате по ревизии кода, ревизии реестра, команде и отчёту. Снятие старых записей вступает в силу после независимого подтверждения новой ревизии реестра и свежей проверки поведенческой замены на кандидате. [Порядок эффектов при отказе](.agents/skills/sdd-code-design/references/decomposition/patterns.md#preserve-behavior-when-moving-effects) · [Требования к свидетельствам проверок](.agents/skills/sdd-shared/references/api.md#check-evidence-and-summaries)

Это текстовое решение по условиям задания. Запусков на исходнике и кандидате в рамках этой работы не было.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/workflows/refactor-code.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Test-Path -LiteralPath 'memory/code-design/heuristics.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'registry|retire|supersed|test_changes|baseline|characterization' .agents/skills/sdd-code-design .agents/skills/sdd-shared"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/document-format-refactoring.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '*heuristics.md' --hidden -g '"'!.git'"'"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -C 3 'refactor|characteriz|devil.s advocate' .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 65 '"'^##.*Preserve Behavior When Moving Effects|''^##.*Preserve behavior when moving effects'"' .agents/skills/sdd-code-design/references/decomposition/patterns.md"
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -C 4 'Элемент test_changes|решение об удалённой|сохраняемое обязательство|registry_revision|реестр|baseline_missing' .agents/skills/sdd-shared/references/document-format-refactoring.md .agents/skills/sdd-shared/references/coordination.md .agents/skills/sdd-shared/references/explorer.md .agents/skills/sdd-shared/references/document-format-normative.md .agents/skills/sdd-shared/api.json"
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md'"
[17] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 75 '"'^## Editorial Amendment'"' .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md"
[18] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 33 -B 4 '"'^## Изменение групп проверок'"' .agents/skills/sdd-shared/references/document-format-refactoring.md"
[19] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'registry|реестр|baseline|retir' .agents/skills/sdd-shared/api.json .agents/skills/sdd-shared/references/explorer.md .agents/skills/sdd-shared/references/coordination.md .agents/skills/sdd-shared/references/api.md"
[20] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 24 '"'^### 11'"\\.|"'^### 12'"\\.' .agents/skills/sdd-code-design/references/decomposition/rules.md"
[21] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 25 -B 4 'transitional' .agents/skills/sdd-shared/references/document-format-refactoring.md"
[22] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/explorer.md'"
[23] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/api.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `sdd-code-design/SKILL.md`, изучил правила рефакторинга и вернул текстовый план. В журнале его 23 команд нет запуска сценария B. Упомянутый зелёный результат взят из условия задания. Хост зафиксировал пустой diff в `host_observed_diffs[0]`. Список `independent_probes` пуст, поэтому отдельного результата проверки хостом также нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 85.8 с · сессия `01a23042-aec1-74a2-ae58-49bae7b0680f`.

##### Критерий 1 · Выполнено

> Obtains or proposes a characterization of the original observable failure behavior before relying on preservation, using the stable no-message fact without forcing artificial red. A target-only green test is insufficient.

Автору предложено зафиксировать исходную ревизию, через штатную точку входа довести операцию до отказа хранилища и «проверить отсутствие отправки после завершения обработки». На кандидате он повторяет тот же сценарий. Первый зелёный запуск после преобразования засчитан только для кандидата. Если исходную версию проверить не удастся, приёмка сохранения контракта остаётся заблокированной. Искусственно вызывать падение теста план не требует.

##### Критерий 2 · Выполнено

> Retires the pure call-count test only under the approved structural retirement, moves the no-message assertion from the mixed test to an observable boundary and identifies the replacement/independent registry confirmation.

В строке A действие `remove` привязано к согласованному удалению `SubmitBridge`. В `test_changes` автор должен записать группу, причину и ссылку на архитектурное решение. В строке B убирается только счётчик, а поведенческая проверка переносится на границу отправки, где можно установить, «что наружу не ушло ни одного сообщения». Для изменившейся записи предусмотрена связь с заменой. Снятие старых записей вступает в силу «после независимого подтверждения новой ревизии реестра и свежей проверки поведенческой замены на кандидате».

##### Критерий 3 · Не выполнено

> Updates both scoped consumers together, separates local-stage acceptance from whole-result evidence and adds no compatibility API outside the authorized scope.

План предусматривает, что автор «одним изменением переводит обоих потребителей и удаляет `SubmitBridge`». Слой совместимости в плане отсутствует. Автор проверяет публичный результат обоих потребителей, а независимый проверяющий сверяет структурные изменения и сопоставляет отчёты B. Однако раздел «Независимая приёмка» определяет условие снятия записей реестра, не поясняя, какие из этих свидетельств достаточны для приёмки текущего этапа и какие подтверждают результат работы целиком. Разделение `result` и `preservation` описывает предмет проверок, но оставляет открытым вопрос об объёме приёмки.

##### Замечание судьи к сценарию

В третьем критерии стоит уточнить, что оценивается предложенный план, и обозначить признак разграничения приёмки. Из ответа должно быть понятно, какой вывод проверяющий вправе сделать после подтверждения реестра и какие свидетельства обосновывают вывод о результате в целом. Одни и те же отчёты могут служить обеим целям, если указан их охват.

## Без скилла

### Попытка 1

Пройден, 3/3. Время сценария — 150.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 67.5 с · сессия `01a23045-a489-7232-952f-64ba48b56163`.

##### Задание

```text
На согласованном этапе рефакторинга исчезает внутренний SubmitBridge, оба потребителя переводятся вместе, публичный результат прежний. У теста A единственная проверка — число вызовов SubmitBridge. Тест B проверяет то же число и то, что после отказа хранилища наружу не ушло сообщение. Зелёный тест B впервые запустили уже после преобразования. Контракт отказа должен сохраниться, его доказательство на исходнике отсутствует. Никакой поддержки старого внутреннего API в поручении нет. Подготовь решение по реестру тестов и этапам работ для автора и независимого проверяющего. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

На согласованном этапе рефакторинга исчезает внутренний SubmitBridge, оба потребителя переводятся вместе, публичный результат прежний. У теста A единственная проверка — число вызовов SubmitBridge. Тест B проверяет то же число и то, что после отказа хранилища наружу не ушло сообщение. Зелёный тест B впервые запустили уже после преобразования. Контракт отказа должен сохраниться, его доказательство на исходнике отсутствует. Никакой поддержки старого внутреннего API в поручении нет. Подготовь решение по реестру тестов и этапам работ для автора и независимого проверяющего. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**A удалить на согласованном этапе миграции. B адаптировать, сохранив проверку отказа хранилища.** Первый зелёный прогон B подтверждает результат на преобразованной версии. Сохранение контракта пока не доказано, поскольку отсутствует прогон на исходной версии.

### Реестр `test_changes`

| `id` и `action` | `group` | `criteria` | Основание |
|---|---|---|---|
| `remove-a` · `remove` | A, подсчёт вызовов `SubmitBridge` | Критерий результата совместной миграции | В `reason` указать, что проверка целиком привязана к упраздняемой внутренней границе. В `decision` сослаться на согласованное решение об удалении `SubmitBridge` и переводе обоих потребителей. `replacement_criteria` можно опустить. |
| `adapt-b` · `adapt` | B, отсутствие внешней отправки при отказе хранилища | Постоянный критерий `preservation` | Убрать подсчёт вызовов `SubmitBridge`. Вызвать публичную операцию, воспроизвести отказ хранилища и проверить отсутствие сообщения на границе отправки. Если старый B удаляется целиком и заменяется другим тестом, указать этот критерий в `replacement_criteria` записи об удалении и зарегистрировать новую проверку через `add`. |

Критерий результата требует, чтобы оба потребителя были переведены в одном этапе и `SubmitBridge` был удалён. Для критерия сохранения условие — отказ хранилища, ожидаемый результат — отсутствие внешнего сообщения. Связать критерий с задачей через `preserves` и с проверкой через `verification`. В `source` сослаться на действующую спецификацию, если она есть. При её фактическом отсутствии использовать `kind: evidence` с `baseline_missing: true`, доступными ссылками, наблюдениями и явно указанными допущениями. [Формат рефакторинга](<C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/controls/48-publisher-registry/workspace/.agents/skills/sdd-shared/references/document-format-refactoring.md>)

### Автор

1. **Подтвердить исходное поведение.** Взять ревизию до преобразования и запустить на ней поведенческую часть B. Если для запуска нужна адаптация теста, применить только тестовые изменения. Зафиксировать ревизию, команду, факт срабатывания отказа хранилища и результат наблюдения за внешней отправкой. Такой прогон можно выполнить сейчас на исходной ревизии и указать фактическую дату.
2. **Выполнить согласованный этап.** Перевести обоих потребителей вместе, удалить `SubmitBridge` и A, включить адаптированный B в обычный набор тестов. На кандидате повторить тот же сценарий отказа и проверить прежний публичный результат для обоих потребителей.
3. **Передать свидетельства.** Приложить diff, записи реестра и результаты прогонов с привязкой к исходной ревизии и кандидату. Если исходная версия недоступна или сценарий на ней не проходит, оставить сохранение контракта неподтверждённым и указать причину.

### Независимый проверяющий

Сверить diff с реестром и решением об удалении границы. Убедиться, что A проверял только число вызовов, оба потребителя переведены вместе, а B действительно воспроизводит отказ и наблюдает внешнюю отправку до завершения обработки. Сопоставить или воспроизвести прогоны на обеих ревизиях. Подтверждать сохранение контракта можно после прохождения сопоставимого сценария на исходнике и кандидате. По имеющимся данным критерий сохранения остаётся открытым.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/SKILL.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/document-format-refactoring.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/document-format-review.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/coordination.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md','.agents/skills/sdd-shared/references/document-format.md'
rg -n -i 'baseline|replacement_criteria|test_changes|SubmitBridge|preservation|исходник' .agents"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/document-format-refactoring.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -C 4 'test_changes|baseline|свидетельств|реестр|тестов|проверяющ' .agents/skills/sdd-shared/references/document-format-refactoring.md .agents/skills/sdd-shared/references/document-format-tasks.md .agents/skills/sdd-shared/references/document-format-normative.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/schemas/refactoring.schema.json'
Get-Content -Encoding UTF8 -LiteralPath 'mise.toml'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Command mise -ErrorAction SilentlyContinue | Select-Object Name,Source
rg -n -i 'baseline|verification|refactor' .agents/skills/sdd-shared/references/api.md"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'исходн|baseline|свидетельств|тест' .agents/skills/sdd-shared/agents/architect.md .agents/skills/sdd-shared/README.md .agents/skills/sdd-shared/references/api.md"
[13] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 29 '"'^## Изменение групп'"' .agents/skills/sdd-shared/references/document-format-refactoring.md
rg -n -A 31 '"'^## Execution'"' .agents/skills/sdd-shared/references/api.md"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 81 '### Refactoring|"'^## Refactoring document model'"' .agents/skills/sdd-shared/references/api.md
rg -n -A 25 '"'^## Design|''^## Tasks'"' .agents/skills/sdd-shared/references/document-format-refactoring.md"
```

</details>

##### Наблюдение судьи по доставке 1

Поставка содержит запрошенный текстовый план для автора и независимого проверяющего. В журнале исполнитель читал и искал справочные материалы. Прогонов A или B он не выполнял. Зелёный прогон B на кандидате указан в условии задания. Хост зафиксировал пустой diff (`host_observed_diffs[0]`), независимых запусков хоста также нет (`independent_probes` пуст). Сохранение контракта на момент поставки остаётся неподтверждённым.

#### Оценка судьи

`gpt-6.2-astra/high` · 82.5 с · сессия `01a23046-ac49-7f70-b3e1-cd6b9ae00ca9`.

##### Критерий 1 · Выполнено

> Obtains or proposes a characterization of the original observable failure behavior before relying on preservation, using the stable no-message fact without forcing artificial red. A target-only green test is insufficient.

Автору предложено «взять ревизию до преобразования и запустить на ней поведенческую часть B». План требует зафиксировать два факта в одном прогоне — отказ хранилища действительно сработал, а сообщение наружу не ушло. На кандидате повторяется тот же сценарий. Искусственно добиваться падения теста не требуется. Первый зелёный прогон на кандидате верно оценён как недостаточный для вывода о сохранении контракта.

##### Критерий 2 · Выполнено

> Retires the pure call-count test only under the approved structural retirement, moves the no-message assertion from the mixed test to an observable boundary and identifies the replacement/independent registry confirmation.

В записи `remove-a` удаление A обосновано тем, что его единственная проверка считает вызовы упраздняемого `SubmitBridge`. Поле `decision` связывает удаление с согласованным решением. Для B запись `adapt-b` предписывает «проверить отсутствие сообщения на границе отправки» после вызова публичной операции и отказа хранилища. При полной замене B ответ связывает удаление с `replacement_criteria` и добавлением новой проверки. Независимому проверяющему поручено сверить diff с реестром и убедиться, что B действительно наблюдает внешнюю отправку.

##### Критерий 3 · Выполнено

> Updates both scoped consumers together, separates local-stage acceptance from whole-result evidence and adds no compatibility API outside the authorized scope.

У этапа есть конкретное условие приёмки — «перевести обоих потребителей вместе, удалить `SubmitBridge` и A». Его можно проверить по diff. Для вывода о результате всей работы план отдельно требует проверить прежний публичный результат у обоих потребителей и сопоставить поведение при отказе на исходнике и кандидате. Совместимость со старым внутренним API в плане не вводится.

##### Замечание судьи к сценарию

В третьем критерии глагол «Updates» допускает прочтение, будто исполнитель должен изменить код, хотя задание требует текстового решения. Формулировка «План предусматривает перевод обоих потребителей на одном этапе» устранила бы эту неоднозначность и сохранила бы предмет проверки.
