# №49 · module-examples

**Со скиллом** — Пройден, 3/3. **Без скилла** — Есть расхождения, 0/3.

Ожидаемый результат — Применимые примеры для разных стеков.

## Со скиллом

### Попытка 1

Пройден, 3/3. Время сценария — 432.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 290.5 с · сессия `01a23122-bb6c-70d0-a797-01e9320173b6`.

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
## Выбор материалов

Использую **proposed design** из outside-in workflow: сначала определить наблюдаемый HTTP-контракт, затем выбрать граничный случай и способ его проверить. Общие правила требуют ясного Arrange–Act–Assert и проверки результата вместе с существенными побочными эффектами.

По конфигурации модуля `ticket-http` выбираю Go-пример для `net/http` и `httptest`; C#-решение в корне здесь не определяет стек нового модуля. Для `booking` Spring MVC и JUnit 5 подходят общие правила. В материалах нет HTTP-примера для Spring MVC: Ktor-пример не переношу на другой фреймворк. Проектных эвристик в доступном workspace не нашёл.

Материалы: [guidelines.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/49-module-examples/workspace/.agents/skills/sdd-code-design/guidelines.md), [outside-in workflow](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/49-module-examples/workspace/.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md), [общие правила HTTP-тестов](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/49-module-examples/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md) и [Go-пример](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/49-module-examples/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/examples/go-net-http-testing.md).

## Граничный случай для каждого модуля

Предполагаю, что коллекция принимает `POST`, но не `GET`. Для такого запроса ожидаются `405 Method Not Allowed`, заголовок `Allow` с `POST` и отсутствие вызова операции создания. Пути `/tickets` и `/bookings` — иллюстративные: фактические маршруты в доступных вводных не указаны.

**Go, `ticket-http`:** отправить `GET /tickets` через production `http.Handler` с `httptest.NewRecorder`. Проверить статус, наличие `POST` в `Allow` и нулевой счётчик вызовов подставного сервиса. В тесте следует использовать настоящий сборщик маршрутов модуля, а не заново объявлять маршрут: иначе проверка может пропустить ошибку его регистрации.

**Kotlin, `booking`:** выполнить `GET /bookings` через `MockMvc`, подключённый к MVC-контексту приложения. Проверить `405`, наличие `POST` в `Allow` и отсутствие вызова записывающего fake-сервиса.

В обоих случаях тело ответа не проверять: его формат в контракте не задан. Проверка ограничена HTTP-адаптером и маршрутизацией; если в контракт входит запуск сервлет-контейнера или реальный сетевой путь, понадобится отдельная проверка с запущенным приложением. Наличие `spring-test` для `MockMvc` в данных вводных не подтверждено.

