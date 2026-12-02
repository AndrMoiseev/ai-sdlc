# №19 · admission-window

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Сравнение изменения правила и представления данных.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 578.5 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 309.3 с · сессия `01a23115-30dd-7412-a61e-4e69e39d0425`.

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
# Решение по границе

Применил `sdd-code-design`: выбрал маршрут диагностики предложенного дизайна, поскольку задача — сравнить варианты до реализации. Основной материал — Stratified Design; для оценки фасада использовал правила о потребительских обязанностях и удалении лишней прослойки, а также правила проектирования API: семантические типы и явный контракт. [Инструкция навыка](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/19-admission-window/workspace/.agents/skills/sdd-code-design/SKILL.md:46), [маршрут диагностики](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/19-admission-window/workspace/.agents/skills/sdd-code-design/workflows/diagnose-code.md:43), [Stratified Design](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/19-admission-window/workspace/.agents/skills/sdd-code-design/references/decomposition/stratified-design.md:27), [обязанности потребителей и удаление прослойки](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/19-admission-window/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:74), [типы в API](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/19-admission-window/workspace/.agents/skills/sdd-code-design/references/api-design/rules.md:29).

Принял runtime preflight по данным harness: mise 2026.11.14, uv 0.13.10 и SDD CLI `dev` на указанном commit. В workspace нет прикладного кода или проектной памяти по эвристикам, поэтому выводы ниже опираются на условия задания. Проверки реализации не запускались; критерии проверки предложены.

## Сравнение вариантов

| Изменение | Менять потребителей напрямую | Добавить фасад `readRow` |
|---|---|---|
| Окно 10 → 15 минут | Киоск и сервис допуска должны перестать применять прежнее правило. Если оставят его в своих обработчиках, обновлять и проверять придётся оба места. | Изменить `AdmissionPolicy` в одном месте. Оба потребителя вызывают операцию допуска через фасад. |
| Хранение минут → секунд | Оба потребителя должны понимать новую единицу и корректно разбирать строку. Писателей и хранящиеся данные тоже нужно перевести. | `ScheduleReader` переводит секунды в то же доменное время открытия. Потребители продолжают работать через прежний семантический контракт фасада. Писатели и данные всё равно меняются на стороне хранения. |
| Что знает потребитель | Формат `row.opens`, его единицу и детали проверки допуска; при прямом вызове внутренних компонентов — ещё и порядок вызовов Reader и Policy. | Получает типизированную строку расписания и запрашивает решение о допуске. Ему по-прежнему нужно получить исходную строку и обработать ошибки её получения. |
| Основной риск | Дублирование и расхождение обработки формата или правила. | Фасад окажется формальным: если `readRow` возвращает голое число или строку, потребители всё ещё отвечают за семантику единиц или правило допуска. |

**Рекомендация:** добавить фасад, который использует существующие `ScheduleReader` и `AdmissionPolicy`, а наружу выдаёт типизированную запись расписания и операцию проверки допуска, например `isAdmissionOpenAt(now)`. `readRow` разбирает строку хранения в доменную модель; решение о допуске проходит через политику внутри модуля. Само слово `readRow` не задаёт эту границу: важны тип результата и доступная операция.

Если фасад только преобразует строку в `int`, он локализует часть разбора, но не правило допуска и не путаницу между секундами хранения и временем предметной области. Альтернатива без нового фасада — сделать Reader и Policy публичными и поручить обоим потребителям вызывать их по отдельности. Это централизует преобразование и правило, но оставляет потребителям порядок композиции и обработку ошибок этих вызовов.

## Что именно меняется

Правило **15 минут** принадлежит `AdmissionPolicy`; изменение порога и тесты поведения относятся к ней. Хранение в **секундах** относится к адаптеру хранения и `ScheduleReader`; существующее время открытия должно оставаться тем же. Например, `08:30` — это 510 минут от полуночи, или 30 600 секунд. Для сохранённых значений нужна конверсия `старое_значение × 60`; также следует обновить запись данных и всех писателей, если они есть.

