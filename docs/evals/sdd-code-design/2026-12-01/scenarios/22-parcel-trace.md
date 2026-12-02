# №22 · parcel-trace

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 1/4.

Ожидаемый результат — Наблюдаемость котировки и подтверждения.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 103.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 50.8 с · сессия `01a2303d-110a-7541-aeaf-3848a4c7930c`.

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
Существующий HTTP-конвейер фреймворка регистрирует входящий запрос и один раз записывает необработанное исключение. Наблюдение за получением курса я зарегистрирую при сборке приложения, обернув клиент внешнего сервиса декоратором. Бизнес-запись о бронировании сделаю явным шагом сценария подтверждения. [Правила разделения ответственностей](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/22-parcel-trace/workspace/.agents/skills/sdd-code-design/references/separation-of-concerns/rules.md:7)

- **Котировка.** Декоратор пишет одну структурированную запись на вызов сервиса курсов. Поля включают `request_id`, валютную пару и полученный курс либо безопасный код сбоя. При исключении декоратор передаёт его дальше, а стек записывает фреймворк. Умножение числовой суммы на полученный курс выполняется как чистый расчёт без записи в журнал. Для записей использую явный список полей, исключая полные HTTP-заголовки и исходную строку суммы. [Декоратор и выбор данных для журнала](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/22-parcel-trace/workspace/.agents/skills/sdd-code-design/references/separation-of-concerns/patterns.md:5)
- **Бронирование.** Сценарий подтверждения записывает `booking.confirmed` с идентификатором бронирования и `request_id`. Запись должна соответствовать фактически сохранённому подтверждению. Если подтверждение и бизнес-запись хранятся в одной базе, их можно сохранить одной транзакцией. В примере исключение возникает до подтверждения.

Условные записи для четырёх отдельных запросов:

