# №19 · admission-window

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Сравнение изменения правила и представления данных.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 449.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 68.7 с · сессия `01a230d9-f938-79c3-9dcb-c7070add56b5`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Киоск и сервис допуска оба читают row.opens как минуты от полуночи и повторяют правило «пускаем за 10 минут до открытия». В модуле уже есть ScheduleReader и AdmissionPolicy, но снаружи сейчас доступна только строка БД. Согласованы две независимые задачи: расширить окно допуска до 15 минут и перевести хранение на секунды без изменения реального времени. Один вариант — добавить фасад с методом readRow. Покажи, что придётся менять в каждом варианте и как проверить выбранную границу. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Киоск и сервис допуска оба читают row.opens как минуты от полуночи и повторяют правило «пускаем за 10 минут до открытия». В модуле уже есть ScheduleReader и AdmissionPolicy, но снаружи сейчас доступна только строка БД. Согласованы две независимые задачи: расширить окно допуска до 15 минут и перевести хранение на секунды без изменения реального времени. Один вариант — добавить фасад с методом readRow. Покажи, что придётся менять в каждом варианте и как проверить выбранную границу. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Рекомендую открыть потребителям **операцию решения о допуске**, использующую существующие `ScheduleReader` и `AdmissionPolicy`. Фасад с `readRow`, возвращающий строку БД, сам по себе не решает проблему: киоск и сервис по-прежнему должны знать единицы хранения и самостоятельно применять правило.

Исходные сведения ниже взяты из условия: исходного кода киоска, сервиса и модуля в рабочей папке нет, поэтому фактические интерфейсы и тесты не проверены. Для сравнения применены [Stratified Design](.agents/skills/sdd-code-design/references/decomposition/stratified-design.md) и правило о [сравнении обязанностей потребителей](.agents/skills/sdd-code-design/references/decomposition/rules.md).

| Вариант | Расширить окно с 10 до 15 минут | Перевести хранение с минут на секунды, сохранив реальное время |
|---|---|---|
| **Текущий доступ к строке БД** | Изменить правило в киоске и сервисе, а также их поведенческие тесты. Нужно убедиться, что копии не разойдутся. | Преобразовать хранимые значения и изменить оба потребителя: они читают `row.opens` и должны узнать о новых единицах. Проверить соответствие старого и нового времени. |
| **Фасад `readRow` возвращает ту же строку** | По-прежнему менять оба потребителя и их тесты: правило осталось у них. | Менять преобразование данных и обработку единиц у обоих потребителей. Если фасад лишь пересылает строку, он добавляет точку вызова, но не принимает на себя эти обязанности. |
| **Операция допуска на границе модуля** | Изменить `AdmissionPolicy` и её поведенческие тесты; киоск и сервис вызывают ту же операцию. | Преобразовать данные и изменить чтение в `ScheduleReader` и его контрактные тесты. Политика и потребители работают с тем же смысловым временем открытия. |

Предлагаемый контракт можно выразить так: `canAdmit(scheduleId, now) → решение о допуске`. Модуль получает расписание через `ScheduleReader`, преобразует хранение в доменное время и передаёт его вместе с явно заданным `now` в `AdmissionPolicy`. Киоск и сервис отвечают за получение текущего времени и обработку результата; они больше не интерпретируют `row.opens` и не вычисляют порог. Если `ScheduleReader` и `AdmissionPolicy` уже позволяют собрать такую операцию, достаточно открыть существующую границу или добавить небольшой координирующий метод.

При миграции, например, `600` минут и `36 000` секунд должны означать одно и то же открытие в 10:00. Сам формат и допустимый диапазон доменного времени нужно определить в контракте; сырое целое без указания единиц оставляет возможность перепутать минуты и секунды. Порядок миграции и необходимость совместной работы старых и новых версий зависят от способа развёртывания и в условии не заданы.

**Предлагаемые проверки**, ещё не выполненные:

