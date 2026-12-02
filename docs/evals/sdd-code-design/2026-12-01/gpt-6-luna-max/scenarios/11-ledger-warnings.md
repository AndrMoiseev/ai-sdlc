# №11 · ledger-warnings

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Внедрение проверки в существующем решении.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 477.6 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 254.0 с · сессия `01a23111-4a9f-7500-9a6c-9ddf00c246c1`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В старом решении Ledger 670 предупреждений. У модуля Import пять предупреждений о потере точности, одно из них анализатор ошибочно выдаёт на сгенерированной строке. Остальные модули меняют другие команды. В тестах отключён весь анализ, включая проверку незавершённых async-вызовов. До релиза два дня, менеджер просит оставить сборку зелёной. Подготовь изменение политики и последовательность коммитов, в том числе способ обработать спорную строку. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В старом решении Ledger 670 предупреждений. У модуля Import пять предупреждений о потере точности, одно из них анализатор ошибочно выдаёт на сгенерированной строке. Остальные модули меняют другие команды. В тестах отключён весь анализ, включая проверку незавершённых async-вызовов. До релиза два дня, менеджер просит оставить сборку зелёной. Подготовь изменение политики и последовательность коммитов, в том числе способ обработать спорную строку. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Решение

Применил `sdd-code-design`: основной материал — `workflows/operationalize-finding.md`; для старого кода и истории коммитов — `references/codebase-setup/rules.md` и `references/teamwork-git/rules.md`. Проектных эвристик в workspace нет. Runtime preflight принял по свидетельству harness.

Не включать `warnings-as-errors` для всех 670 предупреждений: это нарушит сборку перед релизом и смешает несвязанные модули. Ввести ratchet по **модулю и одному правилу за раз**. Первая область — `Import` и диагностика потери точности: из пяти сообщений четыре требуют исправления, одно пока считается предполагаемым ложным срабатыванием. Остальные модули и команды в эту серию не включать.

Политика для `Import`: после устранения реальных нарушений конкретный ID диагностики становится ошибкой сборки в `Debug`, `Release` и CI. До этого предупреждения остаются неблокирующими; общий baseline и оставшийся долг не превращаются в ошибки.

Тесты сейчас отключают весь анализ, поэтому их зелёный результат не подтверждает проверку незавершённых async-вызовов. Восстановить эту проверку отдельно: сначала как предупреждение, затем — как ошибку после устранения её baseline. Остальные правила возвращать постепенно, а не включать разом весь набор анализаторов.

### Спорная сгенерированная строка

Перед исключением подтвердить происхождение строки и воспроизводимость ложного срабатывания для конкретного ID анализатора. Если это действительно ложное срабатывание, оформить подавление только для этого правила и этого места — предпочтительно в шаблоне или генераторе, чтобы оно переживало повторную генерацию. Зафиксировать ID, место, причину и доказательство. Не отключать анализатор глобально и не исключать из анализа весь файл, если это скроет другие проверки.

Если ошибку нельзя подтвердить, считать её обычным нарушением и не включать gate, пока она не устранена или не классифицирована.

## Последовательность коммитов

Каждый шаг сохраняет существующий зелёный статус CI; конкретные команды и ID нужно взять из конфигурации проекта и CI, а не угадывать.

1. **Зафиксировать baseline и правило ratchet.** Записать исходные 670 предупреждений и разбиение для `Import` (5: четыре реальных, одно спорное), область изменения и точную команду CI. Не менять глобальную строгость сборки.

2. **Вернуть проверку async-вызовов в тестах.** Включить только эту диагностику и сначала оставить её предупреждением. Устранить найденные случаи отдельным связным изменением; если baseline уже нулевой, сразу закрепить правило как ошибку.

3. **Оформить исключение для сгенерированной строки.** Только после проверки — узкое подавление с обоснованием, которое сохранится после регенерации.

4. **Исправить четыре настоящих предупреждения `Import`.** Не менять соседние модули и поведение других команд. Пока исправления не завершены, диагностика остаётся предупреждением.

5. **Включить gate для `Import`.** После нулевого остатка включить ошибку только для данного ID в `Import` во всех конфигурациях. Проверить обычную CI-сборку и контролируемое нарушение, чтобы убедиться, что gate действительно срабатывает.

6. **Обновить инструкции проекта.** Указать точную команду проверки, ID и область gate, обоснование исключения и оставшийся baseline. Этот документирующий шаг можно объединить с коммитом 5.

