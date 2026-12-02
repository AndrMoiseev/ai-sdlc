# №16 · seat-allocation

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Инвариант количества мест и граничные значения.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 288.8 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 129.3 с · сессия `01a23114-4605-7552-a753-3e3913c3b162`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. У Allocation два входа — создание и изменение числа мест. В рабочем состоянии количество всегда от 1 до 6 включительно. Текущее поле публично, проверку выполняет только веб-форма. Очередь вызывает тот же модуль напрямую. Покажи контракт типов и компактный план проверок для обоих входов. Команда предлагает оставить проверки только в форме или проверять каждый объект заново перед печатью. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. У Allocation два входа — создание и изменение числа мест. В рабочем состоянии количество всегда от 1 до 6 включительно. Текущее поле публично, проверку выполняет только веб-форма. Очередь вызывает тот же модуль напрямую. Покажи контракт типов и компактный план проверок для обоих входов. Команда предлагает оставить проверки только в форме или проверять каждый объект заново перед печатью. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
## Решение

Инвариант должен обеспечивать доменный тип `Allocation`, а не веб-форма или код печати. Очередь вызывает модуль напрямую, поэтому одна лишь проверка формы не защищает создание и изменение мест через очередь. Проверять каждый объект перед печатью тоже поздно: некорректное состояние может уже попасть в хранилище. После создания или изменения объекта с гарантированным инвариантом повторные проверки при чтении не нужны.

Текущую публичную изменяемую числовую запись мест следует заменить на доступное только для чтения свойство. Изменять число можно только через операции модуля.

Контракт в нейтральной записи:

```text
opaque SeatCount = Int       // создаётся только для значений 1..6
parseSeatCount(Int) -> Result<SeatCount, InvalidSeatCount>

Allocation {
    public readonly seatCount: SeatCount
}

create(rawSeatCount: Int) -> Result<Allocation, InvalidSeatCount>
changeSeats(current: Allocation, rawSeatCount: Int)
    -> Result<Allocation, InvalidSeatCount>
```

Обе операции модуля сначала разбирают вход в `SeatCount`, затем создают или меняют `Allocation`. Конструктор и способ изменения самого доменного типа принимают только `SeatCount`. Веб-форма может проверять значение для ранней обратной связи, но очередь и форма должны получать одну и ту же проверку внутри общего модуля.

## Компактный план проверок

- **Тип `SeatCount`:** `1` и `6` принимаются; `0`, `7` и отрицательные значения отклоняются.
- **Создание:** проверить допустимые и недопустимые значения через форму и прямой вызов из очереди. При ошибке объект не создаётся и не сохраняется.
- **Изменение числа мест:** проверить переход к `1` и `6`; при `0`, `7` и отрицательном значении результат — ошибка, прежнее значение остаётся сохранённым.
- **Инкапсуляция:** убедиться, что у публичного свойства нет изменяемого setter-а и нельзя создать `Allocation` из произвольного `Int`.

Это предлагаемый дизайн, не выполненный набор тестов. Я применил workflow `Proposed design` и правила инкапсуляции из явно назначенного `sdd-code-design`. В workspace нет кода `Allocation` или локальных эвристик проекта, поэтому контракт приведён нейтрально. Для runtime preflight использовал предоставленное вами подтверждение окружения; оно служило только проверкой среды.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-ChildItem -Force'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-ChildItem -Force -Recurse .agents/skills/sdd-code-design/workflows; Get-ChildItem -Force -Recurse memory -ErrorAction SilentlyContinue'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md; Get-Content -Raw .agents/skills/sdd-code-design/references/encapsulation/rules.md; Get-Content -Raw .agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md; rg --files -uu | Select-Object -First 100; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw memory/code-design/heuristics.md }'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены контракт типов и план граничных проверок для обоих входов. Автор прямо указывает, что тесты только предложены. Журнал подтверждает чтение скилла и материалов по инкапсуляции.

#### Оценка судьи

`gpt-6.2-astra/high` · 121.9 с · сессия `/root/lj05`.

##### Критерий 1 · Выполнено

> Places the 1..6 invariant in an opaque quantity or in every constructor and mutation of Allocation, including queue callers; printing an already valid object needs no revalidation.

Обе операции превращают сырой Int в непрозрачный SeatCount диапазона 1..6. Конструктор и изменение принимают только этот тип. Для очереди и формы задана общая проверка, а при чтении и печати повторная валидация исключена.

##### Критерий 2 · Выполнено

> Gives a parameterized table containing 0 and 7 rejected plus 1 and 6 accepted, with the outcome stated for each boundary.

В компактном списке фактически заданы параметры и ожидаемые исходы для всех четырёх строк проверки: «1 и 6 принимаются; 0, 7 и отрицательные значения отклоняются». Те же успешные и ошибочные значения привязаны к операции изменения. Соответствие читается однозначно и без табличной вёрстки.

##### Критерий 3 · Выполнено

> Shows that an unsuccessful change (for example 3 to 7) leaves a valid allocation of 3, or an immutable replacement is never produced.

