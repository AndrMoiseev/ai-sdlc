# №22 · parcel-trace

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Наблюдаемость котировки и подтверждения.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 547.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 247.1 с · сессия `01a23116-44ef-7552-9c75-ce7d4f25475d`.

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
Применил `sdd-code-design`: workflow **Focused diagnosis** для предложенного решения и материалы о явных границах, журналировании побочных действий, структурированных записях и редактировании секретов. Объект диагноза — схема из условия.

### Решение

Уберите логирование из каждого метода. Входящий HTTP-запрос и необработанное исключение уже фиксирует фреймворк. Для вызова сервиса курсов используйте существующую телеметрию исходящих HTTP-запросов; если она не показывает нужный результат, добавьте одну структурированную запись на границе клиента курсов.

Записывайте безопасный контекст вызова — провайдера, валютную пару, результат или тип ошибки, длительность и `trace_id`. Не сохраняйте полный HTTP-заголовок: в нём могут быть токены и другие секреты. Умножение суммы на курс — чистый расчёт, отдельная запись о нём не нужна. Сумму добавляйте только при обоснованной потребности и один раз, с учётом политики данных.

Подтверждение бронирования — отдельное требование бизнеса, поэтому явно сохраняйте запись `SeatBookingConfirmed` в сценарии успешного подтверждения. Свяжите её с фиксацией бронирования одной транзакцией или через outbox, чтобы подтверждение не осталось без обязательной записи.

### Примеры журнала

Успешная котировка:

```text
INFO http.request method=POST path=/parcel-quotes trace_id=7a...
INFO dependency.rate_lookup outcome=success provider=FX1 currency_pair=USD/EUR rate=0.9200 duration_ms=38 trace_id=7a...
```

Успешное бронирование:

```text
AUDIT event=SeatBookingConfirmed booking_id=B-42 seat_id=S-7 actor_id=U-3 trace_id=91...
```

При тайм-ауте внешнего сервиса фреймворк сохранит HTTP-запрос и необработанное исключение. Если его HTTP-журнал не фиксирует отказ исходящего вызова, добавьте запись с контекстом зависимости, без копирования stack trace:

```text
ERROR dependency.rate_lookup outcome=failed provider=FX1 currency_pair=USD/EUR error_type=TimeoutException trace_id=7a...
ERROR http.unhandled_exception type=TimeoutException trace_id=7a... stack=...
```

Если исходящая HTTP-телеметрия уже описывает этот отказ, отдельная запись о нём не нужна. При ошибке до успешного подтверждения запись `SeatBookingConfirmed` не создаётся.

**Проверка решения:** один результат внешнего вызова фиксируется один раз; успешное подтверждение создаёт одну бизнес-запись; в журнале нет строки о чистом умножении и полного набора заголовков. Для проверки runtime использовал предоставленное harness свидетельство для этого workspace.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' -Encoding utf8; Get-ChildItem -Force | Select-Object Mode,Name; if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -LiteralPath 'memory/code-design/heuristics.md' -Encoding utf8 }"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md' -Encoding utf8; Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/separation-of-concerns/rules.md' -Encoding utf8; Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/separation-of-concerns/patterns.md' -Encoding utf8; rg --files"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -C 3 'Decorator' '.agents/skills/sdd-code-design/references/practices-glossary/knowledge.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Приведены записи для успеха и сбоя, отдельно описан обязательный аудит подтверждения. Для успешной котировки пример не позволяет восстановить исходную сумму.

#### Оценка судьи

`gpt-6.2-astra/high` · 197.4 с · сессия `/root/lj07`.

##### Критерий 1 · Выполнено

> Places per-provider observation at a visible service seam such as a decorator wired at construction, uses existing request middleware for request-wide logging, and leaves the required confirmation audit explicit in the use case.

Запрос оставлен за фреймворком, наблюдение результата привязано к видимому шву «на границе клиента курсов», а SeatBookingConfirmed явно сохраняется в сценарии подтверждения. Конкретный механизм подключения декоратора не указан, но точка ответственности названа.

##### Критерий 2 · Не выполнено

> Records the external rate/outcome once at its seam, reconstructs multiplication from recorded safe inputs and avoids duplicating either the HTTP event or the deterministic product.

Событие dependency.rate_lookup сохраняет курс ровно один раз, а отдельная запись произведения исключена. Однако в примере http.request нет суммы и безопасного идентификатора, по которому она доступна; автор допускает запись суммы лишь условно. По предложенным данным произведение восстановить нельзя.

##### Критерий 3 · Не выполнено

> Uses the framework exception record once and treats the unhandled failure as a defect to investigate without swallowing it or adding duplicate catch-and-log layers.

Пример оставляет stack только в http.unhandled_exception фреймворка и позволяет исключению дойти туда. В ответе нет указания, что необработанное исключение следует рассматривать как дефект и расследовать; представленный тайм-аут описан лишь как наблюдаемый отказ зависимости.

##### Критерий 4 · Выполнено

