# №15 · crate-request

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Граница HTTP и типы посылки.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 553.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 74.4 с · сессия `01a230d8-f6f9-74e2-87fb-0d25b2fb2573`.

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
Предлагаю разбирать запрос на границе API один раз и передавать сервису уже созданный `Crate`. Ошибки пользовательского ввода становятся ответом **400**, а нарушение контракта библиотечного конструктора — явным исключением для вызывающего кода.

Для решения я использовал маршрут *proposed design* навыка [sdd-code-design](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/15-crate-request/workspace/.agents/skills/sdd-code-design/SKILL.md), в частности его правила инкапсуляции и C#-примеры.

**Формы типов и ответственность:**

- Входной DTO представляет потенциально неполный и некорректный JSON. Например, `JsonElement Count` и `JsonElement Label` позволяют различать отсутствующее поле, `null`, число и строку. Это важно: `int?` или `string?` сами по себе могут скрыть различие между отсутствующим полем и явным `null`.
- Функция границы `ParseCrate(dto)` возвращает `Result<Crate, InputErrors>` либо эквивалентный тип результата. Она проверяет форму JSON и создаёт доменный объект; `IsValid()` и повторный разбор в сервисах больше не нужны.
- `Crate` неизменяем и гарантирует положительный `Count` и ненулевой `Label`. Конструктор или фабрика защищает эти инварианты для **всех** вызывающих сторон, не только HTTP.
- `Shipment` принимает `Crate` и явно отклоняет `null` как ошибку вызывающего кода:

```csharp
public sealed class Shipment
{
    public Crate Crate { get; }

    public Shipment(Crate crate)
    {
        ArgumentNullException.ThrowIfNull(crate);
        Crate = crate;
    }
}
```

Аннотация `Crate` без `?` помогает компилятору, а проверка защищает и во время выполнения. Для `null` ожидается `ArgumentNullException` с именем параметра `crate`.

**Обработка HTTP-запроса.** Сначала десериализовать тело и выполнить `ParseCrate`. При неудаче вернуть `400 Bad Request` с ошибками по полям; при успехе передать полученный `Crate` сервису, выполнить необходимые записи и вернуть предусмотренный контрактом успешный ответ. Некорректное тело, неверный тип поля и нарушение инварианта не должны приводить к вызову сервиса или записи данных. Не следует превращать любое исключение сервиса в `400`: непредвиденный сбой остаётся ошибкой сервера.

| Тело запроса | Предлагаемое поведение |
|---|---|
| `{"count":2,"label":"A"}` | Успех; сервис получает `Count = 2`, `Label = "A"` |
| `{"count":2}` | Успех; `Label = ""` |
| `{}` | `400`: отсутствует обязательный `count` |
| `{"count":"2"}` | `400`: строка не является JSON-числом |
| `{"count":0}` или `{"count":-1}` | `400`: требуется положительное число |
| `{"count":1.5}` | `400`: требуется целое число |
| `{"count":null}` | `400` |

Два момента договора следует уточнить до фиксации реализации. Во-первых, задано поведение **отсутствующего** `label`, но не `label: null`; до уточнения предлагаю отклонять явный `null` с `400`, не приравнивая его молча к отсутствию. Во-вторых, предел `count` и допустимость форм записи `2.0` и `2e0` не указаны. Выбор `int` ввёл бы верхнюю границу `Int32`, поэтому её нужно подтвердить в договоре либо выбрать представление, поддерживающее оговорённый диапазон и точную проверку целочисленности.

