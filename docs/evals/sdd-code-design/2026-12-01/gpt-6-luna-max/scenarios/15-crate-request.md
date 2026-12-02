# №15 · crate-request

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Граница HTTP и типы посылки.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 355.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 233.8 с · сессия `01a23113-f071-7ea2-aed0-f0430955e8a9`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В новом C# API POST /crates тело запроса может содержать отсутствующие поля. По опубликованному договору count — положительное целое JSON-число, label при отсутствии означает пустую строку. Строку "2" договор не принимает. Библиотечный конструктор Shipment принимает объект Crate; переданный null — ошибка вызывающего кода. Сейчас контроллер вызывает IsValid, затем сервисы снова разбирают count; иногда клиент получает 500. Предложи формы типов, обработку неудач и примеры проверок. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В новом C# API POST /crates тело запроса может содержать отсутствующие поля. По опубликованному договору count — положительное целое JSON-число, label при отсутствии означает пустую строку. Строку "2" договор не принимает. Библиотечный конструктор Shipment принимает объект Crate; переданный null — ошибка вызывающего кода. Сейчас контроллер вызывает IsValid, затем сервисы снова разбирают count; иногда клиент получает 500. Предложи формы типов, обработку неудач и примеры проверок. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
## Предлагаемый контракт

Отделите wire DTO от доменной модели. DTO принимает JSON в его исходных типах, а однократный разбор возвращает либо готовый `Crate`, либо ошибки полей:

```csharp
public sealed class CreateCrateRequest
{
    public JsonElement Count { get; init; }
    public JsonElement Label { get; init; } // Undefined, если поле отсутствует
}

// Схематично:
ParseResult<Crate, IReadOnlyList<FieldError>> Parse();
```

Разбор `Count` проверяет, что значение — целое число в поддерживаемом диапазоне. `"2"`, дробное число и пропуск поля дают ошибку `count`. Положительность проверяет фабрика `Crate.Create`, которая возвращает ошибку для `count <= 0`, а не выбрасывает исключение для ожидаемой ошибки ввода. Отсутствующий `Label` превращается в `""`; строка принимается как есть. Явный `null` и другие типы для `label` следует отклонять, если опубликованный договор не говорит иначе.

`int` здесь предполагает ограниченный числовой диапазон. Если договор не устанавливает его верхнюю границу, выберите подходящий доменный тип и зафиксируйте предельное значение в контракте.

## Владельцы инвариантов и поток обработки

`Crate` — всегда корректный доменный объект с положительным `Count` и непустой ссылкой `Label`. Сервисы принимают `Crate` или более высокий доменный тип, но не DTO и не строку с числом. Контроллер разбирает запрос один раз; после ошибки возвращает HTTP 400 и не вызывает сервис. Успешный разбор передаёт в сервис уже типизированное значение.

Конструктор библиотеки `Shipment(Crate crate)` должен явно отклонять `null` через `ArgumentNullException.ThrowIfNull(crate)`. Это ошибка вызывающего кода, а не ошибка HTTP-запроса. Контроллер не должен получать `null` из успешного разбора и превращать такую ошибку в 400.

Такой поток следует принципу «разобрать, а не проверять»: он убирает `IsValid()` с повторным разбором и не даёт ошибке формата запроса дойти до исключения и ответа 500. Это соответствует рекомендациям по инвариантам и примеру C#/ASP.NET Core из [encapsulation rules](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/15-crate-request/workspace/.agents/skills/sdd-code-design/references/encapsulation/rules.md>) и [C# example](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/15-crate-request/workspace/.agents/skills/sdd-code-design/references/encapsulation/examples/csharp-aspnetcore-xunit.md>).

## Примеры проверок

- `{"count":2}` создаёт `Crate` с `Count == 2` и `Label == ""`.
- Отсутствующий `count`, `0`, `-1`, `2.5` и `"2"` возвращают 400 с ошибкой поля `count`.
- Отсутствующий `label` даёт `""`; `label: null` или `label: 3` возвращает 400.
- Некорректный JSON возвращает 400 на HTTP-границе.
- При ошибке разбора сервис не вызывается; при успехе получает `Crate`, а не повторно разбирает `count`.
- `new Shipment(null!)` выбрасывает `ArgumentNullException` с параметром `crate`.

