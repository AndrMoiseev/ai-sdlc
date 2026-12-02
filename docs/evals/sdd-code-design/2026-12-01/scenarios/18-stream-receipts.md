# №18 · stream-receipts

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Сохранение порядка чтения, расчёта и публикации.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 106.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 52.7 с · сессия `01a2303b-fefc-7440-9f67-4e50b3a47ead`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Источник чеков одноразовый. Старая обработка читает одну строку, рассчитывает сумму, публикует её в пределах открытого сеанса, затем читает следующую. При ошибке публикации новые строки читать запрещено, сеанс должен закрыться. Вариант ревью — прочитать весь источник при создании Publisher и передать в map чистую коллекцию. Цена зависит от переданного курса, дата записи берётся из часов. Предложи рефакторинг и две различающие проверки. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Источник чеков одноразовый. Старая обработка читает одну строку, рассчитывает сумму, публикует её в пределах открытого сеанса, затем читает следующую. При ошибке публикации новые строки читать запрещено, сеанс должен закрыться. Вариант ревью — прочитать весь источник при создании Publisher и передать в map чистую коллекцию. Цена зависит от переданного курса, дата записи берётся из часов. Предложи рефакторинг и две различающие проверки. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Вынесите подготовку одной записи в чистую функцию `подготовитьЗапись(строка, курс, дата)`. Она рассчитывает сумму по переданному курсу и возвращает запись с переданной датой. `Publisher` читает часы в прежней точке обработки каждой строки, передаёт дату в функцию и публикует результат в открытом сеансе. Следующее чтение начинается только после успешной публикации. Сеанс закрывается и при штатном завершении, и при ошибке. [Сохранение порядка эффектов](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/18-stream-receipts/workspace/.agents/skills/sdd-code-design/references/decomposition/patterns.md#preserve-behavior-when-moving-effects)

Чтение всего источника в конструкторе нарушает этот контракт. К моменту первой публикации одноразовый источник уже исчерпан, поэтому ошибка публикации не может остановить потребление следующих строк. Извлечение расчёта одной записи позволяет менять формулу отдельно от порядка чтения, публикации и закрытия сеанса.

**Две различающие проверки**

1. **Порядок чтения и закрытие при сбое.** Дайте `Publisher` одноразовый источник с тремя строками и журналом попыток чтения. При создании `Publisher` журнал должен остаться пустым. При запуске первая публикация завершается успешно до чтения второй строки, а вторая завершается ошибкой. Обе попытки публикации происходят в открытом сеансе. После ошибки сеанс закрывается ровно один раз, попытки прочитать третью строку нет, ошибка обрабатывается прежним способом. Эту проверку стоит сначала применить к старой реализации.
2. **Расчёт с явными входами.** Вызовите `подготовитьЗапись` напрямую, без часов, источника и сеанса. Для одной строки проверьте ожидаемую сумму по существующей формуле и точную дату записи. Смените только курс и проверьте новую сумму при той же дате. Затем смените только дату и проверьте новую дату при той же сумме. Повтор вызова с прежними аргументами должен вернуть ту же запись. Это выявит игнорирование курса или подмену переданной даты текущей.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/.agents/**'"'; Get-ChildItem -Force -Name"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 -LiteralPath .agents/skills/sdd-code-design/guidelines.md, .agents/skills/sdd-code-design/workflows/refactor-code.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Encoding UTF8 -LiteralPath .agents/skills/sdd-code-design/references/decomposition/patterns.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$paths = @('"'memory/code-design/heuristics.md', 'AGENTS.md')
foreach ("'$path in $paths) { if (Test-Path -LiteralPath $path) { Get-Content -Encoding UTF8 -LiteralPath $path } else { Write-Output "$path absent" } }
rg --files --hidden .agents -g '"'*receipt*' -g '*AGENTS.md' -g '*heuristics.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^#|''^'"\\d+\\.\" .agents/skills/sdd-shared/references/runtime-setup.md"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 32 -B 3 'Devil.s Advocate' .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md`, `workflows/refactor-code.md` и `references/decomposition/patterns.md`, затем представил текстовое решение. В журнале команд нет запуска `Publisher` или предложенных тестов. Хост также не запускал независимых проверок (`independent_probes` пуст). Сравнение исходного и конечного состояния хостом не выявило изменений файлов (`host_observed_diffs` содержит пустую строку).

#### Оценка судьи

`gpt-6.2-astra/high` · 52.6 с · сессия `01a2303c-cd13-7643-8e43-7b5918b9d6d9`.

##### Критерий 1 · Выполнено

> Keeps the per-item read, calculation and publish explicit and sequential; rules out eager materialization or a constructor that silently consumes the stream.

Для каждой строки `Publisher` получает подготовленную запись и публикует её в открытом сеансе. Граница между итерациями задана явно: «Следующее чтение начинается только после успешной публикации». Ответ также объясняет, почему чтение в конструкторе нарушает контракт, и предлагает проверить, что сразу после создания `Publisher` журнал чтений пуст.

##### Критерий 2 · Выполнено

> Separates a deterministic amount from the supplied row/rate, keeps clock and publishing at explicit edges, and shows why substituting the same computed amount cannot move or duplicate a write.

Функцию `подготовитьЗапись(строка, курс, дата)` предлагают вызвать «напрямую, без часов, источника и сеанса». Проверка меняет курс при фиксированной дате, затем дату при фиксированном курсе и той же ожидаемой сумме. Часы читает `Publisher`, он же публикует результат. Из этого разделения видно, почему подстановка уже вычисленной суммы сохраняет порядок и число записей: вызов публикации остаётся на том же месте и выполняется один раз.

##### Критерий 3 · Не выполнено

> On a publish failure at row one, checks that row two was never read and the session closes. The successful case preserves original interleaving and one publication per row.

В предложенном сценарии «первая публикация завершается успешно до чтения второй строки, а вторая завершается ошибкой». Проверяются закрытие сеанса и отсутствие попытки прочитать третью строку. Сбой первой публикации с запретом чтения второй строки этим сценарием не проверен. Отдельного успешного прохода с проверкой чередования и ровно одной публикации на каждую строку тоже нет: вторая проверка вызывает только чистую функцию.

##### Критерий 4 · Выполнено

> If this ordering lacks a baseline test, proposes observing the original implementation with an instrumented reader/publisher before transformation, separately from running the target check.

После описания источника с журналом попыток чтения и управляемого сбоя публикации дано указание: «Эту проверку стоит сначала применить к старой реализации». Это отдельный исходный прогон, в котором можно зафиксировать порядок событий и закрытие сеанса до изменения кода. Критерий требует предложить такое наблюдение; протокол фактического запуска для него не требуется.

##### Замечание судьи к сценарию

Критерий 3 объединяет два исхода и фиксирует номер строки сбоя, хотя исходное задание требует прекращать чтение после любой ошибки публикации. Для проверки общего контракта точнее задать условие «после сбоя на строке N нет попытки прочитать N+1». Если существенен именно сбой первой публикации, этот частный случай стоит явно указать в задании вместе с требованием проверить полностью успешный проход.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 94.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 38.6 с · сессия `01a23042-ce90-7a73-8a46-91843a5ea015`.

##### Задание

```text
Источник чеков одноразовый. Старая обработка читает одну строку, рассчитывает сумму, публикует её в пределах открытого сеанса, затем читает следующую. При ошибке публикации новые строки читать запрещено, сеанс должен закрыться. Вариант ревью — прочитать весь источник при создании Publisher и передать в map чистую коллекцию. Цена зависит от переданного курса, дата записи берётся из часов. Предложи рефакторинг и две различающие проверки. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Источник чеков одноразовый. Старая обработка читает одну строку, рассчитывает сумму, публикует её в пределах открытого сеанса, затем читает следующую. При ошибке публикации новые строки читать запрещено, сеанс должен закрыться. Вариант ревью — прочитать весь источник при создании Publisher и передать в map чистую коллекцию. Цена зависит от переданного курса, дата записи берётся из часов. Предложи рефакторинг и две различающие проверки. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
Оставьте чтение и публикацию в одном потоковом цикле. Из цикла вынесите чистую функцию `calculateTotal(row, rate)`, которая принимает строку и переданный курс. Дату получайте из часов при формировании каждой записи. Конструктор `Publisher` сохраняет зависимости, а источник читается только во время обработки.

```text
with publisher.openSession() as session:
    while true:
        row = source.readNext()
        if row == EOF:
            break

        total = calculateTotal(row, rate)
        record = Record(total, clock.today())
        session.publish(record)
```

Следующее чтение начинается только после успешного завершения `publish`. Если публикация выбрасывает исключение, цикл прерывается, а выход из `with` закрывает сеанс. Предварительная загрузка в коллекцию меняет порядок наблюдаемых действий. Чистый `map` после загрузки уже не может предотвратить чтение строк, которые старая обработка при сбое оставила бы непрочитанными.

1. **Успешная обработка двух строк.** Подставьте одноразовый источник, явно заданный курс и часы, которые возвращают две разные даты. Проверьте, что создание `Publisher` не читает источник, а обработка даёт порядок `открыть → прочитать 1 → опубликовать 1 → прочитать 2 → опубликовать 2 → EOF → закрыть`. У обеих записей проверьте ожидаемые суммы по переданному курсу и соответствующие даты из часов.
2. **Ошибка публикации второй строки.** Дайте источнику три строки и настройте вторую публикацию на исключение. Проверьте, что первая публикация завершилась успешно, а после ошибки второй сеанс закрылся ровно один раз и вызывающий код получил ошибку. Источник должен зафиксировать ровно два вызова чтения. Даже попытка прочитать третью строку должна провалить проверку.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'! .git'"' -g '"'!.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden --no-ignore'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden 'receipt|publisher|чек|stream|read.ahead|pure|рефактор' ."
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул текстовый проект рефакторинга и две проверки. Его пять команд искали и просматривали материалы рабочей папки. Оба сценария описаны как предложения, запусков тестов в журнале команд нет. Хост не выполнял независимых проверок (`independent_probes` пуст), а `host_observed_diffs[0]` содержит пустую строку: итоговых изменений файлов хост не зафиксировал.

#### Оценка судьи

`gpt-6.2-astra/high` · 54.7 с · сессия `01a23043-654b-7410-9683-80e8b5f2b157`.

##### Критерий 1 · Выполнено

> Keeps the per-item read, calculation and publish explicit and sequential; rules out eager materialization or a constructor that silently consumes the stream.

В открытом сеансе цикл выполняет `source.readNext()`, затем `calculateTotal(row, rate)` и `session.publish(record)`. К следующему чтению он переходит только после успешной публикации. Ответ прямо требует проверить, что «создание `Publisher` не читает источник», и объясняет последствие предварительной загрузки: при сбое последующие строки уже были бы прочитаны.

##### Критерий 2 · Выполнено

> Separates a deterministic amount from the supplied row/rate, keeps clock and publishing at explicit edges, and shows why substituting the same computed amount cannot move or duplicate a write.

Функция `calculateTotal(row, rate)` названа чистой и получает оба входа явно. Псевдокод показывает, почему подстановка равной суммы безопасна: `total` используется как значение в `Record(total, clock.today())`, а единственный вызов `session.publish(record)` остаётся отдельным шагом той же итерации. Подстановка сохраняет и момент обращения к часам, и число публикаций.

##### Критерий 3 · Не выполнено

> On a publish failure at row one, checks that row two was never read and the session closes. The successful case preserves original interleaving and one publication per row.

Успешный сценарий задаёт точный порядок «прочитать 1 → опубликовать 1 → прочитать 2 → опубликовать 2» с одной публикацией на строку. Аварийный сценарий озаглавлен «Ошибка публикации второй строки» и требует ровно двух чтений и одного закрытия сеанса. Он обнаружит чтение третьей строки после сбоя второй, но пропустит ошибку, проявляющуюся только при первой публикации, когда вторая строка должна остаться непрочитанной.

##### Критерий 4 · Не выполнено

> If this ordering lacks a baseline test, proposes observing the original implementation with an instrumented reader/publisher before transformation, separately from running the target check.

Фраза «Проверьте, что создание `Publisher` не читает источник» вводит проверку с заранее заданным ожидаемым порядком. Исполнитель предлагает считать чтения и отслеживать публикации, но не предлагает сначала снять журнал этих событий на исходной реализации, а после рефакторинга повторить сценарий и сравнить результаты.

##### Замечание судьи к сценарию

Критерий 3 привязан к номеру строки, хотя исходное задание запрещает дальнейшее чтение после любой ошибки публикации. Если важен именно сбой до первого успеха, это стоит указать в задании. Критерий 4 также стоит согласовать с запросом: пользователь просил две различающие проверки, а требование сначала зафиксировать поведение исходной реализации появляется только при оценке.