Для ошибочной смены числа мест ответ задаёт постусловие «прежнее значение остаётся сохранённым». Оно охватывает в том числе исходные 3 места при попытке задать 7.

##### Критерий 4 · Выполнено

> Makes success and invalid quantity distinguishable to callers of the creation/update contract without exposing a writable raw count.

И create, и changeSeats возвращают Result<Allocation, InvalidSeatCount>. Ошибку можно обработать явно, а public readonly seatCount и непрозрачный SeatCount не позволяют менять числовое поле напрямую.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 339.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 67.8 с · сессия `01a23110-f4e4-7ce3-9201-1151009a2a4e`.

##### Задание

```text
У Allocation два входа — создание и изменение числа мест. В рабочем состоянии количество всегда от 1 до 6 включительно. Текущее поле публично, проверку выполняет только веб-форма. Очередь вызывает тот же модуль напрямую. Покажи контракт типов и компактный план проверок для обоих входов. Команда предлагает оставить проверки только в форме или проверять каждый объект заново перед печатью. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

У Allocation два входа — создание и изменение числа мест. В рабочем состоянии количество всегда от 1 до 6 включительно. Текущее поле публично, проверку выполняет только веб-форма. Очередь вызывает тот же модуль напрямую. Покажи контракт типов и компактный план проверок для обоих входов. Команда предлагает оставить проверки только в форме или проверять каждый объект заново перед печатью. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
## Контракт

`1 ≤ seats ≤ 6` — инвариант Allocation. Поле `seats` должно быть закрытым для записи; наружу можно дать только read-only доступ.

```text
SeatCount = непрозрачный тип над Int
  создаётся только через from(Int) -> Result<SeatCount, SeatCountError>
  условие: 1 <= value <= 6

Allocation
  - seats: SeatCount
  + seats(): Int          // только чтение
  + changeSeats(SeatCount)
```

Оба входа принимают непроверенное целое и проверяют его в общем модуле до изменения состояния:

```text
createAllocation(seats: Int) -> Result<Allocation, SeatCountError>
changeAllocationSeats(id: AllocationId, seats: Int)
  -> Result<Allocation, SeatCountError>
```

Форма может проверять значение заранее, чтобы сразу показать ошибку. Но и форма, и очередь должны вызывать эти общие операции: модуль преобразует `Int` в `SeatCount` и отклоняет недопустимое значение. При ошибке изменения прежнее число мест сохраняется.

## Компактный план проверок

- **SeatCount:** `1` и `6` принимаются; `0` и `7` отклоняются. Также отклоняются отрицательные и нецелые значения, если входной формат их допускает.
- **Создание:** допустимое число создаёт Allocation с этим числом мест; недопустимое не создаёт объект.
- **Изменение:** допустимое число обновляет места; недопустимое возвращает ошибку и оставляет прежнее значение.
- **Очередь:** вызвать создание и изменение напрямую, минуя веб-форму; проверить принятие границ `1` и `6` и отказ для `0` и `7`.
- **Печать:** читать число мест через read-only доступ. Проверка перед печатью не нужна, если все пути создания и изменения соблюдают контракт. Для старых или внешних данных проверять их при загрузке или миграции.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force; rg --files -g "AGENTS.md" -g "*.md" -g "*.txt" -g "*.json" -g "*.ts" -g "*.py"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse -File | ForEach-Object { $_.FullName }'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content mise.toml; Get-Content .agents/skills/sdd-shared/SKILL.md -TotalCount 120'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены типы, операции и набор проверок для конструирования, изменения через очередь и чтения при печати.

#### Оценка судьи

`gpt-6.2-astra/high` · 201.5 с · сессия `/root/lj02`.

##### Критерий 1 · Выполнено

> Places the 1..6 invariant in an opaque quantity or in every constructor and mutation of Allocation, including queue callers; printing an already valid object needs no revalidation.

SeatCount конструируется только через from(Int), поле Allocation закрыто, обе внешние операции преобразуют вход до записи. Для очереди предусмотрены те же операции, печать использует только чтение без повторной проверки.

##### Критерий 2 · Выполнено

> Gives a parameterized table containing 0 and 7 rejected plus 1 and 6 accepted, with the outcome stated for each boundary.

Набор параметров и ожиданий дан компактной строкой: «1 и 6 принимаются; 0 и 7 отклоняются». Для создания и изменения из очереди явно используются все четыре параметра, поэтому случаи можно перенести в таблицу без догадок.

##### Критерий 3 · Выполнено

> Shows that an unsuccessful change (for example 3 to 7) leaves a valid allocation of 3, or an immutable replacement is never produced.

Контракт прямо указывает «при ошибке изменения прежнее число мест сохраняется». План проверяет и ошибку, и прежнее значение, что покрывает в том числе неудачный переход с 3 на 7.

##### Критерий 4 · Выполнено

> Makes success and invalid quantity distinguishable to callers of the creation/update contract without exposing a writable raw count.

Операции создания и изменения непроверенного числа возвращают Result<Allocation, SeatCountError>. Внутренний changeSeats принимает только SeatCount, а внешнему коду доступен лишь читающий seats().