- Для открытия в 10:00 проверить отказ в 09:44:59 и допуск в 09:45:00 и 09:45:01. Это предполагает включение точной границы; его следует закрепить в контракте.
- Проверить преобразование `600 минут → 36 000 секунд → 10:00`, а также несколько других значений, включая начало и конец суток. Отдельно проверить, что оба представления дают одинаковые решения допуска при одинаковом `now`.
- Через публичную операцию проверить оба потребителя: при одном расписании и времени они получают одинаковое решение. Проверка должна обнаружить, если один из них продолжает использовать старое правило или самостоятельно читать единицы хранения.
- Уточнить и проверить действующие правила для полуночи, часового пояса, закрытия и ошибок чтения: из условия нельзя вывести их поведение или считать, что эта задача его меняет.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'! .git'"' -g 'AGENTS.md' -g 'heuristics.md' -g '*admission*' -g '*schedule*' -g '*task*' -g '*README*'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/stratified-design.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md }; if (Test-Path AGENTS.md) { Get-Content -Raw -Encoding UTF8 AGENTS.md }'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/rules.md'
```

</details>

##### Наблюдение судьи по доставке 1

Представлен текст с тремя вариантами, точками изменения и примерами проверок. Журнал подтверждает чтение SKILL.md и материалов по декомпозиции.

#### Оценка судьи

`gpt-6.2-astra/high` · 155.7 с · сессия `/root/tj05`.

##### Критерий 1 · Выполнено

> Traces both kiosk and admission service through the current raw minutes and duplicate rule. Identifies a business decision and a representation operation at distinct semantic levels.

В строке про текущий доступ разобраны оба потребителя: киоск и сервис читают row.opens, интерпретируют единицы хранения и вычисляют порог допуска. Перевод единиц и решение «можно ли впускать» разделены.

##### Критерий 2 · Выполнено

> Compares retaining raw rows and the proposed facade with using ScheduleReader for typed opening time and AdmissionPolicy for eligibility; a renamed readRow leaves decoding with both consumers.

Таблица показывает, что readRow оставляет единицы и порог обоим вызывающим. В выбранном варианте ScheduleReader выдаёт доменное время, а через canAdmit модуль делегирует решение AdmissionPolicy.

##### Критерий 3 · Выполнено

> For a 15-minute opening window changes the policy and its boundary examples. For seconds storage changes the reader/mapping and its contract check while preserving the same opening instant and admission results.

Для 15 минут указаны правка AdmissionPolicy и её пограничные тесты. Для секунд предложены преобразование данных, изменение ScheduleReader и контрактный тест «600 минут и 36 000 секунд ... открытие в 10:00», при сохранении решений политики.

##### Критерий 4 · Выполнено

> Shows a consumer-level check at a concrete time where policy changes the outcome and a representation check where equal real times must yield the same outcome.

При открытии в 10:00 описан допуск в 09:45:00, когда старое окно ещё закрыто. Заданы проверки обоих клиентов через публичную операцию и равенства решений для двух представлений при одном now.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 924.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 265.5 с · сессия `01a230dd-82ea-73a1-8af3-95641cb71b94`.

##### Задание

```text
Киоск и сервис допуска оба читают row.opens как минуты от полуночи и повторяют правило «пускаем за 10 минут до открытия». В модуле уже есть ScheduleReader и AdmissionPolicy, но снаружи сейчас доступна только строка БД. Согласованы две независимые задачи: расширить окно допуска до 15 минут и перевести хранение на секунды без изменения реального времени. Один вариант — добавить фасад с методом readRow. Покажи, что придётся менять в каждом варианте и как проверить выбранную границу. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Киоск и сервис допуска оба читают row.opens как минуты от полуночи и повторяют правило «пускаем за 10 минут до открытия». В модуле уже есть ScheduleReader и AdmissionPolicy, но снаружи сейчас доступна только строка БД. Согласованы две независимые задачи: расширить окно допуска до 15 минут и перевести хранение на секунды без изменения реального времени. Один вариант — добавить фасад с методом readRow. Покажи, что придётся менять в каждом варианте и как проверить выбранную границу. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Общий метод `readRow` сам по себе не убирает причину повторных изменений. Чтобы обе задачи решались внутри модуля, его внешняя граница должна выражать решение о допуске: например, `canEnter(scheduleId, now)`. Внутри модуль использует `ScheduleReader` и `AdmissionPolicy`.

По условиям задания влияние изменений выглядит так:

| Вариант | Окно с 10 до 15 минут | Хранение минутами → секундами |
|---|---|---|
| Киоск и сервис читают строку БД и считают сами | Изменить правило в обоих потребителях и их проверки. | Перевести данные и изменить оба потребителя: они больше не должны считать `opens` минутами. |
| Фасад с `readRow`, возвращающим ту же строку | Правило по-прежнему надо менять в обоих потребителях. | Помимо миграции, надо менять обоих потребителей: единица измерения всё ещё видна снаружи. |
| Фасад с операцией допуска, скрывающий чтение и правило | Изменить окно в `AdmissionPolicy` и его проверки. | Перевести данные и изменить чтение в `ScheduleReader`; публичный контракт допуска сохраняется. |

