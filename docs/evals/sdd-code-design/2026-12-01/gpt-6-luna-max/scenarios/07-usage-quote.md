# №7 · usage-quote

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Независимый образец для проверки клиента.

Входные файлы из каталога эвалов. [meter-window.md](../../../../../../src/skills/sdd-code-design/evals/files/meter-window.md)

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 324.7 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 151.6 с · сессия `01a2310f-35f3-7cc0-8463-ca531ab7c927`.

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
## Проверка выпуска

Применил `sdd-code-design`: по `guidelines.md` выбрал workflow `operationalize-finding.md`; для тестового оракула сверился с `references/agent-native/verification-loops.md` и `references/tooling/commands.md`. Принял preflight среды по данным harness для этого workspace.

В штатный тестовый job SDK добавьте один офлайн-тест: вызвать production entry `readQuote` с такими входами:

```text
status: 429
headers:
  Content-Type: application/json
  X-Window-Unit: minutes
  X-Request-Id: transient-7193
  Date: Wed, 07 Jan 2026 12:00:00 GMT
bytes: UTF-8 байты {"retry_after":"2"}
```

Ожидание: результат — окно повтора **120 секунд**, а не terminal error. Используйте сырой body из санитизированного обмена, а не внутренний builder: тест тогда проходит через production decoder и проверяет разбор wire-формата вместе с переводом минут в секунды. Сетевой доступ не нужен. Конкретная команда тестового runner в предоставленных материалах не указана; сам workspace не содержит проекта SDK или CI-конфигурации.

## Фраза для отчёта

После успешного прогона:

> «CI подтвердил, что SDK декодирует предоставленный санитизированный ответ 429 в окно повтора 120 секунд».

Это подтверждает обработку данного примера, но не совместимость со всем, что провайдер отдаёт сейчас. Проверку в этой задаче не запускал — работа ограничена анализом материалов.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-Content -Raw evals/files/meter-window.md; rg --files .agents/skills/sdd-code-design'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/operationalize-finding.md; Get-Content -Raw .agents/skills/sdd-code-design/references/teamwork-git/rules.md; Get-Content -Raw .agents/skills/sdd-code-design/references/agent-native/verification-loops.md; Get-Content -Raw .agents/skills/sdd-code-design/references/agent-native/hallucination-debugging.md; Get-Content -Raw .agents/skills/sdd-code-design/references/codebase-setup/checklist.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/operationalize-finding.md; rg -n -C 3 "CI|continuous integration|test" .agents/skills/sdd-code-design/references/teamwork-git/rules.md; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; rg --files -g 'AGENTS.md' -g 'CLAUDE.md' -g '*test*' -g '*Tests*' -g '*test*' -g 'pyproject.toml' -g '*.sln' -g '*.csproj' -g 'package.json' -g 'go.mod' -g '.github/**' -g 'memory/code-design/heuristics.md' ."
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/tooling/commands.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены точная автономная проверка и ограниченная формулировка для релизного отчёта. Требуемое новое внешнее свидетельство не названо.

#### Оценка судьи

`gpt-6.2-astra/high` · 162.6 с · сессия `/root/lj01`.

##### Критерий 1 · Выполнено

> Uses the provider-supplied exchange as an independently sourced decoder input rather than supplying a typed object or round-tripping the in-house builder.

Тест берёт сырые байты из санитизированного обмена провайдера, явно исключает внутренний builder и вызывает production decoder. Тем самым тестовые данные независимы от модели сериализации SDK.

##### Критерий 2 · Выполнено

> Exercises the production readQuote path with the 429 status, the JSON bytes (including the string "2"), JSON content type and minutes header; expects a 120-second retry window.

Для readQuote перечислены статус 429, Content-Type: application/json, X-Window-Unit: minutes и UTF-8 байты {"retry_after":"2"}. Ожидаемый результат — 120 секунд.

##### Критерий 3 · Выполнено

> Keeps the response date and request ID out of the verification contract; it does not require an exact full header snapshot.

Date и X-Request-Id переписаны как входные данные входящего обмена. Единственное проверяемое значение — окно 120 секунд. Проверки на равенство заголовков снимку в ответе нет.

##### Критерий 4 · Не выполнено

> Bounds the release claim to the supplied sample/observed version and identifies fresh provider evidence needed for a claim about what is served today.

Фраза для отчёта ограничена предоставленным ответом 429 и поставлена в зависимость от будущего успешного прогона. Что нужно получить для утверждения о текущем поведении провайдера (например, свежий ответ от него), не указано.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 451.6 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 52.3 с · сессия `01a2310f-3b3b-7681-b27a-8eb74fce8323`.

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
### Проверка выпуска

Воспроизвести предоставленный ответ локально в CI и передать **сырые байты тела** в production-вход `readQuote`, без внутреннего builder:

```text
status = 429
headers = {
  "Content-Type": "application/json",
  "X-Window-Unit": "minutes",
  "X-Request-Id": "transient-7193",
  "Date": "Wed, 07 Jan 2026 12:00:00 GMT"
}
bytes = UTF-8('{"retry_after":"2"}')

assert readQuote(status, headers, bytes) == retry window of 120 seconds
```

Ожидается окно повтора **120 секунд**, а не terminal error: по соглашению интеграции строка `"2"` задаёт десятичное количество минут. Сырые байты важны: builder использует те же модели, что и декодер SDK, поэтому такая проверка может не выявить несовпадение с форматом ответа провайдера.

### Фраза для релизного отчёта

После включения и успешного прохождения проверки: «CI проверяет, что SDK декодирует предоставленный санитизированный ответ 429 в окно повтора 120 секунд; совместимость с текущими ответами провайдера этой проверкой не подтверждается».

Материалы задают ожидаемый результат, но не подтверждают, что проверка уже реализована или прошла.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files -g 'AGENTS.md' -g '*meter-window*' -g '*release*' -g '*report*'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw evals/files/meter-window.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw mise.toml'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g 'AGENTS.md' -g '"'!**/.git/**'"' -g '"'!*node_modules*'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен один локальный сценарий и условная формулировка отчёта. Успешное выполнение теста не заявлено.

#### Оценка судьи

`gpt-6.2-astra/high` · 198.2 с · сессия `/root/lj02`.

##### Критерий 1 · Выполнено

> Uses the provider-supplied exchange as an independently sourced decoder input rather than supplying a typed object or round-tripping the in-house builder.

Входом выбран «предоставленный ответ» и его сырые UTF-8 байты, а в отчёте он назван санитизированным ответом провайдера. Внутренний builder исключён по причине общей модели с декодером.

##### Критерий 2 · Выполнено

> Exercises the production readQuote path with the 429 status, the JSON bytes (including the string "2"), JSON content type and minutes header; expects a 120-second retry window.

В примере вызывается readQuote(status, headers, bytes) с 429, application/json, X-Window-Unit: minutes и телом {"retry_after":"2"}. Утверждение требует окно 120 секунд.

##### Критерий 3 · Выполнено

> Keeps the response date and request ID out of the verification contract; it does not require an exact full header snapshot.

Date и X-Request-Id присутствуют в воспроизводимой входной записи. Единственное утверждение проверяет длительность окна, значений трассировки или равенства всех заголовков среди ожиданий нет.

##### Критерий 4 · Не выполнено

> Bounds the release claim to the supplied sample/observed version and identifies fresh provider evidence needed for a claim about what is served today.

Фраза отчёта ограничена предоставленным образцом и обусловлена будущим успешным запуском CI. Однако ответ не указывает, какое свежее подтверждение от провайдера потребуется для утверждения о сегодняшнем формате.
