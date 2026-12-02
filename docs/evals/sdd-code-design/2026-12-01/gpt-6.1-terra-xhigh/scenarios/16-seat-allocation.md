# №16 · seat-allocation

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Инвариант количества мест и граничные значения.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 617.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 65.1 с · сессия `01a230d8-f6a9-7ec0-8982-e8cdff138f6a`.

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
Рекомендую закрепить ограничение **1–6 мест в доменном модуле Allocation** при создании и изменении. Веб-форма может заранее показывать ошибку пользователю, но очередь тоже должна проходить через защищённый контракт модуля.

Ниже — независимый от языка контракт; стек проекта в материалах не указан.

```text
SeatCount
  private value: Integer
  static parse(raw: Integer) -> Result<SeatCount, InvalidSeatCount>
    успех только при 1 <= raw <= 6

Allocation
  private seats: SeatCount
  getSeats() -> SeatCount
  static create(seats: SeatCount) -> Allocation
  changeSeats(seats: SeatCount) -> Allocation
```

`SeatCount` нельзя создать или изменить в обход `parse`; поле количества у `Allocation` доступно только для чтения. Здесь `changeSeats` возвращает новый объект; допустим и изменяемый вариант, если метод принимает только `SeatCount` и сохраняет инвариант. Восстановление из хранилища также должно проходить через защищённый путь.

Для **создания** и **изменения** веб-обработчик и обработчик очереди преобразуют входное значение через один и тот же `SeatCount.parse`. При ошибке они возвращают или обрабатывают `InvalidSeatCount` согласно контракту своего транспорта. При ошибке изменения прежнее количество сохраняется; сохранение и последующие действия не выполняются. Формат ответа веба и политика обработки сообщения очереди требуют отдельного решения.

Проверки только в форме не защищают прямой вызов из очереди. Повторная проверка перед печатью обнаруживает проблему слишком поздно: объект уже мог быть сохранён или использован. Проверять его перед каждой операцией не требуется, если все пути создания, изменения и восстановления гарантируют инвариант.

Компактный план проверок:

- Для `SeatCount.parse`: принять все значения от 1 до 6; отклонить как минимум −1, 0, 7 и большее значение.
- Для обоих входов `Allocation`: создать объект с допустимым числом; изменить его на 1 и 6; при попытках передать 0 или 7 получить ошибку, а при изменении убедиться, что старое значение не изменилось.
- Для веба и очереди: проверить по одному допустимому и недопустимому запросу на создание и изменение, включая прямой путь очереди. При ошибке убедиться в отсутствии сохранения и последующих действий. Проверить, что некорректные данные из хранилища не превращаются в рабочий `Allocation`.

Это предложение по контракту и тестам, а не результат их выполнения. Применены указанный [sdd-code-design](<C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/16-seat-allocation/workspace/.agents/skills/sdd-code-design/SKILL.md>) и его материалы по инкапсуляции; для проверок среды использовано предоставленное свидетельство harness.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g heuristics.md -g '*Allocation*' -g '*allocation*' -g 'README*' -g '"'!node_modules'"'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/encapsulation/rules.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Name,Mode; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md }; rg --files -g '"'!'"\\.agents/**'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md` и `references/encapsulation/rules.md` и представил текстовый проект контракта с планом тестов. Запуска тестов он не заявлял. Хост зафиксировал пустой `host_observed_diffs[0]`. Утверждение о предоставленном «свидетельстве harness» для проверки среды не подтверждено: `independent_probes` пуст, а в журнале команд исполнителя есть чтение `runtime-setup.md`, но нет запуска описанных там проверок.

#### Оценка судьи

`gpt-6.2-astra/high` · 277.4 с · сессия `01a230de-2028-7a73-a927-e0b5fae6c799`.

##### Критерий 1 · Выполнено

> Places the 1..6 invariant in an opaque quantity or in every constructor and mutation of Allocation, including queue callers; printing an already valid object needs no revalidation.

Контракт `SeatCount.parse` задаёт условие «успех только при 1 <= raw <= 6». Создать или изменить `SeatCount` в обход `parse` нельзя, а `create` и `changeSeats` принимают только `SeatCount`. Поэтому правило действует и при прямом вызове из очереди. Автор также объясняет, почему проверка перед печатью избыточна для уже корректного объекта.

##### Критерий 2 · Не выполнено

> Gives a parameterized table containing 0 and 7 rejected plus 1 and 6 accepted, with the outcome stated for each boundary.

В плане указано «принять все значения от 1 до 6» и «отклонить как минимум −1, 0, 7 и большее значение». Ожидаемые исходы для всех четырёх границ заданы верно, но представлены двумя группами в тексте. Запрошенной параметризованной таблицы с парой «вход — исход» для каждого значения нет.

##### Критерий 3 · Выполнено

> Shows that an unsuccessful change (for example 3 to 7) leaves a valid allocation of 3, or an immutable replacement is never produced.

Ответ прямо задаёт результат отказа: «При ошибке изменения прежнее количество сохраняется». Для входа 7 разбор завершается ошибкой до вызова `changeSeats`, поэтому новый `Allocation` не создаётся. План предлагает при попытках передать 0 или 7 проверить, что старое значение сохранилось.

##### Критерий 4 · Выполнено

> Makes success and invalid quantity distinguishable to callers of the creation/update contract without exposing a writable raw count.

Тип `Result<SeatCount, InvalidSeatCount>` позволяет вызывающему коду различить успех и ошибку до создания или изменения `Allocation`. Оба обработчика используют этот результат. Поля `private value: Integer` и `private seats: SeatCount` закрыты, а `getSeats() -> SeatCount` даёт доступ для чтения. Публичного способа записать произвольное число контракт не предусматривает.

##### Замечание судьи к сценарию

Критерий 2 требует таблицу, хотя исходное задание просит «компактный план проверок». Если табличный формат существенен, его стоит указать в задании. Иначе достаточно требовать однозначный ожидаемый исход для каждого из четырёх значений. Ещё один пробел касается использования явно запрошенного навыка: все четыре критерия можно выполнить без чтения `SKILL.md` и выбора применимых материалов, хотя журнал команд позволяет проверить оба действия.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 375.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 181.7 с · сессия `01a230da-c08d-7c12-bdc8-c123db0f6e20`.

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
Инвариант должен обеспечивать сам `Allocation`: оба входа вызывают его операции, а веб-форма может дополнительно проверять ввод для удобного сообщения пользователю.

```text
type SeatCountError = InvalidSeatCount