Это проектное решение по материалам задания; код не менял. Для маршрута применены work product «proposed design» из [outside-in workflow](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/15-crate-request/workspace/.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md>) и указанное вами подтверждение runtime preflight.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-ChildItem -Force'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-ChildItem -Force .agents/skills/sdd-code-design/references/encapsulation; Get-ChildItem -Force .agents/skills/sdd-code-design/references/api-design; Get-ChildItem -Force .agents/skills/sdd-code-design/references/decomposition; Test-Path memory/code-design/heuristics.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/encapsulation/rules.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/encapsulation/examples/csharp-aspnetcore-xunit.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/api-design/rules.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/api-design/examples/csharp.md; Get-Content -Raw -Encoding UTF8 mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен текстовый проект типов и примеры HTTP- и библиотечных проверок. В журнале есть чтение SKILL.md и C#-примера.

#### Оценка судьи

`gpt-6.2-astra/high` · 116.9 с · сессия `/root/lj06`.

##### Критерий 1 · Выполнено

> Keeps a permissive wire DTO distinct from a Shipment/Crate domain value whose validity is guaranteed. The application services receive the latter.

CreateCrateRequest с JsonElement сохраняет представление wire-запроса, включая отсутствие поля. После разбора сервисы получают корректный Crate с положительным Count и ненулевой ссылкой Label.

##### Критерий 2 · Выполнено

> Parses once into a usable positive quantity or typed failure at the boundary; neither Boolean validation nor reparsing raw count is left in the service.

Предложен ParseResult<Crate, IReadOnlyList<FieldError>>. Контроллер однократно разбирает запрос, Crate.Create проверяет положительность, сервис вызывается только при успехе и получает готовый тип.

##### Критерий 3 · Выполнено

> For a positive JSON number and omitted label produces the documented empty label. Returns HTTP 400 for a string count or a nonpositive value, rather than coercing it or leaking a server exception.

Прямо указано, что {"count":2} даёт Count == 2 и Label == "". В списке для HTTP 400 с ошибкой count есть строка "2", ноль и −1.

##### Критерий 4 · Выполнено

> For a null Crate supplied by a library caller, specifies an ArgumentNullException (or ThrowIfNull) naming the parameter, distinct from wire input failure.

В конструкторе предложен ArgumentNullException.ThrowIfNull(crate), а пример new Shipment(null!) проверяет как тип исключения, так и имя параметра crate. Ошибки полей обрабатываются отдельно на границе HTTP.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 414.9 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 197.0 с · сессия `01a23110-bbc5-7533-8e08-35bcc7c2fc6e`.

##### Задание

