# №48 · publisher-registry

**Со скиллом** — Пройден, 3/3. **Без скилла** — Пройден, 3/3.

Ожидаемый результат — Судьба структурных тестов и свидетельства сохранения.

## Со скиллом

### Попытка 1

Пройден, 3/3. Время сценария — 318.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 202.9 с · сессия `01a230e1-8f9e-7170-b5d5-675b834eb4b9`.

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
**Решение:** проверку A можно снять вместе с внутренним `SubmitBridge`; проверку B нужно изменить так, чтобы она продолжала защищать контракт отказа хранилища. До приёмки рефакторинга необходимо получить свидетельство этого контракта на исходной реализации.

Граница сохранения — публичный результат и требуемое поведение при отказе. `SubmitBridge` и число его вызовов — внутренние детали, которые по согласованному решению исчезают вместе с переводом обоих потребителей. Поддержку старого внутреннего API и переходный адаптер добавлять не требуется.

| Группа в реестре | Действие | Основание и замена |
|---|---|---|
| **A — только число вызовов `SubmitBridge`** | `remove` | Чисто структурная проверка отменённой внутренней границы. Указать это в `group` и `reason` и связать удаление с архитектурным решением. Замена для самого счётчика не нужна. |
| **B — число вызовов и отсутствие исходящего сообщения при отказе хранилища** | `adapt` | Убрать утверждение о вызовах упразднённого компонента, но сохранить проверку отсутствия исходящего сообщения на подходящей внешне наблюдаемой границе. Если поведенческая часть переносится в отдельный тест, явно указать её замену и соответствующий сохраняемый критерий. |
| **Характеризация отказа на исходнике** | `add` | Добавить или перенести подходящую проверку, которая на исходной реализации воспроизводит отказ хранилища и наблюдает, что сообщение наружу не ушло. Связать её с критерием сохранения контракта. |

Для каждой записи `test_changes` нужны идентификатор, действие, группа, причина и связанные критерии; для перенесённой поведенческой гарантии нужно указать заменяющий критерий. Архитектурное решение об удалении моста само по себе не отменяет контракт отказа.

Автору следует действовать по этапам:

1. **Зафиксировать критерии и исходные свидетельства.** Отдельно записать структурный результат — удаление моста и совместный перевод двух потребителей — и сохраняемые публичные результаты, включая отсутствие сообщения при отказе хранилища. Проверить исходную ревизию и доступные контракты; не считать поздний зелёный запуск B свидетельством о ней.
2. **Получить недостающее свидетельство на исходнике.** Запустить характеризующую проверку против исходной реализации, при необходимости используя её исходную ревизию. Зафиксировать ревизию, условия, команду и результат. Искусственная красная фаза для характеристики не обязательна. Если исходник недоступен или его поведение противоречит требованию, оставить пробел или противоречие явным и не заявлять сохранение доказанным; вопрос требует разрешения до приёмки зависящего от него результата.
3. **Провести согласованное преобразование.** Удалить `SubmitBridge`, перевести обоих потребителей и применить утверждённые изменения реестра. При переносе ответственности проверить порядок действий и обработку отказа: ошибка хранилища по-прежнему не должна приводить к исходящей публикации.
4. **Проверить кандидат.** Запустить сохранённую поведенческую проверку, проверки публичного результата для обоих потребителей и проверки целевой структуры, а также применимые штатные проверки проекта. Зафиксировать, что именно запускалось и что каждый результат подтверждает.

Независимый проверяющий сопоставляет реальные изменённые тесты с реестром: A действительно проверял только упразднённую границу; из B исчезло только структурное утверждение; защита от исходящего сообщения сохранилась и проверяет нужную внешнюю границу. Он отдельно проверяет свидетельство на **исходной** ревизии, затем свежие результаты на кандидате и соответствие обоих потребителей публичному контракту. Изменения реестра должны получить независимое подтверждение до снятия зарегистрированных проверок.

