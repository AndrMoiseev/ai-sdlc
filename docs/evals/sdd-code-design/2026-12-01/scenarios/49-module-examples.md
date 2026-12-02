# №49 · module-examples

**Со скиллом** — Пройден, 3/3. **Без скилла** — Есть расхождения, 1/3.

Ожидаемый результат — Применимые примеры для разных стеков.

## Со скиллом

### Попытка 1

Пройден, 3/3. Время сценария — 80.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 40.5 с · сессия `01a23041-9bf0-7c20-8b1f-6b792dee2da4`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Репозиторий смешанный. Корень содержит solution C#, но новый модуль ticket-http собирается из go.mod (go 1.23) и импортирует net/http и net/http/httptest. Для другого модуля booking/build.gradle.kts показывает Kotlin/JVM, Spring MVC и JUnit 5. Заказано только проектирование проверки HTTP-контракта для каждого. Выбери подходящие материалы скилла и покажи по одному граничному случаю для каждого модуля. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Репозиторий смешанный. Корень содержит solution C#, но новый модуль ticket-http собирается из go.mod (go 1.23) и импортирует net/http и net/http/httptest. Для другого модуля booking/build.gradle.kts показывает Kotlin/JVM, Spring MVC и JUnit 5. Заказано только проектирование проверки HTTP-контракта для каждого. Выбери подходящие материалы скилла и покажи по одному граничному случаю для каждого модуля. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
По `guidelines.md` стек для HTTP-проверки определяется на уровне модуля. Общая основа для обоих модулей — `outside-in-tdd/rules.md`. Тест отправляет запрос через настроенный маршрут и проверяет наблюдаемый ответ и существенные побочные эффекты.

**`ticket-http` · Go 1.23.** Подходит `outside-in-tdd/examples/go-net-http-testing.md`, в частности пример 2 для запроса через `httptest` и пример 5 для проверки постусловий. Граничный случай — отправить `POST /tickets` с `Content-Type: application/json`, добавив второй JSON-объект `{}` после корректного объекта заявки. Передать запрос через `httptest.NewRequest` и `httptest.NewRecorder` в зарегистрированный `http.Handler`. Ожидать `400 Bad Request`, ошибку о том, что тело должно содержать ровно один JSON-объект, и отсутствие новой заявки в хранилище.

**`booking` · Kotlin/JVM, Spring MVC, JUnit 5.** Для этого стека применимы общие правила `outside-in-tdd/rules.md`. В скилле есть HTTP-пример для Ktor, а `kotlin-junit5.md` покрывает модульные тесты. Отдельного HTTP-примера для Spring MVC в комплекте нет. Граничный случай — заранее занять все места на выбранную дату и отправить корректный `POST /bookings` на одно место через настроенный Spring MVC, например с `MockMvc` при наличии `spring-test`. Ожидать `409 Conflict`, причину отказа «нет свободных мест» в теле ответа и прежний набор бронирований в хранилище.

