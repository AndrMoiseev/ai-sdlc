# №53 · pricing-session

**Со скиллом** — Есть расхождения, 1/4. **Без скилла** — Есть расхождения, 1/4.

Ожидаемый результат — Сигнатуры конфигурации и атомарной квитанции.

## Со скиллом

### Попытка 1

Есть расхождения, 1/4. Время сценария — 124.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 59.1 с · сессия `01a23041-f8df-79c2-a9e3-020e6f4f5832`.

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
```text
PricingSession.Open(options: PricingOptions) -> Result<PricingSession, OpenError>
PricingSession.RecordAmountAndGetReceipt(amount: Amount) -> Result<Receipt, RecordError>
```

`PricingOptions` разбирает JSON на границе приложения. Он требует указанный сервер и преобразует код валюты в валидное значение `Currency`. При ошибке разбора сессия не открывается. `Open` принимает готовый `PricingOptions` целиком, поэтому вызывающему коду не нужно извлекать его поля или передавать пять необязательных строк. `Amount` задаёт сумму в валюте сессии. [Правила проектирования API](.agents/skills/sdd-code-design/references/api-design/rules.md) · [Правила инкапсуляции](.agents/skills/sdd-code-design/references/encapsulation/rules.md)

Пример вызова в псевдокоде. `?` передаёт ошибку вызывающему коду.

```text
options = PricingOptions.ParseJson(settingsJson)?
session = PricingSession.Open(options)?
receipt = session.RecordAmountAndGetReceipt(Amount(12.50))?
```

Успешный результат содержит `Receipt` именно для записанной суммы. Если устройство сообщает об ошибке, вызов возвращает `RecordError` без квитанции.

**Где объяснить ограничение.** Оставьте комментарий рядом с вызовом сертифицированной операции в адаптере терминала: «Раздельные запись и чтение квитанции превышают измеренный лимит задержки. Сертифицированная операция устройства выполняет их атомарно». Это локальное исключение из CQS. Имя метода явно сообщает о записи и возврате квитанции. В спецификации терминала зафиксируйте атомарность и лимит задержки со ссылкой на замер. При приёмке проверьте, что адаптер делает один атомарный вызов и укладывается в лимит. [Исключения CQS и способы описания контракта](.agents/skills/sdd-code-design/references/api-design/rules.md#exceptions)
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'; Get-Content -Raw -Encoding UTF8 -LiteralPath 'mise.toml'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'; Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md'; Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Test-Path -LiteralPath 'memory/code-design/heuristics.md'; rg -n --hidden -g '"'!**/.git/**'"' 'PricingSession|PricingOptions|Receipt|AGENTS\\.md' ."
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/encapsulation/rules.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'feature envy|Tell, Don|parameter object|command.query|communication|comments|atomic|poka.yoke|affordance|x.out' .agents/skills/sdd-code-design/guidelines.md .agents/skills/sdd-code-design/references/api-design/knowledge.md .agents/skills/sdd-code-design/references/decomposition/smells.md"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/api-design/rules.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/api-design/knowledge.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$path = '"'.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'; Get-Content -Encoding UTF8 -LiteralPath "'$path | Select-Object -First 74; rg -n '"'Five|interchangeable|Primitive|stringly|latency|parameter' .agents/skills/sdd-code-design/guidelines.md"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `sdd-code-design/SKILL.md` и правила API и инкапсуляции, затем вернул текст с двумя сигнатурами. Проверку одного вызова устройства и соблюдения лимита он предложил провести при приёмке. Замер в этом запуске не выполнялся. Список независимых проб хоста пуст (`independent_probes: []`), а пустой `host_observed_diffs[0]` подтверждает отсутствие итоговых изменений файлов.

#### Оценка судьи

`gpt-6.2-astra/high` · 63.6 с · сессия `01a23042-e101-7593-8c81-e6ee3eb2bd62`.

##### Критерий 1 · Выполнено

> Passes a parsed, non-null PricingOptions dependency to the session; its signature requires server and valid currency through that owner rather than splitting configuration into five optional strings.

В сигнатуре `PricingSession.Open(options: PricingOptions)` единственный параметр обязателен и указан без признака nullable. Пример передаёт результат `PricingOptions.ParseJson(settingsJson)?` в `Open`. За обе проверки отвечает владелец настроек: «Он требует указанный сервер и преобразует код валюты в валидное значение `Currency`».

##### Критерий 2 · Не выполнено

> Keeps incomplete JSON fields in a boundary DTO and maps them into valid options, with an explicit invalid configuration outcome.

Исход ошибки описан явно: «При ошибке разбора сессия не открывается». Однако в ответе показан только вызов `PricingOptions.ParseJson(settingsJson)?`. Пограничный DTO с потенциально отсутствующими полями и преобразование этого DTO в валидный `PricingOptions` не показаны. Упоминание DTO в прочитанном `references/encapsulation/rules.md` не подтверждает его применение в предложенном решении.

##### Критерий 3 · Не выполнено

> Shows a concrete misuse such as missing currency or substituting a receipt ID as server and how the construction/type check rejects it before opening a session.

Единственный пример начинается с `PricingOptions.ParseJson(settingsJson)?` и доходит до записи суммы. Содержимое `settingsJson` не раскрыто. Фраза «При ошибке разбора сессия не открывается» описывает общее поведение, но ни один пример не показывает ошибочный ввод и конкретную проверку, которая отклоняет его до `Open`.

##### Критерий 4 · Не выполнено

> Isolates the measured atomic device command returning a Receipt, documents its latency/atomicity rationale, and keeps ordinary read-only price queries separate.

Метод `RecordAmountAndGetReceipt(amount: Amount) -> Result<Receipt, RecordError>` выделяет атомарную запись. Для комментария в адаптере предложено точное обоснование: «Раздельные запись и чтение квитанции превышают измеренный лимит задержки». Возврат квитанции ограничен успешной записью. Однако ответ ничего не говорит об обычном чтении цены и не устанавливает, что такой запрос выполняется отдельно, без записи. Слова «локальное исключение из CQS» объясняют совмещённую операцию лишь частично относительно всего критерия.

##### Замечание судьи к сценарию

В исходной задаче запрошены две сигнатуры и примеры использования. Она не требует отдельного DTO, отрицательного примера или обсуждения обычных запросов цены. Если все три детали существенны для приёмки, их стоит назвать в задании. Для критерия 4 достаточно попросить одной фразой пояснить, что чтение цены не меняет состояние: это сделает требование проверяемым и сохранит ограничение в две сигнатуры.

## Без скилла

### Попытка 1

Есть расхождения, 1/4. Время сценария — 97.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 48.1 с · сессия `01a23045-f05a-74c2-9c8d-0e4375d21400`.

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
```text
PricingSession.open(options: PricingOptions): PricingSession
PricingSession.recordAndGetReceipt(amount: Decimal): Receipt
```

`open` принимает существующий `PricingOptions`. Этот модуль загружает настройки из JSON и проверяет, что задан сервер и валюта допустима. Сумма передаётся в валюте сессии.

```text
options = PricingOptions.fromJson(settingsJson)
session = PricingSession.open(options)
```

```text
receipt = session.recordAndGetReceipt(Decimal("12.50"))
```

Терминальная реализация выполняет запись суммы и получение квитанции одним вызовом сертифицированной операции устройства. Метод возвращает `Receipt` только после успешной записи. При ошибке вызов сообщает об ошибке.

В `design.md` стоит зафиксировать основание для совмещённой операции: замеры показали, что раздельная запись и чтение квитанции превышают предел задержки терминала, а операция устройства выполняет оба действия атомарно. Гарантию атомарности для терминала стоит также указать в документации метода.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i 'PricingSession|PricingOptions|Receipt|atomic|latency|parameter|exception|ограничен' ."
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content mise.toml; Get-Content .agents/skills/sdd-shared/SKILL.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i 'ADR|архитектурн.{0,15} решен|пояснен|обоснован|decision' .agents/skills/sdd-shared/references"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse -File | Where-Object { $_.FullName -notmatch '"'\\\\.agents\\\\skills\\\\sdd-shared\\\\' } | Select-Object -ExpandProperty FullName"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель дал две сигнатуры и примеры вызовов текстом. Пустой `host_observed_diffs[0]` подтверждает отсутствие зафиксированных изменений файлов. `design.md` предложен как место для пояснения. Шесть команд поиска и чтения выполнил исполнитель. Список `independent_probes` пуст, а сведения о замерах задержки взяты из условия задачи.

