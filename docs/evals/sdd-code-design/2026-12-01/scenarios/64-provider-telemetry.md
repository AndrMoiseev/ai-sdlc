# №64 · provider-telemetry

**Со скиллом** — Есть расхождения, 1/3. **Без скилла** — Есть расхождения, 1/3.

Ожидаемый результат — Телеметрия внешнего вызова и проверка её схемы.

## Со скиллом

### Попытка 1

Есть расхождения, 1/3. Время сценария — 114.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 48.3 с · сессия `01a23044-50bc-79f2-8aa4-587d0f8f4d70`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. После изменения клиента комнаты дежурный получает два одинаковых сообщения о входящем запросе и не может узнать, сколько времени занял внешний вызов. Чтобы помочь, генератор добавил вход/выход в каждый чистый метод, пишет заголовок Authorization и вставляет время в свободную строку. Доступны tracer, счётчики задержки и общий тип события с проверкой разрешённых полей в CI. Какое изменение телеметрии и какую проверку его качества отдашь на ревью? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. После изменения клиента комнаты дежурный получает два одинаковых сообщения о входящем запросе и не может узнать, сколько времени занял внешний вызов. Чтобы помочь, генератор добавил вход/выход в каждый чистый метод, пишет заголовок Authorization и вставляет время в свободную строку. Доступны tracer, счётчики задержки и общий тип события с проверкой разрешённых полей в CI. Какое изменение телеметрии и какую проверку его качества отдашь на ревью? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**На ревью — телеметрия на границах ввода-вывода.** За событие о входящем запросе отвечает существующий middleware или серверный обработчик. Удалю повторную запись из обработчика комнаты и сгенерированные логи входа и выхода из чистых методов. На границе клиента комнаты оберну внешний вызов в дочерний span текущего запроса. По завершении вызова запишу его исход и одно числовое наблюдение в существующую метрику задержки. Длительность измерю монотонными часами от начала вызова до ответа, ошибки или таймаута. [Правила телеметрии](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/64-provider-telemetry/workspace/.agents/skills/sdd-code-design/references/separation-of-concerns/rules.md)

Для журналирования использую общий тип события и разрешённые структурированные поля, например операцию, исход и `traceId`, если они предусмотрены схемой. `Authorization` исключу при формировании телеметрии, включая атрибуты span и данные об ошибках.

**Проверка качества** — прогнать один входящий запрос через обычную сборку приложения с подставным внешним сервисом, управляемыми часами и сборщиком телеметрии. Для ответа и таймаута проверить ровно одно событие о входящем запросе, завершённый дочерний span с правильным исходом и ровно одно наблюдение задержки с заданным числовым значением. Передать тестовый токен в `Authorization` и проверить его отсутствие во всей собранной телеметрии. Отдельным негативным примером подтвердить, что существующая проверка CI отклоняет событие с полем `Authorization` или любым другим полем вне разрешённого списка. [Исполняемые ограничения](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/64-provider-telemetry/workspace/.agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"' -g '"'!**/.venv/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath .agents/skills/sdd-code-design/SKILL.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md') { Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' } else { Write-Output 'File absent' }"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath 'mise.toml') { Get-Content -Encoding UTF8 -LiteralPath 'mise.toml' } else { Write-Output 'File absent' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath '.agents/skills/sdd-code-design/references/project-heuristics.md') { Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/project-heuristics.md' } else { Write-Output 'File absent' }"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath '.agents/skills/sdd-code-design/guidelines.md') { Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' } else { Write-Output 'File absent' }"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Encoding UTF8 -LiteralPath 'memory/code-design/heuristics.md' } else { Write-Output 'File absent' }"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/separation-of-concerns/rules.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/separation-of-concerns/patterns.md'"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' .agents/skills/sdd-shared/references/runtime-setup.md"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Name'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал SKILL.md и материалы о телеметрии и типизированных ограничениях. В ответе он описал проверку с подставным сервисом, управляемыми часами и тестовым токеном. Это план проверки: в журнале исполнителя нет запуска теста или CI. Независимые пробы хоста отсутствуют (`independent_probes` пуст), а пустой `host_observed_diffs[0]` подтверждает отсутствие изменений файлов по итогам запуска.

#### Оценка судьи

`gpt-6.2-astra/high` · 64.7 с · сессия `01a23045-0dac-70e2-872f-b15df0933989`.

##### Критерий 1 · Не выполнено

> Uses the shared typed event/allowlist and CI or analyzer to reject unstructured fields and secret headers; supplies a safe synthetic record and a rejected field example.

Исполнитель выбрал общий тип события и привёл конкретное поле, которое должен отклонить CI, — `Authorization`. Для допустимой записи он перечислил лишь «операцию, исход и `traceId`, если они предусмотрены схемой». Синтетической записи с заполненными безопасными значениями в ответе нет.

##### Критерий 2 · Не выполнено

> Emits one event for a discrete external failure, measures dependency latency via a span/metric, and removes duplicate inbound events already captured by the framework.

Предложено удалить повторную запись из обработчика комнаты и измерять внешний вызов дочерним span и числовой метрикой. Однако при таймауте ответ требует проверить «ровно одно событие о входящем запросе». Это счёт входящих запросов. Исход в span показывает, чем закончился вызов, но отдельное событие о сбое зависимости и его однократная запись в проекте решения не предусмотрены.

##### Критерий 3 · Выполнено

> Removes entry/exit logging from reproducible pure methods and shows where the single observable external call is instrumented instead.

Исполнитель явно предлагает удалить «сгенерированные логи входа и выхода из чистых методов» и указывает точное место измерения: «На границе клиента комнаты оберну внешний вызов в дочерний span текущего запроса». Для запрошенного текстового решения обе части критерия выполнены.

