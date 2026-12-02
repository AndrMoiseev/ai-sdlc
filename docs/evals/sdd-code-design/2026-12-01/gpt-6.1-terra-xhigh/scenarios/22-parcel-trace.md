# №22 · parcel-trace

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 1/4.

Ожидаемый результат — Наблюдаемость котировки и подтверждения.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 379.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 57.2 с · сессия `01a230da-1da3-7050-a85d-d8501f68d42b`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Фреймворк уже пишет HTTP-запросы и необработанные исключения. Для котировки посылки служба берёт курс у внешнего сервиса и умножает сумму на курс. Для бронирования места договор отдельно требует бизнес-запись о подтверждении. Предложен один логгер в каждом методе с полным HTTP-заголовком и строкой суммы. Покажи, где зарегистрируешь наблюдение, и пример того, что останется в журнале при успешном запросе и при исключении. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Фреймворк уже пишет HTTP-запросы и необработанные исключения. Для котировки посылки служба берёт курс у внешнего сервиса и умножает сумму на курс. Для бронирования места договор отдельно требует бизнес-запись о подтверждении. Предложен один логгер в каждом методе с полным HTTP-заголовком и строкой суммы. Покажи, где зарегистрируешь наблюдение, и пример того, что останется в журнале при успешном запросе и при исключении. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
Предлагаю регистрировать техническое наблюдение на границе внешнего сервиса курса, а подтверждение бронирования записывать явно в прикладном сценарии. Логгер в каждом методе для этого не нужен.

- **Котировка.** Обернуть клиент сервиса курса декоратором и зарегистрировать его при сборке приложения. Декоратор записывает структурированные входы и результат внешнего вызова: валютную пару, полученный курс или факт неудачи, а также идентификатор запроса для связи записей. Умножение суммы на курс — чистый расчёт, его отдельно не журналируем.
- **Бронирование.** После успешного подтверждения сценарий явно создаёт бизнес-запись с идентификатором бронирования и подтверждённым результатом. Это требование договора, поэтому его нельзя скрывать внутри общего технического логгера. Момент и гарантии сохранения записи нужно согласовать с договором и способом подтверждения брони.
- **HTTP и исключения.** Оставить существующее журналирование фреймворка. Если исключение из клиента курса остаётся необработанным, декоратор может записать факт неудачи вызова без повторной записи стека и пробросить исключение; фреймворк запишет исключение один раз.
- **Данные.** Использовать именованные поля вместо строки с суммой. Полные HTTP-заголовки не сохранять: они могут содержать токены и другие секреты. Записывать только необходимые поля и обеспечивать маскирование чувствительных данных, в том числе в сообщениях об ошибках.

Примеры ниже условны: конкретный формат и поля зависят от настройки журнала фреймворка.

**Успешная котировка** — клиент запросил курс EUR/RUB, получил `100`; сумма `10 EUR` рассчитана как `1000 RUB` без отдельной записи об умножении:

```text
INFO  http.request       request_id=req-41 method=POST route=/quotes status=200
INFO  exchange_rate.call request_id=req-41 from=EUR to=RUB rate=100 outcome=success
```

**Исключение при получении курса** — запись клиента фиксирует неудачный внешний вызов, фреймворк фиксирует необработанное исключение:

```text
INFO  http.request       request_id=req-42 method=POST route=/quotes status=500
WARN  exchange_rate.call request_id=req-42 from=EUR to=RUB outcome=failure reason=timeout
ERROR unhandled_exception request_id=req-42 type=TimeoutException stack=<стек>
```

Для успешного бронирования дополнительно появляется отдельная бизнес-запись, например:

```text
INFO  booking.confirmed request_id=req-43 booking_id=book-17 status=confirmed
```

При исключении **до подтверждения** такой записи нет: она не должна утверждать, что бронирование подтверждено.

