# №18 · stream-receipts

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Сохранение порядка чтения, расчёта и публикации.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 554.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 65.9 с · сессия `01a230d8-f70a-79b1-849d-e9936034e646`.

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

````text
Предлагаю оставить потоковую обработку в `Publisher`, а расчёт для одной строки вынести в чистую функцию. Вариант ревью с чтением всего источника при создании `Publisher` нарушает требование: если публикация первой записи завершится ошибкой, последующие строки уже будут прочитаны.

```text
publish(source, rate, clock):
    открыть сеанс
    в пределах сеанса:
        пока источник возвращает следующую строку:
            date = clock.считать()          // в прежний момент обработки
            запись = calculate(строка, rate, date)
            сеанс.publish(запись)           // завершить до чтения следующей строки
    закрыть сеанс и при ошибке тоже

calculate(строка, rate, date):
    вычислить сумму и сформировать запись
    только из переданных значений
```

Оболочка владеет одноразовым источником, часами и сеансом; чистая функция — правилом расчёта. Курс и считанная дата передаются явно. Точный момент чтения часов и существующие правила расчёта нужно сохранить по исходной реализации: в условии они не уточнены. Гарантированное закрытие сеанса следует обеспечить конструкцией вроде `try/finally`, сохранив существующее поведение ошибок.

Для сравнения, оставить прежнюю конструкцию — допустимо, но правило цены останется связано с обработкой потока. Предложенное извлечение позволяет менять и проверять расчёт отдельно; его цена — явная передача курса и даты оболочкой. Перед внедрением стоит зафиксировать поведение исходной реализации, особенно момент чтения часов.

Две различающие проверки:

1. **Порядок, ошибка и закрытие.** Одноразовый источник фиксирует каждое чтение и содержит как минимум две строки. Публикация первой записи выбрасывает ошибку. Проверить, что вторая строка не запрошена, сеанс закрыт, а ошибка обработана согласно исходному контракту. Эта проверка отвергает предварительную материализацию и продолжение после ошибки.
2. **Чистый расчёт.** Для одной и той же строки передать известные курсы и даты, выбрать ожидаемые суммы по действующему правилу и проверить, что сумма меняется согласно курсу, а дата записи равна переданной. Повторный вызов с теми же аргументами должен дать тот же результат; функция не должна читать часы или источник. Конкретную формулу и значения ожидаемых сумм нужно взять из исходной реализации, поскольку они в задании не заданы.

