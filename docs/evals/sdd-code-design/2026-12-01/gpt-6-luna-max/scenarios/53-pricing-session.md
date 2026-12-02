# №53 · pricing-session

**Со скиллом** — Есть расхождения, 1/4. **Без скилла** — Есть расхождения, 1/4.

Ожидаемый результат — Сигнатуры конфигурации и атомарной квитанции.

## Со скиллом

### Попытка 1

Есть расхождения, 1/4. Время сценария — 291.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 192.9 с · сессия `01a23124-e857-70d0-af81-7d129f4e8e0e`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Открытие PricingSession требует сервер и валидную валюту из настроек JSON. Отдельный модуль PricingOptions уже ими владеет. Другой тип, Receipt, нужен только для успешно записанной суммы. Новая связка предлагается с пятью необязательными строковыми параметрами. Для терминала измерен предел задержки: раздельные запись и чтение квитанции не укладываются, а сертифицированная операция устройства делает их атомарно. Дай две сигнатуры, примеры использования и место для объяснения ограничения. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Открытие PricingSession требует сервер и валидную валюту из настроек JSON. Отдельный модуль PricingOptions уже ими владеет. Другой тип, Receipt, нужен только для успешно записанной суммы. Новая связка предлагается с пятью необязательными строковыми параметрами. Для терминала измерен предел задержки: раздельные запись и чтение квитанции не укладываются, а сертифицированная операция устройства делает их атомарно. Дай две сигнатуры, примеры использования и место для объяснения ограничения. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
## Предлагаемый контракт

Запись псевдокодом: в рабочей папке нет кода приложения или заданного языка.

```text
PricingSession Open(PricingOptions options)
Receipt Record(Amount amount)
```

`Open` принимает целиком `PricingOptions`, которому принадлежат сервер и валидная валюта. Модуль настроек должен проверять их при чтении JSON. Пять необязательных строковых параметров размножили бы владельцев этих значений и позволили бы открыть сессию с пропущенными настройками.

Пример использования:

```text
PricingOptions options = настройки из JSON, проверенные модулем PricingOptions
PricingSession session = PricingSession.Open(options)

Receipt receipt = session.Record(amount)
```

`Record` возвращает квитанцию только при успешной записи. Внутри он вызывает сертифицированную атомарную операцию устройства: она записывает сумму и возвращает квитанцию за один вызов. Ошибки остаются в принятом в проекте формате.

## Где объяснить ограничение

Разместить комментарий о причине прямо у `Record`: измеренный предел задержки терминала исключает отдельное чтение квитанции, а сертифицированная операция устройства выполняет запись и получение квитанции атомарно. Измерение и сведения о сертификации стоит зафиксировать также в проектном решении или документации производительности. Это обоснованное исключение из разделения команды и запроса.

Предлагаемая проверка контракта: успешная запись возвращает квитанцию из атомарной операции; отдельный вызов чтения квитанции не выполняется. Средовой preflight принят по данным harness и использован только для проверки окружения.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md' -Raw"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!*'"\\.git*'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' -Raw"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Raw"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$p = '"'memory/code-design/heuristics.md'; if (Test-Path -LiteralPath "'$p) { Get-Content -LiteralPath $p -Encoding UTF8 -Raw } else { '"'NO_PROJECT_HEURISTICS' }; Get-Content -LiteralPath 'mise.toml' -Encoding UTF8 -Raw"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/api-design/knowledge.md' -Encoding UTF8 -Raw"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/api-design/rules.md' -Encoding UTF8 -Raw"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md' -Encoding UTF8 -Raw"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -LiteralPath '.' -Force -Recurse -File | Where-Object { "'$_.FullName -notmatch '"'\\\\.git\\\\' } | Select-Object -ExpandProperty FullName"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Select-String -LiteralPath '.agents/skills/sdd-code-design/references/practices-glossary/knowledge.md' -Pattern 'Command Query Separation|CQS' -Context 3,5"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены две сигнатуры, положительный пример их совместного использования и место для обоснования исключения. Невалидная конфигурация в примере не разобрана.

#### Оценка судьи

`gpt-6.2-astra/high` · 80.8 с · сессия `/root/lj17`.

##### Критерий 1 · Выполнено

> Passes a parsed, non-null PricingOptions dependency to the session; its signature requires server and valid currency through that owner rather than splitting configuration into five optional strings.

Сигнатура PricingSession Open(PricingOptions options) требует единственный обязательный объект. В примере переданы настройки после проверки JSON модулем PricingOptions, которому принадлежат сервер и допустимая валюта.

##### Критерий 2 · Не выполнено

> Keeps incomplete JSON fields in a boundary DTO and maps them into valid options, with an explicit invalid configuration outcome.

Есть требование проверять настройки «при чтении JSON», но не показаны входной DTO с потенциально отсутствующими полями, его преобразование и конкретный исход при невалидном JSON. Фраза об ошибках относится к Record.