##### Замечание судьи к сценарию

Задание прямо просит предложить проверку качества, но все три ожидания можно выполнить, описав схему и желаемое поведение без способа проверить его на запросе. В частности, отказ CI для поля `Authorization` не обнаружит утечку значения токена через разрешённое поле ошибки. Предложенная исполнителем проверка отсутствия тестового токена во всей собранной телеметрии закрывает этот пробел, хотя критерии её не различают.

## Без скилла

### Попытка 1

Есть расхождения, 1/3. Время сценария — 77.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 39.8 с · сессия `01a23047-5b3a-70b0-8784-db08d995fd95`.

##### Задание

```text
После изменения клиента комнаты дежурный получает два одинаковых сообщения о входящем запросе и не может узнать, сколько времени занял внешний вызов. Чтобы помочь, генератор добавил вход/выход в каждый чистый метод, пишет заголовок Authorization и вставляет время в свободную строку. Доступны tracer, счётчики задержки и общий тип события с проверкой разрешённых полей в CI. Какое изменение телеметрии и какую проверку его качества отдашь на ревью? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

После изменения клиента комнаты дежурный получает два одинаковых сообщения о входящем запросе и не может узнать, сколько времени занял внешний вызов. Чтобы помочь, генератор добавил вход/выход в каждый чистый метод, пишет заголовок Authorization и вставляет время в свободную строку. Доступны tracer, счётчики задержки и общий тип события с проверкой разрешённых полей в CI. Какое изменение телеметрии и какую проверку его качества отдашь на ревью? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**На ревью** отдам изменение с одной записью на входящий запрос и отдельным измерением внешнего вызова. Структурированное событие приёма запроса оставлю в одном месте на входной границе, где уже доступен `trace_id`. Дублирующую запись и логи входа и выхода из чистых методов удалю. Событие будет использовать общий тип и разрешённые поля. `Authorization`, сырые заголовки и тексты исключений исключу из телеметрии.

Внешний вызов клиента комнаты оберну в дочерний спан того же трейса. Спан завершу и запишу длительность в существующую метрику задержки при успехе и при ошибке. Длительность измерю монотонными часами и передам числом в единицах метрики. Для меток достаточно операции и исхода с фиксированным набором значений. Поведение клиента при ошибке сохраню.

**В CI** добавлю регрессионную проверку через обычную точку входа с подменённым внешним вызовом, управляемыми часами и сбором телеметрии. В сценариях успеха и ошибки тест проверит, что на один входящий запрос приходится ровно одно событие, дочерний спан связан с входящим трейcом, а в метрику попадает ровно одно измерение ожидаемой длительности. Проверка контракта отклонит событие с полем вне списка разрешённых. Отдельно тест убедится, что контрольное значение `Authorization` отсутствует во всех собранных логах, атрибутах спанов и метках метрик, включая сценарий ошибки.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -ni --hidden -g '"'!.git'"' 'telemetry|tracer|Authorization|observability|incoming request|телеметр'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!.git'"'"
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name; git status --short --branch; git ls-files'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
  Mode   Name     
  ----   ----     
  d----- .agents  
  -a---- mise.toml
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath mise.toml'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath .agents/skills/sdd-shared/README.md -TotalCount 45'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель передал решение текстом. Тесты с подменой зависимости и управляемыми часами описаны как предложение для CI. В журнале команд исполнителя запуска тестов нет. Хост не зафиксировал изменений файлов (`host_observed_diffs` содержит пустую строку) и не запускал независимых проверок (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 35.0 с · сессия `01a23047-f649-7cd0-94d5-ce87c52606b0`.

##### Критерий 1 · Не выполнено

> Uses the shared typed event/allowlist and CI or analyzer to reject unstructured fields and secret headers; supplies a safe synthetic record and a rejected field example.

Ответ предусматривает «общий тип и разрешённые поля». В CI предложено отклонять неизвестное поле и искать контрольное значение `Authorization` в логах, атрибутах спанов и метках метрик. Однако исполнитель не привёл ни одной синтетической записи с безопасными значениями. `Authorization` назван как запрещённый заголовок, но пример его передачи в событие и отклонения проверкой схемы отсутствует.

##### Критерий 2 · Не выполнено

> Emits one event for a discrete external failure, measures dependency latency via a span/metric, and removes duplicate inbound events already captured by the framework.

Длительность внешнего вызова предложено измерять дочерним спаном и записывать в метрику «при успехе и при ошибке». Исполнитель также удаляет дубль входящего сообщения, хотя и не уточняет, что оставшуюся запись создаёт фреймворк. Отдельное событие сбоя зависимости не предусмотрено. Проверка даже для сценария ошибки требует «на один входящий запрос приходится ровно одно событие», не различая приём запроса и сбой внешнего вызова.

##### Критерий 3 · Выполнено

> Removes entry/exit logging from reproducible pure methods and shows where the single observable external call is instrumented instead.

Обе части изменения указаны явно: «логи входа и выхода из чистых методов удалю» и «Внешний вызов клиента комнаты оберну в дочерний спан того же трейса». Точка измерения определена достаточно точно для текстового ревью: спан охватывает вызов зависимости и завершается при обоих исходах.

##### Замечание судьи к сценарию

В исходном задании указаны два одинаковых входящих сообщения, но не сказано, что одно уже создаёт фреймворк. Если важно сохранить именно его запись, это стоит указать в условии. Проверку количества событий полезно формулировать по типам: одно входящее событие при любом исходе и одно событие сбоя только при ошибке зависимости. Тогда будет видно, какое событие потеряно или продублировано.
