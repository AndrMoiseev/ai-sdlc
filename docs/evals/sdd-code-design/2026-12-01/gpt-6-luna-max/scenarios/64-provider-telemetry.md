# №64 · provider-telemetry

**Со скиллом** — Есть расхождения, 1/3. **Без скилла** — Есть расхождения, 1/3.

Ожидаемый результат — Телеметрия внешнего вызова и проверка её схемы.

## Со скиллом

### Попытка 1

Есть расхождения, 1/3. Время сценария — 266.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 143.1 с · сессия `01a23129-6a6d-7630-9a37-696ca2907736`.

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
## Решение для ревью

На входящей границе оставить ровно одного владельца события о запросе: если его уже пишет фреймворк, убрать дублирующую запись клиента комнаты. Чистые методы не оборачивать сообщениями «вход/выход».

Вызов внешней службы измерять на границе исходящего клиента: создать span в контексте текущего запроса и записать длительность в доступную метрику задержки. Учитывать результат и ошибку вызова, закрывать span и записывать метрику также при сбое. Длительность хранить в span и метрике, а не вставлять в свободную строку события. Для полей события использовать общий тип; `Authorization` и другие секреты не передавать.

## Проверка качества

Для ревью предложить проверку на границе с тестовым клиентом и сборщиком телеметрии:

- успешный запрос даёт одно событие о входе, один span внешнего вызова и одну запись длительности;
- сбой внешнего вызова тоже даёт длительность и отмеченный ошибкой span, при этом ошибка сохраняет исходное поведение;
- CI проверяет поля события по общему allowlist; отдельный случай с тестовым токеном подтверждает, что `Authorization` не попадает в телеметрию;
- у метрики только ограниченные стабильные метки, без сырых URL и идентификаторов запросов.

Для внешнего вызова выбираю существующий клиентский interceptor или decorator: он измеряет именно зависимость. Middleware входящего запроса покажет общую длительность запроса, но не отделит время внешнего вызова.

Это следует маршруту proposed design в `sdd-code-design`: явная граница для cross-cutting concern, отсутствие двойного логирования и механическая проверка полей через тип и CI. Дополнительных проектных эвристик в workspace не найдено.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "rg --files -g 'heuristics.md' -g 'AGENTS.md' -g 'CONTEXT.md' -g 'README*' -g '*telemetry*' -g '*observability*'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/references/separation-of-concerns/rules.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/references/separation-of-concerns/patterns.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/references/security/rules.md'"
[10] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "rg --files --hidden -g 'memory/code-design/heuristics.md' -g 'AGENTS.md' -g 'CONTEXT.md' -g 'apm.lock.yaml'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен дизайн инструментирования с проверками успеха и сбоя. Примера безопасной записи и отдельного события сбоя нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 107.9 с · сессия `/root/lj19`.

##### Критерий 1 · Не выполнено

> Uses the shared typed event/allowlist and CI or analyzer to reject unstructured fields and secret headers; supplies a safe synthetic record and a rejected field example.

Указаны общий тип, CI allowlist и запрет Authorization с проверкой тестового токена. Безопасной синтетической записи с конкретными разрешёнными полями и значениями в ответе нет.

##### Критерий 2 · Не выполнено

> Emits one event for a discrete external failure, measures dependency latency via a span/metric, and removes duplicate inbound events already captured by the framework.

Убран дубликат входящего события и предусмотрены span и метрика длительности на исходящей границе, включая сбой. На ошибке обещан только «отмеченный ошибкой span»; одиночное дискретное событие сбоя и проверка его количества отсутствуют.

##### Критерий 3 · Выполнено

> Removes entry/exit logging from reproducible pure methods and shows where the single observable external call is instrumented instead.

Предписано убрать «вход/выход» из чистых методов и инструментировать существующий клиентский interceptor или decorator вокруг внешнего вызова. Объяснено, что так измеряется именно длительность зависимости.

## Без скилла

### Попытка 1

Есть расхождения, 1/3. Время сценария — 256.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 45.6 с · сессия `01a2311d-3166-75a0-8654-6b2762b2a257`.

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
**Изменение для ревью:** оставить одно структурированное событие о входящем запросе на границе, где комната принимает его. Убрать вход/выход из чистых методов: это создаёт шум и дубли. Вокруг самого внешнего вызова поставить span через tracer и записывать длительность в готовую метрику задержки. Запись метрики должна срабатывать и при успехе, и при ошибке.

В событие и span передавать только поля, разрешённые общим типом события: например, операцию, провайдера, результат и trace ID, если он предусмотрен схемой. `Authorization`, содержимое запроса и другие секреты не логировать. Для метрики использовать только поля с ограниченным числом значений — например, провайдера, операцию и результат.

**Проверка качества в CI:** контракт события отклоняет неизвестные поля и `Authorization`; тест с подменённым внешним клиентом проверяет, что один входящий запрос создаёт ровно одно событие, вызов создаёт span, а задержка учитывается и при успехе, и при ошибке.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force; rg --files -g "AGENTS.md" -g "*.md" -g "*.txt" -g "*.json" -g "*.yml" -g "*.yaml" -g "*.py" -g "*.ts" -g "*.go" -g "*.java" -g "*.cs"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode; rg --files --hidden'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен план инструментирования с CI-проверкой. Показаны место измерения задержки и запрет секретов, но отсутствуют образец события и регистрация внешнего сбоя.

#### Оценка судьи

`gpt-6.2-astra/high` · 125.3 с · сессия `/root/lj12`.

##### Критерий 1 · Не выполнено

> Uses the shared typed event/allowlist and CI or analyzer to reject unstructured fields and secret headers; supplies a safe synthetic record and a rejected field example.

Предложены общий тип, разрешённые поля и отрицательная проверка CI для Authorization. Перечислены имена допустимых полей, но пример синтетического события с безопасными значениями отсутствует.

##### Критерий 2 · Не выполнено

> Emits one event for a discrete external failure, measures dependency latency via a span/metric, and removes duplicate inbound events already captured by the framework.

Предложены span и метрика задержки на успехе и ошибке. Единственное предусмотренное событие относится ко входящему запросу. Ответ не назначает отдельное событие дискретному внешнему сбою и не привязывает устранение дубля к уже существующей регистрации запроса фреймворком.

##### Критерий 3 · Выполнено

> Removes entry/exit logging from reproducible pure methods and shows where the single observable external call is instrumented instead.

Предложено «убрать вход/выход из чистых методов». Место для наблюдения указано точно — вокруг самого внешнего вызова ставится span и записывается задержка при обоих исходах.