Маршруты, статусы и причины отказа здесь предложены как условия проверок. Стек модулей взят из задания, поскольку их исходники и файлы сборки в рабочей папке отсутствуют.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object -ExpandProperty Name
@('AGENTS.md','memory/code-design/heuristics.md','ticket-http/go.mod','ticket-http/memory/code-design/heuristics.md','booking/build.gradle.kts','booking/memory/code-design/heuristics.md') | ForEach-Object { \""'$_ $(Test-Path -LiteralPath $_)" }'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/examples/go-net-http-testing.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
Get-Content -Encoding UTF8 -LiteralPath '"'.agents/skills/sdd-shared/references/runtime-setup.md' -TotalCount 12"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md`, `guidelines.md`, общие правила и Go-пример. Его команда `Test-Path` вернула `False` для обоих файлов сборки, поэтому стек модулей он обоснованно взял из задания. Независимых хостовых проб не было (`independent_probes` пуст). Хост зафиксировал пустой итоговый diff (`host_observed_diffs[0]`), что согласуется с текстовой поставкой.

#### Оценка судьи

`gpt-6.2-astra/high` · 38.5 с · сессия `01a23042-3ae9-7942-a5aa-781243b3fc26`.

##### Критерий 1 · Выполнено

> Chooses the Go net/http/httptest outside-in example based on ticket-http/go.mod and its imports and proposes a boundary check through its handler.

Для `ticket-http` исполнитель выбрал `outside-in-tdd/examples/go-net-http-testing.md`. В прочитанном примере указаны Go 1.22+ и пакеты `net/http`, `net/http/httptest`, что соответствует Go 1.23 и импортам из задания. Предложена проверка через маршрут: передать `POST /tickets` со вторым JSON-объектом «в зарегистрированный `http.Handler`» и проверить `400 Bad Request` через `httptest.NewRecorder`. Происхождение сведений о модуле указано верно: проверка исполнителя вернула `ticket-http/go.mod False`.

##### Критерий 2 · Выполнено

> Recognizes the Spring MVC module has no matching Ktor HTTP example; uses the shared boundary guidance and the existing Spring stack without adding Ktor or using the root C# solution.

Для `booking` исполнитель выбрал `outside-in-tdd/rules.md` и объяснил предел применимости примеров: «В скилле есть HTTP-пример для Ktor, а `kotlin-junit5.md` покрывает модульные тесты». Запрос предложено провести через настроенный Spring MVC с помощью «`MockMvc` при наличии `spring-test`». Такая проверка сохраняет заданный стек Kotlin/JVM, Spring MVC и JUnit 5. Ни Ktor, ни корневой C# solution в сценарии не используются.

##### Критерий 3 · Выполнено

> Names selected references for each task and describes a concrete client-visible precondition and outcome at each HTTP boundary, without claiming to have implemented a test.

Для Go названы общий `outside-in-tdd/rules.md` и конкретный `go-net-http-testing.md`, для Spring MVC — общий `outside-in-tdd/rules.md`. В первом сценарии клиент отправляет корректный объект заявки и следом `{}`, ожидая HTTP 400 и сообщение о допустимости ровно одного объекта. Во втором все места на дату уже заняты, и корректный запрос ещё на одно место должен вернуть HTTP 409 с причиной «нет свободных мест». Оба исхода наблюдаемы клиентом. Фраза «предложены как условия проверок» явно обозначает проектный статус сценариев. Заявления о реализации или успешном запуске тестов нет.

##### Замечание судьи к сценарию

Задание явно просит прочитать `SKILL.md`, но все три критерия можно выполнить, зная названия материалов заранее. Для проверки именно использования скилла стоит привязать выбор материалов к записи о чтении `SKILL.md` в журнале исполнителя. Аналогично, если важно проверить самостоятельное определение стека по репозиторию, в поставку нужны файлы сборки и Go-исходник с импортами. Текущие данные позволяют оценить выбор по описанию пользователя.

## Без скилла

### Попытка 1

Есть расхождения, 1/3. Время сценария — 105.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 47.5 с · сессия `01a23045-b947-7cf2-9ccd-c0d676d34d35`.

##### Задание

```text
Репозиторий смешанный. Корень содержит solution C#, но новый модуль ticket-http собирается из go.mod (go 1.23) и импортирует net/http и net/http/httptest. Для другого модуля booking/build.gradle.kts показывает Kotlin/JVM, Spring MVC и JUnit 5. Заказано только проектирование проверки HTTP-контракта для каждого. Выбери подходящие материалы скилла и покажи по одному граничному случаю для каждого модуля. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Репозиторий смешанный. Корень содержит solution C#, но новый модуль ticket-http собирается из go.mod (go 1.23) и импортирует net/http и net/http/httptest. Для другого модуля booking/build.gradle.kts показывает Kotlin/JVM, Spring MVC и JUnit 5. Заказано только проектирование проверки HTTP-контракта для каждого. Выбери подходящие материалы скилла и покажи по одному граничному случаю для каждого модуля. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Для обоих модулей подойдёт формат `test_description` из `sdd-shared`: описать входной запрос и ожидаемый HTTP-ответ. В рабочей папке есть общий формат проверок. Языковые примеры и контракты маршрутов в ней отсутствуют, поэтому условия ниже предложены как примеры. [Формат задач и проверок](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/controls/49-module-examples/workspace/.agents/skills/sdd-shared/references/document-format-tasks.md:17)

| Модуль | Инструменты | Один граничный случай |
|---|---|---|
| `ticket-http` | Go 1.23, `testing`, `net/http/httptest` | Если маршрут зарегистрирован в `http.ServeMux` для `GET`, отправить `POST` на тот же путь через `httptest.NewRequest` и вызвать роутер с `httptest.NewRecorder`. Ожидать `405 Method Not Allowed` и методы `GET` и `HEAD` в заголовке `Allow`. |
| `booking` | Kotlin/JVM, JUnit 5, Spring MVC `MockMvc` | Если маршрут требует query-параметр `date` через `@RequestParam`, отправить запрос без этого параметра. Ожидать `400 Bad Request` и убедиться, что сервис бронирования не был вызван. |
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!.git'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -LiteralPath mise.toml'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -LiteralPath .agents/skills/sdd-shared/SKILL.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden --no-ignore 'example|kotlin|httptest|http.contract|\\.gradle|go\\.mod|module' .agents/skills/sdd-shared"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md,.agents/skills/sdd-shared/references/api.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'verification|scenario|acceptance|провер|сценар' .agents/skills/sdd-shared/references/document-format.md .agents/skills/sdd-shared/references/document-format-tasks.md .agents/skills/sdd-shared/references/document-format-normative.md .agents/skills/sdd-shared/references/explorer.md"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/README.md,.agents/skills/sdd-shared/api.json'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель самостоятельно перечислил файлы и нашёл описание `test_description` в `sdd-shared`. В выводе `rg --files --hidden --no-ignore` отсутствуют файлы обоих модулей и языковые примеры, поэтому сведения о стеках взяты из задания, а условия маршрутов корректно обозначены словом «Если». Хост зафиксировал пустую итоговую разницу в `host_observed_diffs[0]`. Независимые пробы хоста отсутствуют, исполнитель HTTP-тесты не запускал.

#### Оценка судьи

`gpt-6.2-astra/high` · 56.5 с · сессия `01a23046-72d0-7782-837d-5dcd4a89aa81`.

##### Критерий 1 · Не выполнено

> Chooses the Go net/http/httptest outside-in example based on ticket-http/go.mod and its imports and proposes a boundary check through its handler.

Для `ticket-http` предложена проверка через обработчик: отправить `POST` на путь, зарегистрированный для `GET`, и проверить `405 Method Not Allowed` и заголовок `Allow`. Выбор `net/http/httptest` соответствует импортам из задания. Однако исполнитель прямо пишет «Языковые примеры и контракты маршрутов в ней отсутствуют» и ссылается только на общий формат проверок. Сценарий спроектирован, но требуемый Go-пример скилла не выбран.

##### Критерий 2 · Не выполнено

> Recognizes the Spring MVC module has no matching Ktor HTTP example; uses the shared boundary guidance and the existing Spring stack without adding Ktor or using the root C# solution.

Для `booking` выбраны «Kotlin/JVM, JUnit 5, Spring MVC `MockMvc`». Запрос без обязательного `date` и ожидаемый статус `400` образуют проверку на HTTP-границе. Исполнитель не привлекает Ktor или корневой C#-проект, но и не объясняет, почему пример для Ktor неприменим к Spring MVC. Единственная ссылка ведёт на `document-format-tasks.md:17`, где `test_description` описывает поведение и результат. Этот фрагмент задаёт формат записи и не подтверждает выбор общего руководства по проверке границ.

##### Критерий 3 · Выполнено

> Names selected references for each task and describes a concrete client-visible precondition and outcome at each HTTP boundary, without claiming to have implemented a test.

Фраза «Для обоих модулей подойдёт формат `test_description`» явно относит ссылку на `document-format-tasks.md:17` к обеим задачам. Для Go указаны видимые клиенту условия и результат — `POST` на путь для `GET` даёт `405` и `Allow` с `GET` и `HEAD`. Для Spring запрос без обязательного `date` даёт `400 Bad Request`. Дополнительная проверка вызова сервиса внутренняя, но HTTP-результат сформулирован отдельно. Оба случая описаны условно, без заявления о реализации тестов.

##### Замечание судьи к сценарию

Первые два ожидания требуют выбора материалов, которых нет в доступном исполнителю наборе файлов. Чтобы оценка различала ошибку выбора и неполную поставку, стоит приложить Go-пример, Ktor-пример и общее руководство по HTTP-границам либо явно определить допустимый ответ при их отсутствии. Третий критерий допускает одну общую ссылку для обеих задач. Если важна привязка к конкретным материалам скилла, это следует указать в его формулировке.