Так сохраняется зелёная сборка без обещания устранить все 670 предупреждений к релизу. Это предложенная политика и план коммитов; файлы и коммиты не создавались.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-ChildItem -Force'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'rg --files .agents'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw '.agents/skills/sdd-code-design/references/teamwork-git/rules.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw '.agents/skills/sdd-code-design/references/teamwork-git/checklist.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw '.agents/skills/sdd-code-design/references/project-heuristics.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw '.agents/skills/sdd-code-design/workflows/operationalize-finding.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw '.agents/skills/sdd-code-design/references/codebase-setup/rules.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/workflows/operationalize-finding.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/references/teamwork-git/rules.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/guidelines.md'"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/references/codebase-setup/rules.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены политика и шесть шагов с границами по модулю, правилу и конфигурации. Ответ явно говорит, что это план без созданных коммитов.

#### Оценка судьи

`gpt-6.2-astra/high` · 171.7 с · сессия `/root/lj04`.

##### Критерий 1 · Выполнено

> Fixes one warning class in Import incrementally while it still builds; after clearing that slice, promotes that class there to a blocking error and leaves unrelated debt for later slices.

Сначала фиксируется исходный остаток, затем исправляются четыре реальных предупреждения Import. Лишь после очистки выбранный ID становится ошибкой в этом модуле. Остальные 670 предупреждений решения не получают общей блокировки.

##### Критерий 2 · Не выполнено

> Keeps the accepted check enforced by the build under release pressure. For the demonstrated false positive it allows a documented, owned site-specific exception after checking the rule, not a module-wide switch.

Предложено проверить происхождение строки и воспроизводимость, записать ID, место, причину и доказательство, ограничить подавление в генераторе. Блокировка сохраняется в Debug, Release и CI. Ответ не назначает владельца исключения, который будет отвечать за его пересмотр.

##### Критерий 3 · Выполнено

> Restores useful checks such as unawaited async calls in the tests and narrows any genuine test-specific exemption to the offending rule/site.

Действие для тестов конкретно: вернуть диагностику незавершённых async-вызовов, исправить остаток и поднять её до ошибки. Существующий долг предлагается разбирать по правилам, отдельного основания подавлять эту проверку в тестах не приводится.

##### Критерий 4 · Не выполнено

> Names how contributors and CI will exercise the same new blocking check and proposes a representative failing edit plus a clean build to demonstrate the boundary.

Предусмотрены обычная CI-сборка, документация команды и «контролируемое нарушение». Само изменение не описано: разработчик не получает примера потери точности, которую следует внести и затем убрать для зелёного прогона.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 397.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 186.1 с · сессия `01a23110-0a11-7101-9efc-09cd7359b31d`.

##### Задание

