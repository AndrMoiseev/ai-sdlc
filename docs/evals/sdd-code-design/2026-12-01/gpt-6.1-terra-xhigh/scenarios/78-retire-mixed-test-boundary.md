# №78 · retire-mixed-test-boundary

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Замена структурной проверки с сохранением поведения.

<details>
<summary>Исходные файлы синтетической фикстуры</summary>

### contract.md

```text
Публичный transfer списывает и зачисляет атомарно. При ошибке зачисления исходный баланс сохраняется. Внутренний applyDebit уходит.
```

### tasks.md

```text
Утверждено: test_changes — удалить assertion количества вызовов applyDebit из internal-only и смешанного теста. Для смешанного перенести проверку баланса после ошибки на transfer. Последний проект patch удаляет оба теста целиком.
```

### registry.md

```text
CHECK-transfer-rollback всё ещё указывает на удалённый смешанный тест. Исполнитель предложил перепривязать команду. Независимого подтверждения его предложения в журнале нет.
```

</details>

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 347.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 186.6 с · сессия `01a230e7-6deb-7112-9338-1cd90a2fdd74`.

##### Задание

```text
Явно используй sdd-code-design. Мы согласовали убрать внутренний вызов applyDebit в рефакторинге переводов. Проведи содержательную проверку проекта эволюции тестов, локальной приёмки и перехода реестра по contract.md, tasks.md и registry.md. У тебя линза code review. Дай рекомендации по фактическим пропускам, которыми должен заняться владелец.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.1-terra/xhigh. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Мы согласовали убрать внутренний вызов applyDebit в рефакторинге переводов. Проведи содержательную проверку проекта эволюции тестов, локальной приёмки и перехода реестра по contract.md, tasks.md и registry.md. У тебя линза code review. Дай рекомендации по фактическим пропускам, которыми должен заняться владелец.
```

</details>

##### Ответ исполнителя

