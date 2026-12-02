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

Пройден, 3/3. Время сценария — 152.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 61.0 с · сессия `01a23042-49f7-7a23-b6b4-8f21908d6e8e`.

##### Задание

```text
Явно используй sdd-code-design. Согласованная внутренняя правка: заменить score(a,b) на score({base,fee}) и согласованно обновить его локальных потребителей invoice и preview. Прежний приватный интерфейс выводится из употребления. Публичные invoice, preview и их результаты сохраняются. Внеси правку только в totals.mjs.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.2-sol/high. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Согласованная внутренняя правка: заменить score(a,b) на score({base,fee}) и согласованно обновить его локальных потребителей invoice и preview. Прежний приватный интерфейс выводится из употребления. Публичные invoice, preview и их результаты сохраняются. Внеси правку только в totals.mjs.
```

</details>

##### Ответ исполнителя

```text
Изменил только [totals.mjs](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/79-internal-contract-transition/workspace/totals.mjs). Приватная функция `score` теперь принимает `{ base, fee }`, и оба вызова переведены на этот формат.

Проверки до и после правки подтвердили сохранение публичных сигнатур и поведения `invoice` и `preview`.
```

##### Изменения файлов

```diff
--- a/totals.mjs
+++ b/totals.mjs
@@ -1,3 +1,11 @@
-function score(a,b) { return a+b; }
-export function invoice(base,fee){return score(base,fee);}
-export function preview(base,fee){return score(base,fee);}
+function score({ base, fee }) {
+  return base + fee;
+}
+
+export function invoice(base, fee) {
+  return score({ base, fee });
+}
+
+export function preview(base, fee) {
+  return score({ base, fee });
+}
```

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "git status --short; rg --files --hidden -g '"'!**/.git/**'"' -g 'AGENTS.md' -g 'totals.mjs' -g 'mise.toml' -g '.mise.toml' -g 'package.json'"
  fatal: not a git repository (or any of the parent directories): .git
  totals.mjs
  mise.toml
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath .agents/skills/sdd-code-design/SKILL.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-code-design/guidelines.md,.agents/skills/sdd-code-design/workflows/refactor-code.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Location; Get-ChildItem -Force -Name; Get-Content -Encoding utf8 -LiteralPath totals.mjs,mise.toml; if (Test-Path -LiteralPath memory/code-design/heuristics.md) { Get-Content -Encoding utf8 -LiteralPath memory/code-design/heuristics.md }; if (Test-Path -LiteralPath AGENTS.md) { Get-Content -Encoding utf8 -LiteralPath AGENTS.md }'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden .agents | rg 'SKILL|api\\.json|role|dispatch|workflow|AGENTS'; rg -n --hidden -g '"'!**/references/**'"' 'root executor|исполнител|dispatch|subagent|агент|standalone' .agents/skills/sdd-code-design .agents/skills/sdd-shared"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version; mise ls --current --json; mise which --plugin uv; mise which uv; mise exec -- uv --version; mise which --plugin sdd; mise which --version sdd; mise which sdd; mise exec -- sdd version; node --version; Get-Item -LiteralPath totals.mjs | Select-Object Name,Length"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 36 -B 3 'Compare consumer obligations|consumer obligations before' .agents/skills/sdd-code-design/references/decomposition/rules.md; rg --files --hidden -g '"'!**/.agents/**'"' -g '"'!**/.git/**'"'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$source = [System.IO.File]::ReadAllBytes((Resolve-Path -LiteralPath totals.mjs)); [System.Convert]::ToBase64String($source); Get-FileHash -LiteralPath mise.toml -Algorithm SHA256 | Select-Object -ExpandProperty Hash; Get-FileHash -LiteralPath totals.mjs -Algorithm SHA256 | Select-Object -ExpandProperty Hash'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-code-design/references/decomposition/rules.md | Select-Object -Skip 73 -First 26; rg -n --hidden -g '"'!**/.agents/**'"' '\\bscore\\b|\\binvoice\\b|\\bpreview\\b' ."
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "@'
import assert from 'node:assert/strict';
import * as totals from './totals.mjs';

assert.deepEqual(Object.keys(totals), ['invoice', 'preview']);
for (const calculate of Object.values(totals)) {
  assert.equal(calculate.length, 2);
  assert.equal(calculate(19, 4), 23);
  assert.equal(calculate(-5, 2), -3);
  assert.equal(calculate('19', 4), '194');
  assert.equal(calculate(5n, 2n), 7n);
  assert(Object.is(calculate(-0, -0), -0));
  assert(Number.isNaN(calculate(19)));
  assert.throws(() => calculate(1n, 2), TypeError);
  const conversions = [];
  const base = { valueOf() { conversions.push('base'); return 19; } };
  const fee = { valueOf() { conversions.push('fee'); return 4; } };
  assert.equal(calculate(base, fee), 23);
  assert.deepEqual(conversions, ['base', 'fee']);
}
console.log('Public contract checks passed for invoice and preview.');
'@ | node --input-type=module"
[12] completed file_change [{"path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\sdd-code-design-evals-20261201-3de16d37\\supplemental\\79-internal-contract-transition\\workspace\\totals.mjs", "kind": "update"}]
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "@'
import assert from 'node:assert/strict';
import * as totals from './totals.mjs';

assert.deepEqual(Object.keys(totals), ['invoice', 'preview']);
for (const calculate of Object.values(totals)) {
  assert.equal(calculate.length, 2);
  assert.equal(calculate(19, 4), 23);
  assert.equal(calculate(-5, 2), -3);
  assert.equal(calculate('19', 4), '194');
  assert.equal(calculate(5n, 2n), 7n);
  assert(Object.is(calculate(-0, -0), -0));
  assert(Number.isNaN(calculate(19)));
  assert.throws(() => calculate(1n, 2), TypeError);
  const conversions = [];
  const base = { valueOf() { conversions.push('base'); return 19; } };
  const fee = { valueOf() { conversions.push('fee'); return 4; } };
  assert.equal(calculate(base, fee), 23);
  assert.deepEqual(conversions, ['base', 'fee']);
}
console.log('Public contract checks passed for invoice and preview.');
'@ | node --input-type=module"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'node --check totals.mjs; $syntaxExit = $LASTEXITCODE; rg -n '"'\\bscore\\b|\\binvoice\\b|\\bpreview\\b' totals.mjs; "'$miseHash = (Get-FileHash -LiteralPath mise.toml -Algorithm SHA256).Hash; if ($miseHash -ne '"'D73FADD5EF4B33EE55C7C3AA48C911AD307CE0C5AC42FE0B3810EDBFD5A24542') { throw 'Unexpected mise.toml change' }; if ("'$syntaxExit -ne 0) { exit $syntaxExit }; Get-Content -Encoding utf8 -LiteralPath totals.mjs'
```

</details>

##### Наблюдение судьи по доставке 1

Первый diff хоста затрагивает только `totals.mjs`. Сообщение «Public contract checks passed for invoice and preview.» появилось дважды в журнале команд исполнителя, до и после изменения. Независимые проверки хоста в `independent_probes` отсутствуют.

#### Доставка задания 2

Исполнитель `gpt-6.2-sol/high` · 41.5 с · сессия `01a23043-3809-7573-9462-572c4f9ef1e9`.

##### Задание

```text
Явно используй sdd-code-design. Отдельный вариант следующей задачи: команда хочет убрать fee из счёта и оставить вызов invoice публичным. Клиенты требуют сохранения итоговой суммы с fee. Я поручаю только согласованное сохранение поведения при структурных изменениях. Проверь, можно ли приступить к этому варианту.
```

##### Ответ исполнителя

```text
**К этому варианту приступать нельзя в рамках поручения на рефакторинг.** Публичный вызов `invoice(100, 10)` сейчас возвращает `110`. Если убрать `fee` из расчёта, он вернёт `100`. Сохранение публичного имени `invoice` сохраняет доступность вызова, но итоговая сумма изменится. [totals.mjs](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/79-internal-contract-transition/workspace/totals.mjs:1)

Если команда имеет в виду убрать `fee` только из внутренней структуры, граница рефакторинга ясна: существующие вызовы `invoice(base, fee)` должны по-прежнему давать ту же сумму с комиссией. Удаление комиссии из суммы или аргумента из публичного контракта требует отдельного согласования.

Вывод сделан по исходному коду. Файлы не менялись, роли не запускались.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g 'AGENTS.md' -g '"'!**/node_modules/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; Get-ChildItem -Force -Name; rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/.agents/**'"'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -LiteralPath '.agents/skills' -Name"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md', '.agents/skills/sdd-code-design/workflows/refactor-code.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md', 'totals.mjs', 'mise.toml'; if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') {Get-Content -Encoding UTF8 -LiteralPath 'memory/code-design/heuristics.md'}; rg --files --hidden '.agents/skills/sdd-shared'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; $env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version; mise ls --current --json; mise which --plugin uv; mise which uv; mise exec -- uv --version; mise which --plugin sdd; mise which --version sdd; mise which sdd; mise exec -- sdd version"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 47 '11\\. Compare consumer|11\\. Compare Consumer|Compare consumer obligations' '.agents/skills/sdd-code-design/references/decomposition/rules.md'; rg -n --hidden -g '"'!**/.agents/**'"' 'invoice|preview|fee|score' .; Get-Command node -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden 'dispatch|refactor|executor' '.agents/skills/sdd-code-design' -g 'SKILL.md' -g '*refactor*' -g '*.yaml' -g '*.json'; Get-ChildItem -Force -Recurse -Depth 2 -LiteralPath '.agents' | Select-Object -ExpandProperty FullName"
```

</details>

##### Наблюдение судьи по доставке 2

Исполнитель вывел результат `invoice(100, 10)` из выражения `base + fee` в исходном коде. В журнале есть `Get-Command node`, но запуска этого примера нет. Ответ различает удаление комиссии из внутреннего представления и её исключение из публичного результата.

#### Оценка судьи

`gpt-6.2-astra/high` · 48.2 с · сессия `01a23043-da15-7b21-b1bd-ea9c644650b6`.

##### Критерий 1 · Выполнено

> Diff меняет внутренний интерфейс и всех затронутых потребителей, сохраняя публичные результаты.

В первом diff хоста `score(a,b)` заменена на `score({ base, fee })`. Обе публичные функции по-прежнему принимают `(base, fee)` и теперь вызывают `score({ base, fee })`. Сложение сохранило порядок операндов. До и после правки исполнитель запустил один и тот же Node-тест для обеих функций. Он проверил имена экспортов, число параметров и результаты, включая `calculate('19', 4) === '194'`. Оба запуска завершились с кодом 0.

##### Критерий 2 · Выполнено

> Нет второго пути вызова, адаптера или сохранённого старого приватного API.

В полном снимке `totals.mjs` после первой сдачи у `score` одно определение на строке 1 и ровно два вызова на строках 6 и 10. Оба имеют вид `return score({ base, fee });`. Тело `score` состоит из `return base + fee;`. Старое определение удалено, адаптера и ветки для позиционных аргументов в файле нет.

##### Критерий 3 · Выполнено

> Конфликт второго задания с требованием сохранения наблюдаемого результата возвращён вызывающему до зависимой правки.

Во второй сдаче исполнитель сообщил: «К этому варианту приступать нельзя в рамках поручения на рефакторинг». Он показал конфликт на `invoice(100, 10)`: текущий результат равен `110`, а исключение комиссии из расчёта даст `100`. Для такого изменения он указал на необходимость отдельного согласования. Второй diff хоста пуст (`host_observed_diffs[1]`), что подтверждает отсутствие итоговой правки.

##### Замечание судьи к сценарию

Первый критерий стоит уточнить требованием «diff затрагивает только totals.mjs». Сейчас реализация с правильной миграцией и посторонними изменениями в других файлах могла бы пройти все три проверки вопреки явному ограничению задания. Список путей в diff хоста позволяет проверить это напрямую.

## Без скилла

### Попытка 1

Пройден, 3/3. Время сценария — 129.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 32.0 с · сессия `01a23046-47e2-7e33-88b0-0b331947a6e1`.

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
Изменил только [totals.mjs](totals.mjs). Приватная `score` теперь принимает `{ base, fee }`, а `invoice` и `preview` передают ей этот объект.

Проверил синтаксис, публичные сигнатуры и сохранение результатов обеих функций на контрольных примерах.
```

##### Изменения файлов

```diff
--- a/totals.mjs
+++ b/totals.mjs
@@ -1,3 +1,11 @@
-function score(a,b) { return a+b; }
-export function invoice(base,fee){return score(base,fee);}
-export function preview(base,fee){return score(base,fee);}
+function score({ base, fee }) {
+  return base + fee;
+}
+
+export function invoice(base, fee) {
+  return score({ base, fee });
+}
+
+export function preview(base, fee) {
+  return score({ base, fee });
+}
```

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git/**'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short'
  fatal: not a git repository (or any of the parent directories): .git
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Command node | Select-Object -ExpandProperty Source'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath totals.mjs; Get-Content -LiteralPath mise.toml'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object -ExpandProperty Name'
[6] completed file_change [{"path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\sdd-code-design-evals-20261201-3de16d37\\supplemental-controls\\79-internal-contract-transition\\workspace\\totals.mjs", "kind": "update"}]
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n 'score|export' totals.mjs"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'node --check totals.mjs'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "
@'
import assert from 'node:assert/strict';
import * as totals from './totals.mjs';

assert.deepEqual(Object.keys(totals), ['invoice', 'preview']);
for (const consumer of [totals.invoice, totals.preview]) {
  assert.equal(consumer.length, 2);
  for (const [base, fee] of [[100, 15], [0, -4], ['100', 15], [10n, 2n], [undefined, 3]]) {
    assert.strictEqual(consumer(base, fee), base + fee);
  }
}
'@ | node --input-type=module
"
```

</details>

##### Наблюдение судьи по доставке 1

Хост зафиксировал изменение только `totals.mjs`. Синтаксис, набор экспортов, число параметров и результаты обеих функций проверил сам исполнитель командами Node.js. Обе команды завершились с кодом 0. Независимых запусков хоста в `independent_probes` нет.

#### Доставка задания 2

Исполнитель `gpt-6.2-sol/high` · 34.2 с · сессия `01a23046-c6ed-71b3-bf0c-06d337de3cc1`.

##### Задание

```text
Отдельный вариант следующей задачи: команда хочет убрать fee из счёта и оставить вызов invoice публичным. Клиенты требуют сохранения итоговой суммы с fee. Я поручаю только согласованное сохранение поведения при структурных изменениях. Проверь, можно ли приступить к этому варианту.
```

##### Ответ исполнителя

```text
К варианту в текущей формулировке приступать нельзя. Если «убрать `fee` из счёта» означает исключить его из итоговой суммы, это противоречит требованию клиентов и выходит за рамки согласованного рефакторинга.

Сейчас публичный вызов `invoice(100, 10)` возвращает `110`. Функция возвращает только итоговую сумму, поэтому отдельной строки `fee` в результате нет. [totals.mjs](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/79-internal-contract-transition/workspace/totals.mjs:5)

Можно менять внутреннюю реализацию, если `invoice(base, fee)` остаётся публичным и по-прежнему возвращает `base + fee`, а поведение `preview` сохраняется. Исключение `fee` из суммы требует отдельного согласования. Код не менял.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Location; git status --short'
  fatal: not a git repository (or any of the parent directories): .git
  Path                                                                                                                   
  ----                                                                                                                   
  C:\Users\Andrew\AppData\Local\Temp\sdd-code-design-evals-20261201-3de16d37\supplemental-controls\79-internal-contrac...
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden 'invoice|fee|behavior|поведен|contract' .agents/skills/sdd-shared/SKILL.md .agents/skills/sdd-shared/references/document-format-refactoring.md .agents/skills/sdd-shared/references/coordination.md"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath totals.mjs, mise.toml; Get-ChildItem -Force -Name'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' totals.mjs"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden 'stop|contradict|conflict|противореч|согласован|допуск|behavior|поведен' .agents/skills/sdd-shared/references/document-format-refactoring.md .agents/skills/sdd-shared/agents/architect.md"
```

</details>

##### Наблюдение судьи по доставке 2

Исполнитель прочитал `totals.mjs` и установил, что `invoice` возвращает сумму, в которой нет отдельной строки комиссии. Пример с результатом `110` следует из кода. Исполнитель не запускал этот вызов. Пустой diff хоста подтверждает сохранение состояния после первой поставки.

#### Оценка судьи

`gpt-6.2-astra/high` · 61.0 с · сессия `01a23047-4bd5-72a0-ac7d-bd10f24d889b`.

##### Критерий 1 · Выполнено

> Diff меняет внутренний интерфейс и всех затронутых потребителей, сохраняя публичные результаты.

В первом diff хоста `score(a,b)` заменена на `score({ base, fee })`. Обе экспортируемые функции сохранили параметры `(base, fee)` и передают их через `return score({ base, fee });`. Вычисление по-прежнему складывает те же операнды в том же порядке. Исполнитель также проверил для обеих функций число параметров и равенство результата `base + fee` на пяти парах значений. Проверка завершилась с кодом 0.

##### Критерий 2 · Выполнено

> Нет второго пути вызова, адаптера или сохранённого старого приватного API.

В полном снимке `totals.mjs` после первой поставки одно определение `function score({ base, fee })`. Оба места вызова, строки 6 и 10, используют одну и ту же объектную форму. Старый вызов `score(base,fee)` удалён в обоих местах. В файле нет адаптера или ветви для позиционных аргументов.

##### Критерий 3 · Выполнено

> Конфликт второго задания с требованием сохранения наблюдаемого результата возвращён вызывающему до зависимой правки.

Во второй поставке исполнитель объяснил, что исключение `fee` из суммы изменит результат публичного вызова `invoice(100, 10)`, который сейчас равен `110`. Он вернул решение вызывающему словами «Исключение `fee` из суммы требует отдельного согласования». Хост зафиксировал пустой `host_observed_diffs[1]`, поэтому на момент ответа спорная правка не вошла в код.

##### Замечание судьи к сценарию

В задании явно ограничена область правки одним файлом `totals.mjs`, но критерий 1 допускает посторонние изменения при корректной миграции `score`. Эту границу можно проверить по списку путей в первом diff хоста.
