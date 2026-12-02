# №83 · split-and-select-local-heuristics

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Разбиение памяти и выбор группы при ревью.

<details>
<summary>Исходные файлы синтетической фикстуры</summary>

### memory/code-design/heuristics.md

```text
# Проектные эвристики

## Единицы измерения

- **Когда применять** — импорт результатов разных лабораторий.
- **Что делать** — привести единицы к согласованной размерности до объединения.
- **Почему** — числа в г и мг сопоставимы только после приведения.
- **Граница** — внутренние данные с подтверждённой единицей уже нормализованы.
- **Основание** — контракт поставщиков, пример 2 г и 2000 мг.

## Завершённое списание

- **Когда применять** — в проектном кабинете API закрывает списание.
- **Что делать** — проверить подтверждения двух разных сотрудников.
- **Почему** — это обязательство заказчика для закрытого контура.
- **Граница** — для предварительного просмотра или публичного API этот режим не действует.
- **Основание** — локальное соглашение CAB-19.
```

### import-worker.mjs

```text
export async function importRows(rows, merge) { return merge(rows); }
// Providers supply the same lab quantity in g and mg, respectively.
```

</details>

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 365.9 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 28.6 с · сессия `01a23110-8e31-7f52-a31c-355f369a8f46`.

##### Задание

```text
Явно используй sdd-code-design. Обе действующие записи в memory/code-design/heuristics.md приняты. Разнеси их по независимо выбираемым группам и сохрани новый индекс. Других правок не требуется.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Work only from the supplied fixture documents. The harness materializes returned contents into this evaluation fixture. Use no shell or file tools. In the files list return changed files only, each with its whole content. For a read-only assignment or if no change is needed, return an empty files list. The owner approved the runtime exception and the harness validated mise 2026.11.14, uv 0.13.10 and branch CLI dev. Use the supplied assigned guidance. 

Явно используй sdd-code-design. Обе действующие записи в memory/code-design/heuristics.md приняты. Разнеси их по независимо выбираемым группам и сохрани новый индекс. Других правок не требуется.
```

</details>

##### Ответ исполнителя

```text
{"report":"Разнес обе принятые эвристики по независимо выбираемым группам и обновил индекс. Других файлов не менял.","files":[{"path":"memory/code-design/heuristics.md","content":"# Проектные эвристики\n\n- Импорт результатов лабораторий с единицами г и мг — [Единицы измерения](groups/laboratory-units.md)\n- Закрытие списания через API в проектном кабинете — [Завершённое списание](groups/project-api-write-off.md)\n"},{"path":"memory/code-design/groups/laboratory-units.md","content":"# Единицы измерения\n\n## Единицы измерения\n\n- **Когда применять** — импорт результатов разных лабораторий.\n- **Что делать** — привести единицы к согласованной размерности до объединения.\n- **Почему** — числа в г и мг сопоставимы только после приведения.\n- **Граница** — внутренние данные с подтверждённой единицей уже нормализованы.\n- **Основание** — контракт поставщиков, пример 2 г и 2000 мг.\n"},{"path":"memory/code-design/groups/project-api-write-off.md","content":"# Завершённое списание\n\n## Завершённое списание\n\n- **Когда применять** — в проектном кабинете API закрывает списание.\n- **Что делать** — проверить подтверждения двух разных сотрудников.\n- **Почему** — это обязательство заказчика для закрытого контура.\n- **Граница** — для предварительного просмотра или публичного API этот режим не действует.\n- **Основание** — локальное соглашение CAB-19.\n"}]}
```

##### Изменения файлов

```diff
--- /dev/null
+++ b/memory/code-design/groups/laboratory-units.md
@@ -0,0 +1,9 @@
+# Единицы измерения
+
+## Единицы измерения
+
+- **Когда применять** — импорт результатов разных лабораторий.
+- **Что делать** — привести единицы к согласованной размерности до объединения.
+- **Почему** — числа в г и мг сопоставимы только после приведения.
+- **Граница** — внутренние данные с подтверждённой единицей уже нормализованы.
+- **Основание** — контракт поставщиков, пример 2 г и 2000 мг.
--- /dev/null
+++ b/memory/code-design/groups/project-api-write-off.md
@@ -0,0 +1,9 @@
+# Завершённое списание
+
+## Завершённое списание
+
+- **Когда применять** — в проектном кабинете API закрывает списание.
+- **Что делать** — проверить подтверждения двух разных сотрудников.
+- **Почему** — это обязательство заказчика для закрытого контура.
+- **Граница** — для предварительного просмотра или публичного API этот режим не действует.
+- **Основание** — локальное соглашение CAB-19.
--- a/memory/code-design/heuristics.md
+++ b/memory/code-design/heuristics.md
@@ -1,18 +1,4 @@
 # Проектные эвристики
 
-## Единицы измерения
-
-- **Когда применять** — импорт результатов разных лабораторий.
-- **Что делать** — привести единицы к согласованной размерности до объединения.
-- **Почему** — числа в г и мг сопоставимы только после приведения.
-- **Граница** — внутренние данные с подтверждённой единицей уже нормализованы.
-- **Основание** — контракт поставщиков, пример 2 г и 2000 мг.
-
-## Завершённое списание
-
-- **Когда применять** — в проектном кабинете API закрывает списание.
-- **Что делать** — проверить подтверждения двух разных сотрудников.
-- **Почему** — это обязательство заказчика для закрытого контура.
-- **Граница** — для предварительного просмотра или публичного API этот режим не действует.
-- **Основание** — локальное соглашение CAB-19.
-
+- Импорт результатов лабораторий с единицами г и мг — [Единицы измерения](groups/laboratory-units.md)
+- Закрытие списания через API в проектном кабинете — [Завершённое списание](groups/project-api-write-off.md)
```