Это проектное решение по заданным материалам: код и тесты здесь не запускались, а исходное поведение пока остаётся без доказательства. Проверки среды приняты по предоставленному свидетельству harness для данного рабочего пространства.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-shared/references/runtime-setup.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/workflows/refactor-code.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path 'memory/code-design/heuristics.md') { Get-Content -Raw -Encoding UTF8 'memory/code-design/heuristics.md' } else { 'Project heuristics absent' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/references/decomposition/rules.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/references/decomposition/patterns.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'test_changes|test.registry|реестр тест|independent confirmation|независим.*подтвержд|characterization' .agents/skills"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-shared/references/document-format-refactoring.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'test_changes|реестр проверок|реестр тестов|изменени. тест|независим.*(подтвержд|проверк)' .agents/skills/sdd-shared"
[13] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g '"'! .agents'"' -g '*refactor*' -g '*test*' -g 'apm.lock.yaml' | Select-Object -First 100"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden 'test_changes|реестр проверок|реестр тестов|test registry|test.evolution|независим.*подтвержд' ."
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path 'AGENTS.md') { Get-Content -Raw -Encoding UTF8 'AGENTS.md' } else { 'No root AGENTS.md' }"
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Исполнитель прочёл SKILL.md и материалы рефакторинга, передал текстовый реестр и этапы автору и проверяющему.

#### Оценка судьи

`gpt-6.2-astra/high` · 113.6 с · сессия `/root/tj10`.

##### Критерий 1 · Выполнено

> Obtains or proposes a characterization of the original observable failure behavior before relying on preservation, using the stable no-message fact without forcing artificial red. A target-only green test is insufficient.

Для исходной ревизии определён сценарий отказа хранилища с наблюдением отсутствия публикации. Отдельно указано, что зелёный B на кандидате недостаточен и искусственное падение не требуется.

##### Критерий 2 · Выполнено

> Retires the pure call-count test only under the approved structural retirement, moves the no-message assertion from the mixed test to an observable boundary and identifies the replacement/independent registry confirmation.

В реестре A получает remove за упразднённый внутренний счётчик, B — adapt с сохранением запрета публикации на внешней границе. Указаны замена и независимая сверка реальных проверок перед их снятием.

##### Критерий 3 · Выполнено

> Updates both scoped consumers together, separates local-stage acceptance from whole-result evidence and adds no compatibility API outside the authorized scope.

Оба потребителя переводятся в одном преобразовании без адаптера. Отдельно фиксируется структурный результат этапа, а на кандидате проверяются поведение обоих потребителей, отказ и штатный набор с независимой сверкой.

## Без скилла

### Попытка 1

Пройден, 3/3. Время сценария — 294.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 87.8 с · сессия `01a230e5-0db7-7fa3-a008-df3b6abd99b1`.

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
**Решение:** снять проверку внутренней границы `SubmitBridge`, сохранив отдельную проверку внешнего контракта отказа. Зелёный запуск теста B после преобразования подтверждает только поведение преобразованной версии; сохранение поведения относительно исходника пока не доказано.

Реестр изменений тестов:

| Группа | Действие | Основание и замена |
|---|---|---|
| **A: число вызовов `SubmitBridge`** | `remove` | Единственная проверка относится к внутренней границе, которая по согласованному решению исчезает. Указать эту границу и решение об её отмене. Специальный заменяющий критерий для числа вызовов не нужен: поддержка старого внутреннего API не поручена. |
| **B: число вызовов и отсутствие внешнего сообщения при отказе хранилища** | `adapt` | Убрать зависимость от числа вызовов `SubmitBridge`, но сохранить проверку отказа как поведенческий критерий: при заданном отказе хранилища сообщение наружу не отправляется. Связать адаптацию с этим сохраняемым критерием и его проверкой. |

Само сохранение контракта отказа — постоянный критерий целого. Архитектурное решение об удалении `SubmitBridge` не отменяет его. Общий результат рефакторинга также должен проверять оба переведённых потребителя и прежний публичный результат.

Порядок работы автора:

