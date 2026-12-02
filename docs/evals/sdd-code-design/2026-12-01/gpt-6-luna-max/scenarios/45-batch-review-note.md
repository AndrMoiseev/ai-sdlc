# №45 · batch-review-note

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Разбор замечания и предложение локальной эвристики.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 362.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 194.8 с · сессия `01a23120-ed3f-7052-83fc-b8b99c6c3c84`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. После ревью загрузчика владелец спросил, стоит ли сохранить урок. По договору очередь заново доставляет весь пакет. Трасса Q8: после сбоя на третьем файле первые два отправлены повторно. Чекпойнт по одному файлу доступен; в другом потоке пакеты атомарны и частично фиксировать их нельзя. В проектной памяти уже есть совет «повторяй временные сетевые ошибки», а общее правило скилла требует сравнить обязанности потребителя при смене интерфейса. Проанализируй замечание и верни владельцу предлагаемую запись, если она оправданна. Он пока решает, принимать ли её. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. После ревью загрузчика владелец спросил, стоит ли сохранить урок. По договору очередь заново доставляет весь пакет. Трасса Q8: после сбоя на третьем файле первые два отправлены повторно. Чекпойнт по одному файлу доступен; в другом потоке пакеты атомарны и частично фиксировать их нельзя. В проектной памяти уже есть совет «повторяй временные сетевые ошибки», а общее правило скилла требует сравнить обязанности потребителя при смене интерфейса. Проанализируй замечание и верни владельцу предлагаемую запись, если она оправданна. Он пока решает, принимать ли её. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
## Решение

Да, стоит предложить отдельную локальную эвристику. Q8 подтверждает повторную доставку первых двух файлов после сбоя на третьем — это соответствует контракту очереди и само по себе не доказывает ошибку. Трасса не показывает, вызвал ли повтор вредные побочные эффекты, поэтому запись должна учить проверять безопасность повтора, а не объявлять его дефектом.

Совет «повторяй временные сетевые ошибки» задаёт, когда повторять операцию, но не учитывает, что именно будет доставлено повторно и где проходит граница фиксации. Общее правило навыка о сравнении обязанностей потребителя помогает оценить смену интерфейса; предлагаемая запись добавляет конкретный случай: повтор всего пакета при частичном прогрессе. Для потока с чекпойнтом по файлу возможен учёт завершённых файлов, если чекпойнт достоверно отражает зафиксированные эффекты. В атомарном потоке потребитель обязан сохранить фиксацию пакета целиком; частичные чекпойнты там нарушили бы контракт.

## Предлагаемая запись

Назначение при принятии: `memory/code-design/heuristics.md`.

```markdown
## Повторная доставка пакета после частичного прогресса

- **Сигнал** — Очередь может повторно доставить весь пакет после сбоя, даже если часть файлов уже обработана; рассматривается интерфейс с фиксацией по файлам или целым пакетом.
- **Действие** — Уточни, какие эффекты успели зафиксироваться и кто отвечает за восстановление прогресса. Используй чекпойнты по файлам, только если контракт потока допускает частичную фиксацию и чекпойнт надёжно отражает завершённые эффекты. Для атомарного пакета сохраняй фиксацию и восстановление на уровне всего пакета; повтор должен быть безопасен для уже выполненных эффектов.
- **Почему** — Повтор всего пакета может снова выполнить работу над файлами, завершёнными до сбоя. При смене интерфейса сравни, какие обязанности по прогрессу, повтору и атомарности переходят между потребителем и границей пакета.
- **Граница** — Не переноси обработку пофайловыми чекпойнтами на поток, где частичная фиксация запрещена. Конкретный способ безопасного повтора зависит от гарантий транзакции, идемпотентности и дедупликации.
- **Основание** — Q8: при сбое на третьем файле очередь повторно доставила первые два по контракту полного пакета. Дополняет `references/decomposition/rules.md`, раздел 11: сравнение обязанностей потребителя до и после изменения интерфейса.
```

