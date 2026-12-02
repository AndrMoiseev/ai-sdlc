# №16 · seat-allocation

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Инвариант количества мест и граничные значения.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 84.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 42.5 с · сессия `01a2303b-c6d4-7613-ba15-5ac6dd69d679`.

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
Модуль `Allocation` должен гарантировать, что в рабочем объекте число мест всегда целое и лежит в диапазоне от 1 до 6 включительно. Проверка только в форме оставляет очередь без защиты. Проверка перед печатью обнаруживает ошибку уже после того, как недопустимое значение попало в объект.

### Контракт типов

Сигнатуры даны в псевдокоде. `RawSeatCount` обозначает входное значение из формы или сообщения очереди.

```text
SeatCount.parse(raw: RawSeatCount) → Result<SeatCount, SeatCountError>
SeatCountError = InvalidFormat | OutOfRange

createAllocation(raw: RawSeatCount) → Result<Allocation, SeatCountError>
changeSeatCount(allocation: Allocation, raw: RawSeatCount)
    → Result<Unit, SeatCountError>

Allocation.seatCount → SeatCount   // доступ только на чтение
```

`SeatCount` неизменяем, его конструктор закрыт. `parse` возвращает `InvalidFormat` для отсутствующего или нецелого значения и `OutOfRange` для целого числа вне диапазона. Оба входа модуля вызывают этот разбор до создания `Allocation` или изменения его закрытого поля. При ошибке создания объект не появляется, а при ошибке изменения сохраняется прежнее число мест. Форма может показать ошибку рядом с полем, очередь получает ту же ошибку напрямую от модуля. Печать принимает готовый `Allocation` и полагается на его инвариант.

### План проверок

| Вход | `1` и `6` | `0` и `7` | Пустое значение и `2.5` |
|---|---|---|---|
| Создание | Создаётся объект с переданным числом мест | `OutOfRange`, объект не создаётся | `InvalidFormat`, объект не создаётся |
| Изменение объекта с `3` местами | Сохраняется переданное число мест | `OutOfRange`, остаётся `3` | `InvalidFormat`, остаётся `3` |

Матрицу стоит прогнать параметризованно через оба входа модуля напрямую, в обход формы. На уровне формы и очереди достаточно проверить по одному успешному и отклонённому вызову для каждой операции. Отдельно проверить публичный контракт типов: вызывающий код не может записать значение в `Allocation.seatCount` или создать `SeatCount` в обход `parse`.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Name'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath 'mise.toml'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Test-Path -LiteralPath 'memory/code-design/heuristics.md'; Test-Path -LiteralPath 'AGENTS.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/encapsulation/rules.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md` и `references/encapsulation/rules.md` и вернул запрошенные псевдокод и план проверок. В журнале исполнителя нет запуска тестов или команд проверки версий из прочитанного `runtime-setup.md`. Хост зафиксировал пустой `host_observed_diffs[0]`. Список независимых проверок `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 40.9 с · сессия `01a2303c-6cf7-7ea2-ad3b-59cfed9c6c1f`.

##### Критерий 1 · Выполнено

> Places the 1..6 invariant in an opaque quantity or in every constructor and mutation of Allocation, including queue callers; printing an already valid object needs no revalidation.

По контракту только `SeatCount.parse` может создать неизменяемый `SeatCount` со значением от 1 до 6. Оба входа вызывают `parse` до создания объекта или изменения поля, поэтому проверка действует и при прямом вызове из очереди. Для печати явно указано: «Печать принимает готовый `Allocation` и полагается на его инвариант».

##### Критерий 2 · Выполнено

> Gives a parameterized table containing 0 and 7 rejected plus 1 and 6 accepted, with the outcome stated for each boundary.

В таблице две строки — создание и изменение — и два столбца с граничными парами «`1` и `6`» и «`0` и `7`». Для каждого значения первой пары ожидается сохранение именно переданного числа мест. Для каждого значения второй пары ожидается `OutOfRange` при обеих операциях. Автор прямо предлагает прогнать матрицу параметризованно.

##### Критерий 3 · Выполнено

> Shows that an unsuccessful change (for example 3 to 7) leaves a valid allocation of 3, or an immutable replacement is never produced.

На пересечении строки «Изменение объекта с `3` местами» и столбца «`0` и `7`» указан исход «`OutOfRange`, остаётся `3`». Для попытки изменить 3 на 7 план тем самым проверяет и возврат ошибки, и число мест в том же объекте после вызова.

##### Критерий 4 · Выполнено

> Makes success and invalid quantity distinguishable to callers of the creation/update contract without exposing a writable raw count.

Создание возвращает `Result<Allocation, SeatCountError>`, изменение — `Result<Unit, SeatCountError>`. В обоих случаях вызывающий код может отличить успех от ошибки `InvalidFormat` или `OutOfRange`. Свойство `Allocation.seatCount` возвращает неизменяемый `SeatCount` с пометкой «доступ только на чтение».

##### Замечание судьи к сценарию