Это предложение по материалам явно вызванного `sdd-code-design`: [сценарий рефакторинга](<C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/18-stream-receipts/workspace/.agents/skills/sdd-code-design/workflows/refactor-code.md>) и [сохранение порядка эффектов](<C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/18-stream-receipts/workspace/.agents/skills/sdd-code-design/references/decomposition/patterns.md>). Проверки предложены, но не запускались; описание исходного поведения взято из условия.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path '.agents/skills/sdd-code-design/guidelines.md') { Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/guidelines.md' } else { Write-Output 'NOT FOUND: .agents/skills/sdd-code-design/guidelines.md' }"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path '.agents/skills/sdd-shared/references/runtime-setup.md') { Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-shared/references/runtime-setup.md' } else { Write-Output 'NOT FOUND: .agents/skills/sdd-shared/references/runtime-setup.md' }"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path '.agents/skills/sdd-code-design/workflows/refactor-code.md') { Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/workflows/refactor-code.md' } else { Write-Output 'NOT FOUND: .agents/skills/sdd-code-design/workflows/refactor-code.md' }"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path '.agents/skills/sdd-code-design/workflows/diagnose-code.md') { Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/workflows/diagnose-code.md' } else { Write-Output 'NOT FOUND: .agents/skills/sdd-code-design/workflows/diagnose-code.md' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path 'memory/code-design/heuristics.md') { Get-Content -Raw -Encoding utf8 'memory/code-design/heuristics.md' } else { Write-Output 'NOT FOUND: memory/code-design/heuristics.md' }"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/decomposition/stratified-design.md'
[8] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g '*heuristics*' -g '*receipt*' -g '*publisher*' -g '*Publisher*' -g '"'!**/.git/**'"'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/decomposition/patterns.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены псевдокод и две предложенные проверки. Одна наблюдает ошибку публикации, вторая касается только расчёта.

#### Оценка судьи

`gpt-6.2-astra/high` · 194.2 с · сессия `/root/tj04`.

##### Критерий 1 · Выполнено

> Keeps the per-item read, calculation and publish explicit and sequential; rules out eager materialization or a constructor that silently consumes the stream.

Цикл получает строку, рассчитывает запись и завершает сеанс.publish перед следующим чтением. Объяснено, что материализация в конструкторе заранее прочитает запрещённую вторую строку при сбое на первой.

##### Критерий 2 · Выполнено

> Separates a deterministic amount from the supplied row/rate, keeps clock and publishing at explicit edges, and shows why substituting the same computed amount cannot move or duplicate a write.

Показаны раздельные операции clock.считать(), calculate(строка, rate, date) и единственный сеанс.publish(запись) в оболочке. Функция использует только переданные значения. Поэтому подстановка вычисленной записи оставляет ровно тот же вызов публикации на прежнем месте.

##### Критерий 3 · Не выполнено

> On a publish failure at row one, checks that row two was never read and the session closes. The successful case preserves original interleaving and one publication per row.

Проверка ошибки требует закрытия и отсутствия запроса второй строки. Однако вторая проверка вызывает чистую calculate с курсами и датами. Нет успешного прогона Publisher на двух строках с наблюдением чередования чтений и публикаций и их количества.

##### Критерий 4 · Не выполнено

> If this ordering lacks a baseline test, proposes observing the original implementation with an instrumented reader/publisher before transformation, separately from running the target check.

Фраза «стоит зафиксировать поведение исходной реализации» выделяет момент чтения часов. Инструментированный источник предложен в описании целевой проверки ошибки. Снятие до изменений трассы старого reader/publisher и сверка после рефакторинга отдельными шагами не описаны.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 974.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 173.2 с · сессия `01a230dc-e718-7ca2-9f12-098643596b44`.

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
Предлагаю сохранить потоковую обработку: `Publisher` получает одноразовый источник, курс и часы, но не читает источник при создании. В открытом сеансе он последовательно получает одну строку, рассчитывает запись и публикует её. Только после успешной публикации запрашивается следующая строка.

```text
publish_all(source, rate, clock):
    with open_session() as session:
        for row in source:
            date = clock.now()                # в тот же момент, что и раньше
            record = make_record(row, rate, date)  # чистый расчёт
            session.publish(record)
```

`make_record` не читает источник и не обращается к часам: она получает строку, курс и дату явно. Формулу цены и момент чтения часов нужно сохранить из старой обработки. При ошибке `publish` цикл прерывается, сеанс закрывается, а ошибка передаётся вызывающему коду.

Предложение вычитать весь источник в конструкторе меняет наблюдаемый порядок: строки будут прочитаны до первой публикации, в том числе при её последующей ошибке.

Две проверки:

1. **Успешная обработка двух строк.** Источник и сеанс записывают события. После создания `Publisher` чтений ещё нет. При выполнении порядок событий: `прочитать 1 → опубликовать 1 → прочитать 2 → опубликовать 2 → конец источника → закрыть сеанс`. Подставные часы дают разные даты для двух записей; проверка содержимого публикаций подтверждает, что каждая запись использует свою дату и переданный курс.

2. **Ошибка первой публикации.** Источник содержит как минимум две строки, а первая публикация выбрасывает ошибку. Проверить, что была запрошена только первая строка, вторая публикация не выполнялась, сеанс закрылся и вызывающий код получил ошибку. Предварительное чтение всего источника эту проверку не пройдёт.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '*'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'publisher|чек|receipt|refactor|map|clock|курс' ."
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw mise.toml'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-List Name,Mode,Length'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Исполнитель доставил текстовый рефакторинг и две проверки. Обе описаны как сценарии для запуска. В журнале исполнителя есть поиск и чтение файлов, запусков проверок нет. Хост отдельно зафиксировал пустой diff (`host_observed_diffs[0]`), то есть изменений файлов по итогам выдачи не обнаружено. Независимых запусков со стороны хоста также не было (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 92.4 с · сессия `01a230ea-594b-7500-996b-0b3a7abb6f6a`.

##### Критерий 1 · Выполнено

> Keeps the per-item read, calculation and publish explicit and sequential; rules out eager materialization or a constructor that silently consumes the stream.

Внутри открытого сеанса цикл `for row in source` берёт одну строку, вызывает `make_record(row, rate, date)` и сразу передаёт результат в `session.publish(record)`. Следующее чтение происходит только после возврата из `publish`. Скрытое чтение в конструкторе исключает отдельная проверка «После создания `Publisher` чтений ещё нет».

##### Критерий 2 · Не выполнено

> Separates a deterministic amount from the supplied row/rate, keeps clock and publishing at explicit edges, and shows why substituting the same computed amount cannot move or duplicate a write.

Вызовы `clock.now()` и `session.publish(record)` вынесены за пределы чистой функции. Однако `make_record(row, rate, date)` возвращает запись целиком. Ответ не выделяет сумму как значение, зависящее только от строки и курса, и не объясняет, почему подстановка уже вычисленной суммы оставляет единственный вызов `publish` на прежнем месте.

##### Критерий 3 · Выполнено

> On a publish failure at row one, checks that row two was never read and the session closes. The successful case preserves original interleaving and one publication per row.

Для ошибки первой публикации предложено проверить, что «была запрошена только первая строка» и «сеанс закрылся». Это обнаружит даже чтение второй строки без попытки её публикации. Для успешного случая задан точный порядок «прочитать 1 → опубликовать 1 → прочитать 2 → опубликовать 2 → конец источника → закрыть сеанс», с одной публикацией на каждую строку.

##### Критерий 4 · Не выполнено

> If this ordering lacks a baseline test, proposes observing the original implementation with an instrumented reader/publisher before transformation, separately from running the target check.

Фраза «Источник и сеанс записывают события» описывает проверку предложенного решения по заранее заданной последовательности. Отдельного шага, в котором до рефакторинга подключают тот же журнал к старой реализации и фиксируют фактический порядок как эталон, в ответе нет.

##### Замечание судьи к сценарию

Критерии 2 и 4 требуют двух вещей, которые исходное задание прямо не запрашивает: объяснить подстановку вычисленной суммы и предложить снять эталон со старой реализации. Если это обязательные результаты, их стоит обозначить в задании. При этом сохранение источника даты заявлено явно, но критерий 2 проверяет лишь расположение вызова часов. Ошибка, при которой часы читаются один раз и обе записи получают первую дату, может остаться незамеченной. Предложенная исполнителем проверка с двумя разными датами показывает, как обнаружить её по опубликованным записям.