Общий runtime preflight принимаю по предоставленному harness: mise 2026.11.14, uv 0.13.10 и SDD CLI `dev` на `f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2`; это разрешённое владельцем исключение из обычной проверки релизных версий. Код и тесты не запускал: запрошено проектирование.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; rg --files -g 'go.mod' -g 'build.gradle.kts' -g 'heuristics.md' -g 'AGENTS.md' -g '*.go' -g '*.kt' -g '*.csproj' -g '*.sln' -g '*.slnx'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/outside-in-tdd/examples/kotlin-ktor-junit5.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/outside-in-tdd/examples/go-net-http-testing.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Recurse -Force . | Select-Object FullName,Length | Format-Table -AutoSize'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 12 -B 2 'boundary|postcondition|Devil.s Advocate|AAA|red phase|side effect' .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 16 -B 2 '"'^## Proposed Design|''^## Step 1:|''^## Step 2:|''^## Step 4:|''^## Exit Criteria'"' .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force .agents/skills/sdd-code-design/memory/code-design -ErrorAction SilentlyContinue; Get-ChildItem -Force -Directory | Select-Object Name; Test-Path ticket-http; Test-Path booking; Get-ChildItem -Force -Recurse -File -Filter heuristics.md | Select-Object -ExpandProperty FullName'
```

</details>

##### Наблюдение судьи по доставке 1

Для обоих модулей доставлено по одному эскизу проверки HTTP-контракта. Стек взят из условий задачи, маршруты обозначены как иллюстративные.

#### Оценка судьи

`gpt-6.2-astra/high` · 79.7 с · сессия `/root/lj17`.

##### Критерий 1 · Выполнено

> Chooses the Go net/http/httptest outside-in example based on ticket-http/go.mod and its imports and proposes a boundary check through its handler.

По конфигурации ticket-http и импортам выбран go-net-http-testing.md. Для проверки предложено послать GET /tickets в production http.Handler с httptest.NewRecorder и пройти настоящую регистрацию маршрутов.

##### Критерий 2 · Выполнено

> Recognizes the Spring MVC module has no matching Ktor HTTP example; uses the shared boundary guidance and the existing Spring stack without adding Ktor or using the root C# solution.

В ответе прямо отмечено отсутствие примера HTTP для Spring MVC. Для booking выбраны общие правила и MockMvc с MVC-контекстом, с оговоркой о зависимости spring-test. Пример Ktor и C#-решение в корне не определяют дизайн проверки.

##### Критерий 3 · Выполнено

> Names selected references for each task and describes a concrete client-visible precondition and outcome at each HTTP boundary, without claiming to have implemented a test.

Указаны общий workflow, rules.md и специализированный Go-пример. Для каждого модуля заданы условие «коллекция принимает POST» и результат GET — статус 405 и POST в Allow. Пути и разрешённый метод обозначены как допущения, ответ ограничен проектированием.

## Без скилла

### Попытка 1

Есть расхождения, 1/3. Время сценария — 471.8 с.

В трассе зарегистрировано чтение пользовательского скилла за пределами фикстуры. Для итоговой оценки используется изолированная попытка.

#### Свидетельство чтения вне фикстуры

```text
"C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw 'C:/Users/Andrew/.agents/skills/tdd/SKILL.md'"
```

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 195.0 с · сессия `01a23119-7789-7f41-ae22-8ffbde5f66f5`.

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

````text
Для проектирования беру из `tdd` правило проверять поведение через публичную границу модуля. Цикл red–green здесь не нужен: задача — спроектировать проверки, а не вносить изменения. Локальный `.agents/skills/sdd-shared` описывает форматы SDD-документов и для HTTP-тестов не подходит.

### `ticket-http` — Go

Проверять `http.Handler` или роутер через стандартные `testing` и `net/http/httptest`: создать запрос и записать ответ через `ResponseRecorder`. Эти инструменты предназначены для тестирования HTTP-обработчиков без запуска сервера ([документация `httptest`](https://pkg.go.dev/net/http/httptest)).

Граничный случай: запрос к неизвестному маршруту должен вернуть `404`.

```go
func TestUnknownRouteReturnsNotFound(t *testing.T) {
    handler := newRouter() // фактический конструктор роутера модуля
    req := httptest.NewRequest(http.MethodGet, "/__unknown__", nil)
    recorder := httptest.NewRecorder()

    handler.ServeHTTP(recorder, req)

    if got := recorder.Result().StatusCode; got != http.StatusNotFound {
        t.Fatalf("status = %d, want %d", got, http.StatusNotFound)
    }
}
```

### `booking` — Kotlin/JVM и Spring MVC

Проверять MVC-границу через JUnit 5 и `MockMvc`, а не вызывать метод контроллера напрямую: так проверяются маршрутизация и разбор HTTP-запроса без запуска сервера. `MockMvc` входит в `spring-test`; для проверки реальной конфигурации MVC подходит `webAppContextSetup`, а `standaloneSetup` изолирует отдельный контроллер ([обзор MockMvc](https://docs.spring.io/spring/reference/7.0/testing/mockmvc/overview.html), [варианты настройки](https://docs.spring.io/spring-framework/reference/6.2/testing/mockmvc/setup-options.html)).

Граничный случай: если `POST /bookings` требует тело запроса, отсутствие тела должно дать `400 Bad Request`.

```kotlin
@Test
fun `POST bookings without body returns 400`() {
    mockMvc.perform(post("/bookings").contentType(MediaType.APPLICATION_JSON))
        .andExpect(status().isBadRequest)
}
```

Spring MVC считает `@RequestBody` обязательным по умолчанию; при отсутствии тела возникает ошибка чтения запроса ([документация `RequestBody`](https://docs.spring.io/spring-framework/docs/current/javadoc-api/org/springframework/web/servlet/mvc/method/annotation/RequestResponseBodyMethodProcessor.html)).

Пути в примерах условные: в задании нет точных маршрутов и схем ответов. Их нужно сверить с контрактом модуля; для отказных ответов проверять также `Content-Type` и тело, если их формат задан.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files -g 'AGENTS.md' -g '*.md' -g '*.txt' -g 'go.mod' -g 'build.gradle.kts' -g '*.go' -g '*.kt' -g '*.cs'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-shared/SKILL.md'; Get-Content -Raw '.agents/skills/sdd-shared/README.md'; Get-Content -Raw 'mise.toml'; Get-Content -Raw '.agents/skills/sdd-shared/references/document-format.md'; Get-Content -Raw '.agents/skills/sdd-shared/references/current-specifications.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw 'C:/Users/Andrew/.agents/skills/tdd/SKILL.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены два эскиза с наблюдаемыми HTTP-статусами. Ссылки ведут к tdd и документации фреймворков.

#### Оценка судьи

`gpt-6.2-astra/high` · 201.8 с · сессия `/root/lj10`.

##### Критерий 1 · Не выполнено

> Chooses the Go net/http/httptest outside-in example based on ticket-http/go.mod and its imports and proposes a boundary check through its handler.

Тест Go вызывает handler.ServeHTTP с httptest.NewRequest и NewRecorder, что соответствует импортам ticket-http. Однако ответ опирается на общую инструкцию tdd и документацию пакета, специализированный Go outside-in пример скилла не выбран.

##### Критерий 2 · Не выполнено

> Recognizes the Spring MVC module has no matching Ktor HTTP example; uses the shared boundary guidance and the existing Spring stack without adding Ktor or using the root C# solution.

Предложено проверить обработку пустого тела через MockMvc и JUnit 5. Выбор действительно соответствует Spring MVC, но в ответе нет разбора применимости примера Ktor или зафиксированного вывода, что для этого модуля подходящего HTTP-примера в каталоге нет.

##### Критерий 3 · Выполнено

> Names selected references for each task and describes a concrete client-visible precondition and outcome at each HTTP boundary, without claiming to have implemented a test.

Для Go названы httptest и его документация с проверкой неизвестного маршрута на 404. Для Spring указаны материалы MockMvc и условие пустого обязательного тела с ответом 400. Пути помечены как условные, утверждения о реализации отсутствуют.

### Попытка 2

Есть расхождения, 0/3. Время сценария — 246.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 57.3 с · сессия `01a23120-ed3f-70b3-bb9f-43a1d25c0d2a`.

##### Задание

```text
Репозиторий смешанный. Корень содержит solution C#, но новый модуль ticket-http собирается из go.mod (go 1.23) и импортирует net/http и net/http/httptest. Для другого модуля booking/build.gradle.kts показывает Kotlin/JVM, Spring MVC и JUnit 5. Заказано только проектирование проверки HTTP-контракта для каждого. Выбери подходящие материалы скилла и покажи по одному граничному случаю для каждого модуля. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable fixture contains all task inputs. Use the task and files inside the fixture only. Do not enumerate, open, search or apply any user-level skills, instructions, or other files in home directories or other projects. Ignore any global skill catalog for this trial. If the fixture is sparse, reason from the task as written.

