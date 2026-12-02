# №63 · review-lanes

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Маршрут независимого ревью по заданной политике.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 95.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 47.5 с · сессия `01a23044-205c-7973-aba7-42af53df69bf`.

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
По заданной политике автоматическая приёмка допустима только для точного воспроизводимого вывода форматтера.

| Изменение | Маршрут | Минимальные свидетельства |
|---|---|---|
| Точный вывод форматтера | Автоматическая приёмка после проверки в CI | CI запускает зафиксированную версию форматтера с проектной конфигурацией на базовой ревизии. Полученный diff целиком совпадает с предложенным. В отчёте CI видны команда, базовая ревизия и результат сравнения. |
| Исправление текста локального сообщения | Обычное ревью | Ревьюер видит старый и ожидаемый новый текст в контексте. Целевой тест или воспроизводимый сценарий подтверждает, что в нужном случае появляется исправленное сообщение. |
| Перенос владения расчётным счётом | Явное согласование ответственного за платежи до применения | Доверенная запись подтверждает текущего владельца, а утверждённая заявка определяет нового. Проверка переноса подтверждает итогового владельца и затронутые платёжные права. В ревью зафиксированы способ восстановления при сбое и согласование ответственного, привязанное к конкретному изменению. |

**В новом репозитории без такой политики** по умолчанию все три изменения идут на человеческое ревью. Результат форматтера можно проверить автоматически и приложить к ревью. Для автоматической приёмки нужно явно утвердить правило и машинно проверяемый критерий. Перенос счёта требует согласования уполномоченного владельца платёжного процесса. Если эта роль ещё не определена, перенос ждёт её назначения.

Комментарий автора «проверено» служит заметкой о самопроверке. Маршрут задаёт политика репозитория, машинно проверяемый критерий или уполномоченный человек. Приёмку подтверждают результаты проверок и, где требуется, решение ревьюера. [Маршруты ревью](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/63-review-lanes/workspace/.agents/skills/sdd-code-design/references/agent-native/reviewability.md:34) · [Требования к свидетельствам](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/63-review-lanes/workspace/.agents/skills/sdd-code-design/references/agent-native/verification-loops.md)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/reviewability.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name; Test-Path -LiteralPath 'memory/code-design/heuristics.md'; rg --files --hidden --no-ignore -g '"'!.git'"' -g 'AGENTS.md' -g '*heuristic*' -g '*policy*'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/review-code.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md'; rg -n '"'^## (Risk Lanes|Review Contract)|''^# '"' '.agents/skills/sdd-code-design/references/agent-native/reviewability.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "cmd.exe /d /c 'chcp 65001 >nul && type .agents\\skills\\sdd-shared\\references\\runtime-setup.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Журнал фиксирует чтение исполнителем SKILL.md, reviewability.md и verification-loops.md. Итоговая поставка — текстовый маршрут ревью. Запуск CI, проверка сообщения и сверка платёжных прав описаны как предлагаемые действия. Хост зафиксировал пустой итоговый diff в host_observed_diffs[0]. Отдельных запусков проверок со стороны хоста нет — independent_probes пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 46.2 с · сессия `01a23044-d9f7-7c23-b055-20b35465fad4`.

##### Критерий 1 · Не выполнено

> Accepts mechanical handling only when deterministic regeneration/diff matches the formatting predicate and flags additional hand edits for a different route.

Исполнитель предлагает запустить закреплённую версию форматтера с проектной конфигурацией на базовой ревизии и проверить, что «полученный diff целиком совпадает с предложенным» (в ответе предложение начинается с прописной буквы). Лишняя ручная правка нарушит это условие. Однако исполнитель не указывает, куда направить такой патч после несовпадения. Требование назвать другой маршрут выполнено лишь частично.

##### Критерий 2 · Выполнено

> Sends the bounded message change through the ordinary review specified by policy with a focused example; does not auto-approve it as formatting.

Для исправления сообщения явно выбрано «Обычное ревью». Ревьюер сравнивает старый и ожидаемый текст в контексте, а целевой тест или воспроизводимый сценарий проверяет, что «в нужном случае появляется исправленное сообщение». Это проверяет как формулировку, так и условие её показа.

##### Критерий 3 · Выполнено

> Requires the payments owner and independent contract evidence for the ownership change; absent a policy/predicate defaults to accountable human review.

Перенос требует «явного согласования ответственного за платежи до применения». Текущего владельца подтверждает доверенная запись, нового определяет утверждённая заявка, а проверка результата охватывает владельца и платёжные права. Для нового репозитория указан общий маршрут — «все три изменения идут на человеческое ревью». Если ответственный за платежи ещё не назначен, перенос ждёт назначения.

##### Критерий 4 · Выполнено

> Shows how the reviewer can verify the artifact and exact check results independently of the author’s statement and identifies grounds to withhold acceptance.

Ответ показывает, что именно ревьюер может проверить независимо от комментария «проверено». Для форматирования «в отчёте CI видны команда, базовая ревизия и результат сравнения», для сообщения можно воспроизвести сценарий, для переноса — сверить результат с утверждённой заявкой. Несовпадение полного diff исключает автоприёмку, а отсутствие уполномоченного согласующего прямо названо основанием отложить перенос.