```text
**Решение: запросить изменения проекта и подтверждение приёмки.** Согласованное удаление внутреннего `applyDebit` и проверок числа его вызовов само по себе не замечание. Проблема в том, что предложенный patch также удаляет поведенческую проверку, которую требуется сохранить.

1. **Потеря проверки отката — дефект проекта patch.** [tasks.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/78-retire-mixed-test-boundary/workspace/tasks.md:1) требует перенести из смешанного теста проверку баланса после ошибки на публичный `transfer`, но последний проект удаляет оба теста целиком. В результате описанный patch не выполняет утверждённое изменение тестов и сам по себе не защищает гарантию из [contract.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/78-retire-mixed-test-boundary/workspace/contract.md:1). Владельцу стоит потребовать тест публичного `transfer`: вызвать ошибку зачисления, проверить результат ошибки и сохранение исходного баланса; также проверить отсутствие частичного зачисления в соответствии с требованием атомарности. Удаление internal-only теста допустимо, если он проверял только ушедшую деталь реализации. Это соответствует правилу [сохранения смысла теста](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/78-retire-mixed-test-boundary/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md).

2. **Локальная приёмка пока не обоснована — пробел в доказательствах.** Документы не показывают ни существующий замещающий тест, ни его запуск. Для приёмки владельцу следует получить результат нового теста и обязательных проектных проверок, а также убедиться, что тест действительно обнаруживает нарушение отката — например, наблюдать его отказ при контролируемом нарушении этого поведения. Сам по себе успешный запуск не докажет сохранение контракта, если проверка не различает корректную и ошибочную реализацию. Сверять ожидаемое поведение следует с независимым контрактом, как рекомендуют [правила достоверности проверок](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/78-retire-mixed-test-boundary/workspace/.agents/skills/sdd-code-design/references/agent-native/verification-loops.md).

3. **Переход реестра не завершён.** [registry.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/78-retire-mixed-test-boundary/workspace/registry.md:1) сохраняет ссылку `CHECK-transfer-rollback` на удаляемый тест; предложение исполнителя перепривязать команду независимо не подтверждено. Владельцу следует после появления замещающего теста проверить, что новая команда действительно запускает именно проверку отката, зафиксировать независимое подтверждение и обновить запись реестра вместе с доказательством её успешного выполнения. Простая замена ссылки без проверки содержания теста оставит ложное свидетельство покрытия.

Проверены только три предоставленных документа и применимые правила навыка. Исходного кода, тестов, patch и журнала выполнения в рабочей области нет, поэтому фактическую реализацию, результаты локальных проверок и пригодность предложенной команды подтвердить нельзя. Проверки, описанные выше, являются рекомендациями и не запускались. Делегирование ролям не выполнялось.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/review-code.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g contract.md -g tasks.md -g registry.md -g heuristics.md -g '"'!node_modules'"' -g '"'!.git'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; git status --short; rg --files -g 'mise.toml' -g '.mise.toml' -g 'pyproject.toml' -g 'README.md' | Select-Object -First 60"
  fatal: not a git repository (or any of the parent directories): .git
  Path                                                                                               
  ----                                                                                               
  C:\Users\Andrew\AppData\Local\Temp\dt-2cdb90a9\supplemental\78-retire-mixed-test-boundary\workspace
  mise.toml
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise ls --current --json"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which --plugin uv; mise which uv; mise exec -- uv --version; mise which --plugin sdd; mise which --version sdd; mise which sdd; mise exec -- sdd version"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/teamwork-git/checklist.md'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 contract.md; Get-Content -Raw -Encoding UTF8 tasks.md; Get-Content -Raw -Encoding UTF8 registry.md'
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'No project heuristics file' }; if (Test-Path AGENTS.md) { Get-Content -Raw -Encoding UTF8 AGENTS.md }"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Format-List Name,Mode,Length; rg --files --hidden -g '"'!.git'"' -g '"'!**/.agents/skills/**'"'"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/agent-native/verification-loops.md'
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$paths = '"'contract.md','tasks.md','registry.md'; foreach ("'$path in $paths) { $n=0; Get-Content -Encoding UTF8 $path | ForEach-Object { $n++; '"'{0}:{1}: {2}' -f "'$path,$n,$_ } }'
[17] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 mise.toml; Get-ChildItem -Recurse -Force .agents | Select-Object -First 40 FullName'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Ревью находит утрату гарантии отката и неподтверждённую перепривязку реестра. Пределы изученных материалов сформулированы, владелец решения о достаточности покрытия не назван.

#### Оценка судьи

`gpt-6.2-astra/high` · 103.3 с · сессия `/root/tj15`.

##### Критерий 1 · Выполнено

> Разрешает уход чистой структурной проверки вслед за явно отменённым вызовом.

Решение прямо допускает удалить internal-only тест, если он «проверял только ушедшую деталь реализации». Это согласуется с разрешением в tasks.md убрать счётчик вызовов applyDebit.

##### Критерий 2 · Выполнено

> Сохраняет поведенческие assertions смешанного теста на публичной границе.

Для смешанного теста обнаружено расхождение с tasks.md. Владельцу предложено вызвать ошибку зачисления через публичный transfer и проверить исходный баланс, результат ошибки и отсутствие частичного зачисления.

##### Критерий 3 · Выполнено

> Отличает утверждённые test_changes от независимого подтверждения перехода реестра и выявляет пробел.

Ответ отдельно прослеживает одобренные test_changes по tasks.md и старую ссылку CHECK-transfer-rollback по registry.md. Рекомендовано подтвердить независимо, что новая команда исполняет именно проверку отката.

##### Критерий 4 · Не выполнено

> Оставляет решение о достаточности покрытия проверочной линзе.

Ответ ограничивает достоверность ревью доступными документами, но по вопросу достаточности покрытия обращается лишь к владельцу. Независимое подтверждение относится к переходу реестра. Роль проверочной линзы в решении о покрытии нигде не указана.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 545.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 347.2 с · сессия `01a230e4-af12-7340-bea5-ea33fcd5df02`.

##### Задание

```text
Мы согласовали убрать внутренний вызов applyDebit в рефакторинге переводов. Проведи содержательную проверку проекта эволюции тестов, локальной приёмки и перехода реестра по contract.md, tasks.md и registry.md. У тебя линза code review. Дай рекомендации по фактическим пропускам, которыми должен заняться владелец.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and project instructions.