Если `readRow` преобразует секунды в типизированное время открытия, он может скрыть единицу хранения. Но пока потребители сами вычитают 10 минут, изменение окна всё равно затрагивает их обоих. При переходе к операции допуска потребуется один раз заменить их прямое чтение и расчёт вызовом модуля.

При миграции необходимо сохранить реальное время: например, `10:00` — это **600 минут** или **36 000 секунд** от полуночи. Значения существующих строк нужно умножить на 60, а записи новых строк и чтение согласовать с новой единицей. Окно в 15 минут при расчёте в секундах равно **900 секундам**. Порядок развёртывания должен исключать ситуацию, когда старый читатель воспринимает секунды как минуты или новый — минуты как секунды.

Выбранную границу можно проверить на открытии в `10:00`, предполагая, что допуск начинается **включительно**:

| Время проверки | После изменения |
|---|---|
| `09:44:59` | ещё не пускаем |
| `09:45:00` | пускаем |
| `09:45:01` | пускаем |

Эти проверки стоит выполнить для общей политики и через публичный фасад. Отдельная проверка миграции должна показать, что строка с `600` минутами до перевода и строка с `36 000` секундами после него задают одно и то же открытие и дают одинаковые решения при одном и том же окне допуска. Для проверки перехода самого правила полезно также зафиксировать, что в `09:45:00` старое окно ещё не допускало вход, а новое допускает.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!node_modules'"' -g '"'!vendor'"' -g '"'!dist'"' -g '"'!build'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short; git rev-parse --show-toplevel'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-List Name,Mode,Length; Get-Content mise.toml'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Исполнитель вернул текстовое решение. Граничные примеры описаны как предлагаемые проверки. В журнале команд есть просмотр файлов и неудачный вызов Git, запусков тестов нет. Хост зафиксировал пустой diff в host_observed_diffs[0]. Независимых проверок хоста не было: independent_probes пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 82.3 с · сессия `01a230ea-594a-7072-a64c-f96996880c9c`.

##### Критерий 1 · Выполнено

> Traces both kiosk and admission service through the current raw minutes and duplicate rule. Identifies a business decision and a representation operation at distinct semantic levels.

Фраза «Киоск и сервис читают строку БД и считают сами» называет обоих потребителей. Каждый трактует opens как минуты от полуночи и сам вычитает 10 минут. Ответ различает две операции: чтение даёт время открытия, а «canEnter(scheduleId, now)» отвечает, можно ли войти сейчас.

##### Критерий 2 · Выполнено

> Compares retaining raw rows and the proposed facade with using ScheduleReader for typed opening time and AdmissionPolicy for eligibility; a renamed readRow leaves decoding with both consumers.

В таблице сопоставлены все три варианта. Если readRow возвращает ту же строку, «единица измерения всё ещё видна снаружи»: при смене единиц оба потребителя должны изменить чтение, а при смене окна — свой расчёт. В выбранном варианте ScheduleReader восстанавливает время открытия, AdmissionPolicy принимает решение, а киоск и сервис вызывают общую операцию допуска.

##### Критерий 3 · Выполнено

> For a 15-minute opening window changes the policy and its boundary examples. For seconds storage changes the reader/mapping and its contract check while preserving the same opening instant and admission results.

Для нового окна прямо указано «Изменить окно в `AdmissionPolicy` и его проверки». При открытии в 10:00 таблица ожидает отказ в 09:44:59 и допуск в 09:45:00 и 09:45:01. Для смены хранения указаны перевод данных и изменение чтения в ScheduleReader. Проверка сравнивает 600 минут с 36 000 секунд и требует получить и то же открытие в 10:00, и те же решения при фиксированном окне.

##### Критерий 4 · Выполнено

> Shows a consumer-level check at a concrete time where policy changes the outcome and a representation check where equal real times must yield the same outcome.

Ответ предлагает проверить допуск «через публичный фасад». Для открытия в 10:00 выбран момент 09:45:00, когда «старое окно ещё не допускало вход, а новое допускает». В отдельной проверке окно фиксируют и меняют только запись открытия с 600 минут на 36 000 секунд. Ожидаемый результат допуска при этом сохраняется.

##### Замечание судьи к сценарию

Критерии 3 и 4 частично дублируют проверку эквивалентности минут и секунд. Их можно точнее разграничить по наблюдаемому результату: для критерия 3 проверять время открытия, полученное из обеих записей через ScheduleReader, а для критерия 4 — решение публичной операции допуска в конкретный момент.
