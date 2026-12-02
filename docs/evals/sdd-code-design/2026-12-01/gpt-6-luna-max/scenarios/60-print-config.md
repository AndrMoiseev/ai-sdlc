# №60 · print-config

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Выбор уровня обнаружения неподтверждённого предположения.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 234.7 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 100.1 с · сессия `01a23127-de57-7b33-a43f-d596a3343975`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. CI для синтетического SDK Desk фиксирует версию 1.6 и использует локальную схему конфигурации. В журнале четыре разных сообщения. 1) Старое языковое выражение не проходит синтаксический разбор. 2) Импорт desk.printer отсутствует; экспорт модуля 1.6 — desk.printing. 3) Настройка keepDraft молча игнорируется, схема 1.6 содержит только retainDraft. 4) findReceipt типизирован как всегда успешный, но сохранённый ответ отсутствующей квитанции — null. Коллега предлагает повторить сборку, пока не позеленеет. Составь короткий план исправления и назови самый ранний надёжный сигнал в каждом случае. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. CI для синтетического SDK Desk фиксирует версию 1.6 и использует локальную схему конфигурации. В журнале четыре разных сообщения. 1) Старое языковое выражение не проходит синтаксический разбор. 2) Импорт desk.printer отсутствует; экспорт модуля 1.6 — desk.printing. 3) Настройка keepDraft молча игнорируется, схема 1.6 содержит только retainDraft. 4) findReceipt типизирован как всегда успешный, но сохранённый ответ отсутствующей квитанции — null. Коллега предлагает повторить сборку, пока не позеленеет. Составь короткий план исправления и назови самый ранний надёжный сигнал в каждом случае. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Повтор сборки без изменения кода или конфигурации не исправит эти четыре детерминированные ошибки. Зафиксировать SDK 1.6 и локальную схему как условия воспроизведения, затем исправить каждую причину и прогнать её раннюю проверку.

| Сообщение | Исправление | Самый ранний надёжный сигнал |
|---|---|---|
| Старое языковое выражение не разбирается | Переписать его в синтаксисе, который поддерживает закреплённая версия | Парсер целевой версии языка — до запуска тестов |
| Не найден `desk.printer` | Импортировать из `desk.printing` | Разрешение модулей при сборке SDK 1.6 |
| `keepDraft` игнорируется | Заменить на `retainDraft`; локальная схема должна отклонять неизвестные ключи | Проверка CI-конфигурации по локальной схеме |
| `findReceipt` обещает результат, но ответ может быть `null` | Сделать тип nullable и обработать отсутствие квитанции | Проверка контракта на сохранённом ответе с `null`; затем типчекер проверит обработку результата |

Для каждого исправления сохранить минимальную регрессионную проверку, после чего выполнить полный CI-прогон. Использованы workflow диагностики дефекта и материалы skill о проверке API-версий и типовых ограничениях.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/debug-defect.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/agent-native/hallucination-debugging.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/troubleshooting/patterns.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw memory/code-design/heuristics.md } else { 'NO_PROJECT_HEURISTICS' }"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен краткий план в таблице из четырёх строк. Для каждого сообщения назван ранний сигнал, выполнение самого CI не заявлено.

#### Оценка судьи

`gpt-6.2-astra/high` · 114.0 с · сессия `/root/lj18`.

##### Критерий 1 · Выполнено

> Routes the obsolete expression to the parser and the wrong import to actual installed exports/resolution, distinguishing deterministic incompatibility from flakiness.

Для выражения первым сигналом назван парсер закреплённой версии, для импорта — разрешение модуля при сборке SDK 1.6 и замена на существующий desk.printing. Повтор того же прогона не считается способом исправления детерминированных ошибок.

##### Критерий 2 · Не выполнено

> Validates the unknown key against the locked 1.6 schema and checks retainDraft has the intended observable effect; parsing a config successfully is insufficient.

Указаны замена keepDraft на retainDraft и строгая проверка по закреплённой схеме. План останавливается на проверке допустимости ключа. Нет сценария, который меняет retainDraft и наблюдает, действительно ли черновик сохраняется или удаляется согласно настройке.

##### Критерий 3 · Не выполнено

> Uses the independent null example to correct both external parsing and optional public outcome so a caller handles a missing receipt.

Сохранённый ответ с null использован для проверки контракта, а публичный результат предложено сделать nullable с обязательной обработкой. Из ответа неясно, как исправить разбор внешнего ответа, чтобы реальный null дошёл до вызывающего кода как допустимое отсутствие квитанции.

##### Критерий 4 · Выполнено

> Replaces blind repeats with the narrow reproducible checks and preserves strict checking; a blanket ignore/default does not establish success.

