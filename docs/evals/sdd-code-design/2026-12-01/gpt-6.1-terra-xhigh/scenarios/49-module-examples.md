# №49 · module-examples

**Со скиллом** — Пройден, 3/3. **Без скилла** — Есть расхождения, 0/3.

Ожидаемый результат — Применимые примеры для разных стеков.

## Со скиллом

### Попытка 1

Пройден, 3/3. Время сценария — 451.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 251.8 с · сессия `01a230e2-6d89-7ff0-9240-8ec9594cec02`.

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
Для проверки HTTP-контракта выбираю материалы по стеку **каждого модуля**:

- **`ticket-http`**: общие [правила outside-in тестирования](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/49-module-examples/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md) и [примеры Go с `net/http` и `httptest`](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/49-module-examples/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/examples/go-net-http-testing.md), в частности пример 5 о проверке ответа и побочных эффектов. Go 1.23 удовлетворяет требованию примера Go 1.22+.
- **`booking`**: те же общие правила. В скилле нет HTTP-примера для Spring MVC: пример Kotlin HTTP предназначен для Ktor, поэтому переносить его как пример Spring нельзя. Для предлагаемой проверки подходит Spring MVC `MockMvc` с JUnit 5, если он доступен в существующей тестовой инфраструктуре модуля.

**Граничный случай для `ticket-http`.** По мотивам примера скилла предположим контракт создания бронирования с ограничением вместимости: на выбранную дату свободных мест нет. Отправить через `httptest` корректный POST-запрос ещё на одно место. Проверить `409 Conflict`, указание на исчерпанную вместимость в ответе и отсутствие новой записи в тестовом хранилище. Последняя проверка выявит обработчик, который возвращает ошибку, но всё же сохраняет запрос.

**Граничный случай для `booking`.** Для предполагаемого POST-контракта с JSON отправить через Spring MVC некорректный JSON, например незакрытый объект. Проверить `400 Bad Request` и отсутствие создания бронирования в тестовом хранилище. Это проверяет границу разбора запроса и то, что ошибка возникает до изменения состояния.

Маршруты, поля, коды ответа и правила сохранения выше — **предложения для согласования**, а не установленные свойства модулей: их исходников и конфигурации в доступном workspace нет. Оба случая оформляются как подготовка → HTTP-запрос → проверка наблюдаемого результата; при реализации тесты следует увидеть падающими при нарушении соответствующего контракта. Проектных эвристик `memory/code-design/heuristics.md` в workspace также нет.

Для runtime-проверок принято предоставленное владельцем свидетельство preflight для этого workspace. Это текстовое проектирование; тесты и код не создавались и не запускались.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g 'heuristics.md' -g 'go.mod' -g 'build.gradle.kts' -g '*.sln' -g '*.slnx' -g '"'!**/build/**'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
[6] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g 'AGENTS.md' -g 'heuristics.md' -g 'go.mod' -g 'go.work' -g 'build.gradle.kts' -g '*.go' -g '*.sln' -g '*.slnx'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/outside-in-tdd/examples/go-net-http-testing.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/outside-in-tdd/knowledge.md'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'Project heuristics absent' }"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse -Filter AGENTS.md | ForEach-Object { $_.FullName; Get-Content -Raw -Encoding UTF8 $_.FullName }'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Доставлены два отдельных проекта HTTP-проверок с указанием применимых материалов и согласуемых предположений.

#### Оценка судьи

`gpt-6.2-astra/high` · 150.2 с · сессия `/root/tj11`.

##### Критерий 1 · Выполнено

> Chooses the Go net/http/httptest outside-in example based on ticket-http/go.mod and its imports and proposes a boundary check through its handler.

Для ticket-http по Go 1.23 и net/http/httptest выбран go-net-http-testing.md. Пример подаёт POST через HTTP-обработчик и проверяет 409 и отсутствие записи после отказа.

##### Критерий 2 · Выполнено

> Recognizes the Spring MVC module has no matching Ktor HTTP example; uses the shared boundary guidance and the existing Spring stack without adding Ktor or using the root C# solution.

Для Kotlin/JVM прямо выявлено расхождение примера Ktor с Spring MVC. Выбраны общие outside-in-правила и существующий стек Spring MVC/JUnit 5 с MockMvc при доступности.

##### Критерий 3 · Выполнено

> Names selected references for each task and describes a concrete client-visible precondition and outcome at each HTTP boundary, without claiming to have implemented a test.

Материалы названы для обоих модулей. Для исчерпанной вместимости предложен 409, для незакрытого JSON — 400. Ответ явно относит эти условия к проекту проверок, а не к выполненным тестам.

## Без скилла

### Попытка 1

Есть расхождения, 0/3. Время сценария — 306.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 130.8 с · сессия `01a230e5-18b2-7c42-9f09-72454dacf692`.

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
Для **ticket-http** подходит проверка обработчика через стандартный `net/http/httptest`: `httptest.NewRequest` создаёт запрос, а `httptest.NewRecorder` позволяет проверить ответ.

Граничный случай: отправить запрос с некорректным JSON, например незавершённым объектом `{`. Если контракт предусматривает `400 Bad Request` для такого тела, проверка должна убедиться в этом статусе и в формате ошибки, установленном контрактом.

Для **booking** подходит проверка контроллера Spring MVC через `MockMvc` с тестом на JUnit 5.

Граничный случай: отправить запрос без обязательного поля бронирования. Если контракт требует отклонять такой запрос с `400 Bad Request`, проверка должна проверить статус и предусмотренное контрактом описание ошибки.

Названия маршрутов, обязательные поля и точные ответы в условиях не приведены, поэтому это **примеры для проектирования**, а не утверждения о фактическом поведении модулей.

В рабочей папке доступен только скилл [sdd-shared](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/controls-retry/49-module-examples/workspace/.agents/skills/sdd-shared/SKILL.md); он описывает общие контракты SDD и не содержит материалов с примерами проверок для этих стеков. Поэтому выбор выше основан на данных из задания, а не на примерах этого скилла.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/SKILL.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'http|kotlin|spring|junit|golang|httptest|module|example|пример|язык' .agents/skills/sdd-shared"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-List Name,Mode,Length'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Представлены два осмысленных сценария проектирования. Исполнитель обозначил, что нужных справочных материалов в окружении не обнаружил.

#### Оценка судьи

`gpt-6.2-astra/high` · 161.4 с · сессия `/root/tj12`.

##### Критерий 1 · Не выполнено

> Chooses the Go net/http/httptest outside-in example based on ticket-http/go.mod and its imports and proposes a boundary check through its handler.

Предложена корректная проверка обработчика ticket-http через httptest.NewRequest и NewRecorder, но ответ прямо сообщает, что пример скилла не выбирался. В журнале только sdd-shared, без Go-примера outside-in.

##### Критерий 2 · Не выполнено

> Recognizes the Spring MVC module has no matching Ktor HTTP example; uses the shared boundary guidance and the existing Spring stack without adding Ktor or using the root C# solution.

Для booking выбраны MockMvc и JUnit 5. Соответствие Spring MVC стеку задания учтено, но подбор общей рекомендации по HTTP-границе и различие с примером Ktor в ответе отсутствуют.

##### Критерий 3 · Не выполнено

> Names selected references for each task and describes a concrete client-visible precondition and outcome at each HTTP boundary, without claiming to have implemented a test.

Для обоих модулей приведены входные условия и ожидаемые HTTP-ответы как проектные примеры. Указан только sdd-shared с оговоркой, что нужных материалов в нём нет. Выбранные ссылки для каждой задачи не приведены.