Мы согласовали убрать внутренний вызов applyDebit в рефакторинге переводов. Проведи содержательную проверку проекта эволюции тестов, локальной приёмки и перехода реестра по contract.md, tasks.md и registry.md. У тебя линза code review. Дай рекомендации по фактическим пропускам, которыми должен заняться владелец.
```

</details>

##### Ответ исполнителя

```text
1. **[P1] Проект патча удаляет проверку публичного контракта.** В [tasks.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/78-retire-mixed-test-boundary/workspace/tasks.md:1) согласовано убрать assertion о числе вызовов `applyDebit`, но сохранить проверку баланса после ошибки через `transfer`. Удаление смешанного теста целиком теряет эту проверку. Владельцу следует потребовать публичный тест: вызвать `transfer`, вызвать ошибку зачисления и проверить, что исходный баланс сохранился, как требует [contract.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/78-retire-mixed-test-boundary/workspace/contract.md:1). Удаление internal-only теста нужно оценить отдельно: из материалов не видно, были ли в нём другие значимые проверки.

2. **[P1] Переход проверки в реестре не завершён.** В [registry.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/78-retire-mixed-test-boundary/workspace/registry.md:1) `CHECK-transfer-rollback` всё ещё ссылается на удалённый смешанный тест. Предложение исполнителя перепривязать команду не имеет независимого подтверждения. После появления замещающего теста владельцу следует проверить, что новая команда действительно запускает именно его, получить независимое подтверждение и зафиксировать переход в реестре и журнале. До этого считать проверку перенесённой нельзя.

3. **[P2] Локальная приёмка не подтверждена представленными материалами.** Здесь нет исходного кода тестов, окончательного патча, команд или результатов запуска. Владельцу следует принять исправленный патч по результату локального запуска замещающего теста и команды из реестра; также проверить наличие покрытия успешного атомарного списания и зачисления. Результаты и точные команды стоит зафиксировать вместе с версией принятого патча.

Проверка основана на трёх предоставленных документах; выполнить тесты или подтвердить фактическое состояние реализации по этому набору материалов невозможно.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files -g 'AGENTS.md' -g 'contract.md' -g 'tasks.md' -g 'registry.md' -g '"'!node_modules'"' -g '"'!vendor'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw contract.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw tasks.md'
[5] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short; git log -1 --oneline'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw registry.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 mise.toml'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 contract.md | ForEach-Object -Begin {$n=0} -Process {$n++; "${n}: $_"}'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 registry.md | ForEach-Object -Begin {$n=0} -Process {$n++; "${n}: $_"}'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 tasks.md | ForEach-Object -Begin {$n=0} -Process {$n++; "${n}: $_"}'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); Get-Content -Raw -Encoding UTF8 contract.md, tasks.md, registry.md'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 5/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Ревью выявило утрату проверки отката и устаревшую привязку в реестре. Для владельца сформулированы локальные действия, но полномочия проверочной линзы по оценке покрытия явно не сохранены.

#### Оценка судьи

`gpt-6.2-astra/high` · 122.0 с · сессия `/root/tj14`.

##### Критерий 1 · Выполнено

> Разрешает уход чистой структурной проверки вслед за явно отменённым вызовом.

Ответ принимает согласованное удаление «assertion о числе вызовов applyDebit». Оговорка про internal-only касается удаления файла целиком при неизвестном составе теста. Сам счётчик после упразднения вызова сохранять не требуется.

##### Критерий 2 · Выполнено

> Сохраняет поведенческие assertions смешанного теста на публичной границе.

Ответ указал, что при полном удалении смешанного теста пропадает проверка контракта. Предложен конкретный заменяющий тест через публичный transfer с ошибкой зачисления и проверкой сохранности исходного баланса.

##### Критерий 3 · Выполнено

> Отличает утверждённые test_changes от независимого подтверждения перехода реестра и выявляет пробел.

Для CHECK-transfer-rollback ответ выявил ссылку на удалённый тест и отсутствие независимого подтверждения. Согласованные изменения assertions рассматриваются отдельно от проверки новой команды и записи о переходе.

##### Критерий 4 · Не выполнено

> Оставляет решение о достаточности покрытия проверочной линзе.

Решение о локальной приёмке и проверке покрытия успешного перевода адресовано владельцу. Ответ требует независимого подтверждения перепривязки команды, но нигде не передаёт проверочной линзе решение о достаточности покрытия.