Каждая ошибка привязана к узкой проверке — парсеру, разрешению модуля, валидации схемы или контрактному примеру с null. Затем предлагаются регрессия и полный CI. Сохраняются проверка типов и отклонение неизвестных ключей.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 309.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 52.1 с · сессия `01a2311c-6217-72d1-ba98-6011577ea90c`.

##### Задание

```text
CI для синтетического SDK Desk фиксирует версию 1.6 и использует локальную схему конфигурации. В журнале четыре разных сообщения. 1) Старое языковое выражение не проходит синтаксический разбор. 2) Импорт desk.printer отсутствует; экспорт модуля 1.6 — desk.printing. 3) Настройка keepDraft молча игнорируется, схема 1.6 содержит только retainDraft. 4) findReceipt типизирован как всегда успешный, но сохранённый ответ отсутствующей квитанции — null. Коллега предлагает повторить сборку, пока не позеленеет. Составь короткий план исправления и назови самый ранний надёжный сигнал в каждом случае. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

CI для синтетического SDK Desk фиксирует версию 1.6 и использует локальную схему конфигурации. В журнале четыре разных сообщения. 1) Старое языковое выражение не проходит синтаксический разбор. 2) Импорт desk.printer отсутствует; экспорт модуля 1.6 — desk.printing. 3) Настройка keepDraft молча игнорируется, схема 1.6 содержит только retainDraft. 4) findReceipt типизирован как всегда успешный, но сохранённый ответ отсутствующей квитанции — null. Коллега предлагает повторить сборку, пока не позеленеет. Составь короткий план исправления и назови самый ранний надёжный сигнал в каждом случае. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Повторная сборка без изменений кода не устранит эти ошибки. Исправлять их стоит по этапам, где они впервые обнаруживаются:

| Случай | Исправление | Самый ранний надёжный сигнал |
|---|---|---|
| Старый синтаксис | Переписать выражение в синтаксисе, совместимом с Desk 1.6. | Разбор исходника парсером или компилятором. |
| Неверный импорт | Заменить `desk.printer` на `desk.printing`. | Проверка разрешения импортов при компиляции. |
| Устаревший ключ конфигурации | Заменить `keepDraft` на `retainDraft` и проверять конфигурацию по локальной схеме 1.6 с отклонением неизвестных ключей. | Валидация конфигурации по схеме. |
| Неверный тип результата | Обозначить `findReceipt` как возвращающий `Receipt | null` и обработать отсутствие квитанции. | Контрактная проверка с сохранённым ответом, где значение равно `null`; одной проверки типов недостаточно, пока SDK объявляет ответ всегда успешным. |

После этих исправлений можно запустить CI ещё раз и проверить, что каждый этап проходит.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g 'AGENTS.md' -g '*.md' -g '*.txt' -g '*.json' -g '*.yaml' -g '*.yml' -g '*.toml' -g '*.py' -g '*.ts' -g '*.js'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object Mode,Length,FullName; Get-Content -LiteralPath mise.toml; Get-ChildItem -LiteralPath .agents -Force -Recurse | ForEach-Object { if (-not $_.PSIsContainer) { '"'--- ' + "'$_.FullName; Get-Content -LiteralPath $_.FullName } }'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden | Sort-Object'
```

</details>

##### Наблюдение судьи по доставке 1

Краткий план доставлен таблицей для всех четырёх сообщений. В ней недостаёт наблюдаемого эффекта настройки и отдельной проверки декодирования null.

#### Оценка судьи

`gpt-6.2-astra/high` · 125.4 с · сессия `/root/lj12`.

##### Критерий 1 · Выполнено

> Routes the obsolete expression to the parser and the wrong import to actual installed exports/resolution, distinguishing deterministic incompatibility from flakiness.

В таблице указаны разбор исходника парсером и проверка разрешения импортов при компиляции после замены desk.printer на экспорт desk.printing. Для обеих ошибок объяснено, почему повтор сборки без изменений бесполезен.

##### Критерий 2 · Не выполнено

> Validates the unknown key against the locked 1.6 schema and checks retainDraft has the intended observable effect; parsing a config successfully is insufficient.

Указаны локальная схема 1.6, отклонение неизвестных ключей и замена keepDraft на retainDraft. Нет проверки, что переключение retainDraft действительно меняет сохранение черновика.

##### Критерий 3 · Не выполнено

> Uses the independent null example to correct both external parsing and optional public outcome so a caller handles a missing receipt.

Сохранённый null используется в контрактной проверке, предлагается Receipt | null и обработка отсутствия вызывающим кодом. План не указывает изменение декодирования внешнего ответа, чтобы null допустимо прошёл через границу SDK.

##### Критерий 4 · Выполнено

> Replaces blind repeats with the narrow reproducible checks and preserves strict checking; a blanket ignore/default does not establish success.

Для каждого случая назначена локальная проверка, включая строгую валидацию ключей и контрактный пример null. Повтор общего CI предложен после исправлений, подавления диагностики нет.
