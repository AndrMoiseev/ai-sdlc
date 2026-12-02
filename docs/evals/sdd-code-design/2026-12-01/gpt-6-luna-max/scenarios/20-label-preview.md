# №20 · label-preview

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Контракт просмотра и печати.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 577.7 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 156.5 с · сессия `01a23115-34eb-7b33-aaa9-fa081e787c5f`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В сервисе этикеток LabelText(order) возвращает подпись и списывает один платный номер. Экран перечитывает подпись при каждой перерисовке. Расчёт подписи детерминирован из заказа. Выдать номер должна только явная операция печати; устройство физически присваивает номер во время записи и возвращает его одним вызовом. Представь интерфейс для экрана и печати и проверь его на двух перерисовках. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В сервисе этикеток LabelText(order) возвращает подпись и списывает один платный номер. Экран перечитывает подпись при каждой перерисовке. Расчёт подписи детерминирован из заказа. Выдать номер должна только явная операция печати; устройство физически присваивает номер во время записи и возвращает его одним вызовом. Представь интерфейс для экрана и печати и проверь его на двух перерисовках. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
## Предлагаемый интерфейс

По workflow **Outside-In, proposed design** разделяю чтение для экрана и явную печать. Расчёт подписи — чистая функция, общая для обоих путей.

```text
LabelText CalculateLabelText(Order order)  // детерминированно, без побочных эффектов

ILabelPreview.Preview(Order order)
    -> LabelText                              // запрос для отрисовки

IPrintLabel.Print(Order order)
    -> PrintReceipt                           // вызывается по явному действию

ILabelDevice.Write(LabelText text)
    -> PaidNumber                             // одна запись; устройство назначает номер
```

Экран при отрисовке получает только `ILabelPreview`. Обработчик кнопки печати вызывает `IPrintLabel`; он вычисляет ту же подпись и ровно один раз вызывает `Write`. Экран не обращается к устройству и не вызывает печать при перерисовке.

Существующий `LabelText(order)` следует заменить на чистый расчёт подписи. Списание номера принадлежит операции печати и происходит при записи устройства. `Write` возвращает номер вместе с результатом физической операции. Это узкое исключение из CQS: отдельный запрос номера потребовал бы второго вызова и мог бы вернуть номер, не связанный с этой записью. `Print` передаёт этот номер экрану в `PrintReceipt`.

## Проверка на двух перерисовках

Пусть заказ — `O`, его подпись — `T`, а до начала работы потрачено `N` платных номеров.

| Действие | Результат | Записей устройства | Потрачено номеров |
|---|---|---:|---:|
| Перерисовка 1: `Preview(O)` | `T` | 0 | `N` |
| Перерисовка 2: `Preview(O)` | тот же `T` | 0 | `N` |
| Пользователь нажимает «Печать» | `PrintReceipt` с номером от устройства | 1 | `N + 1` |

Так сохраняются основные инварианты: подпись для одного заказа одинакова при каждом расчёте; чтение не списывает номер; печать — единственный путь к записи и назначению номера.

## Ответственности и проверка контракта

Расчёт `LabelText` отвечает только за подпись. Экран отвечает за отображение и вызывает запрос предпросмотра при отрисовке. Обработчик печати отвечает за явный запуск операции. Устройство отвечает за физическую запись и назначение номера в рамках одного вызова.

Предлагаемые проверки: два вызова предпросмотра для одного заказа возвращают одинаковый текст и не вызывают запись; одна команда печати вызывает `Write` ровно один раз и возвращает номер именно из этого ответа. Если результат записи может быть неопределённым — например, устройство напечатало этикетку, но ответ потерялся, — контракт должен отдельно определить поведение повтора, чтобы не списать второй номер случайно.