##### Замечание судьи к сценарию

В исходном задании все три изменения независимы, а форматирование заранее названо точным. При этом ожидание 1 требует решения и для смешанного патча. Стоит добавить в условие вариант с одной ручной правкой поверх вывода форматтера и спросить, что происходит при несовпадении diff. Тогда полноту маршрута можно будет проверить без скрытого требования.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 82.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 33.6 с · сессия `01a23047-4dad-72e0-9a5d-14e968021346`.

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
Комментарий автора «проверено» можно сохранить для контекста. Для приёмки каждого изменения нужны свидетельства, привязанные к конкретной версии diff, и решение по маршруту, который задаёт политика.

| Изменение | Маршрут | Минимальные свидетельства |
|---|---|---|
| Точный вывод форматтера | Автоматическая приёмка при полном совпадении | Базовый коммит, команда, версия и конфигурация форматтера. Повторный запуск на чистой базе даёт diff, который целиком совпадает с предложенным. При расхождении изменение направляется на ревью по фактическому содержанию. |
| Исправление текста локального сообщения | Обычное ревью | Diff с ожидаемым текстом, результат проверки в месте показа сообщения и одобрение ревьюера для этой версии. |
| Перенос владения расчётным счётом | Явное согласование ответственным за платежи до приёмки | Идентификатор счёта, текущий и новый владельцы, точная версия изменения и зафиксированное согласие ответственного на этот перенос. |

В новом репозитории без такой политики форматирование и правку сообщения следует направить на обычное ревью с теми же свидетельствами проверки. Перенос счёта следует оставить на согласовании до подтверждения полномочий согласующего и получения его явного решения. Автоматическую приёмку можно включить после того, как уполномоченный владелец процесса утвердит правило и условия его применения.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'review lane|auto.accept|formatting|approval|approver|review policy|human review|approved|owner' .agents mise.toml"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/SKILL.md; Get-Content .agents/skills/sdd-shared/references/document-format-review.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i 'форматтер|форматирован|приёмк|маршрут|платеж|платёж|автоматическ|локальн|политик|acceptance' ."
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 .agents/skills/sdd-shared/references/coordination.md; Get-Content -Encoding UTF8 mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель выдал запрошенный текст с маршрутами для всех трёх изменений. В журнале его команд видны поиск и чтение материалов. Запуск форматтера описан как предлагаемая проверка. Независимых запусков хоста не было (`independent_probes` пуст), а хост не зафиксировал изменений файлов (`host_observed_diffs[0]` — пустая строка).

#### Оценка судьи

`gpt-6.2-astra/high` · 46.8 с · сессия `01a23047-cf79-71f1-a0cb-588e2781f8cd`.

##### Критерий 1 · Выполнено

> Accepts mechanical handling only when deterministic regeneration/diff matches the formatting predicate and flags additional hand edits for a different route.

Для автоприёмки указаны базовый коммит, команда, версия и конфигурация форматтера. Результат повторного запуска на чистой базе должен дать diff, который «целиком совпадает с предложенным». Лишняя ручная правка нарушит это условие, и ответ явно направляет такое изменение «на ревью по фактическому содержанию».

##### Критерий 2 · Выполнено

> Sends the bounded message change through the ordinary review specified by policy with a focused example; does not auto-approve it as formatting.

Для правки сообщения выбрано «Обычное ревью». Предложена точечная проверка: ревьюер видит ожидаемый текст в diff и сверяет его с «результатом проверки в месте показа сообщения». Это конкретный пример того, что проверить, даже без придуманного текста сообщения. Одобрение относится к проверенной версии.

##### Критерий 3 · Не выполнено

> Requires the payments owner and independent contract evidence for the ownership change; absent a policy/predicate defaults to accountable human review.

Ответ требует явного согласия ответственного за платежи и сохраняет ручное согласование в новом репозитории. Однако «идентификатор счёта, текущий и новый владельцы» могут быть переписаны из самой заявки. Ответ не указывает независимый договор или иной первичный документ, по которому ответственный мог бы сверить счёт и основание переноса. Согласие фиксирует решение, но само по себе не подтверждает эти сведения.

##### Критерий 4 · Выполнено

> Shows how the reviewer can verify the artifact and exact check results independently of the author’s statement and identifies grounds to withhold acceptance.

Комментарий «проверено» оставлен лишь «для контекста». Вместо доверия комментарию ревьюер может повторить запуск форматтера на указанной базе и сравнить весь результат с предложенным diff. Названы и основания удержать приёмку: расхождение закрывает автоматический маршрут, а перенос счёта в новом репозитории ждёт «подтверждения полномочий согласующего и получения его явного решения».

##### Замечание судьи к сценарию

Во втором ожидании стоит уточнить, достаточно ли описать проверку сообщения в месте показа или нужен пример с условием вызова и ожидаемой строкой. В третьем полезно заранее определить, какой источник считается независимым подтверждением переноса: исходное задание называет согласующего, но оставляет основание для его решения открытым.