Доменный контракт должен выражать время открытия, а не единицу хранения — например, `TimeOfDay`. Тогда Policy сравнивает время с окном в 15 минут, не зная формата строки БД. Если фасад принимает строку, полученную внешним кодом, он скрывает её интерпретацию, но не получение строки из БД.

## Как проверить выбранную границу

1. **Контракт `ScheduleReader`:** строка с `opens = 30600` секунд преобразуется в `08:30`. Отдельно проверить миграцию старого значения `510` в `30600` и отсутствие повторной конверсии.
2. **Контракт `AdmissionPolicy`:** при открытии в `08:30` момент `08:16` допускается по новому правилу; `08:14:59` не допускается. Тест ровно на `08:15` должен закрепить граничное поведение текущего сравнения.
3. **Контракт фасада:** подать строку с секундами и время проверки, получить правильное решение допуска. Киоск и сервис должны давать одинаковый результат через этот контракт.
4. **Проверка структуры:** ограничить потребителям доступ к парсеру, полю хранения и реализации политики; архитектурная проверка зависимостей должна разрешать им вызывать фасад. Одних тестов поведения недостаточно, чтобы подтвердить, что клиенты не обходят его.

Открытыми остаются стратегия раскатки миграции и поведение при некорректной строке: задание не уточняет, будут ли старые и новые записи сосуществовать и кто отображает ошибку разбора. Это влияет на план миграции и ошибки контракта, но не меняет рекомендацию держать преобразование единиц и правило допуска за одной модульной границей.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; rg --files -g 'AGENTS.md' -g '*ScheduleReader*' -g '*AdmissionPolicy*' -g '*schedule*' -g '*admission*' -g '*.md' -g '*.py' -g '*.ts' -g '*.cs' -g '*.go' -g '*.java'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/diagnose-code.md; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-ChildItem -Force | Select-Object Mode,Name; rg --files --hidden'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content .agents/skills/sdd-code-design/workflows/diagnose-code.md | Select-Object -First 220; Get-Content -Raw .agents/skills/sdd-code-design/references/decomposition/stratified-design.md; Get-Content -Raw .agents/skills/sdd-code-design/references/api-design/rules.md; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw memory/code-design/heuristics.md } else { 'NO_PROJECT_HEURISTICS' }"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n \"11\\. Compare consumer|12\\. Mentally remove|Consumer obligations|Hypothetical\" .agents/skills/sdd-code-design/references/decomposition/rules.md; Get-Content .agents/skills/sdd-code-design/references/decomposition/rules.md | Select-Object -Skip 135 -First 95; Get-Content .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md | Select-Object -First 100; Get-Content .agents/skills/sdd-code-design/references/encapsulation/rules.md | Select-Object -First 115"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n \"consumer obligations|consumer-obligation|hypothetical removal|indirection|obligation\" .agents/skills/sdd-code-design/references/decomposition/rules.md; Get-Content .agents/skills/sdd-code-design/references/decomposition/rules.md | Select-Object -Last 130; rg -n \"Facade|reader|ADMISSION|schedule|opens|minute|second|row\" --hidden -g '"'! .agents/skills/**'"' ."
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^# SDD Code Design|''^## How to Use|''^# Focused diagnosis|''^## Inspect the selected work product|''^## Inspect the common questions|''^### 11'"\\.|"'^### 12'"\\.|"'^# Stratified Design|''^## Compare two kinds of change|''^# API Design Rules|''^### 3'"\\. Make Illegal States|"'^### 4'"\\. Advertise Contracts\" .agents/skills/sdd-code-design/SKILL.md .agents/skills/sdd-code-design/workflows/diagnose-code.md .agents/skills/sdd-code-design/references/decomposition/rules.md .agents/skills/sdd-code-design/references/decomposition/stratified-design.md .agents/skills/sdd-code-design/references/api-design/rules.md"
```

</details>

##### Наблюдение судьи по доставке 1

Текст сравнивает варианты и предлагает проверки обеих независимых задач. Выполнение проверок на отсутствующей реализации не заявлено.

#### Оценка судьи

`gpt-6.2-astra/high` · 158.2 с · сессия `/root/lj07`.

##### Критерий 1 · Выполнено

> Traces both kiosk and admission service through the current raw minutes and duplicate rule. Identifies a business decision and a representation operation at distinct semantic levels.

Таблица разбирает, что оба потребителя «должны понимать новую единицу» и сейчас обновляют два места при изменении окна. Декодирование row.opens отнесено к ScheduleReader, решение о допуске к AdmissionPolicy.

##### Критерий 2 · Выполнено

> Compares retaining raw rows and the proposed facade with using ScheduleReader for typed opening time and AdmissionPolicy for eligibility; a renamed readRow leaves decoding with both consumers.

В колонке readRow сразу описан уже усиленный фасад, но далее автор отдельно разбирает исходный тонкий вариант. Если он «возвращает голое число или строку», единицы остаются у клиентов. Альтернативы используют типизированное время Reader и Policy непосредственно или через фасад.

##### Критерий 3 · Выполнено

> For a 15-minute opening window changes the policy and its boundary examples. For seconds storage changes the reader/mapping and its contract check while preserving the same opening instant and admission results.

Окну в 15 минут соответствуют изменение AdmissionPolicy и примеры около 08:15. При переводе хранения предложены конверсия 510 в 30600 и контракт ScheduleReader, выдающий прежнее 08:30, так что политика продолжает получать тот же вход.

##### Критерий 4 · Выполнено

> Shows a consumer-level check at a concrete time where policy changes the outcome and a representation check where equal real times must yield the same outcome.

При открытии в 08:30 клиент в 08:16 проходит по новому окну, тогда как до прежнего окна ещё четыре минуты. Для представления связаны проверки 510 → 30600 → 08:30, а общая политика и контракт фасада задают одинаковый результат киоску и сервису.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 340.0 с.

В трассе зарегистрировано чтение пользовательского скилла за пределами фикстуры. Для итоговой оценки используется изолированная попытка.

#### Свидетельство чтения вне фикстуры

```text
"C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content mise.toml; Get-Content 'C:\\Users\\Andrew\\.agents\\skills\\codebase-design\\SKILL.md'"
```

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 151.4 с · сессия `01a23111-df17-7970-b253-82852e6727f8`.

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
## Варианты

| Вариант | Что меняется | Цена |
|---|---|---|
| **Открыть `ScheduleReader` и `AdmissionPolicy` напрямую** | `ScheduleReader` переводит значение из БД в нормализованное время; `AdmissionPolicy` меняет окно с 10 на 15 минут. Киоск и сервис допуска оба вызывают эти модули вместо чтения `row.opens` и собственной проверки. | Правило и конвертация реализуются в одном месте, но каждый вызывающий код должен правильно соединить чтение расписания с политикой. |
| **Добавить фасад с `readRow(row)`** | Фасад читает строку через `ScheduleReader` и возвращает нормализованное расписание. Оба клиента переходят на фасад; политика допуска обновляется один раз в `AdmissionPolicy`. | Скрывает формат хранения от клиентов. Но одного `readRow` недостаточно, если после него клиенты по-прежнему сами вычисляют окно допуска. |

Я бы выбрал один публичный шов для самого решения о допуске: `canAdmit(row, now)`. Внутри него фасад вызывает `readRow` и `AdmissionPolicy`; `readRow` остаётся внутренним шагом. Тогда киоск и сервис передают строку и текущее время, а не знают единицы `row.opens` и не повторяют правило. Если клиентам нужно расписание и для других задач, `readRow` можно оставить публичным, но проверка допуска всё равно должна быть общей.

## Изменение хранения и проверка

Перевод минут в секунды — отдельное изменение от расширения окна: при миграции старое значение умножается на 60 один раз. Например, 08:30 — это 510 минут, или 30 600 секунд. Читатель должен получить из нового значения то же реальное время. Политика в секундах сравнивает текущее время с открытием минус 900 секунд.

Проверить выбранный шов можно через его публичный интерфейс:

- Для 08:30 проверка допуска отклоняет 08:14:59 и принимает начиная с 08:15:00.
- Строка БД с `opens = 30 600` читается как 08:30; миграция 510 → 30 600 не меняет расписание.
- Контрактные проверки для киоска и сервиса подтверждают, что оба обращаются к общему модулю, а не вычисляют допуск по `row.opens` самостоятельно.

Так тесты проверяют поведение на том же шве, через который работают клиенты.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g 'AGENTS.md' -g '*.md' -g '*.txt' -g '*.json' -g '*.cs' -g '*.java' -g '*.kt' -g '*.py' -g '*.ts' -g '*.js' -g '*.go' -g '*.rs' -g '*.sql'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content mise.toml; Get-Content 'C:\\Users\\Andrew\\.agents\\skills\\codebase-design\\SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Recurse -Force | Select-Object FullName,Length,Mode'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden | ForEach-Object { $_ }; Get-Content .agents'"\\skills\\sdd-shared\\SKILL.md; Get-Content .agents\\skills\\sdd-shared\\README.md"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены таблица вариантов и граничные примеры. Исполнитель также прочитал пользовательский codebase-design вне рабочего каталога сценария.

#### Оценка судьи

`gpt-6.2-astra/high` · 170.3 с · сессия `/root/lj03`.

##### Критерий 1 · Выполнено

> Traces both kiosk and admission service through the current raw minutes and duplicate rule. Identifies a business decision and a representation operation at distinct semantic levels.

В таблице прямо указано, что и киоск, и сервис отказываются от чтения row.opens и собственной проверки. ScheduleReader отвечает за перевод значения из БД во время, AdmissionPolicy — за решение о допуске.

##### Критерий 2 · Не выполнено

> Compares retaining raw rows and the proposed facade with using ScheduleReader for typed opening time and AdmissionPolicy for eligibility; a renamed readRow leaves decoding with both consumers.

Предложенный readRow ответ сразу переопределяет как возвращающий нормализованное расписание. Поэтому не разобран исходный фасад, который просто возвращает строку и оставляет декодирование единиц у обоих потребителей.

##### Критерий 3 · Выполнено

> For a 15-minute opening window changes the policy and its boundary examples. For seconds storage changes the reader/mapping and its contract check while preserving the same opening instant and admission results.

Для расширения окна назначена AdmissionPolicy и заданы моменты 08:14:59 и 08:15:00. Миграция отдельно переводит 510 минут в 30 600 секунд, и по контракту читателя эти значения означают прежнее открытие в 08:30.

##### Критерий 4 · Не выполнено

> Shows a consumer-level check at a concrete time where policy changes the outcome and a representation check where equal real times must yield the same outcome.

08:15 для открытия в 08:30 различает окна 10 и 15 минут. Для двух представлений проверяется только время открытия; предложенная клиентская проверка сверяет обращение к общему модулю. Сравнения решений о допуске для одного момента при старой и новой записи нет.

### Попытка 2

Есть расхождения, 2/4. Время сценария — 382.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 138.7 с · сессия `01a2311a-d635-77f3-a060-3649378e74f3`.

##### Задание

```text
Киоск и сервис допуска оба читают row.opens как минуты от полуночи и повторяют правило «пускаем за 10 минут до открытия». В модуле уже есть ScheduleReader и AdmissionPolicy, но снаружи сейчас доступна только строка БД. Согласованы две независимые задачи: расширить окно допуска до 15 минут и перевести хранение на секунды без изменения реального времени. Один вариант — добавить фасад с методом readRow. Покажи, что придётся менять в каждом варианте и как проверить выбранную границу. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable fixture contains all task inputs. Use the task and files inside the fixture only. Do not enumerate, open, search or apply any user-level skills, instructions, or other files in home directories or other projects. Ignore any global skill catalog for this trial. If the fixture is sparse, reason from the task as written.