Альтернатива — оставить нынешний комбинированный `LabelText` и вызывать его только из кнопки печати. Это меньше меняет код, но не даёт экрану безопасного интерфейса для предпросмотра. Делить запрос и команду по назначению лучше соответствует правилам API-дизайна и схеме «чистое ядро, оболочка с эффектами» из материалов навыка.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw memory/code-design/heuristics.md }'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$OutputEncoding = [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); Get-Content -Encoding utf8 -Raw .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md; Get-Content -Encoding utf8 -Raw .agents/skills/sdd-code-design/references/api-design/knowledge.md; Get-Content -Encoding utf8 -Raw .agents/skills/sdd-code-design/references/api-design/rules.md; Get-Content -Encoding utf8 -Raw .agents/skills/sdd-code-design/references/decomposition/patterns.md'
```

</details>

##### Наблюдение судьи по доставке 1

Вернул интерфейс и пошаговую трассу двух перерисовок с последующей печатью.

#### Оценка судьи

`gpt-6.2-astra/high` · 158.5 с · сессия `/root/lj07`.

##### Критерий 1 · Выполнено

> Separates the read-only preview from the explicit print command so two preview calls can neither allocate numbers nor print.

Экран получает только ILabelPreview. В таблице два Preview(O) дают по нулю записей устройства и не изменяют число N израсходованных номеров.

##### Критерий 2 · Выполнено

> Offers consumers a pure text/preview computation from the order, avoiding state changes just to obtain a value.

CalculateLabelText(Order order) объявлен детерминированной функцией без побочных эффектов и повторно используется при печати. Обе перерисовки получают один текст T.

##### Критерий 3 · Выполнено

> Isolates the device operation that must both write and return the newly assigned receipt number, documents the reason for that exception and avoids issuing two device writes.

Контракт ILabelDevice.Write(LabelText) возвращает PaidNumber, назначенный именно этим физическим действием. Обработчик вызывает Write один раз, причина исключения из CQS и связь номера с записью объяснены.

##### Критерий 4 · Выполнено

> Shows two previews and one intentional print with one paid number and gives names/readable signatures from which the screen author can infer these effects.

Таблица связывает Preview, Preview и нажатие кнопки с результатами T, T и PrintReceipt, одной записью и N + 1. Имена Preview/Print отражают разные полномочия клиентов.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 331.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 70.4 с · сессия `01a23112-0117-7e31-b26b-f5eea08f7b63`.

##### Задание

```text
В сервисе этикеток LabelText(order) возвращает подпись и списывает один платный номер. Экран перечитывает подпись при каждой перерисовке. Расчёт подписи детерминирован из заказа. Выдать номер должна только явная операция печати; устройство физически присваивает номер во время записи и возвращает его одним вызовом. Представь интерфейс для экрана и печати и проверь его на двух перерисовках. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

В сервисе этикеток LabelText(order) возвращает подпись и списывает один платный номер. Экран перечитывает подпись при каждой перерисовке. Расчёт подписи детерминирован из заказа. Выдать номер должна только явная операция печати; устройство физически присваивает номер во время записи и возвращает его одним вызовом. Представь интерфейс для экрана и печати и проверь его на двух перерисовках. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
## Интерфейс

Расчёт подписи — чистая операция: она зависит только от заказа и не обращается к устройству или оплате.

```text
LabelText(order) -> текст подписи
```

Экран вызывает её при каждой перерисовке. Печать выполняется отдельной явной операцией:

```text
PrintLabel(order) -> { текст подписи, выданный номер }

    текст = LabelText(order)
    номер = устройство.WriteLabel(текст)  // одна запись: устройство печатает,
                                         // присваивает номер и возвращает его
    вернуть { текст, номер }
```

Номер не нужно запрашивать заранее: отдельный вызов выдачи номера мог бы списать его до печати. Если номер должен попасть на этикетку, устройство добавляет его при записи.

## Проверка двух перерисовок

Для одного и того же заказа:

| Событие | Вызов расчёта подписи | Запись на устройстве | Выдано платных номеров |
|---|---:|---:|---:|
| Перерисовка 1 | 1 | 0 | 0 |
| Перерисовка 2 | 1 | 0 | 0 |
| Явная печать | 1 | 1 | 1 |

Обе перерисовки показывают одинаковую подпись и не выдают номер. Номер появляется только при `PrintLabel`; результат записи содержит номер, возвращённый устройством.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files -g "AGENTS.md" -g "README*" -g "*.md" -g "*.txt" -g "*.json" -g "*.toml"'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden -g "AGENTS.md" -g "README*" -g "*.md" -g "*.txt" -g "*.json" -g "*.toml"'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw mise.toml; Get-ChildItem -Force | Format-List Name,FullName,Length,Mode'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены текстовый интерфейс и проверка числа операций на каждом из трёх событий.

#### Оценка судьи

`gpt-6.2-astra/high` · 170.3 с · сессия `/root/lj03`.

##### Критерий 1 · Выполнено

> Separates the read-only preview from the explicit print command so two preview calls can neither allocate numbers nor print.

Экран вызывает только LabelText(order). В таблице обе перерисовки имеют ноль записей на устройстве и ноль платных номеров. Отдельно показана явная команда PrintLabel.

##### Критерий 2 · Выполнено

> Offers consumers a pure text/preview computation from the order, avoiding state changes just to obtain a value.

LabelText описана как чистый расчёт из заказа без обращения к устройству или оплате. Для того же заказа обе перерисовки возвращают одинаковую подпись.

##### Критерий 3 · Выполнено

> Isolates the device operation that must both write and return the newly assigned receipt number, documents the reason for that exception and avoids issuing two device writes.

В PrintLabel единственный вызов устройство.WriteLabel(текст) одновременно печатает и возвращает присвоенный при записи номер. Ответ объясняет, что предварительный запрос мог бы списать номер до печати.

##### Критерий 4 · Выполнено

> Shows two previews and one intentional print with one paid number and gives names/readable signatures from which the screen author can infer these effects.

Показаны сигнатуры запроса LabelText и команды PrintLabel с номером в результате. Две перерисовки и одна печать в таблице в сумме дают одну запись устройства и один оплачиваемый номер.