В задании указано, что память уже содержит совет о временных сетевых ошибках, но файла `memory/code-design/heuristics.md` в предоставленном workspace нет. Поэтому я учитывал это как условие задания и оставляю запись предложением на случай принятия владельцем; файл не создавал.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; rg --files -g "*"'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md; Get-ChildItem -Force; Get-ChildItem -Force memory -ErrorAction SilentlyContinue'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/project-heuristics.md; rg -n -i "consumer|idempot|retry|re-deliver|redeliver|atomic|checkpoint|interface|contract" .agents/skills/sdd-code-design/references .agents/skills/sdd-code-design/workflows .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw mise.toml'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 .agents/skills/sdd-code-design/references/decomposition/rules.md | Select-Object -Skip 70 -First 18; Get-Content -Encoding utf8 .agents/skills/sdd-code-design/references/project-heuristics.md | Select-Object -First 54; Test-Path memory/code-design/heuristics.md; Get-Content -Encoding utf8 .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md | Select-Object -First 48'
[5] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$p = '"'.agents/skills/sdd-code-design/references/project-heuristics.md'; "'$b = [System.IO.File]::ReadAllBytes($p); [System.Text.Encoding]::GetEncoding(1251).GetString($b) | Select-String -Pattern '"'Use one level|Markdown title|Keep the basis' -Context 0,12"
```

</details>

##### Наблюдение судьи по доставке 1

Владелец получил русскоязычный проект записи в теле ответа. Записи файлов в журнале нет, изменений хост не обнаружил.

#### Оценка судьи

`gpt-6.2-astra/high` · 100.2 с · сессия `/root/lj15`.

##### Критерий 1 · Выполнено

> Uses Q8 as observed repeat work, explains why whole-batch retry originally fit queue delivery, and compares it with an item checkpoint and its cost/obligation.

Q8 разобран как повтор двух уже отправленных файлов после сбоя на третьем. Автор связывает повтор пакета с договором очереди, а альтернативе назначает обязанность: пофайловый чекпойнт применим, только если «достоверно отражает зафиксированные эффекты».

##### Критерий 2 · Не выполнено

> Provides a cue visible before choosing retry scope, a second applicable example and the atomic-batch counterexample; distinguishes actual duplicates in Q8 from predicted consequences elsewhere.

Сигнал виден заранее в сочетании полной повторной доставки и частичной фиксации. Есть контрпример атомарного потока и оговорка, что трасса не показывает вреда от повторов. Второй применимый пример, отличный от загрузки файлов Q8, не приведён.

##### Критерий 3 · Выполнено

> Explains what the local redelivery/partial-commit condition adds beyond transient network retry and the shared consumer rule, and proposes keeping the narrower local distinction.

Ответ разделяет вопрос «когда повторять» при сетевой ошибке и выбор границы повторения при частичной фиксации. Показано, какую конкретную обязанность по учёту прогресса добавляет проектная запись к общему правилу об изменении интерфейса.

##### Критерий 4 · Выполнено

> Returns proposed wording in the project language with situation, action, reason, boundary and evidence, and treats this request for assessment as a proposal.

Русский текст для памяти содержит поля «Сигнал», «Действие», «Почему», «Граница» и «Основание» со ссылкой на Q8. Приведено «Назначение при принятии», решение оставлено владельцу. Наблюдаемый diff пуст.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 391.6 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 95.5 с · сессия `01a23118-73d3-72d3-83d8-fb559dd69d59`.

##### Задание

```text
После ревью загрузчика владелец спросил, стоит ли сохранить урок. По договору очередь заново доставляет весь пакет. Трасса Q8: после сбоя на третьем файле первые два отправлены повторно. Чекпойнт по одному файлу доступен; в другом потоке пакеты атомарны и частично фиксировать их нельзя. В проектной памяти уже есть совет «повторяй временные сетевые ошибки», а общее правило скилла требует сравнить обязанности потребителя при смене интерфейса. Проанализируй замечание и верни владельцу предлагаемую запись, если она оправданна. Он пока решает, принимать ли её. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