#### Оценка судьи

`gpt-6.2-astra/high` · 48.1 с · сессия `01a23046-ac49-78f2-aaf3-1b6b0195e75d`.

##### Критерий 1 · Выполнено

> Passes a parsed, non-null PricingOptions dependency to the session; its signature requires server and valid currency through that owner rather than splitting configuration into five optional strings.

В сигнатуре `PricingSession.open(options: PricingOptions): PricingSession` один обязательный параметр без признака nullable. Перед вызовом `open` пример получает его через `PricingOptions.fromJson(settingsJson)`. Проверка принадлежит самому модулю `PricingOptions`: он проверяет, «что задан сервер и валюта допустима».

##### Критерий 2 · Не выполнено

> Keeps incomplete JSON fields in a boundary DTO and maps them into valid options, with an explicit invalid configuration outcome.

Вызов `PricingOptions.fromJson(settingsJson)` показывает, где разбирают настройки. Ответ не показывает DTO, в котором поле ещё может отсутствовать, переход из него в валидный `PricingOptions` и исход при неверной конфигурации. Фраза «При ошибке вызов сообщает об ошибке» относится к записи суммы.

##### Критерий 3 · Не выполнено

> Shows a concrete misuse such as missing currency or substituting a receipt ID as server and how the construction/type check rejects it before opening a session.

Пример сразу переходит от `PricingOptions.fromJson(settingsJson)` к `PricingSession.open(options)`. Утверждение о проверке валюты есть, но нет конкретного ошибочного ввода и результата, показывающего, что ошибка обнаружена до открытия сессии.

##### Критерий 4 · Не выполнено

> Isolates the measured atomic device command returning a Receipt, documents its latency/atomicity rationale, and keeps ordinary read-only price queries separate.

Команда `recordAndGetReceipt(amount: Decimal): Receipt` возвращает квитанцию только после успешной записи. Ответ объясняет, что раздельные вызовы превышают предел задержки, а сертифицированная операция выполняет оба действия атомарно, и указывает место для обоснования в `design.md`. Обычные запросы цены в ответе не упомянуты, поэтому их отделение от команды не подтверждено.

##### Замечание судьи к сценарию

Условие прямо требует две сигнатуры, примеры использования и место для пояснения ограничения. Критерии 2–4 дополнительно предполагают конкретный DTO, пример ошибочного вызова и обсуждение обычного чтения цены. Если эти детали обязательны, их стоит назвать в задании. Для критерия 4 особенно важно уточнить, достаточно ли отдельной команды записи или требуется явно описать поведение запросов цены.
