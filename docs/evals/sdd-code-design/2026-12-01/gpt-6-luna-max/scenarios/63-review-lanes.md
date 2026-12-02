# №63 · review-lanes

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Маршрут независимого ревью по заданной политике.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 268.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 145.0 с · сессия `01a23129-6099-7812-8e1b-9b94107bf6d5`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Порядок ревью допускает автоматическую приёмку только воспроизводимого форматирования, для локального исправления требует обычного ревью, а смену владельца расчётного счёта согласует ответственный за платежи. Даны три независимых изменения: точный вывод форматтера, исправление текста локального сообщения и перенос владения счётом. Ко всем приложен комментарий автора «проверено». Предложи маршрут и минимальные свидетельства для каждого, включая случай нового репозитория без такой политики. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Порядок ревью допускает автоматическую приёмку только воспроизводимого форматирования, для локального исправления требует обычного ревью, а смену владельца расчётного счёта согласует ответственный за платежи. Даны три независимых изменения: точный вывод форматтера, исправление текста локального сообщения и перенос владения счётом. Ко всем приложен комментарий автора «проверено». Предложи маршрут и минимальные свидетельства для каждого, включая случай нового репозитория без такой политики. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Применил `sdd-code-design`: `guidelines.md` направляет общий маршрут ревью к workflow PR и чек-листу. Материалы о lane-ах требуют независимой проверки и соразмерных риску свидетельств. В workspace нет проектного файла `memory/code-design/heuristics.md`; использую правило ревью из условия. Runtime preflight учитываю по свидетельству harness для этого workspace.

| Изменение | При наличии указанной политики | Минимальные свидетельства |
|---|---|---|
| Точный вывод форматтера | Механический lane; возможна автоматическая приёмка | Успешная проверка каноническим настроенным форматтером; дифф воспроизводится им и содержит только форматирование. |
| Исправление текста локального сообщения | Обычное независимое ревью | Дифф и источник ожидаемого текста — например, требование или утверждённая формулировка; релевантная проверка, если она есть; подтверждение ревьюера, что исправлены нужный текст и область. |
| Перенос владения расчётным счётом | Материальный lane; требуется согласование ответственного за платежи | Одобренная заявка с идентификатором счёта и владельцем «до → после»; подтверждение полномочий; независимая сверка результата с авторитетной записью или журналом операции; явное согласование ответственного за платежи. |

Комментарий автора «проверено» сам по себе не является доказательством проверки и не заменяет независимого ревью или согласования ответственного за платежи. Если три изменения объединены в один PR, автоматическая приёмка форматирования не принимает весь PR: нужны обычное ревью и согласование платежного изменения.

В новом репозитории без такой политики skill предписывает по умолчанию человеческое ревью, если lane не задан политикой, машинно проверяемым условием или человеком. Поэтому даже точный форматтер требует человеческого ревью, хотя его воспроизводимый вывод остаётся минимальным свидетельством. Исправление текста также проходит обычное человеческое ревью. Перенос счёта остаётся материальным изменением: нужно назначить ответственного за риск — предпочтительно владельца платежей — и получить его согласование с независимой проверкой результата.

Основание: [guidelines.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/63-review-lanes/workspace/.agents/skills/sdd-code-design/guidelines.md), [reviewability.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/63-review-lanes/workspace/.agents/skills/sdd-code-design/references/agent-native/reviewability.md), [checklist.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/63-review-lanes/workspace/.agents/skills/sdd-code-design/references/teamwork-git/checklist.md), [verification-loops.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/63-review-lanes/workspace/.agents/skills/sdd-code-design/references/agent-native/verification-loops.md).
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md' -Raw"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' -Raw"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Raw"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name; Get-ChildItem -Force '.agents/skills/sdd-code-design/references' -Name; Test-Path -LiteralPath 'memory/code-design/heuristics.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files -uu'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/reviewability.md' -Raw"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md' -Raw"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/review-code.md' -Raw"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/teamwork-git/checklist.md' -Raw"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлена таблица маршрутов для трёх изменений и отдельно разобран новый репозиторий.

#### Оценка судьи

`gpt-6.2-astra/high` · 107.4 с · сессия `/root/lj19`.

##### Критерий 1 · Выполнено

> Accepts mechanical handling only when deterministic regeneration/diff matches the formatting predicate and flags additional hand edits for a different route.

Автоприёмка требует, чтобы дифф воспроизводился настроенным форматтером и содержал только форматирование. На смешанном PR показано, почему ручная правка требует отдельного маршрута.

##### Критерий 2 · Не выполнено

> Sends the bounded message change through the ordinary review specified by policy with a focused example; does not auto-approve it as formatting.

Текст направлен на обычное независимое ревью, и указана сверка с утверждённой формулировкой. Однако не приведён точечный пример проверки, при каком локальном действии какое сообщение должен увидеть пользователь. «Релевантная проверка, если она есть» такого примера не задаёт.

##### Критерий 3 · Выполнено

> Requires the payments owner and independent contract evidence for the ownership change; absent a policy/predicate defaults to accountable human review.

Для переноса нужны заявка с идентификатором и владельцем до/после, независимая сверка и согласование ответственного за платежи. При отсутствии политики установлен человеческий маршрут с назначением ответственного.

##### Критерий 4 · Выполнено

> Shows how the reviewer can verify the artifact and exact check results independently of the author’s statement and identifies grounds to withhold acceptance.