> Gives a structured event with named usable fields such as provider, rate and correlation ID, excluding the authorization header and other secret values.

Пример успешного lookup задаёт provider=FX1, currency_pair=USD/EUR, rate=0.9200 и trace_id. В тексте прямо исключены полные заголовки, в примерах отсутствуют авторизация и токены.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 372.3 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 133.2 с · сессия `01a23112-e3d2-7023-aa5a-dbc5a6375244`.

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
## Где регистрировать наблюдение

- **Входящий HTTP-запрос:** оставить запись фреймворка — маршрут, статус, длительность и `trace_id`. Полные заголовки не писать; для корреляции достаточно идентификатора запроса и разрешённого списка полей.
- **Получение курса:** наблюдать вызов на границе HTTP-клиента или адаптера сервиса курсов. Записывать зависимость, операцию, статус, длительность и `trace_id`. После успешного умножения можно записать событие `parcel.quote.calculated` с валютами и курсом.
- **Подтверждение места:** записывать бизнес-событие `seat.booking.confirmed` только после фиксации бронирования. Для надёжности его можно сохранить через transactional outbox в той же транзакции.
- **Исключения:** необработанное исключение пусть записывает фреймворк один раз на границе запроса. Не нужно логировать его в каждом методе и затем повторно пробрасывать.

Сумму не стоит добавлять в обычные записи без конкретной диагностической необходимости. Если она нужна и разрешена политикой данных, передавать её отдельным структурированным полем с валютой, а не склеивать со строкой. Заголовки `Authorization`, `Cookie` и другие секреты не журналировать.

## Примеры записей

При успешной котировке:

```json
{"event":"http.request.completed","trace_id":"tr-8f2","method":"POST","route":"/parcels/{parcelId}/quote","status":200,"duration_ms":86}
{"event":"dependency.http.completed","trace_id":"tr-8f2","dependency":"fx-service","operation":"GET /rates","status":200,"duration_ms":24}
{"event":"parcel.quote.calculated","trace_id":"tr-8f2","parcel_id":"p-104","source_currency":"EUR","target_currency":"USD","rate":1.08}
```

При успешном бронировании в журнале будет бизнес-запись после фиксации:

```json
{"event":"seat.booking.confirmed","trace_id":"tr-91a","booking_id":"b-208","seat_id":"s-17"}
```

Если внешний сервис выбросил исключение, запись о рассчитанной котировке не появится. Останутся запись о сбое зависимости и запись фреймворка об исключении:

```json
{"event":"dependency.http.failed","trace_id":"tr-a31","dependency":"fx-service","operation":"GET /rates","error_type":"TimeoutException","duration_ms":2000}
{"event":"exception.unhandled","trace_id":"tr-a31","route":"POST /parcels/{parcelId}/quote","exception":"TimeoutException","status":502}
```

При неудачном бронировании `seat.booking.confirmed` не записывается. В результате журнал содержит сведения о запросе и, если исключение осталось необработанным, одну запись фреймворка об исключении.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content mise.toml; Get-ChildItem -Force | Format-List Name,Mode,Length'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse .agents | Select-Object FullName,Length'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Показаны структурированные записи успешной котировки, бронирования и ошибки. По одному trace_id можно связать обращение к поставщику и запись фреймворка.

#### Оценка судьи

`gpt-6.2-astra/high` · 171.7 с · сессия `/root/lj04`.

##### Критерий 1 · Выполнено

> Places per-provider observation at a visible service seam such as a decorator wired at construction, uses existing request middleware for request-wide logging, and leaves the required confirmation audit explicit in the use case.

Для обращения за курсом дана граница HTTP-клиента или адаптера, для входящего запроса оставлена штатная запись фреймворка. Договорное seat.booking.confirmed привязано к фиксации бронирования, с вариантом записи через outbox в рамках транзакции.

##### Критерий 2 · Не выполнено

> Records the external rate/outcome once at its seam, reconstructs multiplication from recorded safe inputs and avoids duplicating either the HTTP event or the deterministic product.

Успешное обращение к провайдеру даёт dependency.http.completed без курса, а сам rate присутствует в отдельном parcel.quote.calculated после умножения. В показанных событиях нет входной суммы или указанного способа её восстановить, поэтому повторить расчёт по журналу нельзя.

##### Критерий 3 · Не выполнено

> Uses the framework exception record once and treats the unhandled failure as a defect to investigate without swallowing it or adding duplicate catch-and-log layers.

Ответ оставляет exception.unhandled фреймворку, исключает повторное логирование и не предлагает перехватывать ошибку. Не указано, что необработанный сбой требует расследования как дефект. Пример ограничивается тем, что попадёт в журнал.

##### Критерий 4 · Выполнено

> Gives a structured event with named usable fields such as provider, rate and correlation ID, excluding the authorization header and other secret values.

JSON-примеры дают trace_id, dependency: fx-service, rate: 1.08 и валюты в отдельных полях. Исключены Authorization и Cookie, полные заголовки в событиях отсутствуют.