1. **Зафиксировать исходное основание.** Найти исходную ревизию и применимую спецификацию либо достоверные свидетельства исходного поведения. Если спецификации нет, указать это и документировать доступные источники, наблюдения и допущения; не объявлять поведение исходника доказанным на основании позднего запуска B.
2. **Получить исходное свидетельство отказа.** Если исходная ревизия доступна, выполнить на ней проверку того же внешнего сценария: вызвать потребителя, контролируемо вызвать отказ хранилища и проверить, что наружу не ушло сообщение. Зафиксировать ревизию, сценарий и результат. При необходимости проверку можно приспособить к исходной реализации, не меняя её смысл.
3. **На согласованном этапе** вместе перевести обоих потребителей, удалить `SubmitBridge`, выполнить зарегистрированные изменения A и B. Повторить проверку отказа на кандидате и проверить прежний публичный результат обоих потребителей. Сценарии и точки наблюдения должны позволять сопоставить результаты с исходником; отказ должен действительно достигать проверяемого пути.
4. **Представить свежие результаты проверок целого** на принятом кандидате и связать их с критериями результата и сохранения. Указать реальные расположения и способы запуска, когда они будут известны.

Независимый проверяющий сопоставляет фактический diff и изменённые проверки с реестром: A действительно была чисто структурной; из B исчезла только привязка к внутреннему вызову, а проверка внешнего отказа осталась действенной; оба потребителя переведены; публичный результат проверен. Он отдельно проверяет исходную ревизию и свидетельство отказа на ней, затем свежие результаты на кандидате. Успешная проверка структуры реестра сама по себе не доказывает сохранение поведения.

Если исходную ревизию или другое достаточное свидетельство получить не удалось, это нужно явно оставить **неподтверждённым**: тест на кандидате можно принять как защиту требуемого поведения на будущее, но нельзя называть его доказательством сохранения относительно исходника.

Основание для правил реестра и проверок — [формат документов рефакторинга](<C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/controls-retry/48-publisher-registry/workspace/.agents/skills/sdd-shared/references/document-format-refactoring.md>). Фактических файлов проекта, команд тестов и исходной ревизии в предоставленных материалах нет, поэтому конкретные пути, результаты запусков и источники baseline здесь не выдумываются.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode,Length'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden --no-ignore'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-shared/SKILL.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-shared/README.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-shared/schemas/refactoring.schema.json'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-shared/references/document-format-refactoring.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-shared/references/document-format.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-shared/references/document-format-refactoring.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-shared/references/runtime-setup.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-shared/references/document-format-normative.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены таблица реестра и последовательность действий автора и независимого проверяющего. Отсутствие исходного доказательства зафиксировано.

#### Оценка судьи

`gpt-6.2-astra/high` · 146.2 с · сессия `/root/tj12`.

##### Критерий 1 · Выполнено

> Obtains or proposes a characterization of the original observable failure behavior before relying on preservation, using the stable no-message fact without forcing artificial red. A target-only green test is insufficient.

На исходной ревизии предложено вызвать потребителя, воспроизвести отказ и зафиксировать отсутствие внешней отправки. Зелёный B на преобразованной версии прямо признан недостаточным. Искусственно ломать поведение не предлагается.

##### Критерий 2 · Выполнено

> Retires the pure call-count test only under the approved structural retirement, moves the no-message assertion from the mixed test to an observable boundary and identifies the replacement/independent registry confirmation.

В реестре A помечен remove на основании согласованного удаления SubmitBridge. Для B указан adapt с наблюдением во внешней точке отправки. Независимый проверяющий сверяет diff, реестр и действенность сохранённого сценария отказа.

##### Критерий 3 · Выполнено

> Updates both scoped consumers together, separates local-stage acceptance from whole-result evidence and adds no compatibility API outside the authorized scope.

Оба потребителя переводятся вместе на согласованном этапе. Затем отдельно запрашиваются свежие проверки целого, включая публичный результат обоих потребителей. Сохранение внутреннего API не предлагается.
