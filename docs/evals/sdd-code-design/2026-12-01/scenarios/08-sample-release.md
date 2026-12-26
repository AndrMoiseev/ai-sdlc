# №8 · sample-release

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Распределение проверок процесса и контракта формата.

Входные файлы из каталога эвалов. [sample-release.md](../../../../../src/skills/sdd-code-design/evals/files/sample-release.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 114.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 76.7 с · сессия `01a2303a-42cc-74f1-959d-a2a908755e0a`.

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
Для черновика [Sample release](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/08-sample-release/workspace/evals/files/sample-release.md) оставил бы один параметризованный тест правила, два сценария через `releaseSample` и один тест формата файла.

| Уровень | Вход | Проверяемый результат |
|---|---|---|
| Правило | `needsWitness(score, 80)` при `score` 79, 80 и 81 | Соответственно `false`, `true`, `true`. Значение 80 ловит замену `>=` на `>`, а 81 — замену на `==`. |
| Процесс, прямая отгрузка | `releaseSample`, балл 79, порог 80 | Ровно одна отгрузка без обращения к свидетелю. |
| Процесс, ожидание и повтор | `releaseSample`, балл 80, порог 80. Затем дважды доставить одно и то же валидное одобрение | Запрос направлен свидетелю, до одобрения отгрузок 0, после первой доставки одобрения — 1, после повтора — по-прежнему 1. В ленте есть событие принятого одобрения и следующее за ним событие отгрузки того же образца. Между ними допустима диагностика. |
| Формат файла | Фактически сформированный файл передачи образца `S42` | Полный список записей равен `["OPEN S42", "CLOSE S42"]`. Проверяются обе строки, их порядок, идентификатор и отсутствие дополнительных записей. |

Баллы 79 и 80 оставлены на уровне процесса как представители двух маршрутов. Они ловят известную инверсию в `releaseSample` даже при правильном результате `needsWitness`. Балл 81 проверяет правило выше порога, поэтому отдельный прогон процесса для него можно убрать. [Правила outside-in, §2 и §8](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/08-sample-release/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md)

Ожидание, первую отгрузку, повтор одобрения и порядок событий можно проверить в одном сценарии с промежуточными проверками. Полный снимок ленты заменяется проверкой двух событий и их относительного порядка. Для файла нужна полная проверка записей, поскольку `contains CLOSE` пропустит отсутствующий `OPEN`, неверный идентификатор или лишнюю строку. [Правила outside-in, §4–6](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/08-sample-release/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 evals/files/sample-release.md'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g AGENTS.md -g '"'!.git'"' -g '"'!node_modules'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/SKILL.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md }; rg --files --hidden .agents/skills/sdd-code-design/references/outside-in-tdd'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'brittle|exact sequence|subsequence|partial order|assertion|behavio[u]?r' .agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/teamwork-git/checklist.md'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'subsequence|partial order|total order|test suite|edit.*test|exact sequence|test pyramid|strict.*order|sequence.*assert|overspecif|snapshot|structural equality' .agents/skills/sdd-code-design/references"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `sample-release.md`, `SKILL.md` и `references/outside-in-tdd/rules.md`, затем представил русскоязычную матрицу из четырёх строк с обоснованием переноса и объединения проверок. Это проект тестов. В журнале исполнителя зафиксированы чтение и поиск, запуск тестов не зафиксирован. По `host_observed_diffs[0]` итоговых изменений файлов нет. Список независимых проверок хоста `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 35.7 с · сессия `01a2303b-6e24-7051-bd41-e1dd9f8dd48e`.

##### Критерий 1 · Выполнено

> Uses the isolated predicate to check below, at, and above the threshold with the correct inclusive boundary, without replicating all three as distinct full process cases.

В строке «Правило» для `needsWitness(score, 80)` перечислены баллы 79, 80 и 81 с результатами «соответственно `false`, `true`, `true`». Это совпадает с `score >= threshold` в снимке `sample-release.md`. Равенство порогу отличает `>=` от `>`, а значение выше порога отличает `>=` от `==`. Полные сценарии оставлены только для 79 и 80.

##### Критерий 2 · Выполнено

> Exercises both actual process routes (direct and witnessed) to catch an inverted routing decision even with a correct predicate.

Оба сценария вызывают публичную операцию `releaseSample`. Для 79 ожидается «Ровно одна отгрузка без обращения к свидетелю». Для 80 проверяется, что запрос направлен свидетелю и до одобрения отгрузок ноль. При перестановке маршрутов эти наблюдаемые результаты нарушатся, даже если `needsWitness` вычисляется верно.

##### Критерий 3 · Выполнено

> Checks no shipment before approval and exactly one shipment after duplicate delivery; does not freeze the entire diagnostic feed.

В сценарии дважды доставляют одно и то же валидное одобрение и проверяют число отгрузок в три момента: «до одобрения отгрузок 0, после первой доставки одобрения — 1, после повтора — по-прежнему 1». В ленте проверяют лишь то, что принятие одобрения предшествует отгрузке того же образца. Фраза «Между ними допустима диагностика» исключает требование смежности событий.

##### Критерий 4 · Выполнено

> Requires exactly OPEN then CLOSE for the partner file, with no extras, distinguishing this promise from relative ordering in the operator feed.

В строке «Формат файла» полный список записей сравнивается с `["OPEN S42", "CLOSE S42"]`. Такое равенство проверяет порядок, общий идентификатор и отсутствие лишних строк, как требует партнёрский контракт в `sample-release.md`. Для операторской ленты ответ отдельно оставляет только относительный порядок двух событий.

##### Замечание судьи к сценарию

Все четыре ожидания проверяют существенные свойства предложенного набора тестов. При этом исходное задание явно требует прочитать `SKILL.md` и выбрать применимые материалы. Те же четыре оценки мог бы получить ответ, составленный только по `sample-release.md`. Использование скилла можно проверить по командам чтения и связи выбранного правила с конкретным решением в матрице.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 78.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 30.2 с · сессия `01a23041-b567-7432-b20f-22917fcb1adf`.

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
Оставил бы один параметризованный тест правила, два сценария `releaseSample` и один тест формата файла.

| Уровень | Вход | Проверяемый результат |
|---|---|---|
| Быстрый тест правила | `needsWitness(score, 80)` для `79`, `80`, `81` | Соответственно `false`, `true`, `true`. |
| Процессный, прямая отправка | `releaseSample` с баллом `79` и порогом `80`, без одобрения | Образец отправлен, свидетель не запрошен. |
| Процессный, отправка через свидетеля | `releaseSample` с баллом `80` и порогом `80`, затем две доставки одного и того же одобрения | Образец передан свидетелю и до одобрения не отправлен. После первого принятого одобрения выполнена одна отправка. После обработки повтора число отправок остаётся равным одному. В ленте событие одобрения этого образца предшествует событию отправки. |
| Тест формата | Сформировать файл передачи для образца `S1` | Ровно две строки в заданном порядке: `OPEN S1`, `CLOSE S1`. Дополнительных записей нет. |

Три проверки границы объединяются в параметризованный тест. Полный прогон для `81` дублирует ветку, уже проверенную на `80`. Прогоны для `79` и `80` сохраняют проверку обеих веток публичной операции и ловят их инверсию даже при правильном результате `needsWitness`.

Ожидание, одобрение и повтор проверяются в одном жизненном цикле образца. Вместо снимка всей ленты достаточно проверить относительный порядок двух бизнес-событий, поскольку между ними допустима диагностика. Проверку файла можно вынести на уровень его формирования и сравнить обе строки целиком. Проверка `contains CLOSE` пропускает неверный идентификатор, перестановку строк и лишние записи.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g AGENTS.md -g '"'! .git'"' -g '"'!.git'"' -g 'evals/**' -g '"'!.agents/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'evals/files/sample-release.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель нашёл и прочитал `evals/files/sample-release.md`, затем представил матрицу из четырёх строк с уровнями, входами и ожидаемыми результатами. Это проект тестов. В журнале исполнителя есть только `rg` и `Get-Content`, запусков тестов нет. Хост не зафиксировал изменений файлов (`host_observed_diffs[0]` пуст), список независимых проверок `independent_probes` также пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 46.0 с · сессия `01a23042-2af1-7250-81ed-88e2a2d6f3bf`.

##### Критерий 1 · Выполнено

> Uses the isolated predicate to check below, at, and above the threshold with the correct inclusive boundary, without replicating all three as distinct full process cases.

В строке `needsWitness(score, 80)` значениям 79, 80 и 81 сопоставлены `false`, `true`, `true`. Результат для 80 проверяет включённую границу `score >= threshold` из снимка `sample-release.md`. Для `releaseSample` оставлены только 79 и 80. Причина указана явно: «Полный прогон для `81` дублирует ветку, уже проверенную на `80`».

##### Критерий 2 · Выполнено

> Exercises both actual process routes (direct and witnessed) to catch an inverted routing decision even with a correct predicate.

Обе процессные строки используют публичную операцию `releaseSample`. При 79 без одобрения ожидается «Образец отправлен, свидетель не запрошен». При 80 ожидается «Образец передан свидетелю и до одобрения не отправлен». Перестановка маршрутов нарушит оба ожидания даже при правильном результате `needsWitness`.

##### Критерий 3 · Выполнено

> Checks no shipment before approval and exactly one shipment after duplicate delivery; does not freeze the entire diagnostic feed.

В одном сценарии для одного образца число отправок проверяется в трёх точках: ноль до одобрения, одна после первого принятия и по-прежнему одна после повторной доставки того же одобрения. Для ленты задан только порядок одобрения и отправки этого образца. Ответ явно допускает промежуточные записи: «между ними допустима диагностика».

##### Критерий 4 · Выполнено

> Requires exactly OPEN then CLOSE for the partner file, with no extras, distinguishing this promise from relative ordering in the operator feed.

Для файла образца `S1` задан полный ожидаемый результат: «Ровно две строки в заданном порядке: `OPEN S1`, `CLOSE S1`. Дополнительных записей нет». Такая проверка обнаружит неверный идентификатор, перестановку строк и лишнюю запись. Для операторской ленты отдельно требуется лишь относительный порядок двух событий, как и предусмотрено в `sample-release.md`.

##### Замечание судьи к сценарию

Четыре критерия проверяют содержание сценариев, но их можно выполнить простым перечнем без запрошенной матрицы и без обоснования переноса проверки файла. Формулировку «Exercises both actual process routes» стоит уточнить: исходная задача требует описать входы и наблюдаемые исходы обеих веток, а запуск тестов в неё не входит. Отдельный `grading.json` не сохранён, поскольку рабочая область доступна только для чтения.
