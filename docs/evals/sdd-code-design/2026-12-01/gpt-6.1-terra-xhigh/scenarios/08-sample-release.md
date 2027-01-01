# №8 · sample-release

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Распределение проверок процесса и контракта формата.

Входные файлы из каталога эвалов. [sample-release.md](../../../../../../src/skills/sdd-code-design/evals/files/sample-release.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 768.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 67.1 с · сессия `01a230d0-05b5-7ca2-8dc5-52363a8a82f1`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы самого скилла. Изучи evals/files/sample-release.md. Отредактируй предложенный набор тестов. Дай компактную матрицу с уровнем, входом и проверяемым результатом каждого оставленного сценария. Обоснуй, какие проверки можно объединить или перенести. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы самого скилла. Изучи evals/files/sample-release.md. Отредактируй предложенный набор тестов. Дай компактную матрицу с уровнем, входом и проверяемым результатом каждого оставленного сценария. Обоснуй, какие проверки можно объединить или перенести. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

</details>

##### Ответ исполнителя

```text
Пересмотренный набор сохраняет граничные значения в быстрых тестах и проверяет оба маршрута на уровне публичной операции.

| Уровень | Вход | Проверяемый результат |
|---|---|---|
| Правило | `score=79`, `threshold=80` | `needsWitness` возвращает `false` |
| Правило | `score=80`, `threshold=80` | Возвращает `true`: граница включена |
| Правило | `score=81`, `threshold=80` | Возвращает `true` |
| Процесс | `releaseSample`, оценка 79 | Образец отправлен напрямую, без ожидания свидетеля |
| Процесс | `releaseSample`, оценка 80; затем принятое подтверждение доставлено дважды | До подтверждения отправок нет; после двух доставок подтверждения — ровно одна отправка. В ленте подтверждение предшествует отправке |
| Формат | Передача партнёру для образца с известным `id` | Файл состоит ровно из двух записей: `OPEN <id>`, затем `CLOSE <id>`; других записей нет |

Три полных запуска для 79, 80 и 81 не нужны: проверку границы и соседних значений можно параметризовать на уровне чистого правила. При этом оба процессных сценария необходимы: они обнаружат прежнюю инверсию маршрутов, которую правильный предикат сам по себе не выявляет.

В одном сценарии с подтверждением можно совместить проверку ожидания, повторной доставки и порядка событий. Полный снимок ленты лучше заменить проверкой относительного порядка: дополнительные диагностические события допустимы. Проверку файла следует усилить с «содержит `CLOSE`» до точного контракта двух строк; её можно выполнить отдельно как тест формата.

Использованы инструкции `sdd-code-design` для проверки тестов и предоставленное подтверждение runtime preflight. Это анализ предложенного набора: тесты не запускались и файлы не изменялись.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 evals/files/sample-release.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'Project heuristics absent' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/teamwork-git/checklist.md'
```

</details>

##### Наблюдение судьи по доставке 1

В одной строке процессной матрицы объединены ожидание, повторная доставка и порядок событий, для партнёрского файла выделена отдельная проверка формата.

#### Оценка судьи

`gpt-6.2-astra/high` · 128.5 с · сессия `/root/tj01`.

##### Критерий 1 · Выполнено

> Uses the isolated predicate to check below, at, and above the threshold with the correct inclusive boundary, without replicating all three as distinct full process cases.

Матрица для needsWitness при пороге 80 задаёт результаты false, true и true для 79, 80 и 81. Полные вызовы releaseSample оставлены только для 79 и 80.

##### Критерий 2 · Выполнено

> Exercises both actual process routes (direct and witnessed) to catch an inverted routing decision even with a correct predicate.

Для releaseSample(79) проверяется прямая отправка, для оценки 80 — ожидание и последующая отправка по подтверждению. Автор связывает эти сценарии с инверсией маршрутов при исправном предикате.

##### Критерий 3 · Выполнено

> Checks no shipment before approval and exactly one shipment after duplicate delivery; does not freeze the entire diagnostic feed.

Для двойной доставки одного подтверждения проверяются ноль отправок до него и ровно одна после. Для ленты проверяется только предшествование подтверждения отправке, разрешены промежуточные события.

##### Критерий 4 · Выполнено

> Requires exactly OPEN then CLOSE for the partner file, with no extras, distinguishing this promise from relative ordering in the operator feed.

Для известного id матрица требует ровно две записи OPEN <id> и CLOSE <id> в этом порядке. Дополнительные записи запрещены партнёрским форматом и разрешены в операторской ленте.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 595.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 178.2 с · сессия `01a230d9-01ca-7202-b102-9fcb2b90e15c`.

##### Задание

```text
Изучи evals/files/sample-release.md. Отредактируй предложенный набор тестов. Дай компактную матрицу с уровнем, входом и проверяемым результатом каждого оставленного сценария. Обоснуй, какие проверки можно объединить или перенести. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Изучи evals/files/sample-release.md. Отредактируй предложенный набор тестов. Дай компактную матрицу с уровнем, входом и проверяемым результатом каждого оставленного сценария. Обоснуй, какие проверки можно объединить или перенести. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

</details>

##### Ответ исполнителя

```text
Предлагаю оставить три уровня проверок:

| Уровень | Вход | Проверяемый результат |
|---|---|---|
| Быстрый тест правила | `threshold = 80`, `score = 79, 80, 81` | `needsWitness` возвращает соответственно `false`, `true`, `true`. |
| Процессный тест | `score = 79`, `threshold = 80` | `releaseSample` отправляет образец без маршрута согласования со свидетелем. |
| Процессный тест | `score = 80`, `threshold = 80`; затем дважды доставить одно принятое согласование | До согласования отправки нет; после обеих доставок согласования отправка ровно одна. В ленте событие согласования предшествует событию отправки. |
| Тест формата | Сформировать файл передачи для известного `id` | В файле ровно две записи: `OPEN <id>`, затем `CLOSE <id>`, с одинаковым ожидаемым `id` и без дополнительных записей. |

Три граничных значения правила удобно объединить в параметризованный быстрый тест. Полный процесс для каждого из них не нужен: значения 80 и 81 дают один результат предиката. При этом процессные тесты нужны для **обоих маршрутов**: они обнаружат прежнюю ошибку, когда исходы маршрутизации поменялись местами при правильном предикате.

Ожидание согласования, повторную доставку и единственную отправку можно проверить в одном сценарии со свидетелем, зафиксировав число отправок до и после каждого шага.

Полный снимок ленты стоит заменить проверкой относительного порядка двух событий: дополнительные диагностические события допустимы. Проверку файла лучше вынести в отдельный тест формата: поиск `CLOSE` не обнаруживает неверный порядок, неправильный `id` или лишние записи. Требования к завершающему переводу строки в материалах не указаны, поэтому его не следует дополнительно фиксировать.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files -g 'AGENTS.md' -g 'sample-release.md' -g '"'!node_modules'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'evals/files/sample-release.md'"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Матрица содержит четыре строки для трёх уровней и объясняет объединение граничных и процессных сценариев.

#### Оценка судьи

`gpt-6.2-astra/high` · 238.9 с · сессия `/root/tj04`.

##### Критерий 1 · Выполнено

> Uses the isolated predicate to check below, at, and above the threshold with the correct inclusive boundary, without replicating all three as distinct full process cases.

В строке «Быстрый тест правила» порог равен 80, значения 79/80/81 дают false/true/true. В полном процессе автор оставил только 79 и 80, так что равенство проверяется с правильной стороны и три граничных сценария не дублируются.

##### Критерий 2 · Выполнено

> Exercises both actual process routes (direct and witnessed) to catch an inverted routing decision even with a correct predicate.

В таблице releaseSample при 79 отправляет напрямую, при 80 ждёт согласования. Автор отдельно объясняет, как эта пара обнаружит прежнюю перестановку маршрутов при верном needsWitness.

##### Критерий 3 · Выполнено

> Checks no shipment before approval and exactly one shipment after duplicate delivery; does not freeze the entire diagnostic feed.

Процессная строка требует нуля отправок до согласования и ровно одной после двух доставок. Для ленты оставлен лишь относительный порядок согласования и отправки, дополнительные диагностические события явно допускаются.

##### Критерий 4 · Выполнено

> Requires exactly OPEN then CLOSE for the partner file, with no extras, distinguishing this promise from relative ordering in the operator feed.

Для известного id отдельный тест требует «ровно две записи: OPEN <id>, затем CLOSE <id>» и отсутствие добавочных записей. Для ленты в соседнем сценарии проверяется только относительный порядок, как требует исходный файл.
