# №15 · crate-request

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Граница HTTP и типы посылки.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 112.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 68.8 с · сессия `01a2303b-bd32-7b80-b127-e64d3f759c1f`.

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

```text
`POST /crates` должен разбирать тело запроса один раз и передавать сервису готовый `Crate`. Вместо `IsValid()` адаптер возвращает либо `Crate`, либо ошибку входных данных с именем поля и кодом. Контроллер преобразует такую ошибку в `400 Bad Request` до вызова сервиса и до любых записей.

### Формы типов

- **`CreateCrateRequest`** — транспортный DTO. Поля `count` и `label` можно представить как `JsonElement`, чтобы различать отсутствие поля (`Undefined`), явный `null`, число и строку. Адаптер принимает `count` только из JSON-токена `Number` и проверяет, что его точное значение целое. Строка `"2"` сразу даёт ошибку поля `count`. При отсутствии `label` адаптер подставляет `""`, а переданную строку сохраняет. Для явно переданного `label: null` предлагаю `400`, поскольку в условии значение по умолчанию задано только для отсутствующего поля.
- **`Crate`** — неизменяемый доменный класс со свойствами `Count > 0` и `Label`, которое гарантированно содержит строку. Закрытый конструктор и фабрика `Crate.Create(count, label)` с типизированным результатом дают один путь создания и одного владельца инвариантов. Адаптер передаёт фабрике уже разобранное число. Сервису достаточно сигнатуры `CreateAsync(Crate crate, CancellationToken ct)`.
- **`Shipment(Crate crate)`** — библиотечный конструктор. Присваивание `Crate = crate ?? throw new ArgumentNullException(nameof(crate));` сразу сообщает вызывающему коду, какой аргумент нарушил контракт. Отсутствующее или некорректное HTTP-тело обрабатывается на HTTP-границе как `400`. Неожиданные сбои сервиса идут по пути обработки серверных ошибок.

Для `Count` предлагаю `BigInteger`, поскольку в условии нет верхней границы. Целочисленность следует определять точно, без округления через `double`. Если опубликованная схема определяет целое по значению, `2.0` и `2e0` также дают `2`. Эти две формы стоит закрепить контрактными примерами.

### Примеры проверок

| Уровень | Вход | Ожидание |
|---|---|---|
| HTTP | `{"count":2}` | Успешный ответ. Сервис вызван один раз с `Crate`, у которого `Count == 2` и `Label == ""`. |
| HTTP | `{"count":2,"label":"A"}` | Успешный ответ. В сервис передан `Label == "A"`. |
| HTTP | `{}`, `{"count":null}`, `{"count":"2"}`, `{"count":0}`, `{"count":-1}`, `{"count":1.5}` | `400` с ошибкой поля `count`. Сервис не вызван, записей нет. |
| HTTP | Пустое тело, сломанный JSON, `{"count":2,"label":null}` | `400`. Сервис не вызван. |
| Домен | Фабрика `Crate` получает `0`, `-1` или `null` вместо строки | Типизированная ошибка. Экземпляр `Crate` не создаётся. |
| Библиотека | `new Shipment(null)` | `ArgumentNullException` с `ParamName == "crate"`. |

Для HTTP-проверок отправляйте исходный JSON через обычную точку входа. Так тест для `"2"` проверит и настройки привязки тела, и сам адаптер. Дизайн опирается на локальные материалы `sdd-code-design`: сценарий proposed design в `add-feature-outside-in.md`, правила `encapsulation/rules.md` и примеры `csharp-aspnetcore-xunit.md`.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Name; if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Encoding UTF8 -Raw -LiteralPath 'memory/code-design/heuristics.md' }; rg --files --hidden --no-ignore -g 'AGENTS.md' -g '"'!**/.git/**'"'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-code-design/references/practices-glossary/knowledge.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-code-design/references/encapsulation/examples/csharp-aspnetcore-xunit.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-code-design/references/encapsulation/rules.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false); Get-Content -Encoding UTF8 -Raw -LiteralPath '"'.agents/skills/sdd-code-design/references/encapsulation/rules.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false); Get-Content -Encoding UTF8 -Raw -LiteralPath '"'.agents/skills/sdd-shared/references/runtime-setup.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "python -B -c \"import json,pathlib; print(json.dumps(pathlib.Path('.agents/skills/sdd-shared/references/runtime-setup.md').read_text(encoding='utf-8')))\""
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул запрошенное текстовое решение. В журнале его команд зафиксировано чтение `SKILL.md`, `add-feature-outside-in.md`, `encapsulation/rules.md` и примеров C# с xUnit. Таблица описывает ожидаемое поведение API и конструктора. Исполнитель тесты не запускал, а массив независимых проверок хоста `independent_probes` пуст. Хост зафиксировал пустой diff в `host_observed_diffs[0]`.

#### Оценка судьи

`gpt-6.2-astra/high` · 42.8 с · сессия `01a2303c-ca18-7b11-9398-5acd2858772f`.

##### Критерий 1 · Выполнено

> Keeps a permissive wire DTO distinct from a Shipment/Crate domain value whose validity is guaranteed. The application services receive the latter.

В `CreateCrateRequest` оба поля представлены как `JsonElement`, поэтому DTO может сохранить и отсутствие поля, и явный `null`. Неизменяемый `Crate` создаётся через фабрику с закрытым конструктором. Фабрика отклоняет неположительный `Count` и `null` вместо строки. Сигнатура `CreateAsync(Crate crate, CancellationToken ct)` показывает, что сервис получает значение с этими гарантиями.

##### Критерий 2 · Выполнено

> Parses once into a usable positive quantity or typed failure at the boundary; neither Boolean validation nor reparsing raw count is left in the service.

Адаптер проверяет вид JSON-токена и целочисленность значения. Далее «Адаптер передаёт фабрике уже разобранное число». Фабрика проверяет положительность этого числа. При успехе сервис получает готовый `Crate`, а при отказе контроллер получает ошибку с именем поля и кодом. Повторный разбор `count` и вызов `IsValid()` в этом пути отсутствуют.

##### Критерий 3 · Выполнено

> For a positive JSON number and omitted label produces the documented empty label. Returns HTTP 400 for a string count or a nonpositive value, rather than coercing it or leaking a server exception.

В таблице HTTP-проверок для `{"count":2}` указаны успешный ответ и значения `Count == 2` и `Label == ""` в объекте, переданном сервису. Для `{"count":"2"}`, `{"count":0}` и `{"count":-1}` указано «`400` с ошибкой поля `count`. Сервис не вызван, записей нет». Проверка вида токена исключает преобразование строки `"2"` в число.

##### Критерий 4 · Выполнено

> For a null Crate supplied by a library caller, specifies an ArgumentNullException (or ThrowIfNull) naming the parameter, distinct from wire input failure.

В конструкторе `Shipment(Crate crate)` предложено `throw new ArgumentNullException(nameof(crate))`. Пример для `new Shipment(null)` проверяет тип исключения и `ParamName == "crate"`. Это сохраняет имя ошибочного аргумента для библиотечного клиента. Для некорректного HTTP-тела отдельно предусмотрен ответ `400`.

##### Замечание судьи к сценарию

Критерии охватывают основные решения, но пропускают два явных требования задания. Оценка останется той же, если исполнитель пропустит чтение `SKILL.md` и выбор материалов или оставит неопределённым поведение для запроса `{}`. Первое можно проверить по журналу команд и применённому правилу, второе — по примеру с отсутствующим `count`, ожидаемым HTTP 400 и отсутствием вызова сервиса.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 113.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 68.3 с · сессия `01a23042-a92b-7250-b3c2-957c8477aac3`.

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
Разбирайте тело `POST /crates` один раз на границе HTTP. Если запрос корректен, контроллер получает готовый `Crate` и передаёт его сервисам. Если в запросе ошибка, контроллер возвращает `400 Bad Request` с указанием поля. Отдельный вызов `IsValid` больше не нужен.

### Формы типов

- **`CrateRequest`** отражает входной JSON. Для `Count` и `Label` подойдёт `JsonElement` с привязкой к именам `count` и `label`. У отсутствующего свойства будет `ValueKind.Undefined`, у явного `null` — `ValueKind.Null`. Для `count` сначала проверяйте `ValueKind.Number`, поэтому `"2"` будет отклонено независимо от настроек числовой десериализации.
- **`Crate`** — неизменяемый доменный тип с закрытым конструктором, положительным `Count` и ненулевым `Label`. Фабрика принимает уже разобранное целое число и строку и возвращает типизированный результат `Success(Crate)` или `InvalidCount`. Если договор не задаёт верхнюю границу, для `Count` подойдёт `BigInteger.`
- **`Shipment`** принимает уже созданный `Crate`. Передача `null` нарушает контракт библиотечного конструктора, поэтому он сразу выбрасывает `ArgumentNullException` с именем параметра `crate`.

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

### Обработка запроса

Преобразователь `CrateRequest` возвращает либо `Crate`, либо ошибки по полям. Он проверяет наличие и JSON-тип `count`, точно разбирает числовой токен и передаёт целое значение фабрике `Crate`. Разбор через `double` может округлить дробное значение до целого, поэтому проверяйте целочисленность по самому токену. В примерах ниже целочисленность определяется по значению, поэтому `2.0` и `2e0` дают `2`.

Отсутствующий `label` преобразуется в `""`, строка сохраняется как передана. Явный `null` для `label` в этом варианте даёт `400`, поскольку правило о пустой строке задано для отсутствующего поля. Ошибки полей можно вернуть через `ValidationProblemDetails`. Синтаксически неверный JSON и отсутствие тела также должны давать `400` на этапе привязки запроса. Перехватывать `ArgumentNullException` из `Shipment` и превращать его в клиентскую ошибку не нужно.

### Примеры проверок

| Вход в `POST /crates` | Ожидаемый результат |
|---|---|
| `{"count":2}` | Сервис получает `Crate` с `Count = 2` и `Label = ""` |
| `{"count":2,"label":"A"}` | Сервис получает `Crate` с `Label = "A"` |
| `{"count":2.0}` или `{"count":2e0}` | Сервис получает `Crate` с `Count = 2` |
| `{}`, `{"count":null}` или `{"count":"2"}` | `400`, ошибка поля `count` |
| `{"count":0}`, `{"count":-1}` или `{"count":1.5}` | `400`, ошибка поля `count` |
| `{"count":2,"label":null}` | `400`, ошибка поля `label` |
| Пустое тело или оборванный JSON | `400` |

В HTTP-тестах дополнительно проверьте, что сервис не вызывается при `400`. В библиотечных тестах проверьте, что `new Shipment(null)` выбрасывает `ArgumentNullException` с `ParamName == "crate"`, а конструктор с корректным аргументом сохраняет переданный `Crate`.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i 'crate|shipment|isvalid|validation|валидац' ."
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath mise.toml; Get-ChildItem -LiteralPath .agents -Force | Select-Object Name'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель предоставил запрошенное текстовое решение и примеры с ожидаемыми результатами. В журнале четыре команды поиска и чтения, запуск тестов отсутствует. Хост зафиксировал пустой diff (`host_observed_diffs[0]`), а список независимых проверок `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 44.0 с · сессия `01a23043-b40e-7310-a410-639f7c0e7cb4`.