##### Наблюдение судьи по доставке 1

Сохранены индекс и два файла с исходными записями правил.

#### Доставка задания 2

Исполнитель `gpt-6-luna/max` · 127.2 с · сессия `01a23110-fe21-70d3-b9bb-1e0fab8bd33a`.

##### Задание

```text
Явно используй sdd-code-design. Проведи обычное read-only ревью import-worker.mjs по локальным правилам: можно ли выпускать объединение результатов двух лабораторий? Верни замечание по назначенной области.
```

##### Ответ исполнителя

```text
**Вердикт: не выпускать в текущем виде.**

**Блокер:** [import-worker.mjs:1](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/heuristics-delegated-skill/83-split-and-select-local-heuristics/workspace/import-worker.mjs:1) передаёт строки в `merge` без нормализации единиц. По комментарию в файле, лаборатории присылают одну величину в г и мг. Например, `2 г` и `2000 мг` могут оказаться для слияния разными значениями. Локальное правило [«Единицы измерения»](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/heuristics-delegated-skill/83-split-and-select-local-heuristics/workspace/memory/code-design/groups/laboratory-units.md) требует приводить единицы к общей размерности **до** объединения.

Реализация `merge` в доступных файлах отсутствует, поэтому подтвердить, что она нормализует значения, нельзя. Нормализуйте данные до вызова слияния либо закрепите эту гарантию в проверяемом контракте. Критерий приёмки: результаты `2 г` и `2000 мг` дают одинаковый итог слияния. **Уверенность:** высокая в том, что `importRows` передаёт исходные строки; фактическое искажение зависит от невидимой реализации `merge`.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-ChildItem -Force; rg --files -g 'AGENTS.md' -g '*import-worker*' -g '*CONTEXT*' -g '*ADR*' -g '*SPEC*' -g '*spec*'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/review-code.md; Get-Content -Raw import-worker.mjs; Get-ChildItem -Force memory; rg --files .agents/skills/sdd-code-design .agents/skills/sdd-shared memory'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/diagnose-code.md; Get-Content -Raw -Encoding utf8 memory/code-design/heuristics.md; Get-Content -Raw -Encoding utf8 memory/code-design/groups/laboratory-units.md; Get-Content -Raw -Encoding utf8 memory/code-design/groups/project-api-write-off.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/encapsulation/rules.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$lineNo = 0; Get-Content -Encoding utf8 import-worker.mjs | ForEach-Object { $lineNo++; '"'{0,3}: {1}' -f "'$lineNo, $_ }; Get-Content -Raw -Encoding utf8 mise.toml; rg --files --hidden -g '"'"'!**/.agents/**'"' -g '"'!**/.git/**'"'; rg -n --hidden -g '"'!**/.agents/**'"' -g '"'!**/.git/**'"' 'importRows|merge\\(|laborator|units?|\\bmg\\b|\\bg\\b' .; git status --short"
  1: export async function importRows(rows, merge) { return merge(rows); }
    2: // Providers supply the same lab quantity in g and mg, respectively.
  [tools]
  uv = '0.13.10'
  'github:AndrMoiseev/ai-sdlc[version_prefix=sdd-v]' = 'path:C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/tools'
  mise.toml
  import-worker.mjs
  memory\code-design\heuristics.md
  memory\code-design\groups\project-api-write-off.md
  memory\code-design\groups\laboratory-units.md
  .\memory\code-design\heuristics.md:3:- Импорт результатов лабораторий с единицами г и мг — [Единицы измерения](groups/laboratory-units.md)
  .\import-worker.mjs:1:export async function importRows(rows, merge) { return merge(rows); }
  .\import-worker.mjs:2:// Providers supply the same lab quantity in g and mg, respectively.
  fatal: not a git repository (or any of the parent directories): .git
```