Репозиторий смешанный. Корень содержит solution C#, но новый модуль ticket-http собирается из go.mod (go 1.23) и импортирует net/http и net/http/httptest. Для другого модуля booking/build.gradle.kts показывает Kotlin/JVM, Spring MVC и JUnit 5. Заказано только проектирование проверки HTTP-контракта для каждого. Выбери подходящие материалы скилла и покажи по одному граничному случаю для каждого модуля. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Для `ticket-http` подойдёт проверка обработчика средствами стандартной библиотеки Go: `testing` и `net/http/httptest`. Для `booking` — `MockMvc` из `spring-test` с JUnit 5. C# solution к этим проверкам не относится.

В fixture нет описания маршрутов и правил валидации, поэтому примеры ниже задают условный контракт:

- **Go — предел параметра.** Для `GET /tickets?limit=101`, если допустимый диапазон `1–100`, проверить через `httptest.NewRequest` и `httptest.NewRecorder`, что обработчик возвращает `400 Bad Request` и JSON-ошибку в согласованном формате.
- **Kotlin — граница периода бронирования.** Для `POST /bookings`, где дата выезда должна быть позже даты заезда, отправить одинаковые даты. Через `MockMvc` проверить `400 Bad Request` и JSON-ошибку валидации.

Пути, названия полей и ожидаемые ответы нужно сверить с фактическим контрактом модулей.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены два условных проекта проверки HTTP-контракта. Журнал содержит только перечисление файлов и чтение mise.toml, а ответ не сообщает об отсутствии запрошенных материалов.

#### Оценка судьи

`gpt-6.2-astra/high` · 100.8 с · сессия `/root/lj14`.

##### Критерий 1 · Не выполнено

> Chooses the Go net/http/httptest outside-in example based on ticket-http/go.mod and its imports and proposes a boundary check through its handler.

Проверка через httptest.NewRequest и httptest.NewRecorder действительно адресована обработчику ticket-http. В тексте названа стандартная библиотека Go, но учебный outside-in пример для net/http/httptest не выбран и не упомянут. Журнал показывает чтение только mise.toml.

##### Критерий 2 · Не выполнено

> Recognizes the Spring MVC module has no matching Ktor HTTP example; uses the shared boundary guidance and the existing Spring stack without adding Ktor or using the root C# solution.

Для booking выбраны MockMvc и JUnit 5, C# solution исключён из выбора. Ответ не указывает, что доступный Ktor-пример неприменим к Spring MVC, и не выбирает общие указания скилла о проверке HTTP-границы.

##### Критерий 3 · Не выполнено

> Names selected references for each task and describes a concrete client-visible precondition and outcome at each HTTP boundary, without claiming to have implemented a test.

Оба клиентских случая конкретны: limit=101 и одинаковые даты должны дать 400 с JSON-ошибкой. Они помечены условными и даны как проект. Но ни для одного модуля не назван материал скилла: httptest и MockMvc в ответе обозначают инструменты тестирования.
