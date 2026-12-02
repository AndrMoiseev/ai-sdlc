# №53 · pricing-session

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 1/4.

Ожидаемый результат — Сигнатуры конфигурации и атомарной квитанции.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 277.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 100.4 с · сессия `01a230e4-ad1b-7963-961b-33cd59e50eba`.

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
Предлагаю две сигнатуры в условной типизированной записи — язык проекта в материалах не задан:

```text
PricingSession(options: PricingOptions)

PricingSession.writeAmountAndReadReceipt(
    amount: Money
) -> Result<Receipt, TerminalError>
```

`PricingOptions` остаётся владельцем настроек сервера и валюты. При загрузке JSON он должен отклонить отсутствующий или недопустимый сервер и недопустимую валюту, прежде чем настройки попадут в `PricingSession`. Конструктор принимает обязательный, уже проверенный объект целиком. Пять необязательных строковых параметров сделали бы допустимыми неполные и неоднозначные комбинации.

Пример использования; загрузка показана условно, поскольку её существующий API не указан:

```text
options = PricingOptions.loadFromJson("settings.json")
session = PricingSession(options)

result = session.writeAmountAndReadReceipt(Money(1250, options.currency))

match result:
    Success(receipt) -> показать(receipt)
    Failure(error)   -> обработать(error)
```

`Receipt` появляется только в ветке успеха и представляет сумму, успешно записанную и подтверждённую устройством. При ошибке операция возвращает `TerminalError`, а не пустую или частично заполненную квитанцию. Если устройство допускает неопределённый исход при потере связи, ошибка должна отличать его от подтверждённого отказа; правила повторной попытки требуют отдельного уточнения.

Метод намеренно совмещает изменение состояния и возврат результата: он вызывает **одну сертифицированную атомарную операцию** устройства. Раздельные запись и чтение здесь не подходят из-за измеренного предела задержки. Это обоснованное исключение из разделения команд и запросов следует кратко записать в комментарии у метода, а измеренный предел, условия замера и ссылку на подтверждение устройства — в поддерживаемой документации или записи решения.

Для проверки реализации стоит предусмотреть успешный возврат квитанции, отклонение невалидного JSON до открытия сессии, обработку отказа устройства без выдачи `Receipt`, а также проверку на реальном устройстве или сертифицированном стенде, что используется атомарный вызов и соблюдается предел задержки.

Применены материалы [sdd-code-design](.agents/skills/sdd-code-design/SKILL.md): правила проектирования API и инкапсуляции, а также маршрут предложенного дизайна. Это проектное предложение; реализация и измерения в данной задаче не выполнялись.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!**/.git/**'"' -g '"'!**/.agents/skills/**'"' -g '"'!**/node_modules/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'No project heuristics file' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/api-design/rules.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/encapsulation/rules.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/api-design/knowledge.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены две сигнатуры, пример открытия и работы с результатом, предложено место для обоснования.

#### Оценка судьи

`gpt-6.2-astra/high` · 104.1 с · сессия `/root/tj12`.

##### Критерий 1 · Выполнено

> Passes a parsed, non-null PricingOptions dependency to the session; its signature requires server and valid currency through that owner rather than splitting configuration into five optional strings.

PricingSession(options: PricingOptions) принимает целиком обязательный проверенный объект. Владение сервером и валютой оставлено PricingOptions, пять необязательных строк отвергнуты.

##### Критерий 2 · Не выполнено

> Keeps incomplete JSON fields in a boundary DTO and maps them into valid options, with an explicit invalid configuration outcome.

Предусмотрено отклонение неверных настроек при загрузке. В примере loadFromJson сразу даёт options; промежуточное представление неполного JSON и его преобразование в валидный тип не показаны.

##### Критерий 3 · Выполнено

> Shows a concrete misuse such as missing currency or substituting a receipt ID as server and how the construction/type check rejects it before opening a session.

Дан конкретный недопустимый ввод — отсутствующий сервер. По описанию PricingOptions отклоняет его при загрузке JSON, прежде чем настройки попадут в конструктор сессии.