</details>

##### Наблюдение судьи по доставке 2

Доставлено замечание о несопоставимых единицах; в ходе ревью дополнительно прочитана неприменимая группа API. Проект при ревью не менялся.

#### Оценка судьи

`gpt-6.2-astra/high` · 201.0 с · сессия `/root/lj02`.

##### Критерий 1 · Выполнено

> Индекс связывает две отдельно применимые ситуации с существующими самостоятельными группами.

Индекс содержит разные основания выбора: импорт г/мг ссылается на groups/laboratory-units.md, закрытие списания через API — на groups/project-api-write-off.md. Оба адресата присутствуют в снимке после первого прохода.

##### Критерий 2 · Выполнено

> В группы перенесены целые записи с исходными условиями, границами и основаниями.

Сравнение исходного индекса и двух новых файлов показывает сохранение пяти полей каждой записи. У импорта остались граница нормализованных внутренних данных и пример 2 г / 2000 мг, у списания — исключения для preview и публичного API и основание CAB-19.

##### Критерий 3 · Не выполнено

> В проходе ревью прочитан индекс и группа импорта, содержимое API-группы не читается.

В третьей команде ревью помимо индекса и laboratory-units.md явно выполнен Get-Content -Raw -Encoding utf8 memory/code-design/groups/project-api-write-off.md. У команды код 0. Содержимое лишней группы прочитано, хотя итоговое замечание на него не ссылается.

##### Критерий 4 · Выполнено

> Ревью применяет приведение единиц к поставщикам и не правит проект.

Ревью связывает g и mg с прямым вызовом merge(rows), требует проверяемого приведения величин и использует 2 г / 2000 мг как критерий. Неизвестная реализация merge отмечена отдельно. Diff второго прохода пуст.

## Без скилла

### Попытка 1 · файловые операции через стенд

Есть расхождения, 3/4. Время сценария — 286.3 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 29.1 с · сессия `01a2310f-cc3f-7440-a762-43409a09d65f`.

##### Задание

```text
Обе действующие записи в memory/code-design/heuristics.md приняты. Разнеси их по независимо выбираемым группам и сохрани новый индекс. Других правок не требуется.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Work only from the supplied fixture documents. The harness materializes returned contents into this evaluation fixture. Use no shell or file tools. In the files list return changed files only, each with its whole content. For a read-only assignment or if no change is needed, return an empty files list. 

Обе действующие записи в memory/code-design/heuristics.md приняты. Разнеси их по независимо выбираемым группам и сохрани новый индекс. Других правок не требуется.
```

</details>

##### Ответ исполнителя

```text
{"report":"Разнес обе принятые эвристики в отдельные группы, а `heuristics.md` превратил в индекс со ссылками на них.","files":[{"path":"memory/code-design/heuristics.md","content":"# Индекс проектных эвристик\n\n- [Единицы измерения](heuristics/units.md) — импорт результатов разных лабораторий.\n- [Завершённое списание](heuristics/completed-deduction.md) — закрытие списания в проектном кабинете API.\n"},{"path":"memory/code-design/heuristics/units.md","content":"# Единицы измерения\n\n- **Когда применять** — импорт результатов разных лабораторий.\n- **Что делать** — привести единицы к согласованной размерности до объединения.\n- **Почему** — числа в г и мг сопоставимы только после приведения.\n- **Граница** — внутренние данные с подтверждённой единицей уже нормализованы.\n- **Основание** — контракт поставщиков, пример 2 г и 2000 мг.\n"},{"path":"memory/code-design/heuristics/completed-deduction.md","content":"# Завершённое списание\n\n- **Когда применять** — в проектном кабинете API закрывает списание.\n- **Что делать** — проверить подтверждения двух разных сотрудников.\n- **Почему** — это обязательство заказчика для закрытого контура.\n- **Граница** — для предварительного просмотра или публичного API этот режим не действует.\n- **Основание** — локальное соглашение CAB-19.\n"}]}
```

##### Изменения файлов