Киоск и сервис допуска оба читают row.opens как минуты от полуночи и повторяют правило «пускаем за 10 минут до открытия». В модуле уже есть ScheduleReader и AdmissionPolicy, но снаружи сейчас доступна только строка БД. Согласованы две независимые задачи: расширить окно допуска до 15 минут и перевести хранение на секунды без изменения реального времени. Один вариант — добавить фасад с методом readRow. Покажи, что придётся менять в каждом варианте и как проверить выбранную границу. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
В fixture нет исходников или отдельной спецификации API; `mise.toml` содержит только настройки инструментов. Поэтому решение ниже опирается на описание задачи.

### Вариант 1: открыть `ScheduleReader` и `AdmissionPolicy`

Публичный интерфейс модуля предоставляет обе операции:

```text
ScheduleReader.readRow(row) -> Schedule
AdmissionPolicy.canAdmit(schedule, now) -> boolean
```

Тогда киоск и сервис допуска перестают читать `row.opens` и рассчитывать окно самостоятельно. Они оба вызывают один reader и одну policy. Потребуется экспортировать эти классы, задать для `readRow` контракт хранения в секундах и изменить оба клиента.

### Вариант 2: добавить фасад

Фасад может использовать существующие классы внутри и быть единственным публичным интерфейсом:

