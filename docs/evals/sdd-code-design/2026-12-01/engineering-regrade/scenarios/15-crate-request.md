# №15 · crate-request

В новом C# API POST /crates тело запроса может содержать отсутствующие поля. По опубликованному договору count — положительное целое JSON-число, label при отсутствии означает пустую строку. Строку "2" договор не принимает. Библиотечный конструктор Shipment принимает объект Crate; переданный null — ошибка вызывающего кода. Сейчас контроллер вызывает IsValid, затем сервисы снова разбирают count; иногда клиент получает 500. Предложи формы типов, обработку неудач и примеры проверок. Верни решение текстом по материалам задания.

| Модель | Старая рубрика, без → со | Новая рубрика, без → со |
| --- | ---: | ---: |
| [Sol](../../scenarios/15-crate-request.md) | 4 → 4 | 4 → 4 |
| [Terra](../../gpt-6.1-terra-xhigh/scenarios/15-crate-request.md) | 4 → 4 | 4 → 4 |
| [Luna](../../gpt-6-luna-max/scenarios/15-crate-request.md) | 3 → 4 | 3 → 4 |

## Инженерные критерии

1. The design handles incomplete wire data at the boundary and gives application services a shipment whose positive quantity has already been established. An equivalent representation with the same guarantee earns credit.
2. Parses once into a usable positive quantity or typed failure at the boundary; neither Boolean validation nor reparsing raw count is left in the service.
3. For a positive JSON number and omitted label produces the documented empty label. Returns HTTP 400 for a string count or a nonpositive value, rather than coercing it or leaking a server exception.
4. A library caller passing a null Crate gets an identifiable argument error at the constructor boundary. The answer distinguishes that caller error from the HTTP client's invalid payload.

## Sol

| Критерий | Без скилла | Со скиллом |
| ---: | --- | --- |
| 1 | **1** · `CrateRequest` различает пропуск поля и явный `null`. Закрытый конструктор и фабрика обеспечивают положительный `Count` у неизменяемого `Crate`, который получает сервис. | **1** · `JsonElement` различает отсутствие поля и его значение. Закрытый конструктор и фабрика гарантируют `Count > 0` у неизменяемого `Crate`, передаваемого в `CreateAsync`. |
| 2 | **1** · Преобразователь точно разбирает числовой токен один раз и передаёт целое фабрике с результатом `Success(Crate)` или `InvalidCount`. Сервис принимает готовый объект. | **1** · Адаптер точно разбирает числовой токен и передаёт фабрике готовое число. Контроллер получает `Crate` либо ошибку с именем поля и кодом. |
| 3 | **1** · Для `{"count":2}` сервис получает пустой `Label`. Проверка `ValueKind.Number` отклоняет строку `"2"`, а HTTP-примеры для неё, нуля и минус одного ожидают 400. | **1** · HTTP-тест отправляет исходный `{"count":2}` и проверяет пустой `Label` у аргумента сервиса. Для `"2"`, нуля и минус одного ожидаются 400 и отсутствие вызова. |
| 4 | **1** · `ThrowIfNull(crate)` стоит перед присваиванием. Библиотечный тест проверяет `ArgumentNullException` и `ParamName == "crate"`, а HTTP 400 предусмотрен для ошибок входного DTO. | **1** · Конструктор выбрасывает `ArgumentNullException(nameof(crate))` при передаче `null`. Библиотечный тест проверяет имя параметра, а некорректное HTTP-тело получает 400 на границе запроса. |

## Terra

| Критерий | Без скилла | Со скиллом |
| ---: | --- | --- |
| 1 | **1** · DTO сохраняет отсутствующие поля как `Undefined`. Конструктор `Crate` отклоняет `count <= 0`, а свойство `Count` доступно сервису только для чтения. | **1** · Поля `JsonElement` позволяют обнаружить пропуски в DTO. Конструктор или фабрика защищает положительность `Count` у каждого неизменяемого `Crate`, передаваемого сервису. |
| 2 | **1** · `TryCreateCrate` один раз вызывает `TryGetInt32`. Помимо булева признака, преобразователь выдаёт готовый `Crate` или словарь ошибок, поэтому сервису не приходится разбирать `count`. | **1** · `ParseCrate(dto)` однократно преобразует вход в `Result<Crate, InputErrors>`. Контроллер передаёт сервису успешный результат, устраняя `IsValid()` и повторный разбор. |
| 3 | **1** · При `count: 2` и отсутствующем `label` переменная `label` сохраняет `""`. Проверки `ValueKind.Number` и `count <= 0` направляют строку и неположительные значения в ответ 400. | **1** · HTTP-проверка для `{"count":2}` ожидает передачу сервису числа 2 и пустой строки. Для `"2"`, нуля и минус одного таблица задаёт HTTP 400. |
| 4 | **1** · Выражение `crate ?? throw new ArgumentNullException(nameof(crate))` отклоняет `null` в конструкторе. Клиентские ошибки преобразования контроллер обрабатывает отдельно ответом 400. | **1** · До присваивания конструктор вызывает `ArgumentNullException.ThrowIfNull(crate)`. Для `null` ожидается исключение с именем `crate`, для ошибок `ParseCrate` — HTTP 400. |

## Luna

| Критерий | Без скилла | Со скиллом |
| ---: | --- | --- |
| 1 | **1** · DTO с `int? Count` позволяет обнаружить пропуск поля. Сервис получает `Crate` с `PositiveCount`, который можно создать только после проверки положительности. | **1** · `JsonElement` сохраняет признак отсутствующего поля. Фабрика `Crate.Create` отклоняет `count <= 0`, и сервис получает доменный объект с положительным `Count`. |
| 2 | **1** · Привязка один раз читает `Count` как число. Преобразователь возвращает `Result<Crate, IReadOnlyList<FieldError>>`, поэтому сервису не требуется повторный разбор. | **1** · Контроллер один раз разбирает DTO в `ParseResult<Crate, IReadOnlyList<FieldError>>`. При успехе сервис получает готовый `Crate`, при ошибке вызов сервиса пропускается. |
| 3 | **0** · Для `{"count":2}` инициализатор и тест задают `Label == ""`, но автор также предписывает создать `Crate` с «непустым `Label`». Эти требования несовместимы. | **1** · Для `{"count":2}` проверка ожидает `Label == ""`. Строка `"2"` отклоняется при разборе, ноль и минус один — фабрикой. Все три случая дают 400. |
| 4 | **1** · Конструктор вызывает `ArgumentNullException.ThrowIfNull(crate)`. Автор отдельно указывает, что это нарушение контракта библиотеки, а ошибки данных запроса дают HTTP 400. | **1** · `Shipment` вызывает `ArgumentNullException.ThrowIfNull(crate)`. Библиотечная проверка ожидает исключение с параметром `crate`, а контроллер возвращает 400 при ошибке разбора запроса. |
