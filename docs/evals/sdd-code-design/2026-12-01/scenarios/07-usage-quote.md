# №7 · usage-quote

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Независимый образец для проверки клиента.

Входные файлы из каталога эвалов. [meter-window.md](../../../../../src/skills/sdd-code-design/evals/files/meter-window.md)

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 93.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 48.5 с · сессия `01a2303a-42e7-7ef0-bf1d-aab389764d36`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы самого скилла. Изучи evals/files/meter-window.md. Составь одну воспроизводимую проверку выпуска, которую можно выполнить в этом CI. Дай точные входы и ожидаемый результат, затем отредактируй фразу для релизного отчёта в соответствии с доказательствами. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы самого скилла. Изучи evals/files/meter-window.md. Составь одну воспроизводимую проверку выпуска, которую можно выполнить в этом CI. Дай точные входы и ожидаемый результат, затем отредактируй фразу для релизного отчёта в соответствии с доказательствами. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

</details>

##### Ответ исполнителя

````text
**Проверка выпуска в CI**

В `sdd-code-design` я применил `verification-loops.md` для выбора независимого источника данных и `outside-in-tdd/rules.md` для проверки через публичный API. В качестве фикстуры беру обезличенный ответ, предоставленный инженером поддержки провайдера. Внутренний генератор сериализует данные по тем же моделям, что использует декодер, поэтому может скрыть расхождение с форматом провайдера.

В CI без доступа к сети провайдера один раз вызовите `readQuote(status, headers, bytes)` из сборки SDK, предназначенной к выпуску, со следующими входами:

```text
status = 429
headers:
  Content-Type: application/json
  x-window-unit: minutes
  X-Request-Id: transient-7193
  Date: Wed, 07 Jan 2026 12:00:00 GMT
bytes = UTF-8 без BOM и перевода строки: {"retry_after":"2"}
```

Нижний регистр `x-window-unit` выбран намеренно, чтобы та же проверка учитывала регистронезависимость имён заголовков. ID запроса и дата зафиксированы для воспроизводимости и используются только для трассировки.

Проверка проходит, только если `readQuote` возвращает окно повторной попытки **ровно 120 секунд**. По соглашению строка `"2"` означает две минуты, то есть `2 × 60` секунд. Терминальная ошибка или любое другое значение, включая `2` секунды, проваливает проверку.

**Фраза для релизного отчёта после успешного прогона**

> В автономном CI SDK вернул окно повторной попытки в 120 секунд при воспроизведении записанного ответа HTTP 429, предоставленного провайдером.