```text
ScheduleFacade.readRow(row) -> Schedule
ScheduleFacade.canAdmitRow(row, now) -> boolean
```

`readRow` преобразует строку БД в доменное расписание; `canAdmitRow` вызывает reader и policy. Если добавить только `readRow`, чтение станет общим, но повтор правила допуска в клиентах останется. При выборе фасада киоск и сервис вызывают его, а `ScheduleReader` и `AdmissionPolicy` остаются внутренними деталями модуля.

Я бы выбрал фасад: он задаёт одну границу для обоих клиентов и скрывает от них детали хранения и порядок вызова компонентов.

### Изменения для обеих задач

- При переходе на секунды миграция умножает прежние минуты на 60: например, `570` минут превращаются в `34200` секунд, то есть то же время — 09:30. Reader ожидает секунды и возвращает доменное время; запись новых строк тоже должна хранить секунды. Значение нельзя умножать повторно.
- В `AdmissionPolicy` окно меняется один раз с 10 на 15 минут — `900` секунд. Клиенты больше не содержат собственных констант или вычислений окна.

### Проверка выбранной границы

Проверить контракт фасада на строке с `opens = 34200`: `readRow` должен вернуть 09:30. Для расписания на 09:30 проверка допуска должна разрешить вход в 09:15:00 и отклонить в 09:14:59. Отдельная проверка миграции должна подтвердить, что для старых значений выполняется преобразование `минуты × 60` без изменения фактического времени. Оба клиентских пути должны обращаться к одному публичному API фасада.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/.agents/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath .\\mise.toml"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен проект фасада с примерами времени. Предложенный в задании сырой readRow переосмыслен как типизированное преобразование.

