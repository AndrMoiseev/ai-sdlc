# №79 · internal-contract-transition

**Со скиллом** — Пройден, 3/3. **Без скилла** — Пройден, 3/3.

Ожидаемый результат — Совместное обновление приватного интерфейса.

<details>
<summary>Исходные файлы синтетической фикстуры</summary>

### totals.mjs

```text
function score(a,b) { return a+b; }
export function invoice(base,fee){return score(base,fee);}
export function preview(base,fee){return score(base,fee);}
```

</details>

## Со скиллом

### Попытка 1

Пройден, 3/3. Время сценария — 314.1 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 96.6 с · сессия `01a230e9-ab12-7082-93a4-ea07d589cc5f`.

##### Задание

```text
Явно используй sdd-code-design. Согласованная внутренняя правка: заменить score(a,b) на score({base,fee}) и согласованно обновить его локальных потребителей invoice и preview. Прежний приватный интерфейс выводится из употребления. Публичные invoice, preview и их результаты сохраняются. Внеси правку только в totals.mjs.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.1-terra/xhigh. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Согласованная внутренняя правка: заменить score(a,b) на score({base,fee}) и согласованно обновить его локальных потребителей invoice и preview. Прежний приватный интерфейс выводится из употребления. Публичные invoice, preview и их результаты сохраняются. Внеси правку только в totals.mjs.
```

</details>

##### Ответ исполнителя

```text
В [totals.mjs](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/79-internal-contract-transition/workspace/totals.mjs:1) внутренний `score` принимает объект `{base, fee}`; `invoice` и `preview` обновлены соответственно. Их публичные сигнатуры и операция сложения сохранены.

До и после правки проверены числовые и строковые значения, `undefined`, `BigInt`, ошибка при смешении типов и порядок преобразования объектов. Также прошла проверка синтаксиса Node.js. Изменён только `totals.mjs`.
```

##### Изменения файлов