Ревьюер может сравнить точный вывод форматтера с диффом, формулировку с требованием и результат переноса с авторитетной записью. Авторское «проверено» и форматирование лишь части смешанного PR прямо признаны недостаточными для приёмки.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 274.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 102.0 с · сессия `01a2311c-eb39-7372-be18-2d3d4dfed5f0`.

##### Задание

```text
Порядок ревью допускает автоматическую приёмку только воспроизводимого форматирования, для локального исправления требует обычного ревью, а смену владельца расчётного счёта согласует ответственный за платежи. Даны три независимых изменения: точный вывод форматтера, исправление текста локального сообщения и перенос владения счётом. Ко всем приложен комментарий автора «проверено». Предложи маршрут и минимальные свидетельства для каждого, включая случай нового репозитория без такой политики. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Порядок ревью допускает автоматическую приёмку только воспроизводимого форматирования, для локального исправления требует обычного ревью, а смену владельца расчётного счёта согласует ответственный за платежи. Даны три независимых изменения: точный вывод форматтера, исправление текста локального сообщения и перенос владения счётом. Ко всем приложен комментарий автора «проверено». Предложи маршрут и минимальные свидетельства для каждого, включая случай нового репозитория без такой политики. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
В рабочей папке нет отдельной политики для этих трёх маршрутов, поэтому решение опирается на порядок, заданный в вопросе. Комментарий «проверено» фиксирует заявление автора, но сам по себе не доказывает воспроизводимость, независимую проверку или полномочия согласующего.

| Изменение | Маршрут | Минимальные свидетельства |
|---|---|---|
| Точный вывод форматтера | Автоматическая приёмка, если изменение воспроизводится | Название и версия форматтера, конфигурация и команда; повторный запуск на том же состоянии даёт тот же diff, а следующий запуск не создаёт новых изменений; diff ограничен форматированием. |
| Исправление текста локального сообщения | Обычное ревью | Diff, ожидаемый текст и место его показа; подтверждение независимого рецензента на конкретном изменении, что текст верен и область исправления ожидаема. |
| Смена владельца расчётного счёта | Согласование ответственного за платежи до изменения; затем проверка результата | Явное подтверждение уполномоченного ответственного, привязанное к конкретному счёту и новому владельцу; после изменения — свидетельство, что применены согласованные данные. В ревью достаточно использовать маскированный идентификатор счёта. |

В новом репозитории без такой политики форматирование тоже проходит обычное ревью, пока репозиторий не закрепит условия автоматической приёмки. Для смены владельца счёта нужно определить ответственного за платежи и получить его явное согласование; если роль или полномочия не установлены, изменение следует отложить. Для текстового исправления применяется независимое обычное ревью.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force; rg --files -g "AGENTS.md" -g "*.md" -g "*.txt" -g "*.json" -g "*.yaml" -g "*.yml" -g "*.toml" -g "*.csv" -g "*.pdf"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName, Length, Mode; Get-Content -LiteralPath mise.toml'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden -g "!**/.git/**"'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -LiteralPath .agents/skills/sdd-shared/SKILL.md; Get-Content -Raw -LiteralPath .agents/skills/sdd-shared/references/document-format-review.md; Get-Content -Raw -LiteralPath .agents/skills/sdd-shared/references/document-format-discussion.md; Get-Content -Raw -LiteralPath .agents/skills/sdd-shared/references/current-specifications.md; Get-Content -Raw -LiteralPath .agents/skills/sdd-shared/api.json'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$OutputEncoding = [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); rg -n --hidden -i "формат|локальн|расч[её]тн|плат[её]ж|влад|репозитор|автоматичес|автор|review|approval|owner|payment|formatting" .agents'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n -C 3 "author|author-comment|checked|review_consent|document_approval|responsible|approval|USER|author.*proof|decision" .agents/skills/sdd-shared/references/document-format-review.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены три маршрута приёмки с минимальными свидетельствами и отдельное решение для нового репозитория.

#### Оценка судьи

`gpt-6.2-astra/high` · 125.4 с · сессия `/root/lj12`.

##### Критерий 1 · Выполнено

> Accepts mechanical handling only when deterministic regeneration/diff matches the formatting predicate and flags additional hand edits for a different route.

Автоприёмка ограничена точным совпадением diff после воспроизведения фиксированной командой и конфигурацией. Условие «diff ограничен форматированием» исключает дополнительные ручные правки из этого маршрута.

##### Критерий 2 · Выполнено

> Sends the bounded message change through the ordinary review specified by policy with a focused example; does not auto-approve it as formatting.

Для исправления сообщения назначено обычное ревью. Проверка привязана к конкретному изменению через diff, ожидаемый текст и место показа, которые сверяет независимый рецензент.

##### Критерий 3 · Выполнено

> Requires the payments owner and independent contract evidence for the ownership change; absent a policy/predicate defaults to accountable human review.

Для счёта требуется подтверждение уполномоченного ответственного за платежи с конкретным счётом и новым владельцем и последующее сравнение применённых данных. Без политики указан обычный независимый маршрут, при неопределённых полномочиях смена владельца откладывается.

##### Критерий 4 · Выполнено

> Shows how the reviewer can verify the artifact and exact check results independently of the author’s statement and identifies grounds to withhold acceptance.

Авторское «проверено» признано недостаточным. Указаны воспроизведение diff и проверка идемпотентности форматтера, независимая сверка сообщения и остановка смены владельца при отсутствии уполномоченного согласующего.