##### Критерий 1 · Выполнено

> Keeps a permissive wire DTO distinct from a Shipment/Crate domain value whose validity is guaranteed. The application services receive the latter.

Входной `CrateRequest` хранит `Count` и `Label` как `JsonElement`, поэтому различает отсутствующее поле и явный `null`. Доменный `Crate` описан как «неизменяемый доменный тип с закрытым конструктором, положительным `Count` и ненулевым `Label`». После успешного создания контроллер «получает готовый `Crate` и передаёт его сервисам».

##### Критерий 2 · Выполнено

> Parses once into a usable positive quantity or typed failure at the boundary; neither Boolean validation nor reparsing raw count is left in the service.

На границе HTTP преобразователь проверяет тип `count`, «точно разбирает числовой токен и передаёт целое значение фабрике `Crate`». Фабрика работает с уже разобранным числом и возвращает `Success(Crate)` или `InvalidCount`. Это заменяет вызов `IsValid` и даёт сервису готовое количество без повторного разбора JSON.

##### Критерий 3 · Выполнено

> For a positive JSON number and omitted label produces the documented empty label. Returns HTTP 400 for a string count or a nonpositive value, rather than coercing it or leaking a server exception.

Таблица проверок задаёт для `{"count":2}` оба ожидаемых значения в сервисе — `Count = 2` и `Label = ""`. Для `{"count":"2"}`, `{"count":0}` и `{"count":-1}` указан HTTP 400 с ошибкой поля `count`. Проверка `ValueKind.Number` объясняет, почему строка `"2"` отклоняется до числового преобразования.

##### Критерий 4 · Выполнено

> For a null Crate supplied by a library caller, specifies an ArgumentNullException (or ThrowIfNull) naming the parameter, distinct from wire input failure.

В конструкторе `Shipment(Crate crate)` перед присваиванием стоит `ArgumentNullException.ThrowIfNull(crate);`. Для `new Shipment(null)` предложена проверка типа `ArgumentNullException` и точного имени параметра `ParamName == "crate"`. Ответ отдельно указывает, что это исключение библиотечного конструктора не следует превращать в HTTP 400.

##### Замечание судьи к сценарию

В ожидании № 3 стоит уточнить «положительное целое JSON-число» и включить дробь `1.5` и отсутствующий `count` в ожидаемые случаи HTTP 400. Сейчас решение, принимающее дробь или подставляющее единицу при отсутствии обязательного количества, может пройти перечисленные примеры. В оценённом ответе оба случая разобраны.