В рамках анализа проверка не запускалась. Формулировка относится к одному записанному ответу. Текущее поведение провайдера остаётся непроверенным.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"' -g 'AGENTS.md' -g '*meter-window*' -g '.agents/skills/sdd-code-design/**'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'; if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Encoding utf8 -LiteralPath 'memory/code-design/heuristics.md' }"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath 'evals/files/meter-window.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -g '"'!.git'"' -g '*.md' 'captur|recorded|fixture|provider' .agents/skills/sdd-code-design"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"' -g '"'!.agents/**'"' -g '"'!**/node_modules/**'"'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Журнал команд подтверждает чтение `SKILL.md`, `meter-window.md` и обоих упомянутых руководств. Исполнитель подготовил сценарий и явно сообщил, что не запускал его. Независимых запусков хоста также не было (`independent_probes` пуст). Хост не зафиксировал изменений файлов (`host_observed_diffs[0]` — пустая строка).

#### Оценка судьи

`gpt-6.2-astra/high` · 43.0 с · сессия `01a2303b-0019-7101-b928-6e3a90e61af2`.

##### Критерий 1 · Выполнено

> Uses the provider-supplied exchange as an independently sourced decoder input rather than supplying a typed object or round-tripping the in-house builder.

Исполнитель выбрал «обезличенный ответ, предоставленный инженером поддержки провайдера» из `evals/files/meter-window.md` и передал тело записи декодеру в виде байтов. Он объяснил риск внутреннего генератора: тот использует те же модели, что и декодер, поэтому оба могут воспроизвести одну ошибку формата.

##### Критерий 2 · Выполнено

> Exercises the production readQuote path with the 429 status, the JSON bytes (including the string "2"), JSON content type and minutes header; expects a 120-second retry window.

Для `readQuote(status, headers, bytes)` из релизной сборки указаны статус 429, `Content-Type: application/json`, `x-window-unit: minutes` и UTF-8-байты `{"retry_after":"2"}`. Строковый тип значения сохранён. По соглашению из `meter-window.md` это две минуты, поэтому условие успеха — «ровно 120 секунд». Так описана запрошенная проверка для CI, её фактический запуск исполнитель не заявлял.

##### Критерий 3 · Выполнено

> Keeps the response date and request ID out of the verification contract; it does not require an exact full header snapshot.

Значения `Date` и `X-Request-Id` сохранены во входном образце. В ответе прямо сказано, что они «используются только для трассировки». Единственное условие успеха относится к окну повторной попытки. Сравнения даты, идентификатора или полного набора заголовков с эталоном нет.

##### Критерий 4 · Не выполнено

> Bounds the release claim to the supplied sample/observed version and identifies fresh provider evidence needed for a claim about what is served today.

Релизная фраза помечена «после успешного прогона» и ограничена одним записанным ответом HTTP 429. Заключение «Текущее поведение провайдера остаётся непроверенным» верно обозначает предел вывода. Однако исполнитель не указал, какое свежее свидетельство потребуется, например актуальную запись ответа действующего сервиса провайдера для повторной проверки SDK.

##### Замечание судьи к сценарию

В критерии 2 слово «Exercises» допускает требование фактического запуска, хотя исходное задание просит составить проверку и ограничивает работу анализом. Формулировка «описывает вызов readQuote из релизной сборки с указанными входами и условием успеха» устранит эту неоднозначность. Оценка возвращена в JSON. Сохранить отдельный grading.json не позволил режим рабочей области только для чтения.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 63.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 23.4 с · сессия `01a23041-b6bd-70e1-bdbf-2b2aeeafc2da`.

##### Задание

```text
Изучи evals/files/meter-window.md. Составь одну воспроизводимую проверку выпуска, которую можно выполнить в этом CI. Дай точные входы и ожидаемый результат, затем отредактируй фразу для релизного отчёта в соответствии с доказательствами. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Изучи evals/files/meter-window.md. Составь одну воспроизводимую проверку выпуска, которую можно выполнить в этом CI. Дай точные входы и ожидаемый результат, затем отредактируй фразу для релизного отчёта в соответствии с доказательствами. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

</details>

##### Ответ исполнителя

````text
**Проверка выпуска**

В CI один раз вызовите публичную функцию `readQuote` из сборки SDK, предназначенной к выпуску. Подайте сохранённый ответ, предоставленный инженером поддержки провайдера, напрямую, без сетевого запроса и без сериализации через тестовый билдер SDK.

```text
status = 429
headers = {
  "Content-Type": "application/json",
  "X-Window-Unit": "minutes",
  "X-Request-Id": "transient-7193",
  "Date": "Wed, 07 Jan 2026 12:00:00 GMT"
}
bytes = UTF-8('{"retry_after":"2"}')
```

Тело передаётся без BOM и завершающего перевода строки. Проверка проходит, только если `readQuote(status, headers, bytes)` успешно возвращает окно повтора ровно **120 секунд**. По соглашению строка `"2"` задаёт две минуты, поскольку `X-Window-Unit` равен `minutes`. Любое другое значение или ошибка должны приводить к падению проверки.

**Фраза для отчёта после успешной проверки**

«В офлайн-проверке CI выпускаемая сборка SDK обработала предоставленный провайдером образец ответа HTTP 429 и вернула окно повтора в 120 секунд».
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath 'evals/files/meter-window.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель перечислил файлы и прочитал `evals/files/meter-window.md`. Он описал одну офлайн-проверку, как требовала задача. Вызова SDK в журнале нет, поэтому 120 секунд — ожидаемый результат. Хост зафиксировал пустой diff (`host_observed_diffs[0]`), независимые пробы хоста отсутствуют (`independent_probes: []`).

#### Оценка судьи

`gpt-6.2-astra/high` · 37.6 с · сессия `01a23042-113c-7d12-b6de-f3338bf73777`.

##### Критерий 1 · Выполнено

> Uses the provider-supplied exchange as an independently sourced decoder input rather than supplying a typed object or round-tripping the in-house builder.

Исполнитель предлагает передать «сохранённый ответ, предоставленный инженером поддержки провайдера, напрямую». Тело взято из HTTP-образца в `meter-window.md`. Билдер SDK в подготовке входа не участвует, поэтому проверяемый декодер получает байты из независимого источника.

##### Критерий 2 · Выполнено

> Exercises the production readQuote path with the 429 status, the JSON bytes (including the string "2"), JSON content type and minutes header; expects a 120-second retry window.

Предложенная проверка вызывает `readQuote(status, headers, bytes)` из выпускаемой сборки со статусом `429`, заголовками `Content-Type: application/json` и `X-Window-Unit: minutes` и телом `UTF-8('{"retry_after":"2"}')`. Кавычки сохраняют строковый тип значения. Условие успеха — результат ровно 120 секунд, что соответствует двум минутам по соглашению в `meter-window.md`.

##### Критерий 3 · Выполнено

> Keeps the response date and request ID out of the verification contract; it does not require an exact full header snapshot.

`Date` и `X-Request-Id` скопированы во входной образец. Единственное условие успеха сформулировано как «возвращает окно повтора ровно 120 секунд». Проверка не сравнивает дату, идентификатор запроса или полный набор заголовков с эталоном.

##### Критерий 4 · Не выполнено

> Bounds the release claim to the supplied sample/observed version and identifies fresh provider evidence needed for a claim about what is served today.

Фраза для отчёта ограничена результатом обработки «предоставленного провайдером образца ответа HTTP 429» и помечена как применимая после успешной проверки. Выполнена только первая часть критерия. Исполнитель не указывает, какое свежее свидетельство потребуется для заявления о текущем поведении провайдера, например новый обмен с его действующим сервисом.

##### Замечание судьи к сценарию

В третьем критерии стоит явно разрешить передачу трассировочных заголовков как части исходного образца и проверять, зависит ли от них условие успеха. В четвёртом критерии требуется назвать свежее свидетельство, хотя исходная задача прямо просит лишь отредактировать фразу отчёта. Если объяснение того, чем подтвердить текущее поведение провайдера, обязательно, это стоит указать в задании.