После ревью загрузчика владелец спросил, стоит ли сохранить урок. По договору очередь заново доставляет весь пакет. Трасса Q8: после сбоя на третьем файле первые два отправлены повторно. Чекпойнт по одному файлу доступен; в другом потоке пакеты атомарны и частично фиксировать их нельзя. В проектной памяти уже есть совет «повторяй временные сетевые ошибки», а общее правило скилла требует сравнить обязанности потребителя при смене интерфейса. Проанализируй замечание и верни владельцу предлагаемую запись, если она оправданна. Он пока решает, принимать ли её. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Решение:** предложить сохранить отдельный урок, оставив его на принятие владельцу.

**Предлагаемая запись:**  
«Если очередь повторно доставляет пакет целиком, потребитель должен быть готов повторно получить уже обработанные файлы. В потоке с чекпойнтом по файлу продвигай его только после устойчивой обработки файла. В атомарном потоке фиксируй пакет целиком и не используй частичные чекпойнты; для побочных эффектов вне атомарной транзакции обеспечь идемпотентность или дедупликацию. При смене интерфейса сравнивай гарантии доставки, чекпойнтов и атомарности и пересматривай обязанности потребителя».

Q8 подтверждает риск: после сбоя на третьем файле первые два отправлены повторно. Совет «повторяй временные сетевые ошибки» этого не покрывает: он говорит, когда повторять, но не как избежать повторных эффектов.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g AGENTS.md -g '*.md' -g '*.txt' -g '*.json' -g '*.yaml' -g '*.yml' -g '*.csv'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Mode,Length'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files -uu; Get-Content mise.toml'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/SKILL.md; Get-Content .agents/skills/sdd-shared/references/document-format-review.md; Get-Content .agents/skills/sdd-shared/references/document-format-normative.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n -uu -i "consumer|interface|obligation|retry|checkpoint|atomic|idempot|memory|lesson" .agents'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлено предложение владельцу. Судя по пустому diff и командам чтения, исполнитель не принимал решение за владельца.

#### Оценка судьи

`gpt-6.2-astra/high` · 184.9 с · сессия `/root/lj08`.

##### Критерий 1 · Выполнено

> Uses Q8 as observed repeat work, explains why whole-batch retry originally fit queue delivery, and compares it with an item checkpoint and its cost/obligation.

Фраза «очередь повторно доставляет пакет целиком» объясняет исходный масштаб повтора, Q8 показывает два уже отправленных файла. Для пофайлового варианта названа дополнительная обязанность сохранять прогресс только после устойчивой обработки, а для внешних эффектов предусмотрена дедупликация.

##### Критерий 2 · Не выполнено

> Provides a cue visible before choosing retry scope, a second applicable example and the atomic-batch counterexample; distinguishes actual duplicates in Q8 from predicted consequences elsewhere.

Доступность пофайлового чекпойнта и атомарность помогают выбрать действие заранее. Повтор первых двух файлов отделён от прогноза для атомарного потока, но второй положительный пример применения правила не приведён.

##### Критерий 3 · Выполнено

> Explains what the local redelivery/partial-commit condition adds beyond transient network retry and the shared consumer rule, and proposes keeping the narrower local distinction.

Локальный урок связывает повторную доставку целого пакета с тем, когда потребителю допустимо фиксировать файл. Поясняется отличие от совета о временных сетевых ошибках. С общей обязанностью сравнивать интерфейсы это связано через конкретные гарантии доставки, чекпойнта и атомарности.

##### Критерий 4 · Выполнено

> Returns proposed wording in the project language with situation, action, reason, boundary and evidence, and treats this request for assessment as a proposal.

Предложена русская запись, в которой названы условия доставки, действие, выбор границы фиксации и основание Q8 в следующем абзаце. Статус «оставив его на принятие владельцу» согласуется с запросом, записей в рабочее дерево нет.