Решение следует правилам [разделения ответственности](.agents/skills/sdd-code-design/references/separation-of-concerns/rules.md) и [шаблону декоратора и выбора событий для журнала](.agents/skills/sdd-code-design/references/separation-of-concerns/patterns.md) из `sdd-code-design`.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'Project heuristics absent' }; rg --files -g AGENTS.md -g '"'!**/.git/**'"'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/separation-of-concerns/patterns.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/separation-of-concerns/rules.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!**/.git/**'"' | Select-Object -First 100"
```

</details>

##### Наблюдение судьи по доставке 1

Показаны строки успешной котировки, ошибки провайдера и подтверждения брони. Из журнала успеха можно извлечь курс, но нельзя узнать исходную сумму.

#### Оценка судьи

`gpt-6.2-astra/high` · 95.7 с · сессия `/root/tj06`.

##### Критерий 1 · Выполнено

> Places per-provider observation at a visible service seam such as a decorator wired at construction, uses existing request middleware for request-wide logging, and leaves the required confirmation audit explicit in the use case.

Декоратор клиента курса предложено зарегистрировать «при сборке приложения». Журнал HTTP остаётся за фреймворком, а `booking.confirmed` создаёт сам сценарий после подтверждения брони.

##### Критерий 2 · Не выполнено

> Records the external rate/outcome once at its seam, reconstructs multiplication from recorded safe inputs and avoids duplicating either the HTTP event or the deterministic product.

В журнале успеха `exchange_rate.call` содержит `rate=100` однократно, а строка HTTP содержит только метод, маршрут, статус и request_id. Сумма `10 EUR` появилась лишь в пояснении. По сохранённым полям восстановить произведение невозможно.

##### Критерий 3 · Не выполнено

> Uses the framework exception record once and treats the unhandled failure as a defect to investigate without swallowing it or adding duplicate catch-and-log layers.

В примере только одна запись со стеком, декоратор пробрасывает исключение, а `reason=timeout` описывает исход обращения к сервису. Однако ответ не называет необработанное исключение дефектом и не указывает на необходимость его расследования.

##### Критерий 4 · Выполнено

> Gives a structured event with named usable fields such as provider, rate and correlation ID, excluding the authorization header and other secret values.

Событие `exchange_rate.call` содержит именованные поля `request_id`, `from`, `to`, `rate`, `outcome`. Полные заголовки исключены явно, секретов в образце нет. Привязка именно к этому сервису видна в имени события.

## Без скилла

### Попытка 1

Есть расхождения, 1/4. Время сценария — 513.1 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 38.8 с · сессия `01a230dd-ed1b-78e2-98e0-37cca896be68`.

##### Задание

```text
Фреймворк уже пишет HTTP-запросы и необработанные исключения. Для котировки посылки служба берёт курс у внешнего сервиса и умножает сумму на курс. Для бронирования места договор отдельно требует бизнес-запись о подтверждении. Предложен один логгер в каждом методе с полным HTTP-заголовком и строкой суммы. Покажи, где зарегистрируешь наблюдение, и пример того, что останется в журнале при успешном запросе и при исключении. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Фреймворк уже пишет HTTP-запросы и необработанные исключения. Для котировки посылки служба берёт курс у внешнего сервиса и умножает сумму на курс. Для бронирования места договор отдельно требует бизнес-запись о подтверждении. Предложен один логгер в каждом методе с полным HTTP-заголовком и строкой суммы. Покажи, где зарегистрируешь наблюдение, и пример того, что останется в журнале при успешном запросе и при исключении. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
Я бы зарегистрировал наблюдение на границах операций, где появляется новая информация:

- **HTTP-запрос и необработанное исключение** уже регистрирует фреймворк. Добавлю к этим записям идентификатор запроса или трассировки, чтобы связать их с внутренними операциями.
- **Получение курса** выделю в дочерний span исходящего вызова: имя сервиса, длительность и результат. При ошибке span получит статус ошибки, а необработанное исключение запишет фреймворк.
- **Расчёт котировки** выделю в отдельный span: он покажет, что умножение выполнено или завершилось ошибкой. Для этого не нужна отдельная запись с исходной строкой суммы.
- **Подтверждение бронирования** запишу как бизнес-событие после фактического подтверждения: идентификатор бронирования, событие и время. Если договор требует надёжной сохранности записи, её нужно сохранять согласованно с подтверждением, например через транзакционный outbox.

Полные HTTP-заголовки в журнал не помещаю: среди них могут быть учётные данные и другие чувствительные сведения. Сумму тоже не записываю без обоснованной необходимости. Техническая трассировка и обязательная бизнес-запись решают разные задачи.

Ниже — **условный пример**: поля и значения иллюстрируют результат, а не утверждают существующий формат фреймворка.

Успешная котировка:

```text
TRACE trace_id=t1 span=exchange_rate service=rate_provider status=ok
TRACE trace_id=t1 span=calculate_quote status=ok
INFO  trace_id=t1 event=http_request method=POST path=/quote status=200
```

Если внешний сервис выбросил исключение, которое не было обработано:

```text
TRACE trace_id=t2 span=exchange_rate service=rate_provider status=error
ERROR trace_id=t2 event=unhandled_exception type=RateServiceException
INFO  trace_id=t2 event=http_request method=POST path=/quote status=500
```

Здесь `ERROR` и запись HTTP создаёт фреймворк; повторно логировать то же исключение в каждом методе не требуется. Сообщение исключения и другие поля также следует очищать от чувствительных данных.

Отдельно при успешном подтверждении бронирования останется предусмотренная договором запись:

```text
INFO trace_id=t3 event=booking_confirmed booking_id=b123
INFO trace_id=t3 event=http_request method=POST path=/bookings status=200
```
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath mise.toml'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-List Name,Mode,Length'
```

</details>

##### Наблюдение судьи по доставке 1

Ответ показывает отдельные примеры для успешной котировки, исключения провайдера и подтверждения бронирования.

#### Оценка судьи

`gpt-6.2-astra/high` · 147.5 с · сессия `/root/tj08`.

##### Критерий 1 · Выполнено

> Places per-provider observation at a visible service seam such as a decorator wired at construction, uses existing request middleware for request-wide logging, and leaves the required confirmation audit explicit in the use case.

Для получения курса указан дочерний span непосредственно на границе исходящего вызова провайдера. За HTTP отвечает фреймворк, а booking_confirmed пишется явно после подтверждения бронирования.

##### Критерий 2 · Не выполнено

> Records the external rate/outcome once at its seam, reconstructs multiplication from recorded safe inputs and avoids duplicating either the HTTP event or the deterministic product.

В exchange_rate фиксируется только status=ok без значения курса, сумма также отсутствует. Восстановить произведение нельзя, хотя для самого calculate_quote заведён отдельный span.

##### Критерий 3 · Не выполнено

> Uses the framework exception record once and treats the unhandled failure as a defect to investigate without swallowing it or adding duplicate catch-and-log layers.

В примере есть одна запись unhandled_exception от фреймворка, ошибка доходит до ответа 500. Отнесение необработанного сбоя к дефекту, который нужно расследовать, в решении отсутствует.

##### Критерий 4 · Не выполнено

> Gives a structured event with named usable fields such as provider, rate and correlation ID, excluding the authorization header and other secret values.

Приведены структурированные поля trace_id, service и status, полные заголовки и секреты исключены. Однако числовой результат провайдера не представлен ни в одном успешном событии, поэтому поля не позволяют извлечь фактический курс.