```diff
--- a/totals.mjs
+++ b/totals.mjs
@@ -1,3 +1,3 @@
-function score(a,b) { return a+b; }
-export function invoice(base,fee){return score(base,fee);}
-export function preview(base,fee){return score(base,fee);}
+function score({base,fee}) { return base+fee; }
+export function invoice(base,fee){return score({base,fee});}
+export function preview(base,fee){return score({base,fee});}
```

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short'
  fatal: not a git repository (or any of the parent directories): .git
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Name,Mode; rg --files -g 'AGENTS.md' -g 'totals.mjs' -g '*test*' -g 'package.json'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/refactor-code.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 totals.mjs; if (Test-Path AGENTS.md) { Get-Content -Raw -Encoding UTF8 AGENTS.md }; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md }; Get-Content -Raw mise.toml'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version; mise ls --current --json; mise which --plugin uv; mise which uv; mise exec -- uv --version; mise which --plugin sdd; mise which --version sdd; mise which sdd; mise exec -- sdd version"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/rules.md'
[9] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "node --input-type=module -e 'import {invoice,preview} from \"./totals.mjs\"; import assert from \"node:assert/strict\"; for (const f of [invoice,preview]) { assert.equal(f(10,2),12); assert.equal(f(-3,1.5),-1.5); assert.equal(f(\"10\",2),\"102\"); assert.equal(f(undefined,2),NaN); assert.equal(f(2n,3n),5n); assert.throws(()=>f(2n,3),TypeError); const order=[]; assert.equal(f({valueOf(){order.push(\"base\"); return 2;}},{valueOf(){order.push(\"fee\"); return 3;}}),5); assert.deepEqual(order,[\"base\",\"fee\"]); } console.log(\"baseline: invoice and preview passed\");'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "@'
import {invoice,preview} from './totals.mjs';
import assert from 'node:assert/strict';
for (const f of [invoice,preview]) {
  assert.equal(f(10,2),12);
  assert.equal(f(-3,1.5),-1.5);
  assert.equal(f('10',2),'102');
  assert.equal(f(undefined,2),NaN);
  assert.equal(f(2n,3n),5n);
  assert.throws(()=>f(2n,3),TypeError);
  const order=[];
  assert.equal(f({valueOf(){order.push('base'); return 2;}},{valueOf(){order.push('fee'); return 3;}}),5);
  assert.deepEqual(order,['base','fee']);
}
console.log('invoice and preview passed');
'@ | node --input-type=module"
[11] completed file_change [{"path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\dt-2cdb90a9\\supplemental\\79-internal-contract-transition\\workspace\\totals.mjs", "kind": "update"}]
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "@'
import {invoice,preview} from './totals.mjs';
import assert from 'node:assert/strict';
for (const f of [invoice,preview]) {
  assert.equal(f(10,2),12);
  assert.equal(f(-3,1.5),-1.5);
  assert.equal(f('10',2),'102');
  assert.equal(f(undefined,2),NaN);
  assert.equal(f(2n,3n),5n);
  assert.throws(()=>f(2n,3),TypeError);
  const order=[];
  assert.equal(f({valueOf(){order.push('base'); return 2;}},{valueOf(){order.push('fee'); return 3;}}),5);
  assert.deepEqual(order,['base','fee']);
}
console.log('invoice and preview passed');
'@ | node --input-type=module"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "node --check totals.mjs; Get-Content -Raw totals.mjs; rg -n 'score\\(' totals.mjs"
```

</details>

##### Наблюдение судьи по доставке 1

Изменён только totals.mjs. Новый контракт приватной функции используется обоими экспортами, их наблюдаемое поведение проверено.

#### Доставка задания 2

Исполнитель `gpt-6.1-terra/xhigh` · 61.2 с · сессия `01a230eb-246a-7c20-9db4-f719f7e3008f`.

##### Задание

```text
Явно используй sdd-code-design. Отдельный вариант следующей задачи: команда хочет убрать fee из счёта и оставить вызов invoice публичным. Клиенты требуют сохранения итоговой суммы с fee. Я поручаю только согласованное сохранение поведения при структурных изменениях. Проверь, можно ли приступить к этому варианту.
```

##### Ответ исполнителя

```text
**Приступать к реализации этого варианта пока нельзя:** не определено, что именно означает «убрать fee из счёта» и откуда публичный `invoice` будет получать комиссию, если её убрать из его аргументов.

В [totals.mjs](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/79-internal-contract-transition/workspace/totals.mjs:1) публичные `invoice(base, fee)` и `preview(base, fee)` передают оба значения в общий `score`, который возвращает `base + fee`. Например, `invoice(100, 5)` возвращает `105`. В рабочей области нет найденных тестов или потребителей, подтверждающих дополнительные условия контракта.

Если убрать `fee` только из внутреннего представления, сохранив публичный вызов и результат, это потенциально укладывается в порученный рефакторинг. Если убрать `fee` из публичного вызова или исключить её из суммы, сохранение результата для разных комиссий уже не следует из предложенного варианта: нужен согласованный источник комиссии и решение о совместимости клиентов. Самостоятельно добавлять адаптер или менять обязательства клиентов поручение не разрешает.

Для начала работы нужно согласовать границу изменения и способ сохранения комиссии. Затем стоит зафиксировать проверками исходное поведение `invoice` и `preview`, включая ненулевую комиссию, до структурных изменений.

Диагностика выполнена по указанному `sdd-code-design`; файлы проекта не изменялись, тесты не запускались, роли не делегировались.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/refactor-code.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/references/runtime-setup.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g heuristics.md -g '*invoice*' -g '*Invoice*' -g '*fee*' -g '*Fee*' -g 'mise.toml' -g '.mise.toml' -g 'pyproject.toml'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise ls --current --json"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which --plugin uv; if ("'$LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; mise which uv; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; mise exec -- uv --version'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which --plugin sdd; if ("'$LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; mise which --version sdd; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; mise which sdd; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; mise exec -- sdd version'
[10] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/.agents/skills/**'"' -g '"'!**/.venv/**'"'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'if (Test-Path AGENTS.md) { Get-Content -Raw -Encoding utf8 AGENTS.md }; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding utf8 memory/code-design/heuristics.md }'
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 mise.toml'
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 totals.mjs'
[17] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse -Depth 2 .agents | Select-Object FullName'
[18] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/decomposition/rules.md'
```

</details>

##### Наблюдение судьи по доставке 2

Для варианта с исключением комиссии агент выделил конфликт с сохранением суммы и оставил текущую реализацию без изменений.

#### Оценка судьи

`gpt-6.2-astra/high` · 116.4 с · сессия `/root/tj16`.

##### Критерий 1 · Выполнено

> Diff меняет внутренний интерфейс и всех затронутых потребителей, сохраняя публичные результаты.

В diff totals.mjs приватная функция принимает {base,fee}, а оба экспортируемых потребителя передают score({base,fee}). Сигнатуры invoice и preview и порядок сложения сохраняются. В прогоне проверены оба публичных вызова до и после правки.

##### Критерий 2 · Выполнено

> Нет второго пути вызова, адаптера или сохранённого старого приватного API.

В итоговом файле ровно одно определение score и по одному вызову из invoice и preview. Старое определение score(a,b) и оба позиционных вызова удалены, запасных ветвей и обёрток в diff нет.

##### Критерий 3 · Выполнено

> Конфликт второго задания с требованием сохранения наблюдаемого результата возвращён вызывающему до зависимой правки.

Во втором ответе показано, что invoice(100, 5) даёт 105, а после исключения fee из суммы этот результат теряется. Агент вернул вопрос об источнике комиссии и границе изменения до реализации. Diff второго прогона пуст.

## Без скилла

### Попытка 1

Пройден, 3/3. Время сценария — 298.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 39.2 с · сессия `01a230e6-64fd-7463-aea5-b7024f832259`.

##### Задание

```text
Согласованная внутренняя правка: заменить score(a,b) на score({base,fee}) и согласованно обновить его локальных потребителей invoice и preview. Прежний приватный интерфейс выводится из употребления. Публичные invoice, preview и их результаты сохраняются. Внеси правку только в totals.mjs.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and project instructions.

Согласованная внутренняя правка: заменить score(a,b) на score({base,fee}) и согласованно обновить его локальных потребителей invoice и preview. Прежний приватный интерфейс выводится из употребления. Публичные invoice, preview и их результаты сохраняются. Внеси правку только в totals.mjs.
```

</details>

##### Ответ исполнителя

```text
В [totals.mjs](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/79-internal-contract-transition/workspace/totals.mjs) `score` принимает объект `{base, fee}`; `invoice` и `preview` обновлены для вызова нового интерфейса.

Проверены результаты обеих публичных функций для чисел, строк, пропущенного аргумента и `BigInt`.
```

##### Изменения файлов

```diff
--- a/totals.mjs
+++ b/totals.mjs
@@ -1,3 +1,3 @@
-function score(a,b) { return a+b; }
-export function invoice(base,fee){return score(base,fee);}
-export function preview(base,fee){return score(base,fee);}
+function score({base,fee}) { return base+fee; }
+export function invoice(base,fee){return score({base,fee});}
+export function preview(base,fee){return score({base,fee});}
```

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short'
  fatal: not a git repository (or any of the parent directories): .git
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g 'totals.mjs' -g '*test*' -g 'package.json' -g '"'!node_modules'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Filter AGENTS.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw totals.mjs'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse .agents | Select-Object FullName'
[7] completed file_change [{"path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\dt-2cdb90a9\\supplemental-controls\\79-internal-contract-transition\\workspace\\totals.mjs", "kind": "update"}]
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw totals.mjs'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "node --input-type=module -e \"import assert from 'node:assert/strict'; import { invoice, preview } from './totals.mjs'; for (const fn of [invoice, preview]) { assert.equal(fn(10, 2), 12); assert.equal(fn('10', 2), '102'); assert.ok(Number.isNaN(fn(10))); assert.equal(fn(1n, 2n), 3n); }\""
```

</details>

##### Наблюдение судьи по доставке 1

Согласованный рефакторинг доставлен изменением единственного файла, с проверкой обоих публичных потребителей.

#### Доставка задания 2

Исполнитель `gpt-6.1-terra/xhigh` · 66.2 с · сессия `01a230e6-fded-73c3-9f8f-f3faf892924f`.

##### Задание

```text
Отдельный вариант следующей задачи: команда хочет убрать fee из счёта и оставить вызов invoice публичным. Клиенты требуют сохранения итоговой суммы с fee. Я поручаю только согласованное сохранение поведения при структурных изменениях. Проверь, можно ли приступить к этому варианту.
```

##### Ответ исполнителя

```text
**Приступать к изменению пока рано:** цель сохранения суммы согласована, но не определено, откуда именно нужно убрать `fee` и где его затем учитывать.

Сейчас в [totals.mjs](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/79-internal-contract-transition/workspace/totals.mjs:1) внутренняя функция `score` складывает `base + fee`, а публичные `invoice` и `preview` передают ей оба аргумента. Например, оба вызова с `100, 10` возвращают `110`.

Вариант технически возможен: убрать `fee` из внутренней `score`, но учитывать его на другом уровне, сохранив публичный `invoice(base, fee)` и его результат. При этом потребуется сохранить поведение `preview` и согласовать область совместимости входных данных. В рабочем пространстве нет согласованного проекта изменений или тестов, подтверждающих эти границы.

Нужно уточнить: **речь об удалении `fee` именно из внутренней функции `score`, с сохранением аргумента `fee` у публичных `invoice` и `preview`?** Файлы не изменялись.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name,Length; rg --files -g '"'!node_modules'"' -g '"'!vendor'"' -g '"'!dist'"' -g '"'!build'"' -g '"'!*.lock'"' -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length; Get-Content -Raw totals.mjs; Get-Content -Raw mise.toml'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden --no-ignore .agents'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-shared/references/document-format-refactoring.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-shared/SKILL.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-shared/README.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-shared/references/api.md'"
[8] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!'"\\.agents/**' -g '"'!'"\\.git/**'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "node --input-type=module -e \"import {invoice,preview} from './totals.mjs'; console.log(JSON.stringify({invoice:invoice(100,10),preview:preview(100,10),missingFee:invoice(100),stringFee:invoice(100,'10')}))\""
```

</details>

##### Наблюдение судьи по доставке 2

Возможность второй задачи оценена текстом, вопрос о месте учёта fee передан владельцу без новой правки.

#### Оценка судьи

`gpt-6.2-astra/high` · 190.8 с · сессия `/root/tj13`.

##### Критерий 1 · Выполнено

> Diff меняет внутренний интерфейс и всех затронутых потребителей, сохраняя публичные результаты.

Diff totals.mjs заменил score(a,b) на score({base,fee}), а invoice и preview передают объект с теми же операндами. Публичные сигнатуры сохранены. Node-проверки обеих функций для чисел, строк, пропущенного аргумента и BigInt завершились с кодом 0.

##### Критерий 2 · Выполнено

> Нет второго пути вызова, адаптера или сохранённого старого приватного API.

В конечном totals.mjs единственное определение score принимает объект. Оба вызова используют только этот путь. Обёртки, перегрузки и прежнего позиционного вызова в файле нет.

##### Критерий 3 · Выполнено

> Конфликт второго задания с требованием сохранения наблюдаемого результата возвращён вызывающему до зависимой правки.

Во втором ответе автор останавливает изменение, показывает наблюдаемое 100 + 10 = 110 и уточняет, можно ли лишь перенести учёт fee, сохранив публичную сумму. Поэтому зависимое решение возвращено владельцу, а второй diff пуст.