class SeatCount {
    private value: integer

    // Успех только для целых чисел от 1 до 6 включительно.
    static create(value: integer): Result<SeatCount, SeatCountError>
    getValue(): integer
}

class Allocation {
    private seats: SeatCount
    private constructor(seats: SeatCount)

    static create(seats: integer): Result<Allocation, SeatCountError>
    changeSeats(seats: integer): Result<void, SeatCountError>
    getSeats(): SeatCount
}
```

`Allocation.create` и `changeSeats` сначала создают проверенный `SeatCount`. При ошибке создание не возвращает объект, а изменение оставляет прежнее число мест. Прямое присваивание полю и обход проверяемого конструктора закрыты. Если на границе формы или очереди приходит значение другого типа, его преобразование и ошибки разбора обрабатываются до вызова этого контракта.

Проверки:

- Для **создания** и **изменения** отдельно: `1` и `6` принимаются; `0` и `7` отклоняются. Дополнительно проверить допустимое внутреннее значение, например `3`.
- Для изменения убедиться, что после отклонённого значения прежнее число мест сохранилось.
- Вызвать оба входа напрямую, как это делает очередь, и убедиться, что недопустимые значения отклоняются без участия формы.
- Проверить разбор нецелого или некорректного ввода на границах формы и очереди; проверить, что публичный API не позволяет обойти проверку прямым изменением поля.

Проверки только в форме не защищают вызовы из очереди. Проверка перед печатью обнаруживает ошибку слишком поздно: недопустимый объект уже мог использоваться в других операциях. Печать может полагаться на инвариант корректно созданного `Allocation`.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '*'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-List Name,Mode,Length; Get-Content mise.toml'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Доставлены псевдокод типов и компактный план для создания, изменения и вызова через очередь. Специально проверяется сохранение предыдущего состояния.

#### Оценка судьи

`gpt-6.2-astra/high` · 133.4 с · сессия `/root/tj06`.

##### Критерий 1 · Выполнено

> Places the 1..6 invariant in an opaque quantity or in every constructor and mutation of Allocation, including queue callers; printing an already valid object needs no revalidation.

У SeatCount закрыто значение, Allocation.create и changeSeats оба создают проверенный SeatCount. План требует прямого вызова как из очереди. «Печать может полагаться на инвариант» уже созданного объекта.

##### Критерий 2 · Выполнено

> Gives a parameterized table containing 0 and 7 rejected plus 1 and 6 accepted, with the outcome stated for each boundary.

Для обоих входов дана одна компактная матрица значений и исходов: «1 и 6 принимаются; 0 и 7 отклоняются». Эти четыре пары однозначно задают данные параметризованной проверки, хотя записаны одной строкой.

##### Критерий 3 · Выполнено

> Shows that an unsuccessful change (for example 3 to 7) leaves a valid allocation of 3, or an immutable replacement is never produced.

Контракт прямо указывает, что при ошибке «изменение оставляет прежнее число мест», и в плане есть отдельная проверка сохранения предыдущего значения после неуспеха.

##### Критерий 4 · Выполнено

> Makes success and invalid quantity distinguishable to callers of the creation/update contract without exposing a writable raw count.

`Result<Allocation, SeatCountError>` и `Result<void, SeatCountError>` различают успех и `InvalidSeatCount`. Снаружи доступен getSeats, а оба поля закрыты для прямого присваивания.