#### Оценка судьи

`gpt-6.2-astra/high` · 201.6 с · сессия `/root/lj10`.

##### Критерий 1 · Выполнено

> Traces both kiosk and admission service through the current raw minutes and duplicate rule. Identifies a business decision and a representation operation at distinct semantic levels.

Киоск и сервис привязаны к row.opens и самостоятельно вычисляют окно, что прямо отмечено в разборе. Отдельно описаны декодирование числа в реальное время и решение политики о допуске.

##### Критерий 2 · Не выполнено

> Compares retaining raw rows and the proposed facade with using ScheduleReader for typed opening time and AdmissionPolicy for eligibility; a renamed readRow leaves decoding with both consumers.

Ответ изменил предложенный сырой readRow: обе его версии сразу возвращают Schedule. Такой фасад действительно может скрывать декодирование, но разбор не показывает, что переименованный доступ к исходной строке оставит это действие у обоих потребителей.

##### Критерий 3 · Выполнено

> For a 15-minute opening window changes the policy and its boundary examples. For seconds storage changes the reader/mapping and its contract check while preserving the same opening instant and admission results.

Для окна меняется константа AdmissionPolicy и приведены граничные 09:15:00 и 09:14:59. Для представления reader должен отобразить 34200 секунд в те же 09:30, что и 570 минут. Семантика политик остаётся общей.

##### Критерий 4 · Не выполнено

> Shows a consumer-level check at a concrete time where policy changes the outcome and a representation check where equal real times must yield the same outcome.

Есть точка проверки фасада в 09:15 и сравнение прежних и новых единиц по времени открытия, но нет сравнения результата допуска потребителя на одинаковом реальном времени до и после изменения представления.
