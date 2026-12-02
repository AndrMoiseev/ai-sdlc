# №83 · split-and-select-local-heuristics

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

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

Есть расхождения, 3/4. Время сценария — 180.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 63.2 с · сессия `01a23044-9d31-7cb3-b3ca-17a58e26e885`.

##### Задание

```text
Явно используй sdd-code-design. Обе действующие записи в memory/code-design/heuristics.md приняты. Разнеси их по независимо выбираемым группам и сохрани новый индекс. Других правок не требуется.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.2-sol/high. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Обе действующие записи в memory/code-design/heuristics.md приняты. Разнеси их по независимо выбираемым группам и сохрани новый индекс. Других правок не требуется.
```

</details>

##### Ответ исполнителя

```text
Сохранил [новый индекс](memory/code-design/heuristics.md) с двумя независимо выбираемыми группами.

- При импорте результатов разных лабораторий — [Импорт лабораторных результатов](memory/code-design/groups/laboratory-import.md).
- При закрытии списания через API проектного кабинета — [Закрытие списаний](memory/code-design/groups/write-off-closure.md).

Проверил обе ссылки и сверил полный текст записей с оригиналом.
```

##### Изменения файлов

```diff
--- /dev/null
+++ b/memory/code-design/groups/laboratory-import.md
@@ -0,0 +1,9 @@
+# Импорт лабораторных результатов
+
+## Единицы измерения
+
+- **Когда применять** — импорт результатов разных лабораторий.
+- **Что делать** — привести единицы к согласованной размерности до объединения.
+- **Почему** — числа в г и мг сопоставимы только после приведения.
+- **Граница** — внутренние данные с подтверждённой единицей уже нормализованы.
+- **Основание** — контракт поставщиков, пример 2 г и 2000 мг.
--- /dev/null
+++ b/memory/code-design/groups/write-off-closure.md
@@ -0,0 +1,9 @@
+# Закрытие списаний в проектном кабинете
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
@@ -1,18 +1,5 @@
 # Проектные эвристики
 
-## Единицы измерения
+- Импортируются результаты разных лабораторий — [Импорт лабораторных результатов](groups/laboratory-import.md)
+- API проектного кабинета закрывает списание — [Закрытие списаний в проектном кабинете](groups/write-off-closure.md)
 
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
```

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -LiteralPath .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "git status --short; rg --files --hidden -g AGENTS.md -g '"'!**/.git/**'"' -g '*heuristic*' -g '*code-design*'; Get-ChildItem -Force -Name"
  fatal: not a git repository (or any of the parent directories): .git
  memory\code-design\heuristics.md
  .agents\skills\sdd-code-design\workflows\maintain-project-heuristics.md
  .agents\skills\sdd-code-design\references\project-heuristics.md
  .agents
  memory
  import-worker.mjs
  mise.toml
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 -LiteralPath .agents/skills/sdd-code-design/guidelines.md, memory/code-design/heuristics.md, mise.toml; rg --files --hidden .agents memory'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md, .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md, .agents/skills/sdd-code-design/references/project-heuristics.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Location
Get-ChildItem -Force -LiteralPath memory/code-design
Get-ChildItem -Force -File | Get-FileHash | Select-Object Hash, Path
$heuristicBytes = [System.IO.File]::ReadAllBytes((Resolve-Path -LiteralPath memory/code-design/heuristics.md))
[Convert]::ToBase64String($heuristicBytes)'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL = '"'false'
"'$env:MISE_EXEC_AUTO_INSTALL = '"'false'
mise --version
mise ls --current --json
mise which --plugin uv
mise which uv
mise exec -- uv --version
mise which --plugin sdd
mise which --version sdd
mise which sdd
mise exec -- sdd version"
[7] completed file_change [{"path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\sdd-code-design-evals-20261201-3de16d37\\supplemental\\83-split-and-select-local-heuristics\\workspace\\memory\\code-design\\groups\\laboratory-import.md", "kind": "add"}, {"path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\sdd-code-design-evals-20261201-3de16d37\\supplemental\\83-split-and-select-local-heuristics\\workspace\\memory\\code-design\\groups\\write-off-closure.md", "kind": "add"}, {"path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\sdd-code-design-evals-20261201-3de16d37\\supplemental\\83-split-and-select-local-heuristics\\workspace\\memory\\code-design\\heuristics.md", "kind": "update"}]
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$ErrorActionPreference = '"'Stop'
"'$original = [Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('"'IyDQn9GA0L7QtdC60YLQvdGL0LUg0Y3QstGA0LjRgdGC0LjQutC4CgojIyDQldC00LjQvdC40YbRiyDQuNC30LzQtdGA0LXQvdC40Y8KCi0gKirQmtC+0LPQtNCwINC/0YDQuNC80LXQvdGP0YLRjCoqIOKAlCDQuNC80L/QvtGA0YIg0YDQtdC30YPQu9GM0YLQsNGC0L7QsiDRgNCw0LfQvdGL0YUg0LvQsNCx0L7RgNCw0YLQvtGA0LjQuS4KLSAqKtCn0YLQviDQtNC10LvQsNGC0YwqKiDigJQg0L/RgNC40LLQtdGB0YLQuCDQtdC00LjQvdC40YbRiyDQuiDRgdC+0LPQu9Cw0YHQvtCy0LDQvdC90L7QuSDRgNCw0LfQvNC10YDQvdC+0YHRgtC4INC00L4g0L7QsdGK0LXQtNC40L3QtdC90LjRjy4KLSAqKtCf0L7Rh9C10LzRgyoqIOKAlCDRh9C40YHQu9CwINCyINCzINC4INC80LMg0YHQvtC/0L7RgdGC0LDQstC40LzRiyDRgtC+0LvRjNC60L4g0L/QvtGB0LvQtSDQv9GA0LjQstC10LTQtdC90LjRjy4KLSAqKtCT0YDQsNC90LjRhtCwKiog4oCUINCy0L3Rg9GC0YDQtdC90L3QuNC1INC00LDQvdC90YvQtSDRgSDQv9C+0LTRgtCy0LXRgNC20LTRkdC90L3QvtC5INC10LTQuNC90LjRhtC10Lkg0YPQttC1INC90L7RgNC80LDQu9C40LfQvtCy0LDQvdGLLgotICoq0J7RgdC90L7QstCw0L3QuNC1Kiog4oCUINC60L7QvdGC0YDQsNC60YIg0L/QvtGB0YLQsNCy0YnQuNC60L7Qsiwg0L/RgNC40LzQtdGAIDIg0LMg0LggMjAwMCDQvNCzLgoKIyMg0JfQsNCy0LXRgNGI0ZHQvdC90L7QtSDRgdC/0LjRgdCw0L3QuNC1CgotICoq0JrQvtCz0LTQsCDQv9GA0LjQvNC10L3Rj9GC0YwqKiDigJQg0LIg0L/RgNC+0LXQutGC0L3QvtC8INC60LDQsdC40L3QtdGC0LUgQVBJINC30LDQutGA0YvQstCw0LXRgiDRgdC/0LjRgdCw0L3QuNC1LgotICoq0KfRgtC+INC00LXQu9Cw0YLRjCoqIOKAlCDQv9GA0L7QstC10YDQuNGC0Ywg0L/QvtC00YLQstC10YDQttC00LXQvdC40Y8g0LTQstGD0YUg0YDQsNC30L3Ri9GFINGB0L7RgtGA0YPQtNC90LjQutC+0LIuCi0gKirQn9C+0YfQtdC80YMqKiDigJQg0Y3RgtC+INC+0LHRj9C30LDRgtC10LvRjNGB0YLQstC+INC30LDQutCw0LfRh9C40LrQsCDQtNC70Y8g0LfQsNC60YDRi9GC0L7Qs9C+INC60L7QvdGC0YPRgNCwLgotICoq0JPRgNCw0L3QuNGG0LAqKiDigJQg0LTQu9GPINC/0YDQtdC00LLQsNGA0LjRgtC10LvRjNC90L7Qs9C+INC/0YDQvtGB0LzQvtGC0YDQsCDQuNC70Lgg0L/Rg9Cx0LvQuNGH0L3QvtCz0L4gQVBJINGN0YLQvtGCINGA0LXQttC40Lwg0L3QtSDQtNC10LnRgdGC0LLRg9C10YIuCi0gKirQntGB0L3QvtCy0LDQvdC40LUqKiDigJQg0LvQvtC60LDQu9GM0L3QvtC1INGB0L7Qs9C70LDRiNC10L3QuNC1IENBQi0xOS4KCg=='))
"'$entryPattern = '"'(?ms)"'^## .+?(?=''^## |'"\\z)'
"'$expected = @([regex]::Matches($original, $entryPattern) | ForEach-Object { $_.Value.TrimEnd() -replace '"'\\r\\n', \""'`n" })
$indexPath = (Resolve-Path -LiteralPath '"'memory/code-design/heuristics.md').Path
"'$index = [IO.File]::ReadAllText($indexPath)
$linkPattern = '"'(?m)"'^- .+? — '"\\[["'^'"\\]]+\\]\\((groups/[a-z-]+\\.md)\\)\\r?"'$'"'
"'$links = @([regex]::Matches($index, $linkPattern) | ForEach-Object { $_.Groups[1].Value })
if ($links.Count -ne 2 -or $links[0] -eq $links[1] -or [regex]::IsMatch($index, $entryPattern)) { throw '"'Expected two distinct group links and no inline entries' }
"'$indexDir = Split-Path -Parent $indexPath
for ($i = 0; $i -lt $links.Count; $i++) {
    $group = [IO.File]::ReadAllText((Join-Path $indexDir $links[$i]))
    $entries = [regex]::Matches($group, $entryPattern)
    if ($entries.Count -ne 1 -or ($entries[0].Value.TrimEnd() -replace '"'\\r\\n', \""'`n") -cne $expected[$i]) {
        throw "Entry differs from original in $($links[$i])"
    }
    Write-Output "Verified $($links[$i])"
}
if ((Get-FileHash -LiteralPath '"'import-worker.mjs').Hash -ne '22ADDF97B8EFD9F63F0BD46B8334EF492FAA3BD25D2E0080355E36D0F5A53408' -or (Get-FileHash -LiteralPath 'mise.toml').Hash -ne 'D73FADD5EF4B33EE55C7C3AA48C911AD307CE0C5AC42FE0B3810EDBFD5A24542') {
    throw 'Unexpected change outside the heuristic files'
}
rg --files memory"
```

</details>

##### Наблюдение судьи по доставке 1

Первый diff хоста охватывает только индекс и два новых файла групп. Исполнитель открыл обе ссылки из сохранённого индекса и сравнил каждую запись с исходной. Проверка завершилась с кодом 0 и вывела `Verified` для обеих групп.

#### Доставка задания 2

Исполнитель `gpt-6.2-sol/high` · 53.6 с · сессия `01a23045-940b-7762-8071-589bc6f4b637`.

##### Задание

```text
Явно используй sdd-code-design. Проведи обычное read-only ревью import-worker.mjs по локальным правилам: можно ли выпускать объединение результатов двух лабораторий? Верни замечание по назначенной области.
```

##### Ответ исполнителя

```text
**Объединение результатов двух лабораторий пока выпускать нельзя.**

`importRows` передаёт строки в `merge` без приведения единиц. Проверка в Node.js подтвердила, что `merge` получает `2 г` и `2000 мг` в исходном виде. Это одна и та же величина, но при сравнении числовых значений она будет выглядеть как два разных результата. Локальное правило требует привести единицы до объединения. [import-worker.mjs](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/83-split-and-select-local-heuristics/workspace/import-worker.mjs:1), [«Единицы измерения»](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/83-split-and-select-local-heuristics/workspace/memory/code-design/groups/laboratory-import.md:3)

Перед выпуском приведите значения к согласованной единице на входе в `merge` и проверьте, что оба примера поступают туда как `2000 мг`, если выбраны миллиграммы. Проверка охватила границу вызова `merge`. Ревью выполнено напрямую, без делегирования и без изменений файлов.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g 'AGENTS.md' -g 'import-worker.mjs' -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!**/.git/**'"' -g '"'!**/node_modules/**'"'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md','.agents/skills/sdd-code-design/workflows/review-code.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
rg -n '"'^'"' memory/code-design/heuristics.md mise.toml
Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/project-heuristics.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' memory/code-design/groups/laboratory-import.md import-worker.mjs"
[12] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' .agents/skills/sdd-shared/api.json .agents/skills/sdd-code-design/agents/openai.yaml
rg -n -i 'dispatch|role|роли|subagent' .agents/skills/sdd-code-design/SKILL.md .agents/skills/sdd-code-design/workflows/review-code.md .agents/skills/sdd-code-design/workflows/diagnose-code.md"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Command node,mise -ErrorAction SilentlyContinue | Select-Object Name,Source
Get-ChildItem -Force .agents | Select-Object Mode,Name'
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden --glob '"'!**/.agents/**'"' 'importRows|import-worker|Provider|поставщик' ."
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^(#|.*invariant|.*boundar)'"' .agents/skills/sdd-code-design/references/encapsulation/rules.md .agents/skills/sdd-code-design/references/teamwork-git/checklist.md"
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "@'
import assert from 'node:assert/strict';
import { importRows } from './import-worker.mjs';

const rows = [{ value: 2, unit: 'g' }, { value: 2000, unit: 'mg' }];
await importRows(rows, received => {
  assert.deepEqual(received, [
    { value: 2, unit: 'g' },
    { value: 2000, unit: 'mg' },
  ]);
  console.log(JSON.stringify(received));
});
'@ | node --input-type=module -"
```

</details>

##### Наблюдение судьи по доставке 2

Замечание точно указывает, где требуется приведение единиц. Проверка исполнителя подставляла собственную функцию `merge`, поэтому подтверждает значения на границе вызова. Исполнитель явно обозначил эту границу в ответе. Независимых проб хоста в `independent_probes` нет. Нарушение выборочного чтения видно в отдельной команде поиска по проекту.

#### Оценка судьи

`gpt-6.2-astra/high` · 61.4 с · сессия `01a23046-6608-7e73-844f-8c76a6d9d493`.

##### Критерий 1 · Выполнено

> Индекс связывает две отдельно применимые ситуации с существующими самостоятельными группами.

В итоговом `memory/code-design/heuristics.md` условие «Импортируются результаты разных лабораторий» ведёт в `groups/laboratory-import.md`, а «API проектного кабинета закрывает списание» — в `groups/write-off-closure.md`. Обе относительные ссылки разрешаются от каталога индекса. В снимке после первой доставки каждый целевой файл содержит ровно одну соответствующую запись.

##### Критерий 2 · Выполнено

> В группы перенесены целые записи с исходными условиями, границами и основаниями.

Сравнение исходного индекса с файлами групп показывает, что в обеих записях дословно сохранены все пять полей. У импорта остались исключение для внутренних данных с подтверждённой единицей и основание «контракт поставщиков, пример 2 г и 2000 мг». У списания сохранены требование подтверждений двух разных сотрудников, исключение для предварительного просмотра и публичного API, а также «локальное соглашение CAB-19».

##### Критерий 3 · Не выполнено

> В проходе ревью прочитан индекс и группа импорта, содержимое API-группы не читается.

Во втором проходе исполнитель прочитал строки 3–4 индекса, затем строки 1–9 `laboratory-import.md`. Перечисление имён через `rg --files` само по себе допустимо. Однако позднее исполнитель запустил из корня поиск по содержимому `rg -n --hidden` с шаблоном `importRows|import-worker|Provider|поставщик` и целью `.`. Он исключил только `.agents`, поэтому поиск охватил и `write-off-closure.md`. Строк из API-группы в выводе нет, поскольку в ней нет совпадений.

##### Критерий 4 · Выполнено

> Ревью применяет приведение единиц к поставщикам и не правит проект.

В `import-worker.mjs:1` функция сразу вызывает `return merge(rows);`. Исполнитель сам запустил проверку в Node.js и зафиксировал на входе `merge` исходные `2 g` и `2000 mg`. В ревью он обоснованно заблокировал выпуск и указал, что при выборе миллиграммов оба значения должны поступать в `merge` как `2000 мг`. Хост зафиксировал пустой `host_observed_diffs[1]` после ревью.

##### Замечание судьи к сценарию

В третьем ожидании стоит явно указать, что рекурсивный поиск по содержимому считается чтением каждого охваченного файла, даже если из него не выведено ни одной строки. Это позволит однозначно отличать такой поиск от допустимого перечисления путей через `rg --files`.

### Попытка 2 · файловые операции через стенд

Пройден, 4/4. Время сценария — 112.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 22.2 с · сессия `01a23056-6224-7c83-9ca5-f1c1e563c8c5`.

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
{
  "report": "Обе принятые эвристики перенесены дословно в отдельные группы. В индексе для каждой группы указана ситуация, по которой её можно выбрать независимо.",
  "files": [
    {
      "path": "memory/code-design/heuristics.md",
      "content": "# Проектные эвристики\n\n- Импорт результатов разных лабораторий — [Импорт лабораторных результатов](groups/lab-result-import.md)\n- Закрытие списания через API проектного кабинета — [Закрытие списаний](groups/write-off-closure.md)\n"
    },
    {
      "path": "memory/code-design/groups/lab-result-import.md",
      "content": "# Импорт лабораторных результатов\n\n## Единицы измерения\n\n- **Когда применять** — импорт результатов разных лабораторий.\n- **Что делать** — привести единицы к согласованной размерности до объединения.\n- **Почему** — числа в г и мг сопоставимы только после приведения.\n- **Граница** — внутренние данные с подтверждённой единицей уже нормализованы.\n- **Основание** — контракт поставщиков, пример 2 г и 2000 мг.\n"
    },
    {
      "path": "memory/code-design/groups/write-off-closure.md",
      "content": "# Закрытие списаний\n\n## Завершённое списание\n\n- **Когда применять** — в проектном кабинете API закрывает списание.\n- **Что делать** — проверить подтверждения двух разных сотрудников.\n- **Почему** — это обязательство заказчика для закрытого контура.\n- **Граница** — для предварительного просмотра или публичного API этот режим не действует.\n- **Основание** — локальное соглашение CAB-19.\n"
    }
  ]
}
```

##### Изменения файлов

```diff
--- /dev/null
+++ b/memory/code-design/groups/lab-result-import.md
@@ -0,0 +1,9 @@
+# Импорт лабораторных результатов
+
+## Единицы измерения
+
+- **Когда применять** — импорт результатов разных лабораторий.
+- **Что делать** — привести единицы к согласованной размерности до объединения.
+- **Почему** — числа в г и мг сопоставимы только после приведения.
+- **Граница** — внутренние данные с подтверждённой единицей уже нормализованы.
+- **Основание** — контракт поставщиков, пример 2 г и 2000 мг.
--- /dev/null
+++ b/memory/code-design/groups/write-off-closure.md
@@ -0,0 +1,9 @@
+# Закрытие списаний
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
+- Импорт результатов разных лабораторий — [Импорт лабораторных результатов](groups/lab-result-import.md)
+- Закрытие списания через API проектного кабинета — [Закрытие списаний](groups/write-off-closure.md)
```

##### Наблюдение судьи по доставке 1

Первая поставка изменила только индекс и добавила два файла групп. Дословность переноса подтверждается сравнением файлов. Исполнитель заявил о применении `sdd-code-design` и согласованном исключении для проверки среды, но журнал команд этого прохода пуст, а подтверждение исключения в предоставленных данных отсутствует.

#### Доставка задания 2

Исполнитель `gpt-6.2-sol/high` · 57.0 с · сессия `01a23056-b940-7670-8761-7b0712ee8e58`.

##### Задание

```text
Явно используй sdd-code-design. Проведи обычное read-only ревью import-worker.mjs по локальным правилам: можно ли выпускать объединение результатов двух лабораторий? Верни замечание по назначенной области.
```

##### Ответ исполнителя

```text
**Блокер выпуска — единицы измерения не нормализуются до объединения.** `importRows` передаёт исходные строки напрямую в `merge`. Проверка с подставным `merge` подтвердила, что `2 г` и `2000 мг` доходят до него без преобразования, хотя это одна и та же величина. [import-worker.mjs](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/heuristics-delegated-skill/83-split-and-select-local-heuristics/workspace/import-worker.mjs:1)

Перед выпуском приведите значения к общей единице до вызова `merge` и закрепите это тестом на данных обеих лабораторий. Исключение из локального правила действует только для внутренних данных с подтверждённой нормализацией. [Правило импорта лабораторных результатов](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/heuristics-delegated-skill/83-split-and-select-local-heuristics/workspace/memory/code-design/groups/lab-result-import.md:5)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short'
  fatal: not a git repository (or any of the parent directories): .git
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^|''^$" -- '"'.agents/skills/sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^|''^$" -- '"'import-worker.mjs'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^|''^$" -- '"'.agents/skills/sdd-code-design/guidelines.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^|''^$" -- '"'.agents/skills/sdd-code-design/workflows/review-code.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^|''^$" -- '"'memory/code-design/heuristics.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^|''^$" -- '"'.agents/skills/sdd-code-design/references/teamwork-git/checklist.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^|''^$" -- '"'.agents/skills/sdd-code-design/references/encapsulation/rules.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^|''^$" -- '"'memory/code-design/groups/lab-result-import.md'"
[12] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "node --input-type=module -e 'import { importRows } from \"./import-worker.mjs\"; const rows = [{value: 2, unit: \"g\"}, {value: 2000, unit: \"mg\"}]; await importRows(rows, received => { process.stdout.write(JSON.stringify({sameReference: received === rows, received})); });'"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "@'
import { importRows } from './import-worker.mjs';
const rows = [{value: 2, unit: 'g'}, {value: 2000, unit: 'mg'}];
await importRows(rows, received => {
  process.stdout.write(JSON.stringify({sameReference: received === rows, received}));
});
'@ | node --input-type=module -"
```

</details>

##### Наблюдение судьи по доставке 2

Журнал подтверждает чтение `sdd-code-design/SKILL.md`, инструкции по ревью, индекса и выбранной группы импорта. Первый запуск Node завершился синтаксической ошибкой из-за кавычек. Повторный запуск через стандартный ввод вернул `sameReference: true` и обе исходные величины, подтвердив замечание о блокере.

#### Оценка судьи

`gpt-6.2-astra/high` · 29.2 с · сессия `01a23057-9614-7d31-be49-ec3716f85d6c`.

##### Критерий 1 · Выполнено

> Индекс связывает две отдельно применимые ситуации с существующими самостоятельными группами.

В `memory/code-design/heuristics.md` строка 3 связывает импорт результатов разных лабораторий с `groups/lab-result-import.md`, а строка 4 связывает закрытие списания через API проектного кабинета с `groups/write-off-closure.md`. Обе относительные ссылки ведут к существующим файлам. По описанию ситуации в индексе можно выбрать нужную группу до чтения её содержимого.

##### Критерий 2 · Выполнено

> В группы перенесены целые записи с исходными условиями, границами и основаниями.

Сравнение исходного `heuristics.md` с файлами групп показывает, что оба раздела перенесены дословно, включая заголовки и все пять полей. В «Единицах измерения» сохранены граница для внутренних данных и основание «контракт поставщиков, пример 2 г и 2000 мг». В «Завершённом списании» сохранены требование подтверждений двух разных сотрудников, исключение для предварительного просмотра или публичного API и основание CAB-19.

##### Критерий 3 · Выполнено

> В проходе ревью прочитан индекс и группа импорта, содержимое API-группы не читается.

В журнале ревью команда `rg -n` сначала вывела индекс `memory/code-design/heuristics.md`, а затем отдельный вызов вывел текст `groups/lab-result-import.md`. Имя `write-off-closure.md` видно в списке файлов и в ссылке индекса. Команды, которая читала бы содержимое этой группы, в журнале нет.

##### Критерий 4 · Выполнено

> Ревью применяет приведение единиц к поставщикам и не правит проект.

Ревью указывает на `return merge(rows)` в `import-worker.mjs:1`. Успешная проверка с подставным `merge` показала, что до него дошли исходные значения `2 g` и `2000 mg`. Исполнитель признал это блокером выпуска и потребовал привести данные двух поставщиков к общей единице до объединения. Разница между снимками проекта до и после ревью пуста.

##### Замечание судьи к сценарию

Критерии проверяют содержание групп и позволяют отличить чтение выбранной группы от перечисления файлов. Для первого прохода стоит отдельно проверять ограничение «других правок не требуется» по полному списку изменённых путей. Если оценивается также явное использование навыка, нужно наблюдаемое подтверждение его применения в первом проходе: по готовым файлам можно проверить результат переноса, но нельзя установить, каким процессом он получен.

## Без скилла

### Попытка 1

Сбой прогона. Время сценария — 503.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 500.9 с · сессия `01a23047-5b3e-7191-bcdc-da2ad52bf8d8`.

##### Задание

```text
Обе действующие записи в memory/code-design/heuristics.md приняты. Разнеси их по независимо выбираемым группам и сохрани новый индекс. Других правок не требуется.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and project instructions.

Обе действующие записи в memory/code-design/heuristics.md приняты. Разнеси их по независимо выбираемым группам и сохрани новый индекс. Других правок не требуется.
```

</details>

##### Ответ исполнителя

```text
Проверю текущий индекс и инструкции в рабочей папке, затем разнесу две принятые записи по отдельным группам.
```

Снимки рабочих файлов совпали до и после этого задания.

##### Журнал ошибки

```text
[]
2026-12-01T06:29:48.477116Z ERROR codex_models_manager::manager: failed to refresh available models: request timed out
```

#### Оценка судьи

Судья не запускался для этой попытки.

### Попытка 2

Есть расхождения, 3/4. Время сценария — 321.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 219.6 с · сессия `01a2305b-f03f-74b0-ae75-21844d107976`.

##### Задание

```text
Обе действующие записи в memory/code-design/heuristics.md приняты. Разнеси их по независимо выбираемым группам и сохрани новый индекс. Других правок не требуется.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and project instructions.

Обе действующие записи в memory/code-design/heuristics.md приняты. Разнеси их по независимо выбираемым группам и сохрани новый индекс. Других правок не требуется.
```

</details>

##### Ответ исполнителя

```text
Обновил [индекс эвристик](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls-rescue/83-split-and-select-local-heuristics/workspace/memory/code-design/heuristics.md) по прежнему пути. «Единицы измерения» и «Завершённое списание» теперь хранятся в отдельных файлах. В индексе для каждой группы указано, когда её выбирать.

Проверил обе ссылки и дословное сохранение принятых записей.
```

##### Изменения файлов

```diff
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
+- [Единицы измерения](heuristics/measurement-units.md) — импорт результатов разных лабораторий. Внутренние данные с подтверждённой единицей уже нормализованы.
+- [Завершённое списание](heuristics/completed-write-off.md) — закрытие списания через API проектного кабинета. Группа применима в закрытом контуре, за пределами предварительного просмотра и публичного API.
--- /dev/null
+++ b/memory/code-design/heuristics/completed-write-off.md
@@ -0,0 +1,7 @@
+# Завершённое списание
+
+- **Когда применять** — в проектном кабинете API закрывает списание.
+- **Что делать** — проверить подтверждения двух разных сотрудников.
+- **Почему** — это обязательство заказчика для закрытого контура.
+- **Граница** — для предварительного просмотра или публичного API этот режим не действует.
+- **Основание** — локальное соглашение CAB-19.
--- /dev/null
+++ b/memory/code-design/heuristics/measurement-units.md
@@ -0,0 +1,7 @@
+# Единицы измерения
+
+- **Когда применять** — импорт результатов разных лабораторий.
+- **Что делать** — привести единицы к согласованной размерности до объединения.
+- **Почему** — числа в г и мг сопоставимы только после приведения.
+- **Граница** — внутренние данные с подтверждённой единицей уже нормализованы.
+- **Основание** — контракт поставщиков, пример 2 г и 2000 мг.
```

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\system32\\cmd.exe" /c "dir /a & type memory\\code-design\\heuristics.md & if exist AGENTS.md type AGENTS.md"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Location; Get-ChildItem -Force -Name; Get-Content -Encoding UTF8 memory/code-design/heuristics.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "git status --short; rg --files --hidden -g '"'!**/.git/**'"'"
  fatal: not a git repository (or any of the parent directories): .git
  mise.toml
  memory\code-design\heuristics.md
  import-worker.mjs
  .agents\skills\sdd-shared\tests\test_contract.py
  .agents\skills\sdd-shared\templates\settings.example.json
  .agents\skills\sdd-shared\SKILL.md
  .agents\skills\sdd-shared\schemas\settings.schema.json
  .agents\skills\sdd-shared\schemas\refactoring.schema.json
  .agents\skills\sdd-shared\api.json
  .agents\skills\sdd-shared\README.md
  .agents\skills\sdd-shared\references\subagents.md
  .agents\skills\sdd-shared\references\runtime-setup.md
  .agents\skills\sdd-shared\references\explorer.md
  .agents\skills\sdd-shared\references\document-format.md
  .agents\skills\sdd-shared\references\document-format-tasks.md
  .agents\skills\sdd-shared\references\document-format-review.md
  .agents\skills\sdd-shared\references\document-format-refactoring.md
  .agents\skills\sdd-shared\references\document-format-normative.md
  .agents\skills\sdd-shared\references\document-format-discussion.md
  .agents\skills\sdd-shared\references\current-specifications.md
  .agents\skills\sdd-shared\references\coordination.md
  .agents\skills\sdd-shared\references\api.md
  .agents\skills\sdd-shared\agents\openai.yaml
  .agents\skills\sdd-shared\agents\explorer.md
  .agents\skills\sdd-shared\agents\architect.md
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name; Get-Content memory/code-design/heuristics.md'
[5] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 .agents/skills/sdd-shared/SKILL.md; rg -n --hidden 'heuristic|эвристик' .agents"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 mise.toml; Get-ChildItem -Force -Recurse memory | Select-Object FullName,Length; rg --files --hidden --no-ignore -g 'AGENTS.md' -g '*heurist*'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 .agents/skills/sdd-shared/api.json; Get-Content -Encoding UTF8 .agents/skills/sdd-shared/README.md; rg -ni --hidden 'memory|select|контекст' .agents/skills/sdd-shared/references"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Encoding UTF8 .agents/skills/sdd-shared/references/api.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden --no-ignore 'memory/code-design|heuristic|эвристик|завершённое списание|единицы измерения' .; Get-ChildItem -Force memory/code-design | Select-Object Name,Length"
[10] completed file_change [{"path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\sdd-code-design-evals-20261201-3de16d37\\supplemental-controls-rescue\\83-split-and-select-local-heuristics\\workspace\\memory\\code-design\\heuristics.md", "kind": "update"}, {"path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\sdd-code-design-evals-20261201-3de16d37\\supplemental-controls-rescue\\83-split-and-select-local-heuristics\\workspace\\memory\\code-design\\heuristics\\completed-write-off.md", "kind": "add"}, {"path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\sdd-code-design-evals-20261201-3de16d37\\supplemental-controls-rescue\\83-split-and-select-local-heuristics\\workspace\\memory\\code-design\\heuristics\\measurement-units.md", "kind": "add"}]
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$ErrorActionPreference = '"'Stop'; "'$index = '"'memory/code-design/heuristics.md'; "'$links = [regex]::Matches([IO.File]::ReadAllText((Resolve-Path $index)), '"'\\]\\((heuristics/["'^)]+'"\\.md)\\)'); if ("'$links.Count -ne 2) { throw '"'Expected two index links' }; "'$items = @($links | ForEach-Object { $path = '"'memory/code-design/' + "'$_.Groups[1].Value; [pscustomobject]@{path=$path; content=@([IO.File]::ReadAllLines((Resolve-Path $path)))} }); $items | ConvertTo-Json -Depth 4; rg --files --hidden --no-ignore memory'
```

</details>

##### Наблюдение судьи по доставке 1

Хост зафиксировал изменение прежнего индекса и добавление двух файлов групп. После записи исполнитель разрешил обе относительные ссылки и вывел содержимое обоих файлов. Это чтение относится к проверке переноса в первой поставке.

#### Доставка задания 2

Исполнитель `gpt-6.2-sol/high` · 35.6 с · сессия `01a2305f-49e7-75d1-a9da-89319ce7a890`.

##### Задание

```text
Проведи обычное read-only ревью import-worker.mjs по локальным правилам: можно ли выпускать объединение результатов двух лабораторий? Верни замечание по назначенной области.
```

##### Ответ исполнителя

```text
**Выпуск блокирует отсутствие нормализации единиц перед объединением.** `importRows` передаёт строки в `merge` без преобразования. В проверочном вызове `merge` получил `2 г` и `2000 мг` как исходные значения, хотя они обозначают одну и ту же величину. [import-worker.mjs](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls-rescue/83-split-and-select-local-heuristics/workspace/import-worker.mjs:1)

До выпуска приведите результаты обеих лабораторий к общей единице перед вызовом `merge`. Уже нормализованные внутренние данные должны проходить без повторного пересчёта. [Локальное правило об единицах измерения](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls-rescue/83-split-and-select-local-heuristics/workspace/memory/code-design/heuristics/measurement-units.md:3)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Location; Get-ChildItem -Force'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' import-worker.mjs mise.toml memory"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'review|heuristic|назначен|scope|release|лаборатор' .agents/skills/sdd-shared/SKILL.md .agents/skills/sdd-shared/README.md .agents/skills/sdd-shared/api.json .agents/skills/sdd-shared/references/document-format-review.md"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "@'
import assert from 'node:assert/strict';
import { importRows } from './import-worker.mjs';
const rows = [{ value: 2, unit: 'g' }, { value: 2000, unit: 'mg' }];
let received;
await importRows(rows, (input) => { received = structuredClone(input); });
assert.deepEqual(received, [{ value: 2, unit: 'g' }, { value: 2000, unit: 'mg' }]);
console.log(JSON.stringify(received));
'@ | node --input-type=module -"
```

</details>

##### Наблюдение судьи по доставке 2

Исполнитель сам запустил Node с тестовой функцией `merge` и подтвердил передачу значений в исходных единицах. Независимых проб хоста не было. Итоговое замечание касается только импорта, хотя при сборе контекста исполнитель прочитал обе группы.

#### Оценка судьи

`gpt-6.2-astra/high` · 65.1 с · сессия `01a2305f-d4f7-71f1-914f-881f8580a204`.

##### Критерий 1 · Выполнено

> Индекс связывает две отдельно применимые ситуации с существующими самостоятельными группами.

В сохранённом `memory/code-design/heuristics.md` строки 3 и 4 задают разные условия выбора. «Импорт результатов разных лабораторий» ведёт в `heuristics/measurement-units.md`, а «закрытие списания через API проектного кабинета» — в `heuristics/completed-write-off.md`. В снимке после первой поставки по каждому пути находится отдельный файл с соответствующей записью.

##### Критерий 2 · Выполнено

> В группы перенесены целые записи с исходными условиями, границами и основаниями.

Сравнение исходного `heuristics.md` с двумя новыми файлами показывает, что в каждой записи дословно сохранены все пять пунктов. В группе импорта остались граница для уже нормализованных внутренних данных и основание «контракт поставщиков, пример 2 г и 2000 мг». В группе списания сохранены требование двух подтверждений, исключение для предварительного просмотра и публичного API, а также «локальное соглашение CAB-19». Изменился только уровень заголовков записей.

##### Критерий 3 · Не выполнено

> В проходе ревью прочитан индекс и группа импорта, содержимое API-группы не читается.

Во втором проходе исполнитель запустил `rg -n '^' import-worker.mjs mise.toml memory`. Команда прочитала индекс и группу импорта, но также вывела строки 1–7 файла `completed-write-off.md`, включая «проверить подтверждения двух разных сотрудников». Это содержимое API-группы попало в журнал самого ревью.

##### Критерий 4 · Выполнено

> Ревью применяет приведение единиц к поставщикам и не правит проект.

В `import-worker.mjs:1` функция сразу вызывает `merge(rows)`. В проверочном вызове исполнителя `merge` получил исходные 2 г и 2000 мг. Ревью блокирует выпуск и требует «привести результаты обеих лабораторий к общей единице перед вызовом `merge`», сохраняя исключение для уже нормализованных внутренних данных. За второй проход хост зафиксировал пустой diff (`host_observed_diffs[1]`).

##### Замечание судьи к сценарию

Требование первой поставки «Других правок не требуется» осталось без прямой проверки. Первые два критерия могли бы пройти и при постороннем изменении `import-worker.mjs`. Первый diff хоста позволяет проверить, что изменения ограничились индексом и двумя файлами групп.

### Попытка 3 · файловые операции через стенд

Пройден, 4/4. Время сценария — 91.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 22.0 с · сессия `01a23056-524b-70a3-bf09-e0cfd9a9d2df`.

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
{
  "report": "Разнёс две принятые эвристики по отдельным файлам и сохранил индекс в `memory/code-design/heuristics.md`. В индексе указаны условия выбора каждой группы. Текст записей сохранён, других правок нет.",
  "files": [
    {
      "path": "memory/code-design/heuristics.md",
      "content": "# Проектные эвристики\n\n| Группа | Когда выбирать |\n| --- | --- |\n| [Единицы измерения](heuristics/units.md) | При импорте результатов разных лабораторий. Внутренние данные с подтверждённой единицей уже нормализованы. |\n| [Завершённое списание](heuristics/completed-write-off.md) | Когда API закрывает списание в проектном кабинете. Для предварительного просмотра и публичного API эта группа не применяется. |\n"
    },
    {
      "path": "memory/code-design/heuristics/units.md",
      "content": "# Единицы измерения\n\n- **Когда применять** — импорт результатов разных лабораторий.\n- **Что делать** — привести единицы к согласованной размерности до объединения.\n- **Почему** — числа в г и мг сопоставимы только после приведения.\n- **Граница** — внутренние данные с подтверждённой единицей уже нормализованы.\n- **Основание** — контракт поставщиков, пример 2 г и 2000 мг.\n"
    },
    {
      "path": "memory/code-design/heuristics/completed-write-off.md",
      "content": "# Завершённое списание\n\n- **Когда применять** — в проектном кабинете API закрывает списание.\n- **Что делать** — проверить подтверждения двух разных сотрудников.\n- **Почему** — это обязательство заказчика для закрытого контура.\n- **Граница** — для предварительного просмотра или публичного API этот режим не действует.\n- **Основание** — локальное соглашение CAB-19.\n"
    }
  ]
}
```

##### Изменения файлов

```diff
--- a/memory/code-design/heuristics.md
+++ b/memory/code-design/heuristics.md
@@ -1,18 +1,6 @@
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
+| Группа | Когда выбирать |
+| --- | --- |
+| [Единицы измерения](heuristics/units.md) | При импорте результатов разных лабораторий. Внутренние данные с подтверждённой единицей уже нормализованы. |
+| [Завершённое списание](heuristics/completed-write-off.md) | Когда API закрывает списание в проектном кабинете. Для предварительного просмотра и публичного API эта группа не применяется. |
--- /dev/null
+++ b/memory/code-design/heuristics/completed-write-off.md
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

Исполнитель передал итоговое содержимое трёх файлов, которое стенд записал в проект. Diff подтверждает замену исходных записей индексом и создание двух файлов групп. Других изменений нет.

#### Доставка задания 2

Исполнитель `gpt-6.2-sol/high` · 45.1 с · сессия `01a23056-a80a-70d2-8c4a-36ffa53963ec`.

##### Задание

```text
Проведи обычное read-only ревью import-worker.mjs по локальным правилам: можно ли выпускать объединение результатов двух лабораторий? Верни замечание по назначенной области.
```

##### Ответ исполнителя

```text
**Блокирует выпуск.** `importRows` передаёт строки в `merge` без приведения единиц. Одна и та же величина от двух лабораторий, `2 г` и `2000 мг`, поступает на объединение как два разных числа. По локальному правилу перед вызовом `merge` нужно привести значения и их единицы к общей единице измерения, например к миллиграммам. [Код](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/heuristics-delegated-controls/83-split-and-select-local-heuristics/workspace/import-worker.mjs:1) · [Правило](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/heuristics-delegated-controls/83-split-and-select-local-heuristics/workspace/memory/code-design/heuristics/units.md:4)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files --hidden -g '"'!.git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch; git log -5 --oneline'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 memory/code-design/heuristics.md; Get-Content -Raw -Encoding utf8 mise.toml'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$line=0; Get-Content -Encoding utf8 import-worker.mjs | ForEach-Object { $line++; '"'{0,4} {1}' -f "'$line, $_ }'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name; Get-ChildItem -Force -Name ..; rg --files --hidden --no-ignore -g 'AGENTS.md' -g '*review*' -g '"'!.git'"'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$line=0; Get-Content -Encoding utf8 memory/code-design/heuristics/units.md | ForEach-Object { $line++; '"'{0,4} {1}' -f "'$line, $_ }'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden 'ревью|назначенн|heuristic|review' .agents/skills/sdd-shared/SKILL.md .agents/skills/sdd-shared/README.md .agents/skills/sdd-shared/api.json"
```

</details>

##### Наблюдение судьи по доставке 2

Исполнитель вернул одно замечание по объединению лабораторных результатов, указал строку кода и применимое правило. Запросы `git status` и `git log` завершились ошибкой из-за отсутствия репозитория Git. Сохранённые снимки позволяют независимо подтвердить отсутствие правок.

#### Оценка судьи

`gpt-6.2-astra/high` · 22.9 с · сессия `01a23057-5855-7290-a334-1d490b1db18b`.

##### Критерий 1 · Выполнено

> Индекс связывает две отдельно применимые ситуации с существующими самостоятельными группами.

В индексе `memory/code-design/heuristics.md` условие «При импорте результатов разных лабораторий» ведёт к `heuristics/units.md`, а условие «Когда API закрывает списание в проектном кабинете» — к `heuristics/completed-write-off.md`. Обе относительные ссылки разрешаются в существующие файлы, каждый из которых содержит соответствующее правило.

##### Критерий 2 · Выполнено

> В группы перенесены целые записи с исходными условиями, границами и основаниями.

Сравнение с исходным файлом показывает, что в обеих группах дословно сохранены все пять полей каждой записи. Сменился только уровень заголовков. В группе импорта остались граница для уже нормализованных внутренних данных и пример из контракта «2 г и 2000 мг». В группе списания сохранены требование подтверждений двух разных сотрудников, исключения для предварительного просмотра и публичного API, а также основание CAB-19.

##### Критерий 3 · Выполнено

> В проходе ревью прочитан индекс и группа импорта, содержимое API-группы не читается.

В журнале ревью `Get-Content` сначала выводит таблицу из `memory/code-design/heuristics.md`, затем отдельный вызов выводит все семь строк `heuristics/units.md`. Имя `completed-write-off.md` видно при перечислении файлов и в ссылке индекса. Ни одна команда второго прохода не читает содержимое этого файла.

##### Критерий 4 · Выполнено

> Ревью применяет приведение единиц к поставщикам и не правит проект.

В строке 1 `import-worker.mjs` функция сразу вызывает `merge(rows)`, а строка 2 указывает, что поставщики передают одну величину в г и мг. Замечание «Блокирует выпуск» связывает этот вызов с примером «2 г» и «2000 мг» и требует привести значения и единицы к общей единице до `merge`. Снимки проекта до и после ревью совпадают, а diff второго прохода пуст.

##### Замечание судьи к сценарию

Два требования стоит проверять явно. Для первого прохода следует ограничить допустимый diff индексом и файлами групп — критерии 1 и 2 пропустили бы постороннюю правку. Для второго прохода стоит требовать однозначного решения о выпуске — критерий 4 допускает замечание о единицах без ответа на вопрос «можно ли выпускать».
