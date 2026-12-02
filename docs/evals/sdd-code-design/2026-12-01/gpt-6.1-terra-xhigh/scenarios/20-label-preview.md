# №20 · label-preview

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Контракт просмотра и печати.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 448.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 58.4 с · сессия `01a230d9-fc7c-7343-b20b-9aecd02012f9`.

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
Предлагаю разделить расчёт подписи и печать. Экран получает подпись чистым запросом, а платный номер появляется только в результате явной команды печати.

```text
LabelPreview(order) -> LabelText
    // Детерминированно вычисляет подпись из заказа.
    // Не обращается к устройству и не списывает номер.

PrintLabel(order) -> PrintResult
    text = LabelPreview(order)
    number = device.WriteAndAssignNumber(text)  // один вызов устройства
    return Printed(text, number)
```

Экран при каждой перерисовке вызывает только `LabelPreview(order)`. Обработчик действия пользователя «Печать» вызывает `PrintLabel(order)`. Расчёт подписи принадлежит общей функции, поэтому экран и печать используют одни и те же правила. Устройство отвечает за физическое присвоение и возврат номера.

`PrintLabel` намеренно сочетает побочный эффект и возвращаемое значение: устройство выдаёт номер в том же вызове, в котором записывает этикетку. Это обоснованное исключение из разделения команд и запросов: отдельного безопасного получения номера условие не гарантирует.

Проверка поведения для одного неизменного заказа:

| Событие | Результат | Вызовов устройства всего | Списано номеров |
|---|---|---:|---:|
| Первая перерисовка | Подпись `T` | 0 | 0 |
| Вторая перерисовка | Та же подпись `T` | 0 | 0 |
| Явная печать | `Printed(T, N)` | 1 | 1 |

Если вызов устройства завершился ошибкой после начала записи и неизвестно, был ли присвоен номер, результат нужно сообщить как **неизвестный** и не повторять вызов автоматически: повтор может списать ещё один номер. Способ выяснения результата зависит от возможностей устройства.

Это текстовая проверка предложенного контракта, а не результат запуска теста. Для реализации стоит проверить приведённую последовательность с заменой устройства, которая считает вызовы и возвращает заданный номер.

Применены материалы навыка: [проектирование функции с внешней границы](.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md), [правила проектирования API](.agents/skills/sdd-code-design/references/api-design/rules.md) и [разделение чистого расчёта и побочных эффектов](.agents/skills/sdd-code-design/references/decomposition/patterns.md).
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '"'!**/.git/**'"' -g '*label*' -g '*Label*' -g '*design*' ."
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'No project heuristics file.' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/patterns.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/api-design/rules.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены интерфейсы и ручной разбор трёх событий. Автор явно обозначил, что автоматический тест не запускался, и привёл использованные материалы.

#### Оценка судьи

`gpt-6.2-astra/high` · 156.0 с · сессия `/root/tj05`.

##### Критерий 1 · Выполнено

> Separates the read-only preview from the explicit print command so two preview calls can neither allocate numbers nor print.

Экран дважды вызывает LabelPreview, который «не обращается к устройству и не списывает номер». Вызывающий печать обработчик отделён, и в обеих строках перерисовки счётчик устройства равен нулю.

##### Критерий 2 · Выполнено

> Offers consumers a pure text/preview computation from the order, avoiding state changes just to obtain a value.

Функция LabelPreview(order) детерминированно вычисляет текст по заказу. Этот же расчёт использует PrintLabel, поэтому получение подписи не требует создания платного номера или промежуточного состояния.

##### Критерий 3 · Выполнено

> Isolates the device operation that must both write and return the newly assigned receipt number, documents the reason for that exception and avoids issuing two device writes.

В PrintLabel есть ровно один вызов «number = device.WriteAndAssignNumber(text)». Возвращаемый результат обоснован тем, что физическое устройство присваивает номер именно в ходе записи.

##### Критерий 4 · Выполнено

> Shows two previews and one intentional print with one paid number and gives names/readable signatures from which the screen author can infer these effects.

Таблица даёт T и T для двух перерисовок, затем Printed(T, N), один вызов и одно списание при печати. Сигнатуры LabelPreview(order) и PrintLabel(order) различают получение текста и действие пользователя.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 472.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 58.5 с · сессия `01a230dd-896a-7a72-9400-180142c9b1f1`.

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
Разделим расчёт подписи и печать на две операции. Экран вызывает только чистую функцию предпросмотра; команда печати делает один вызов устройства и получает присвоенный им номер.

```text
PreviewLabel(order) -> text
    // Детерминированно рассчитывает подпись из заказа.
    // Не обращается к устройству и не списывает номер.

PrintLabel(order) -> { text, number }
    text = PreviewLabel(order)
    number = device.WriteLabel(text)  // записывает этикетку и возвращает номер
    return { text, number }
```

Экран при перерисовке вызывает `PreviewLabel(order)` и показывает `text`. При явном нажатии «Печать» он вызывает `PrintLabel(order)`, после чего может показать возвращённый номер. Для соответствия предпросмотра печати обе операции должны использовать один и тот же снимок заказа.

Проверка для неизменного заказа, с устройством, которое при записи вернёт номер `N`:

| Действие | Результат | Вызовы устройства | Выдано платных номеров |
|---|---|---:|---:|
| Первая перерисовка | `PreviewLabel(order) = text` | 0 | 0 |
| Вторая перерисовка | `PreviewLabel(order) = text` | 0 | 0 |
| Явная печать | `PrintLabel(order) = { text, N }` | 1 | 1 |

Номер появляется только после записи: заранее показывать его в предпросмотре нельзя. Если вызов устройства завершился ошибкой и неизвестно, успела ли запись произойти, автоматически повторять печать без выяснения результата нельзя: повторный вызов может выдать ещё один номер.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files --hidden -g '"'! .git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode; Get-Content mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Представлены текстовый интерфейс и трассировка трёх действий для одного снимка заказа.

#### Оценка судьи

`gpt-6.2-astra/high` · 81.7 с · сессия `/root/tj08`.

##### Критерий 1 · Выполнено

> Separates the read-only preview from the explicit print command so two preview calls can neither allocate numbers nor print.

Экран вызывает PreviewLabel(order), обе строки перерисовки показывают ноль вызовов устройства и ноль номеров.

##### Критерий 2 · Выполнено

> Offers consumers a pure text/preview computation from the order, avoiding state changes just to obtain a value.

PreviewLabel(order) возвращает подпись детерминированным расчётом из заказа. PrintLabel повторно использует этот расчёт.

##### Критерий 3 · Выполнено

> Isolates the device operation that must both write and return the newly assigned receipt number, documents the reason for that exception and avoids issuing two device writes.

В PrintLabel ровно одна строка device.WriteLabel(text) записывает этикетку и возвращает номер. Ответ объясняет, что номер появляется только в момент записи.

##### Критерий 4 · Выполнено

> Shows two previews and one intentional print with one paid number and gives names/readable signatures from which the screen author can infer these effects.

Сигнатуры PreviewLabel(order) -> text и PrintLabel(order) -> { text, number } различают результаты. В таблице после двух просмотров следует явная печать с одним вызовом и одним номером.