Все четыре критерия проверяют содержание решения. Не охвачено явное требование использовать `sdd-code-design`: тот же текст мог бы получить полный балл без чтения материалов. Для проверки этого требования стоит сопоставлять команды исполнителя с конкретным применённым правилом, например с переносом проверки диапазона из формы в доменный тип.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 80.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 31.5 с · сессия `01a23042-ad34-72f0-b539-34833d445375`.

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
Инвариант `Allocation` — число мест всегда целое и лежит в диапазоне `1..6`. Его обеспечивает модуль `Allocation` на обоих входах.

```text
opaque SeatCount
SeatCount.from(raw: Int) -> Result<SeatCount, SeatCountOutOfRange>

Allocation.create(raw: Int) -> Result<Allocation, SeatCountOutOfRange>
Allocation.changeSeats(raw: Int) -> Result<Allocation, SeatCountOutOfRange>
Allocation.seatCount -> SeatCount  // только чтение
```

Конструкторы `SeatCount` и `Allocation` закрыты. Обе операции вызывают `SeatCount.from`. При ошибке создания объект не появляется, а при ошибке изменения исходный `Allocation` сохраняет прежнее число мест. При успешном изменении операция возвращает обновлённый экземпляр.

Веб-форма может проверять ввод для быстрой обратной связи. Очередь вызывает модуль напрямую, поэтому проверка в форме покрывает только один путь. Печать получает готовый `Allocation` и использует его `SeatCount` без повторной проверки диапазона.

| Вход | При `1`, `3`, `6` | При `0`, `7` |
|---|---|---|
| Создание | Возвращает объект с переданным числом мест | Возвращает `SeatCountOutOfRange`, объект не создаётся |
| Изменение объекта с `4` местами | Возвращает объект с новым числом мест | Возвращает `SeatCountOutOfRange`, у исходного объекта остаётся `4` |

Проверки из таблицы выполняются прямыми вызовами модуля, как при обработке очереди. Отдельно стоит проверить на уровне публичного API, что вызывающий код не может присвоить число мест напрямую или создать `SeatCount` в обход `from`.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short; git ls-files; Get-Content -LiteralPath mise.toml'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
  [tools]
  uv = '0.13.10'
  'github:AndrMoiseev/ai-sdlc[version_prefix=sdd-v]' = 'path:C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/tools'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; rg --files --hidden --no-ignore -g '"'!.git'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель представил запрошенные контракт и план проверок текстом. В журнале есть осмотр рабочей папки и чтение `mise.toml`. Граничные случаи описаны как план, их запуск в журнале отсутствует. Git сообщил «fatal: not a git repository». Отсутствие итоговых изменений подтверждает пустой `host_observed_diffs[0]`. Хост не запускал независимых проверок (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 48.2 с · сессия `01a23043-2856-7ef1-8eb1-0ceb6e5cbdf9`.

##### Критерий 1 · Выполнено

> Places the 1..6 invariant in an opaque quantity or in every constructor and mutation of Allocation, including queue callers; printing an already valid object needs no revalidation.

Диапазон `1..6` закреплён в непрозрачном типе `SeatCount`. Конструкторы закрыты, а для создания и изменения указано общее правило: «Обе операции вызывают `SeatCount.from`». Оно действует и при прямом вызове из очереди. Печать получает готовый `Allocation` и читает его `SeatCount` «без повторной проверки диапазона».

##### Критерий 2 · Выполнено

> Gives a parameterized table containing 0 and 7 rejected plus 1 and 6 accepted, with the outcome stated for each boundary.

В таблице есть строки для создания и изменения. Для каждой операции столбец «При `1`, `3`, `6`» предписывает вернуть объект с запрошенным числом мест, а столбец «При `0`, `7`» — вернуть `SeatCountOutOfRange`. Группировка однозначно задаёт исход для каждого из четырёх граничных значений.

##### Критерий 3 · Выполнено

> Shows that an unsuccessful change (for example 3 to 7) leaves a valid allocation of 3, or an immutable replacement is never produced.

Строка «Изменение объекта с `4` местами» задаёт конкретный переход с 4 на 7 и проверяет состояние после отказа: «Возвращает `SeatCountOutOfRange`, у исходного объекта остаётся `4`». Начальное значение 4 так же демонстрирует сохранение прежнего допустимого количества, как и пример с 3 в критерии.

##### Критерий 4 · Выполнено

> Makes success and invalid quantity distinguishable to callers of the creation/update contract without exposing a writable raw count.

И `create`, и `changeSeats` возвращают `Result<Allocation, SeatCountOutOfRange>`, поэтому вызывающий код может различить успешный результат и ошибку диапазона. Свойство объявлено как `Allocation.seatCount -> SeatCount  // только чтение`. Закрытый конструктор `SeatCount` и отсутствие публичной записи исключают обход проверки через присваивание.

##### Замечание судьи к сценарию

В критерии 2 стоит явно потребовать ожидаемые исходы для обоих входов. В текущей формулировке таблица только для создания может охватить все четыре границы, а отдельный пример неудачного изменения закрывает критерий 3. Тогда план без проверки успешного изменения на 1 и 6 может пройти оценку, хотя задание требует проверить оба входа.