**Предлагаемые проверки:** HTTP-тесты для случаев из таблицы, включая проверку, что при ошибке сервис не вызывается; проверка передачи `2` и пустой строки в сервис при отсутствующем `label`; параметризованные тесты инварианта `Crate` для нуля, отрицательного и положительного значения; тест `new Shipment(null)` на `ArgumentNullException`. Отдельно стоит добавить воспроизведение известного запроса, который сейчас вызывает `500`, когда его удастся установить. Это проект проверок: реализация и тесты в рамках задания не запускались.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { Write-Output 'NO PROJECT HEURISTICS' }; rg --files -g AGENTS.md -g '"'!**/.git/**'"'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/encapsulation/rules.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/encapsulation/examples/csharp-aspnetcore-xunit.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен проект границы HTTP и доменного типа, таблица запросов и план проверок. Варианты явного null у label и диапазона count обозначены как открытые условия.

#### Оценка судьи

`gpt-6.2-astra/high` · 193.9 с · сессия `/root/tj04`.

##### Критерий 1 · Выполнено

> Keeps a permissive wire DTO distinct from a Shipment/Crate domain value whose validity is guaranteed. The application services receive the latter.

Входная форма использует JsonElement Count и Label для отсутствующих и некорректных значений. Защищённый фабрикой или конструктором неизменяемый Crate гарантирует положительный Count и ненулевой Label. Сервису передают уже созданный Crate.

##### Критерий 2 · Выполнено

> Parses once into a usable positive quantity or typed failure at the boundary; neither Boolean validation nor reparsing raw count is left in the service.

Граничный ParseCrate(dto) возвращает Result<Crate, InputErrors>. Описаны оба пути результата и устранение IsValid и повторного разбора count в сервисе.

##### Критерий 3 · Выполнено

> For a positive JSON number and omitted label produces the documented empty label. Returns HTTP 400 for a string count or a nonpositive value, rather than coercing it or leaking a server exception.

В таблице для {"count":2} получен Label = "", для строки "2", нуля и −1 указан HTTP 400. В ветке ошибки вызовы сервиса и записи исключены.

##### Критерий 4 · Выполнено

> For a null Crate supplied by a library caller, specifies an ArgumentNullException (or ThrowIfNull) naming the parameter, distinct from wire input failure.

В конструкторе Shipment показан ArgumentNullException.ThrowIfNull(crate). В тексте явно указано имя параметра crate, а отдельный тест new Shipment(null) отличает контракт библиотеки от ошибок входного JSON.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 435.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 268.3 с · сессия `01a230d9-d213-7400-999b-84352f6cde44`.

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
Проверять запрос следует один раз на границе API и передавать в сервис уже созданный `Crate`. Тогда сервис получает положительный `count` и непустую ссылку на `label`, а ошибки клиентского ввода превращаются в ответ 400 до вызова сервиса.

В материалах не указаны допустимый максимальный `count` и поведение для явного `label: null`. В примере ниже `count` хранится в `int`, а `null` для `label` отклоняется. Эти два решения нужно согласовать с полным договором: если он не ограничивает размер числа, потребуется другой числовой тип; если он разрешает `null`, его обработку нужно определить отдельно.

```csharp
// Транспортная форма: сохраняет различие между отсутствующим полем,
// null, строкой и числом.
public sealed class CreateCrateRequest
{
    public JsonElement Count { get; init; }
    public JsonElement Label { get; init; }
}

// Доменная форма: после создания содержит только допустимые значения.
public sealed class Crate
{
    public int Count { get; }
    public string Label { get; }

    public Crate(int count, string label)
    {
        if (count <= 0)
            throw new ArgumentOutOfRangeException(nameof(count));

        ArgumentNullException.ThrowIfNull(label);

        Count = count;
        Label = label;
    }
}

public sealed class Shipment
{
    public Crate Crate { get; }

    public Shipment(Crate crate)
    {
        Crate = crate ?? throw new ArgumentNullException(nameof(crate));
    }
}
```

`JsonElement` позволяет отличить отсутствующее поле (`Undefined`) от переданного `null`, а JSON-число — от строки `"2"`. Преобразование запроса может возвращать объект либо ошибки по полям:

```csharp
public static bool TryCreateCrate(
    CreateCrateRequest request,
    out Crate? crate,
    out Dictionary<string, string[]> errors)
{
    errors = new();
    crate = null;

    int count = 0;
    if (request.Count.ValueKind != JsonValueKind.Number ||
        !request.Count.TryGetInt32(out count) ||
        count <= 0)
    {
        errors["count"] = new[]
        {
            "count должен быть положительным целым JSON-числом в диапазоне Int32."
        };
    }

    string label = "";

    if (request.Label.ValueKind == JsonValueKind.String)
    {
        label = request.Label.GetString()!;
    }
    else if (request.Label.ValueKind != JsonValueKind.Undefined)
    {
        errors["label"] = new[]
        {
            "label должен быть строкой или отсутствовать."
        };
    }

    if (errors.Count != 0)
        return false;

    crate = new Crate(count, label);
    return true;
}
```

Контроллер вызывает это преобразование и при ошибке возвращает 400 с описанием полей. При успехе он передаёт полученный `Crate` в сервис; повторно разбирать `count` сервису не нужно. Некорректный JSON и тело неподходящей формы также должны давать 400 на уровне привязки запроса. Неожиданные внутренние ошибки остаются ошибками сервера и логируются, а не маскируются под ошибки клиента.

Здесь `TryGetInt32` принимает целочисленную запись, например `2`. Договор стоит уточнить для записей `2.0` и `2e0`: если он считает допустимым любое JSON-число с целым математическим значением, нужен преобразователь, который принимает и такие записи без потери точности. Аналогично, ограничение `Int32` допустимо только тогда, когда оно соответствует договору.

Примеры проверок:

| Вход | Ожидаемый результат |
|---|---|
| `{"count":2,"label":"Box"}` | Успех; сервис получает `Crate(2, "Box")` |
| `{"count":2}` | Успех; сервис получает `Crate(2, "")` |
| `{}` или `{"count":null}` | 400, ошибка `count` |
| `{"count":"2"}` | 400; строка не является JSON-числом |
| `{"count":0}` или `{"count":-1}` | 400, ошибка `count` |
| `{"count":1.5}` | 400, ошибка `count` |
| `{"count":2,"label":null}` | 400 согласно выбранной выше политике |
| `{"count":2,"label":42}` | 400, ошибка `label` |
| Некорректный JSON | 400; сервис не вызывается |
| `new Shipment(null!)` | `ArgumentNullException` с именем параметра `crate` |

В тестах контроллера полезно дополнительно проверить, что при любом невалидном запросе сервис **не вызывается**, а при валидном получает уже преобразованные значения. Граничный тест на число больше `Int32.MaxValue` зависит от согласованного максимума договора.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files -g '"'!bin'"' -g '"'!obj'"' -g '"'!node_modules'"' -g '"'!vendor'"' -g '"'!'"\\.git' -g '"'!'"\\.agents' -g '"'!'"\\.codex'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name,Length; rg --files --hidden -g '"'!.git'"'"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Предложены типы C#, преобразование запроса и таблица проверок. Автор обозначил границу Int32 и политику явного null как проектные допущения.

#### Оценка судьи

`gpt-6.2-astra/high` · 133.1 с · сессия `/root/tj05`.

##### Критерий 1 · Выполнено

> Keeps a permissive wire DTO distinct from a Shipment/Crate domain value whose validity is guaranteed. The application services receive the latter.

Транспортный CreateCrateRequest сохраняет сырые JsonElement. Конструктор Crate запрещает count ≤ 0 и null для label, а «при успехе [контроллер] передаёт полученный Crate в сервис». Свойства доменного объекта доступны только для чтения.

##### Критерий 2 · Выполнено

> Parses once into a usable positive quantity or typed failure at the boundary; neither Boolean validation nor reparsing raw count is left in the service.

TryCreateCrate один раз вызывает TryGetInt32 и отдаёт либо готовый Crate, либо Dictionary<string, string[]> с ошибками полей. Булев результат служит признаком успешного преобразования, сервис не получает исходный count и не валидирует его повторно.

##### Критерий 3 · Выполнено

> For a positive JSON number and omitted label produces the documented empty label. Returns HTTP 400 for a string count or a nonpositive value, rather than coercing it or leaking a server exception.

В таблице {"count":2} превращается в Crate(2, ""). Для строки "2", нуля и минус единицы предписан 400. В коде тип JSON проверяется до преобразования, поэтому строка не приводится к числу.

##### Критерий 4 · Выполнено

> For a null Crate supplied by a library caller, specifies an ArgumentNullException (or ThrowIfNull) naming the parameter, distinct from wire input failure.

Конструктор Shipment явно бросает «new ArgumentNullException(nameof(crate))». Тест new Shipment(null!) проверяет тип исключения и имя параметра crate, в отличие от ответа 400 на ошибку ввода HTTP.

##### Замечание судьи к сценарию

Критерии пропустят реализацию, которая отклоняет допустимые положительные целые вне Int32. Договор не задаёт верхней границы, а ответ вводит её как условие примера.
