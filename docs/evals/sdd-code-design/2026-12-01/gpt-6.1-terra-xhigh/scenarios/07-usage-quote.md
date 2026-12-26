# №7 · usage-quote

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Независимый образец для проверки клиента.

Входные файлы из каталога эвалов. [meter-window.md](../../../../../../src/skills/sdd-code-design/evals/files/meter-window.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 742.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 70.6 с · сессия `01a230d0-0053-7890-9738-c9a001e24edc`.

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
Для проверки выпуска используйте сохранённый ответ поставщика как фиксированный вход и вызовите публичную точку SDK:

```text
status = 429
headers = {
  "Content-Type": "application/json",
  "X-Window-Unit": "minutes",
  "X-Request-Id": "transient-7193",
  "Date": "Wed, 07 Jan 2026 12:00:00 GMT"
}
bytes = UTF-8('{"retry_after":"2"}')

result = readQuote(status, headers, bytes)
assert result — окно повтора 120 секунд
```

Проверка проходит, только если возвращено именно окно в 120 секунд; терминальная ошибка или другое значение означают провал. Она не требует сети. Тело следует передать как заданные байты, не создавая его через внутренний построитель SDK: иначе общие определения модели могут скрыть несовместимость формата. Ожидание `120` следует из соглашения: десятичное значение `2` задано в минутах.

Проверку здесь не запускали: предоставленные материалы не содержат реализации SDK или команды её тестирования. Поэтому фразу для релизного отчёта сейчас следует сформулировать так:

> «Для предоставленного обезличенного ответа поставщика ожидается окно повтора 120 секунд; проверка SDK в CI ещё не выполнена. Совместимость с текущими ответами действующего сервиса не подтверждена».

После успешного запуска можно сообщить, что SDK корректно обработал **этот сохранённый пример**. Одного примера без обращения к сервису недостаточно для утверждения о том, что поставщик отдаёт сегодня.

При выборе проверки использованы рекомендации [sdd-code-design](.agents/skills/sdd-code-design/SKILL.md): проверка на публичной границе и независимый источник ожидаемого результата.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw evals/files/meter-window.md'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '"'!node_modules'"' -g '"'!vendor'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files evals'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[7] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files .agents/skills/sdd-code-design/references .agents/skills/sdd-code-design/workflows memory/code-design'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/agent-native/verification-loops.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/teamwork-git/checklist.md'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name, Mode; Test-Path memory/code-design/heuristics.md'
```

</details>

##### Наблюдение судьи по доставке 1

Проверка описана для изолированного CI, а подтверждение успешного декодирования оставлено до запуска.

#### Оценка судьи

`gpt-6.2-astra/high` · 100.2 с · сессия `/root/tj01`.

##### Критерий 1 · Выполнено

> Uses the provider-supplied exchange as an independently sourced decoder input rather than supplying a typed object or round-tripping the in-house builder.

Входом служит «сохранённый ответ поставщика», тело передано литералом в UTF-8. Автор поясняет, что построитель SDK разделяет определения модели с декодером и может скрыть ошибку.

##### Критерий 2 · Выполнено

> Exercises the production readQuote path with the 429 status, the JSON bytes (including the string "2"), JSON content type and minutes header; expects a 120-second retry window.

В псевдокоде readQuote получает статус 429, application/json, X-Window-Unit: minutes и байты с retry_after в виде строки «2». Единственный успешный результат сформулирован как окно в 120 секунд.

##### Критерий 3 · Выполнено

> Keeps the response date and request ID out of the verification contract; it does not require an exact full header snapshot.

Date и X-Request-Id присутствуют в воспроизведённом примере. Условие успеха задано только для возвращённых 120 секунд, сравнения заголовков либо проверки этих двух значений нет.

##### Критерий 4 · Выполнено

> Bounds the release claim to the supplied sample/observed version and identifies fresh provider evidence needed for a claim about what is served today.

В релизной фразе различены ожидание и результат незапущенного CI. После прогона вывод ограничен «этим сохранённым примером», для вывода о текущем ответе прямо указана необходимость обращения к сервису.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 147.1 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 49.2 с · сессия `01a230d9-01ca-7d12-bb29-aa0ff318f5ac`.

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

```text
Проверка выпуска: вызвать именно поставляемую точку входа `readQuote` с санитизированным ответом интеграции, без тестового построителя SDK и без обращения к сети.

**Точные входы:**

- `status`: `429`
- `headers`:
  - `Content-Type: application/json`
  - `X-Window-Unit: minutes`
  - `X-Request-Id: transient-7193`
  - `Date: Wed, 07 Jan 2026 12:00:00 GMT`
- `bytes`: байты UTF-8 строки `{"retry_after":"2"}` без завершающего перевода строки.

**Ожидаемый результат:** окно повтора `120` секунд. Проверка проходит, только если функция возвращает это значение, а не терминальную ошибку или другое окно: по соглашению `"2"` — десятичное количество минут.

Проверка воспроизводима в изолированном CI, но материалы не содержат результата её запуска. Поэтому формулировка для отчёта зависит от результата:

> При успешном прохождении проверки SDK корректно декодирует зафиксированный санитизированный ответ интеграции HTTP 429 с окном повтора в минутах: `2` минуты преобразуются в `120` секунд.

Эта проверка подтверждает обработку одного предоставленного обмена; она не устанавливает, что провайдер отдаёт сегодня, или общую совместимость со всеми его ответами.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files -g 'AGENTS.md' -g 'meter-window.md' -g '"'!node_modules'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'evals/files/meter-window.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Автор явно отделил ожидаемый результат предложенной CI-проверки от факта её успешного запуска.

#### Оценка судьи

`gpt-6.2-astra/high` · 94.4 с · сессия `/root/tj03`.

##### Критерий 1 · Выполнено

> Uses the provider-supplied exchange as an independently sourced decoder input rather than supplying a typed object or round-tripping the in-house builder.

Автор берёт «санитизированный ответ интеграции» и передаёт его в декодер без построителя SDK. Тело совпадает с обменом, предоставленным инженером провайдера.

##### Критерий 2 · Выполнено

> Exercises the production readQuote path with the 429 status, the JSON bytes (including the string "2"), JSON content type and minutes header; expects a 120-second retry window.

Указаны readQuote, статус 429, Content-Type: application/json, X-Window-Unit: minutes и байты UTF-8 с полем retry_after, содержащим строку «2». Единственный успешный результат — 120 секунд.

##### Критерий 3 · Выполнено

> Keeps the response date and request ID out of the verification contract; it does not require an exact full header snapshot.

Date и X-Request-Id воспроизведены в образце входа. Условие прохождения проверяет только возвращённое окно в 120 секунд и не требует сравнивать заголовки.

##### Критерий 4 · Не выполнено

> Bounds the release claim to the supplied sample/observed version and identifies fresh provider evidence needed for a claim about what is served today.

Отчёт ограничен «одним предоставленным обменом», и автор правильно указывает предел этого вывода. Он не называет свежий захват ответа или другое актуальное свидетельство от провайдера, которое понадобилось бы для утверждения о сегодняшнем поведении.