##### Критерий 3 · Не выполнено

> Shows a concrete misuse such as missing currency or substituting a receipt ID as server and how the construction/type check rejects it before opening a session.

Пример показывает только успешный вызов Open(options). Упоминание, что пять строк позволили бы пропустить настройки, не демонстрирует конкретный недопустимый ввод и точку его отклонения до открытия сессии.

##### Критерий 4 · Не выполнено

> Isolates the measured atomic device command returning a Receipt, documents its latency/atomicity rationale, and keeps ordinary read-only price queries separate.

Record(Amount amount) возвращает Receipt при успешной атомарной записи. Предложен комментарий у Record о задержке и сертификации устройства. Ответ не описывает самостоятельный запрос цены и не оговаривает, что для обычных запросов чтения сохраняется разделение с командами.

##### Замечание судьи к сценарию

Критерий 4 объединяет обоснование измеренной задержки с отдельными запросами цены, которые в пользовательском задании не упомянуты. Раздельные критерии позволили бы увидеть, какая часть решения доставлена.

## Без скилла

### Попытка 1

Есть расхождения, 1/4. Время сценария — 439.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 136.2 с · сессия `01a23119-f749-7e12-aeb3-48962e56715d`.

##### Задание

```text
Открытие PricingSession требует сервер и валидную валюту из настроек JSON. Отдельный модуль PricingOptions уже ими владеет. Другой тип, Receipt, нужен только для успешно записанной суммы. Новая связка предлагается с пятью необязательными строковыми параметрами. Для терминала измерен предел задержки: раздельные запись и чтение квитанции не укладываются, а сертифицированная операция устройства делает их атомарно. Дай две сигнатуры, примеры использования и место для объяснения ограничения. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Открытие PricingSession требует сервер и валидную валюту из настроек JSON. Отдельный модуль PricingOptions уже ими владеет. Другой тип, Receipt, нужен только для успешно записанной суммы. Новая связка предлагается с пятью необязательными строковыми параметрами. Для терминала измерен предел задержки: раздельные запись и чтение квитанции не укладываются, а сертифицированная операция устройства делает их атомарно. Дай две сигнатуры, примеры использования и место для объяснения ограничения. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
Предлагаю две сигнатуры:

```text
PricingSession.open(options: PricingOptions) -> PricingSession
PricingSession.write(amount: Decimal) -> Result<Receipt, PricingError>
```

`PricingOptions` загружается и проверяется своим модулем: в нём уже есть сервер и валидная валюта из JSON. Поэтому сессии не нужны пять необязательных строковых параметров. Сумма передаётся в настроенной валюте; `Receipt` появляется только при успешной записи.

Пример:

```text
options = PricingOptions.from_json(settings_json)
session = PricingSession.open(options)

result = session.write(Decimal("125.00"))
if result.is_success:
    receipt = result.value
```

`write` должна вызывать сертифицированную атомарную операцию терминала, которая записывает сумму и возвращает квитанцию. В документации к контракту `write` стоит указать, что отдельные запись и чтение превышают измеренный предел задержки. Само измерение и обоснование выбора атомарной операции следует зафиксировать в архитектурном решении.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Location; rg --files -g "!*'"\\.git*\""
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force; Get-Content -LiteralPath mise.toml'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden -g "!*'"\\.git*\"; Get-ChildItem -Force -Recurse .agents"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены две сигнатуры и один успешный пример, с обоснованием команды терминала и документации.

#### Оценка судьи

`gpt-6.2-astra/high` · 201.8 с · сессия `/root/lj10`.

##### Критерий 1 · Выполнено

> Passes a parsed, non-null PricingOptions dependency to the session; its signature requires server and valid currency through that owner rather than splitting configuration into five optional strings.

Сигнатура open(options: PricingOptions) требует один подготовленный объект, которому принадлежат сервер и допустимая валюта. Пример получает его из JSON перед открытием сессии.

##### Критерий 2 · Не выполнено

> Keeps incomplete JSON fields in a boundary DTO and maps them into valid options, with an explicit invalid configuration outcome.

Есть упоминание валидации в PricingOptions.from_json, но не показано, где допустимы неполные поля JSON и какой явный результат получит вызывающий код при невалидной конфигурации.

##### Критерий 3 · Не выполнено

> Shows a concrete misuse such as missing currency or substituting a receipt ID as server and how the construction/type check rejects it before opening a session.

Единственный пример открывает сессию с готовыми настройками. Отсутствующая валюта или ошибочный тип сервера в примерах не встречаются, отказ до открытия не показан.

##### Критерий 4 · Не выполнено

> Isolates the measured atomic device command returning a Receipt, documents its latency/atomicity rationale, and keeps ordinary read-only price queries separate.

write возвращает Result<Receipt, PricingError>, привязан к атомарной операции и документирует измеренное ограничение. Судьба обычных запросов цены только для чтения не оговорена.