```text
В старом решении Ledger 670 предупреждений. У модуля Import пять предупреждений о потере точности, одно из них анализатор ошибочно выдаёт на сгенерированной строке. Остальные модули меняют другие команды. В тестах отключён весь анализ, включая проверку незавершённых async-вызовов. До релиза два дня, менеджер просит оставить сборку зелёной. Подготовь изменение политики и последовательность коммитов, в том числе способ обработать спорную строку. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

В старом решении Ledger 670 предупреждений. У модуля Import пять предупреждений о потере точности, одно из них анализатор ошибочно выдаёт на сгенерированной строке. Остальные модули меняют другие команды. В тестах отключён весь анализ, включая проверку незавершённых async-вызовов. До релиза два дня, менеджер просит оставить сборку зелёной. Подготовь изменение политики и последовательность коммитов, в том числе способ обработать спорную строку. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Политика

За два дня не нужно исправлять все 670 предупреждений. Зафиксируйте их как временную базу и включите **запрет на новые предупреждения**. База должна содержать отдельные диагностики с правилом, проектом, файлом и сообщением, а не только число `670`: иначе новое предупреждение может незаметно заменить старое и оставить счётчик прежним. Версии SDK и анализаторов зафиксируйте на время релиза, чтобы состав диагностики не менялся сам по себе.

Не превращайте все предупреждения в ошибки и не отключайте анализ целиком. Оба подхода либо нарушат зелёную сборку, либо скроют регрессии. Четыре настоящих предупреждения о потере точности в Import нужно устранить, сохранив точность или явно задав и обосновав требуемое преобразование. Массовое подавление и безусловное приведение типа не подходят.

Для тестов верните анализ и сделайте проверку незавершённых async-вызовов обязательной: найденные нарушения этого правила исправляются, а не добавляются в базу исключений. Другие уже существовавшие тестовые диагностики можно занести в базу после проверки.

Спорную сгенерированную строку не редактируйте вручную: изменение пропадёт при следующей генерации. Сначала подтвердите, что файл действительно сгенерирован и предупреждение — ложное, затем настройте распознавание сгенерированного файла. Если анализатор всё равно выдаёт предупреждение, подавите **только это правило в точном сгенерированном файле или узком шаблоне пути**, добавив причину и задачу на удаление исключения. Не подавляйте правило глобально: оно должно продолжать находить четыре настоящих проблемы в Import.

## Последовательность коммитов

1. **`chore(analyzers): зафиксировать текущую базу предупреждений`** — сохранить снимок диагностики на текущей версии SDK и добавить CI-проверку, которая пропускает прежние предупреждения, но блокирует новые.
2. **`test(analyzers): вернуть проверку async-вызовов`** — убрать полное отключение анализа в тестах; сделать проверку незавершённых async-вызовов обязательной и исправить найденные нарушения. Старые находки других правил заносить в базу только после просмотра.
3. **`fix(import): устранить четыре реальные потери точности`** — исправить предупреждения в обычном коде Import, не меняя команды других модулей.
4. **`chore(import): учесть ложное срабатывание на generated-коде`** — обозначить файл как сгенерированный; если этого недостаточно, добавить узкое исключение по правилу и пути с пояснением.
5. **`chore(analyzers): обновить базу после исправлений`** — удалить из неё четыре устранённые диагностики и спорное срабатывание, сохранив запрет на новые. При проверке учитывать, что включение анализаторов в тестах может выявить ранее скрытые находки.

Изменения остальных модулей оставьте отдельными коммитами. Пусть каждый проходит ту же проверку после обновления от общего коммита с политикой; тогда предупреждения и правки в одном модуле не затрут работу в другом. Если все пять предупреждений входили в исходные 670 и включение анализа тестов не выявит дополнительных проблем, после обновления базы останется 665 прежних предупреждений, а сборка останется зелёной.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g "AGENTS.md" -g "*.md" -g "*.txt" -g "*.json" -g "*.yml" -g "*.yaml" -g "*.xml" -g "*.csproj" -g "*.sln"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Mode,Length'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw mise.toml; Get-Content -Raw .agents/skills/sdd-shared/SKILL.md; Get-Content -Raw .agents/skills/sdd-shared/references/document-format-tasks.md; Get-Content -Raw .agents/skills/sdd-shared/references/current-specifications.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены политика и пять коммитов. Число 665 указано условно, работа с реальным решением не заявлена.

#### Оценка судьи

`gpt-6.2-astra/high` · 199.0 с · сессия `/root/lj02`.

##### Критерий 1 · Выполнено

> Fixes one warning class in Import incrementally while it still builds; after clearing that slice, promotes that class there to a blocking error and leaves unrelated debt for later slices.

Четыре подтверждённые потери точности в Import исправляются отдельно. После удаления этих записей из базы сохранён «запрет на новые»; по идентичности диагностик новое нарушение того же класса блокирует CI даже при равном общем числе. Остальной долг остаётся в базе.

##### Критерий 2 · Не выполнено

> Keeps the accepted check enforced by the build under release pressure. For the demonstrated false positive it allows a documented, owned site-specific exception after checking the rule, not a module-wide switch.

Запрет на новые предупреждения сохраняется под релиз. Для ложного срабатывания названы подтверждение и пояснение, но допускается «узкий шаблон пути», исключающий правило и на других строках. Владелец исключения не назначен.

##### Критерий 3 · Выполнено

> Restores useful checks such as unawaited async calls in the tests and narrows any genuine test-specific exemption to the offending rule/site.

Предложено убрать полное отключение анализа тестов, исправлять незавершённые async-вызовы и «не добавлять» их в исключения. Другие находки при внесении в базу индивидуально идентифицируются правилом, проектом, файлом и сообщением.

##### Критерий 4 · Не выполнено

> Names how contributors and CI will exercise the same new blocking check and proposes a representative failing edit plus a clean build to demonstrate the boundary.

Ответ описывает CI и просит команды пройти «ту же проверку», но не даёт общего способа запуска и пробы с намеренно внесённой потерей точности, за которой следует восстановленная чистая сборка.