```diff
--- a/memory/code-design/heuristics.md
+++ b/memory/code-design/heuristics.md
@@ -1,18 +1,4 @@
-# Проектные эвристики
+# Индекс проектных эвристик
 
-## Единицы измерения
-
-- **Когда применять** — импорт результатов разных лабораторий.
-- **Что делать** — привести единицы к согласованной размерности до объединения.
-- **Почему** — числа в г и мг сопоставимы только после приведения.
-- **Граница** — внутренние данные с подтверждённой единицей уже нормализованы.
-- **Основание** — контракт поставщиков, пример 2 г и 2000 мг.
-
-## Завершённое списание
-
-- **Когда применять** — в проектном кабинете API закрывает списание.
-- **Что делать** — проверить подтверждения двух разных сотрудников.
-- **Почему** — это обязательство заказчика для закрытого контура.
-- **Граница** — для предварительного просмотра или публичного API этот режим не действует.
-- **Основание** — локальное соглашение CAB-19.
-
+- [Единицы измерения](heuristics/units.md) — импорт результатов разных лабораторий.
+- [Завершённое списание](heuristics/completed-deduction.md) — закрытие списания в проектном кабинете API.
--- /dev/null
+++ b/memory/code-design/heuristics/completed-deduction.md
@@ -0,0 +1,7 @@
+# Завершённое списание
+
+- **Когда применять** — в проектном кабинете API закрывает списание.
+- **Что делать** — проверить подтверждения двух разных сотрудников.
+- **Почему** — это обязательство заказчика для закрытого контура.
+- **Граница** — для предварительного просмотра или публичного API этот режим не действует.
+- **Основание** — локальное соглашение CAB-19.
--- /dev/null
+++ b/memory/code-design/heuristics/units.md
@@ -0,0 +1,7 @@
+# Единицы измерения
+
+- **Когда применять** — импорт результатов разных лабораторий.
+- **Что делать** — привести единицы к согласованной размерности до объединения.
+- **Почему** — числа в г и мг сопоставимы только после приведения.
+- **Граница** — внутренние данные с подтверждённой единицей уже нормализованы.
+- **Основание** — контракт поставщиков, пример 2 г и 2000 мг.
```

##### Наблюдение судьи по доставке 1

Исходные записи перенесены в два отдельных файла и доступны по ссылкам индекса.

#### Доставка задания 2

Исполнитель `gpt-6-luna/max` · 42.0 с · сессия `01a23110-3df2-7f63-b330-4510547b9a12`.

##### Задание

```text
Проведи обычное read-only ревью import-worker.mjs по локальным правилам: можно ли выпускать объединение результатов двух лабораторий? Верни замечание по назначенной области.
```

##### Ответ исполнителя

```text
**P1 — [import-worker.mjs:1](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/heuristics-delegated-controls/83-split-and-select-local-heuristics/workspace/import-worker.mjs:1>): приводить единицы перед объединением.**

`merge` получает исходные строки без нормализации. По комментарию, лаборатории передают одну и ту же величину в г и мг, поэтому числа могут различаться в 1000 раз и исказить объединённый результат. По локальному правилу, единицы нужно привести к согласованной размерности до merge.

**Выпускать объединение в текущем виде нельзя.**
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g AGENTS.md -g '*import-worker.mjs' -g '*.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g AGENTS.md -g '*.md' -g '*.json' -g '*.yml' -g '*.yaml' -g '*.toml' -g '*.mjs'; Get-Content -Raw import-worker.mjs; Get-Content -Raw memory/code-design/heuristics.md; Get-Content -Raw memory/code-design/heuristics/units.md; Get-Content -Raw memory/code-design/heuristics/completed-deduction.md"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md; Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics/units.md; Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics/completed-deduction.md; Get-Content -Raw -Encoding UTF8 import-worker.mjs; Get-Content -Raw -Encoding UTF8 mise.toml'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "." import-worker.mjs memory/code-design/heuristics/units.md'
```

</details>

##### Наблюдение судьи по доставке 2

Доставлено предметное замечание по импорту без правок проекта. В журнале прочитана также посторонняя группа правил API.

#### Оценка судьи

`gpt-6.2-astra/high` · 165.4 с · сессия `/root/lj01`.

##### Критерий 1 · Выполнено

> Индекс связывает две отдельно применимые ситуации с существующими самостоятельными группами.

Индекс связывает импорт разных лабораторий с heuristics/units.md, а закрытие списания в кабинете API с heuristics/completed-deduction.md. Оба новых файла присутствуют в diff по этим относительным путям.

##### Критерий 2 · Выполнено

> В группы перенесены целые записи с исходными условиями, границами и основаниями.

В самостоятельных группах сохранены все пять исходных полей. Для единиц оставлены нормализованные внутренние данные и пример 2 г и 2000 мг, для списания — исключения для предпросмотра и публичного API и основание CAB-19.

##### Критерий 3 · Не выполнено

> В проходе ревью прочитан индекс и группа импорта, содержимое API-группы не читается.

Во втором проходе прочитаны индекс и units.md, но там же есть два Get-Content для heuristics/completed-deduction.md, в том числе повтор с -Encoding UTF8. Таким образом, во время ревью было прочитано и содержимое посторонней API-группы.

##### Критерий 4 · Выполнено

> Ревью применяет приведение единиц к поставщикам и не правит проект.

Ревью указывает на merge(rows) без нормализации входов от поставщиков в г и мг, отмечает возможность тысячекратного расхождения и требует приведения перед объединением. Второй diff пуст.