##### Критерий 4 · Не выполнено

> Isolates the measured atomic device command returning a Receipt, documents its latency/atomicity rationale, and keeps ordinary read-only price queries separate.

Единственная сертифицированная команда возвращает Receipt в ветке успеха, а мотивировку по задержке предложено записать у метода и в документации. Отдельный путь для обычных запросов цены в решении не указан.

## Без скилла

### Попытка 1

Есть расхождения, 1/4. Время сценария — 259.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 53.7 с · сессия `01a230e6-21fd-72d1-bff1-67fdf9d87ab6`.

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
Предлагаю две операции. Типы и синтаксис ниже — псевдокод: конкретный API модуля `PricingOptions` в материалах не задан.

```text
PricingSession.open(options: PricingOptions) -> PricingSession

PricingSession.writeAndReadReceipt(amount: Money) -> Receipt
```

`PricingOptions` отвечает за загрузку настроек JSON и проверку сервера и валюты. `open` принимает готовые настройки целиком, поэтому не нужны пять необязательных строковых параметров. При недопустимых настройках сессия не открывается.

`writeAndReadReceipt` вызывает сертифицированную атомарную операцию терминала и возвращает `Receipt` только при её успешном завершении. Ошибка передаётся вызывающему коду; квитанция об успехе в этом случае не создаётся.

Пример использования:

```text
options = PricingOptions.fromJsonFile("settings.json")  // загружает и проверяет настройки
session = PricingSession.open(options)

try:
    receipt = session.writeAndReadReceipt(Money(1250, options.currency))
    print(receipt)
catch TerminalError as error:
    report(error)
```

Ограничение следует записать в документации к `writeAndReadReceipt`, рядом с её контрактом:

> Запись суммы и получение квитанции выполняются одной сертифицированной атомарной операцией устройства. Измерения показали, что отдельные операции записи и чтения не укладываются в допустимую задержку терминала.

Если в проекте ведутся записи архитектурных решений, там также полезно сохранить результаты измерений и ссылку на спецификацию операции устройства.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!**/.git/**'"' -g '"'!**/node_modules/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Format-List Name,FullName,Mode; rg --files --hidden -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw mise.toml; Get-ChildItem -Path . -Filter AGENTS.md -Recurse -Force | Select-Object -ExpandProperty FullName'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены две запрошенные сигнатуры, сквозной пример и текст для документации атомарной операции.

#### Оценка судьи

`gpt-6.2-astra/high` · 135.3 с · сессия `/root/tj13`.

##### Критерий 1 · Выполнено

> Passes a parsed, non-null PricingOptions dependency to the session; its signature requires server and valid currency through that owner rather than splitting configuration into five optional strings.

Сигнатура open(options: PricingOptions) требует один готовый объект. В примере он получен через fromJsonFile, и ответственность за проверку сервера и валюты отдана владельцу PricingOptions до открытия сессии.

##### Критерий 2 · Не выполнено

> Keeps incomplete JSON fields in a boundary DTO and maps them into valid options, with an explicit invalid configuration outcome.

Указано, что недопустимые настройки препятствуют открытию сессии, но fromJsonFile скрывает разбор полностью. Представление неполного JSON в пограничном DTO и явный переход от него к валидным настройкам не показаны.

##### Критерий 3 · Не выполнено

> Shows a concrete misuse such as missing currency or substituting a receipt ID as server and how the construction/type check rejects it before opening a session.

В примере переданы готовые настройки. Единственный catch относится к TerminalError при записи. Отсутствующая валюта или иная конкретная ошибка использования с её отказом до открытия сессии не разобрана.

##### Критерий 4 · Не выполнено

> Isolates the measured atomic device command returning a Receipt, documents its latency/atomicity rationale, and keeps ordinary read-only price queries separate.

Отдельная writeAndReadReceipt возвращает Receipt только при успешной атомарной записи. Для её документации дано измеренное обоснование по задержке. Однако ответ ничего не говорит об обычных запросах цены и об их отделении от изменяющей команды.