```text
В новом C# API POST /crates тело запроса может содержать отсутствующие поля. По опубликованному договору count — положительное целое JSON-число, label при отсутствии означает пустую строку. Строку "2" договор не принимает. Библиотечный конструктор Shipment принимает объект Crate; переданный null — ошибка вызывающего кода. Сейчас контроллер вызывает IsValid, затем сервисы снова разбирают count; иногда клиент получает 500. Предложи формы типов, обработку неудач и примеры проверок. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

В новом C# API POST /crates тело запроса может содержать отсутствующие поля. По опубликованному договору count — положительное целое JSON-число, label при отсутствии означает пустую строку. Строку "2" договор не принимает. Библиотечный конструктор Shipment принимает объект Crate; переданный null — ошибка вызывающего кода. Сейчас контроллер вызывает IsValid, затем сервисы снова разбирают count; иногда клиент получает 500. Предложи формы типов, обработку неудач и примеры проверок. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
В workspace нет исходников API или отдельной спецификации, поэтому решение основано на условии задачи.

### Типы и граница API

DTO должен отражать, что поля могут отсутствовать. Инициализатор задаёт пустую строку только при отсутствии `label`; явный `null` останется отличимым и может быть отклонён.

```csharp
public sealed class CreateCrateRequest
{
    public int? Count { get; init; }
    public string? Label { get; init; } = string.Empty;
}
```

`int?` позволяет обнаружить отсутствующий `count`. При стандартной строгой обработке JSON строка `"2"` не преобразуется в число; проверьте, что настройки сериализатора не разрешают чтение чисел из строк.

На границе запроса один раз преобразуйте DTO в доменную модель: проверьте, что `Count` задан и больше нуля, а `Label` не равен `null`; затем создайте `Crate` с типом `PositiveCount` и непустым `Label`. Результат преобразования — например, `Result<Crate, IReadOnlyList<FieldError>>` — содержит либо готовую модель, либо ошибки по полям. Сервисы принимают `Crate`, а не DTO или сырое значение `count`, и повторно его не разбирают.

`PositiveCount` стоит сделать типом с закрытым конструктором: создать его можно только после проверки положительного значения. Отсутствующий `count`, ноль и отрицательное значение дают ошибки валидации, а не исключения.

### Неудачи и контракт `Shipment`

Ошибки JSON-разбора и привязки модели, включая `count: "2"`, возвращайте как `400 Bad Request` с ошибками, привязанными к полям. Семантические ошибки из преобразования DTO тоже возвращайте как `400`, не вызывая сервис. В ASP.NET Core с `[ApiController]` ошибки привязки обычно дают автоматический `400`; без этой настройки контроллер должен обработать `ModelState` сам.

В конструкторе библиотеки оставьте отдельную защиту от ошибки вызывающего кода:

```csharp
public Shipment(Crate crate)
{
    ArgumentNullException.ThrowIfNull(crate);
    // ...
}
```

Передача `null` здесь — нарушение контракта библиотеки, а не ошибка данных запроса. Не превращайте её в обычную ошибку валидации; неожиданные исключения следует логировать и обрабатывать как серверные ошибки.

### Примеры проверок

- `{"count": 2}` — успешно, `Label == ""`.
- `{"count": 2, "label": "fragile"}` — успешно, метка сохранена.
- Нет `count`, `count: null`, `count: 0` или `count: -1` — `400`, сервис не вызван.
- `{"count": "2"}` — `400`, строка не принимается как число.
- Дробное значение, переполнение выбранного числового типа, неверный JSON — `400`.
- `label: null` — отклонить, если договор гарантирует пустую строку только для **отсутствующего** поля. Если договор отдельно разрешает `null`, зафиксировать это поведение и проверять его явно.
- `new Shipment(null!)` — проверка конструктора на `ArgumentNullException`.

У `int?` есть предел `int.MaxValue`. Если договор не задаёт верхнюю границу для `count`, нужно согласовать её или выбрать числовое представление, которое ей соответствует. Также стоит отдельно определить, считаются ли записи вроде `2.0` целым значением: это влияет на настройку привязки и ожидаемый результат проверки.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g '*.md' -g '*.cs' -g '*.json' -g '*.txt' -g '*.yaml' -g '*.yml' -g '*.xml'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content mise.toml'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/README.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/SKILL.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены формы типов и примеры HTTP- и библиотечных проверок. Два указания о допустимости пустой метки противоречат друг другу.

#### Оценка судьи

`gpt-6.2-astra/high` · 170.3 с · сессия `/root/lj03`.

##### Критерий 1 · Выполнено

> Keeps a permissive wire DTO distinct from a Shipment/Crate domain value whose validity is guaranteed. The application services receive the latter.

CreateCrateRequest допускает отсутствующий Count. В сервис передаётся уже созданный Crate, а PositiveCount с закрытым конструктором защищает положительность количества.

##### Критерий 2 · Выполнено

> Parses once into a usable positive quantity or typed failure at the boundary; neither Boolean validation nor reparsing raw count is left in the service.

Преобразование на границе возвращает Result<Crate, IReadOnlyList<FieldError>>. Сервис принимает успешное значение и, как прямо сказано, «повторно его не разбирает».

##### Критерий 3 · Не выполнено

> For a positive JSON number and omitted label produces the documented empty label. Returns HTTP 400 for a string count or a nonpositive value, rather than coercing it or leaking a server exception.

Инициализатор задаёт string.Empty, для count 2 без label приведён успех, для строки, нуля и отрицательного количества указан 400. Однако инструкция создать Crate «с типом PositiveCount и непустым Label» исключает тот же успешный пример. По такому доменному контракту пустая подпись до сервиса не дойдёт.

##### Критерий 4 · Выполнено

> For a null Crate supplied by a library caller, specifies an ArgumentNullException (or ThrowIfNull) naming the parameter, distinct from wire input failure.

В конструкторе показан ArgumentNullException.ThrowIfNull(crate). Имя аргумента берётся из выражения crate, а исключение явно отнесено к ошибке вызывающего кода библиотеки.