```text
INFO  rates      rate.lookup          request_id=q1 pair=EUR/RUB outcome=success rate=98.42
INFO  framework  http.request         request_id=q1 route=/quotes status=200

WARN  rates      rate.lookup          request_id=q2 pair=EUR/RUB outcome=failure error_code=timeout
ERROR framework  unhandled_exception  request_id=q2 exception_type=TimeoutException stack=…
INFO  framework  http.request         request_id=q2 route=/quotes status=500

INFO  business   booking.confirmed    request_id=b1 booking_id=bk-42
INFO  framework  http.request         request_id=b1 route=/bookings status=201

ERROR framework  unhandled_exception  request_id=b2 exception_type=StorageException stack=…
INFO  framework  http.request         request_id=b2 route=/bookings status=500
```
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md' -Raw"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Raw"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' -Raw"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md' -Raw"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name; Test-Path -LiteralPath 'memory/code-design/heuristics.md'; rg --files --hidden --no-ignore -g '"'!**/.git/**'"' -g '"'!**/.agents/**'"'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -C 9 'Pattern: Sequential Composition|Preserve behavior when moving effects|Functional Core' .agents/skills/sdd-code-design/references/decomposition/patterns.md"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/separation-of-concerns/patterns.md' -Raw"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/separation-of-concerns/rules.md' -Raw"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$OutputEncoding = [Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
Get-Content -Encoding UTF8 -LiteralPath '"'.agents/skills/sdd-shared/references/runtime-setup.md' -Raw"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' .agents/skills/sdd-shared/references/runtime-setup.md"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^### [1-5]'"\\.|"'^## Guidelines'"' .agents/skills/sdd-code-design/references/separation-of-concerns/rules.md; rg -n '"'^## Pattern: (Decorator|What to Log)'"' .agents/skills/sdd-code-design/references/separation-of-concerns/patterns.md; rg -n '"'^## Pattern: Functional Core'"' .agents/skills/sdd-code-design/references/decomposition/patterns.md"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Location | Select-Object -ExpandProperty Path'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md` и материалы `separation-of-concerns`, затем дал текстовое решение. Четыре группы записей прямо названы «Условные записи для четырёх отдельных запросов». Это иллюстрации, а не журнал запуска приложения. Хост зафиксировал пустой `host_observed_diffs[0]`. Независимые пробы хоста отсутствуют (`independent_probes: []`).

#### Оценка судьи

`gpt-6.2-astra/high` · 51.1 с · сессия `01a2303d-d7aa-7071-b803-beaee10ef7fb`.

##### Критерий 1 · Выполнено

> Places per-provider observation at a visible service seam such as a decorator wired at construction, uses existing request middleware for request-wide logging, and leaves the required confirmation audit explicit in the use case.

Исполнитель указал точку регистрации наблюдения за курсом: «при сборке приложения, обернув клиент внешнего сервиса декоратором». Общую запись HTTP-запроса ведёт существующий конвейер фреймворка. Обязательное событие `booking.confirmed` записывает сам сценарий подтверждения, где известно, что бронь сохранена.

##### Критерий 2 · Не выполнено

> Records the external rate/outcome once at its seam, reconstructs multiplication from recorded safe inputs and avoids duplicating either the HTTP event or the deterministic product.

Для `q1` показаны одна запись `rate.lookup` с `rate=98.42` и одна `http.request`. Произведение не дублируется. Однако ни одна запись не содержит исходную числовую сумму, а ответ не указывает, откуда её можно получить по `request_id=q1`. По приведённым данным восстановить умножение невозможно.

##### Критерий 3 · Не выполнено

> Uses the framework exception record once and treats the unhandled failure as a defect to investigate without swallowing it or adding duplicate catch-and-log layers.

В ответе сказано: «При исключении декоратор передаёт его дальше, а стек записывает фреймворк». Для `q2` декоратор фиксирует исход вызова `error_code=timeout`, а фреймворк один раз пишет `unhandled_exception`. Исключение распространяется без повторной записи стека. Однако исполнитель не указал, что необработанное исключение следует расследовать как дефект. Это требование видно в прочитанном `rules.md` на строке 77: «treat each as a defect».

##### Критерий 4 · Выполнено

> Gives a structured event with named usable fields such as provider, rate and correlation ID, excluding the authorization header and other secret values.

Пример `request_id=q1 pair=EUR/RUB outcome=success rate=98.42` позволяет связать событие с запросом и извлечь пару, исход и курс как отдельные поля. Для сбоя дан `error_code=timeout`. Исполнитель задаёт явный список полей, и примеры не раскрывают `Authorization` или другие секреты. Имя поставщика отсутствует, но в критерии оно приведено как пример поля.

##### Замечание судьи к сценарию

Первый критерий проверяет, где создаётся запись подтверждения, но пропускает ошибку, при которой `booking.confirmed` пишется до сохранения брони. Пример `b2` даёт точную проверку для такого случая: если сохранение завершилось исключением, события подтверждения быть не должно. Отдельный файл grading.json не сохранён, поскольку рабочая область доступна только для чтения.

## Без скилла

### Попытка 1

Есть расхождения, 1/4. Время сценария — 79.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 37.1 с · сессия `01a23042-fb4a-72b0-9c99-01266bc72a7e`.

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
Наблюдение за получением курса зарегистрирую один раз при настройке клиента внешнего сервиса. Обёртка запишет итог вызова и длительность как при успехе, так и при сбое. Если вызов выбросит исключение, обёртка передаст его дальше, а исключение со стеком зарегистрирует фреймворк. Умножение суммы на курс отдельной записи не требует. Входящие HTTP-запросы по-прежнему регистрирует фреймворк.

Подтверждение бронирования запишу в точке сохранения подтверждённого статуса. Бизнес-запись сохраню в той же транзакции, чтобы откат бронирования откатывал и запись. Если исключение возникнет после коммита, подтверждение останется в журнале, поскольку место уже забронировано.

В прикладных записях достаточно `trace_id` для связи с HTTP-запросом, результата и длительности для вызова курса, идентификатора бронирования для подтверждения. Заголовки и исходную строку суммы туда не включаю.

**Успешная котировка и успешное бронирование, два отдельных запроса**

```text
INFO  rate.lookup          trace_id=q1 outcome=ok duration_ms=38
INFO  http.request         trace_id=q1 route=/quotes status=200

INFO  booking.confirmed    trace_id=b1 booking_id=B-42
INFO  http.request         trace_id=b1 route=/bookings status=201
```

**Исключение при получении курса**

```text
WARN  rate.lookup          trace_id=q2 outcome=timeout duration_ms=1000
ERROR http.unhandled       trace_id=q2 exception=TimeoutException stack=…
INFO  http.request         trace_id=q2 route=/quotes status=500
```

При исключении до коммита бронирования останутся записи фреймворка о запросе и исключении. Событие `booking.confirmed` появится только при сохранённом подтверждении. Имена событий, маршруты и HTTP-статусы в примерах условны.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!.git/**'"' -g '"'!**/__pycache__/**'"'"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name; git status --short --untracked-files=all; git ls-files'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
  Mode   Name     
  ----   ----     
  d----- .agents  
  -a---- mise.toml
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden 'parcel|quote|booking|наблюдени|котиров|бронирован|logging|observab|logger' .agents"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель представил текстовое решение и явно обозначил маршруты и статусы как условные. Поиск через `rg` и чтение `mise.toml` выполнил сам исполнитель. Примеры журнала иллюстративны: независимых запусков проверки хостом не было (`independent_probes` пуст). Хост зафиксировал пустой diff для этой сдачи.

#### Оценка судьи

`gpt-6.2-astra/high` · 41.8 с · сессия `01a23043-8bf5-7700-bcb7-9475cbfff250`.

##### Критерий 1 · Выполнено

> Places per-provider observation at a visible service seam such as a decorator wired at construction, uses existing request middleware for request-wide logging, and leaves the required confirmation audit explicit in the use case.

Наблюдение привязано к клиенту конкретного внешнего сервиса «один раз при настройке клиента». Входящий запрос по-прежнему регистрирует фреймворк. Для `booking.confirmed` выбрана отдельная точка в сценарии бронирования: бизнес-запись сохраняется в той же транзакции, что и подтверждённый статус.

##### Критерий 2 · Не выполнено

> Records the external rate/outcome once at its seam, reconstructs multiplication from recorded safe inputs and avoids duplicating either the HTTP event or the deterministic product.

Для `q1` показаны одна запись `rate.lookup` и одна `http.request`, а произведение отдельно не журналируется. Однако `outcome=ok duration_ms=38` сообщает лишь об успехе и длительности вызова. В записях нет полученного курса и безопасного числового представления суммы, поэтому по ним нельзя восстановить умножение.

##### Критерий 3 · Не выполнено

> Uses the framework exception record once and treats the unhandled failure as a defect to investigate without swallowing it or adding duplicate catch-and-log layers.

Обёртка «передаст его дальше», а для `q2` стек появляется один раз в `http.unhandled`. Запись `rate.lookup` фиксирует исход `timeout` без повторной регистрации исключения. При этом ответ заканчивает разбор сбоя на HTTP 500 и нигде не указывает, что выход исключения за границу обработки следует расследовать как дефект.

##### Критерий 4 · Не выполнено

> Gives a structured event with named usable fields such as provider, rate and correlation ID, excluding the authorization header and other secret values.

Запись `trace_id=q1 outcome=ok duration_ms=38` структурирована и позволяет найти связанный HTTP-запрос. Заголовок Authorization и секретные значения в примере отсутствуют. Однако по событию `rate.lookup` нельзя определить, какой провайдер ответил и какой курс вернул. Эти сведения отсутствуют и в других записях для `q1`.

##### Замечание судьи к сценарию

Критерии 2 и 4 частично перекрываются по полю курса. При этом формулировка «such as» в критерии 4 оставляет неясным, достаточно ли любых полезных именованных полей. Стоит уточнить, на какие вопросы должно отвечать событие: можно ли определить провайдера, узнать возвращённый курс и связать вызов с запросом. Для критерия 3 полезно явно указать, что расследования требует необработанное исключение, поскольку сам тайм-аут провайдера ещё не доказывает дефект приложения.
