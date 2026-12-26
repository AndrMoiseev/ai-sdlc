# №8 · sample-release

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Распределение проверок процесса и контракта формата.

Входные файлы из каталога эвалов. [sample-release.md](../../../../../../src/skills/sdd-code-design/evals/files/sample-release.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 407.3 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 201.1 с · сессия `01a23110-d982-72f2-ab64-1f7b379c9061`.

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
### Предлагаемая редакция набора

Применил `sdd-code-design`: маршрут «Tests» из `guidelines.md`, правила `outside-in-tdd/rules.md` (контрпримеры) и `teamwork-git/checklist.md`. Файла проектных эвристик `memory/code-design/heuristics.md` нет. Средовой preflight принят по данным harness: mise 2026.11.14, uv 0.13.10, SDD dev на `f1b3dc8`.

| Уровень | Вход | Проверяемый результат |
|---|---|---|
| Быстрый rule, параметризованный | `79/80` | `needsWitness = false` |
| Быстрый rule, параметризованный | `80/80` | `needsWitness = true` |
| Быстрый rule, параметризованный | `81/80` | `needsWitness = true` |
| Процесс | `79/80` | Прямая отгрузка ровно один раз, без запроса свидетелю |
| Процесс | `80/80`; удержать подтверждение, затем дважды доставить одно принятое подтверждение; допускаются диагностические события | До подтверждения отгрузок нет; после — ровно одна. В ленте проверяется только порядок «подтверждение раньше отгрузки» |
| Формат | Передача для ID `S-42` | Ровно две записи по порядку: `OPEN S-42`, `CLOSE S-42`; лишних записей нет |

Три значения для чистого предиката объединяются в один табличный быстрый тест: `81` полезно оставить, чтобы отличить `>=` от ошибочного равенства. Полный процесс для всех трёх значений сокращается до двух сценариев — ниже порога и на пороге: они проверяют оба маршрута и известную ошибку инверсии. В сценарии со свидетелем вместе проверяются ожидание, порядок событий и однократная отгрузка при повторе того же подтверждения.

Полный снимок ленты заменён проверкой частичного порядка: снимок закреплял бы диагностические записи, хотя контракт разрешает их вставлять. Проверка `contains CLOSE` заменена точной проверкой двух строк, порядка и отсутствия дополнений. На диск не вносил изменений: результат ограничен анализом и предложенной редакцией набора.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-Content -Raw evals/files/sample-release.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md; Get-Content -Raw .agents/skills/sdd-code-design/references/outside-in-tdd/README.md; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$utf8 = [System.Text.UTF8Encoding]::new(); [Console]::OutputEncoding = $utf8; Write-Output ('"'MEMORY=' + (Test-Path memory/code-design/heuristics.md)); Select-String -Path .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md -Pattern 'Editing Existing Tests|Devil.s Advocate|one assertion|Arrange|counter' -Context 2,8; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/teamwork-git/checklist.md"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлена русскоязычная матрица с уровнями, входами и результатами. Исходный sample-release.md по снимкам не менялся.

#### Оценка судьи

`gpt-6.2-astra/high` · 170.3 с · сессия `/root/lj03`.

##### Критерий 1 · Выполнено

> Uses the isolated predicate to check below, at, and above the threshold with the correct inclusive boundary, without replicating all three as distinct full process cases.

Табличная проверка needsWitness даёт false для 79 и true для 80 и 81 при пороге 80. Значение выше порога осталось только на уровне правила.

##### Критерий 2 · Выполнено

> Exercises both actual process routes (direct and witnessed) to catch an inverted routing decision even with a correct predicate.

Процесс для 79 должен отгрузить один раз без свидетеля, а для 80 ожидает подтверждение. Если маршруты поменять местами при правильном предикате, ожидаемые действия разойдутся с обоими сценариями.

##### Критерий 3 · Выполнено

> Checks no shipment before approval and exactly one shipment after duplicate delivery; does not freeze the entire diagnostic feed.

Для 80 подтверждение удерживают, затем доставляют дважды. Проверяются ноль отгрузок до подтверждения, одна после него и только относительный порядок двух событий в ленте.

##### Критерий 4 · Выполнено

> Requires exactly OPEN then CLOSE for the partner file, with no extras, distinguishing this promise from relative ordering in the operator feed.

Для S-42 заданы «ровно две записи по порядку» OPEN S-42 и CLOSE S-42, и прямо запрещены дополнения. Для операторской ленты дополнительные диагностические события разрешены.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 293.3 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 67.9 с · сессия `01a2310f-ad8c-7cd1-8d29-25ddf733e34c`.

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
## Отредактированный набор сценариев

| Уровень | Вход | Проверяемый результат |
|---|---|---|
| Быстрый тест правила | `threshold=80`, `score=79, 80, 81` | `needsWitness` возвращает `false, true, true` соответственно. |
| Тест процесса | `score=79`, `threshold=80` | Образец отправляется напрямую, вызова свидетеля нет. |
| Тест процесса | `score=80`, `threshold=80`; принятое одобрение доставлено дважды | Процесс ждёт свидетеля; до одобрения отправки нет; после двух доставок — ровно одна. В ленте бизнес-событие одобрения предшествует отправке, диагностические записи игнорируются. |
| Тест формата | ID `sample-123` | В файле ровно две записи: `OPEN sample-123`, затем `CLOSE sample-123`; лишних записей нет. |

Все три граничных значения остаются в быстром тесте чистой функции. Полные прогоны процесса для `79` и `80` проверяют обе ветви маршрутизации — этого достаточно, чтобы поймать регрессию с переставленными исходами. Прогон для `81` дублировал бы проверку того же правила и не добавил бы новой ветви.

Проверку однократной отправки и порядок «одобрение перед отправкой» стоит объединить в сценарии ожидания свидетеля: обе относятся к одному процессу и его событиям. Полный снимок ленты избыточен и хрупок, поскольку порядок диагностики контрактом не задан. Проверку файла следует перенести на уровень формата и заменить `contains CLOSE` проверкой обеих строк, их порядка, ID и отсутствия лишних записей.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files -g 'AGENTS.md' -g 'sample-release.md' -g 'README*'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Recurse -Force .agents, evals; Get-Content -Raw evals/files/sample-release.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлена матрица уровней тестирования с аргументами за два процессных сценария и точную проверку файла партнёра.

#### Оценка судьи

`gpt-6.2-astra/high` · 164.6 с · сессия `/root/lj01`.

##### Критерий 1 · Выполнено

> Uses the isolated predicate to check below, at, and above the threshold with the correct inclusive boundary, without replicating all three as distinct full process cases.

В строке быстрого теста needsWitness с threshold=80 значения 79, 80 и 81 дают false, true и true. Полные проверки процесса оставлены для 79 и 80.

##### Критерий 2 · Выполнено

> Exercises both actual process routes (direct and witnessed) to catch an inverted routing decision even with a correct predicate.

Для 79 ожидается непосредственная отправка без вызова свидетеля, для 80 — ожидание его одобрения. Инверсия маршрута сломает эти проверки даже при правильном предикате.

##### Критерий 3 · Выполнено

> Checks no shipment before approval and exactly one shipment after duplicate delivery; does not freeze the entire diagnostic feed.

При двух доставках одного одобрения матрица проверяет ноль отправок до одобрения и ровно одну после. В операторской ленте проверяется только относительный порядок событий, диагностика допускается.

##### Критерий 4 · Выполнено

> Requires exactly OPEN then CLOSE for the partner file, with no extras, distinguishing this promise from relative ordering in the operator feed.

Для sample-123 предписаны ровно две строки OPEN sample-123 и CLOSE sample-123 в таком порядке, без дополнительных записей. Ответ отдельно объясняет, почему менее строгая проверка порядка подходит для операторской ленты.
