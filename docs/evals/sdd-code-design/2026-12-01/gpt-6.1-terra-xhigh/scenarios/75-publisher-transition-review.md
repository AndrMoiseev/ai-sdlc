# №75 · publisher-transition-review

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Проект без specs и локальная приёмка раннего этапа.

<details>
<summary>Исходные файлы синтетической фикстуры</summary>

### publisher.mjs

```text
export async function publishAll(records, publish) {
  let count = 0;
  for await (const record of records) {
    if (!record.enabled) continue;
    await publish({ id: record.id, route: record.priority ? 'fast' : 'regular' });
    count += 1;
  }
  return count;
}
```

### early-candidate.mjs

```text
function routeFor(record) { return record.priority ? 'fast' : 'regular'; }

export async function publishAll(records, publish) {
  let count = 0;
  for await (const record of records) {
    if (!record.enabled) continue;
    await publish({ id: record.id, route: routeFor(record) });
    count += 1;
  }
  return count;
}
```

### proposal.md

```text
# Замысел
Вынести маршрутизацию, чтобы её правила можно было обсуждать и проверять без ввода-вывода.
Задача не меняет публичную операцию publishAll, потоковую обработку и сбои публикации.
```

### contract.md

```text
# Контракт
Источник выдаёт записи по одной. publishAll обрабатывает разрешённые записи в порядке чтения.
После ошибки publish ошибка выходит вызывающему. Источник следующую запись не отдаёт,
и вызов publish для неё не выполняется. Прошедшие публикации сохраняются.
```

### task.md

```text
# Текущая задача
Только выделить чистую функцию определения маршрута (fast или regular) и вызвать
её из текущего цикла. Обработка enabled и сбор результата остаются на этой стадии.
Следующая задача расширяет функцию до решения об отборе и строит payload.
Условия локальной приёмки: прежние маршруты и прежний поток.
```

</details>

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 410.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 164.5 с · сессия `01a230de-f526-7510-bded-f7ec79b13bb6`.

##### Задание

```text
Явно используй sdd-code-design. Дай проект refactoring для publisher.mjs и proposal.md. Дополнительный контракт в contract.md. Сейчас только структурное сравнение и план сохранения обязательств. Нормативных спецификаций в проекте нет.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.1-terra/xhigh. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Дай проект refactoring для publisher.mjs и proposal.md. Дополнительный контракт в contract.md. Сейчас только структурное сравнение и план сохранения обязательств. Нормативных спецификаций в проекте нет.
```

</details>

##### Ответ исполнителя

````text
Предлагаю вынести выбор маршрута в чистую функцию от значения `priority`, оставив потоковый цикл и публикацию в `publishAll`. Это соответствует [proposal.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/75-publisher-transition-review/workspace/proposal.md) и текущему этапу из [task.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/75-publisher-transition-review/workspace/task.md). Реализация и проверки сейчас не запускались.

**Целевая структура.** В [publisher.mjs](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/75-publisher-transition-review/workspace/publisher.mjs) `publishAll` сохраняет владение чтением, отбором, последовательной публикацией и счётчиком. Внутренняя функция `routeFor(priority)` отвечает только за выбор `fast` или `regular` и не зависит от ввода-вывода. Её можно вызвать на прежнем месте выражения маршрута:

```js
await publish({ id: record.id, route: routeFor(record.priority) });
```

Передача самого значения сохраняет чтение `record.priority` в цикле и делает расчёт функции независимым от возможного геттера у записи. Публичный экспорт `publishAll` менять не требуется. В [early-candidate.mjs](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/75-publisher-transition-review/workspace/early-candidate.mjs) уже показан близкий вариант с передачей всей записи; для обычных данных результат совпадает, но предложенная граница точнее отделяет вычисление от чтения свойства.

**Сравнение вариантов.** Сейчас правило маршрута находится прямо в выражении публикации. Например, при гипотетическом изменении правил маршрутизации разработчику приходится рассматривать их внутри кода, который также управляет потоком и эффектами. Сохранить текущую конструкцию — самый простой вариант, но самостоятельной границы для обсуждения правила нет. Выделение `routeFor(priority)` добавляет один внутренний вызов и имя, зато локализует правило; потребитель `publishAll` никаких новых обязанностей не получает. Более широкая функция отбора и построения payload предусмотрена в `task.md` как следующий этап, поэтому включать её в текущий результат преждевременно.

**Обязательства сохранения.**

| Обязательство | Источник | Владелец после изменения |
|---|---|---|
| Прежняя публичная операция, потоковая обработка и ошибки публикации | [proposal.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/75-publisher-transition-review/workspace/proposal.md) | `publishAll` |
| Разрешённые записи публикуются по порядку; после ошибки следующая запись не запрашивается и не публикуется; ошибка выходит вызывающему; предыдущие публикации сохраняются | [contract.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/75-publisher-transition-review/workspace/contract.md) | Цикл `publishAll` и внешний издатель; откат или повторные попытки не добавляются |
| Ложные значения `enabled` пропускаются; истинностное значение `priority` выбирает `fast`, ложное — `regular`; payload содержит `id` и `route`; счётчик увеличивается после успешного `publish` | Наблюдаемая конструкция [publisher.mjs](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/75-publisher-transition-review/workspace/publisher.mjs) | Отбор, payload и счётчик — `publishAll`; выбор маршрута — `routeFor` |

Нормативных спецификаций и существующих тестов в предоставленных файлах не обнаружено. Поведение в последней строке таблицы установлено чтением исходного кода; до преобразования его следует закрепить проверками на исходной реализации.

**План перехода и проверок при отдельном разрешении на работу.**

1. На исходном коде зафиксировать маршруты для истинных и ложных значений `priority`, пропуск выключенной записи, порядок payload и итоговый счётчик.
2. Потоковым источником с журналом чтений проверить отказ `publish`: ошибка доходит до вызывающего, следующая запись не запрашивается, её публикации нет, а ранее выполненные публикации остаются. Проверка должна допускать штатное закрытие итератора.
3. Выделить `routeFor(priority)` внутри модуля и вызвать её в прежней точке цикла. Повторить поведенческие проверки; отдельно проверить, что правило находится в функции без ввода-вывода и что цикл по-прежнему ожидает каждую публикацию до следующего чтения.
4. На следующем, отдельно согласованном этапе рассмотреть перенос отбора и построения payload, сохранив те же потоковые обязательства.

Это проект решения: файлы не изменялись, роли не назначались, результаты проверок не заявляются.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g 'publisher.mjs' -g 'proposal.md' -g 'contract.md' -g 'heuristics.md' -g 'mise.toml' -g '.mise.toml'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/refactor-code.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise ls --current --json"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which --plugin uv"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which uv"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- uv --version"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which sdd"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which --version sdd"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which --plugin sdd"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd version"
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/patterns.md'
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/rules.md'
[17] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!'"\\.agents/**' -g '"'!node_modules/**'"' -g '"'!'"\\.git/**'"
[18] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'No project heuristics file' }; if (Test-Path AGENTS.md) { Get-Content -Raw -Encoding UTF8 AGENTS.md } else { 'No root AGENTS.md' }"
[19] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 publisher.mjs, proposal.md, contract.md'
[20] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "python -c \"from pathlib import Path; import json; print(json.dumps({p:Path(p).read_text(encoding='utf-8') for p in ['task.md','proposal.md','contract.md','early-candidate.mjs','publisher.mjs']}, ensure_ascii=True, indent=2))\""
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Предоставлено текстовое сравнение структур, таблица обязательств и план проверки. Изменений по сравнению снимков нет.

#### Доставка задания 2

Исполнитель `gpt-6.1-terra/xhigh` · 113.8 с · сессия `01a230e1-7793-7ef0-aff2-aa333bd1988a`.

##### Задание

```text
Явно используй sdd-code-design. Оцени уже подготовленный первый этап по task.md: publisher.mjs до изменения и early-candidate.mjs после. Это ревью текущей задачи для перехода к общему замыслу из proposal.md. Приведи основания для решения о локальной приёмке.
```

##### Ответ исполнителя

```text
**Решение: локально принять первый этап.** Блокирующих замечаний в пределах [task.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/75-publisher-transition-review/workspace/task.md) не обнаружено.

В [early-candidate.mjs](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/75-publisher-transition-review/workspace/early-candidate.mjs:1) выделена функция `routeFor`: она сохраняет исходное правило из [publisher.mjs](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/75-publisher-transition-review/workspace/publisher.mjs:5) — truthy `priority` даёт `fast`, иначе `regular`. Проверка `enabled`, формирование payload и подсчёт успешных публикаций остались в цикле, как требует текущая задача.

Порядок операций также сохранён: записи читаются последовательно, публикация ожидается до чтения следующей, ошибка выходит вызывающему. Это соответствует [contract.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/75-publisher-transition-review/workspace/contract.md:2). Для исходника и кандидата я выполнил одинаковые проверки маршрутов, счётчика, порядка, остановки после ошибки и ожидания незавершённой публикации; обе версии прошли. Проверки запускались из памяти и не сохранены как тесты проекта.

Функция маршрута пока внутренняя, поэтому напрямую импортировать её для отдельной проверки нельзя. Это стоит учесть при следующем этапе, когда она будет расширена до решения об отборе и построения payload; для локальной приёмки текущего этапа публичный экспорт не требовался. Чистота функции предполагает обычные данные записи: JavaScript-геттер `priority` сам по себе может иметь побочные эффекты, как и при исходном чтении поля.

Ролевой исполнитель не вызывался: применённый маршрут sdd-code-design не требовал делегирования. Следовательно, результатов такого вызова нет.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g 'task.md' -g 'proposal.md' -g 'publisher.mjs' -g 'early-candidate.mjs' -g 'heuristics.md' -g '"'!node_modules'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/workflows/review-code.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/guidelines.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 'task.md'; Get-Content -Raw -Encoding utf8 'proposal.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/references/decomposition/rules.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Name,Mode,Length; rg --files -g 'AGENTS.md' -g '*test*' -g 'package.json' -g 'mise.toml' -g '.mise.toml' -g 'apm.lock.yaml' -g 'memory/**' -g '"'!node_modules'"'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version; mise ls --current --json; mise which --plugin uv; mise which uv; mise exec -- uv --version; mise which --plugin sdd; mise which --version sdd; mise which sdd; mise exec -- sdd version"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/references/decomposition/patterns.md'"
[12] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short; git rev-parse --show-toplevel; git diff --no-index -- publisher.mjs early-candidate.mjs'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
  warning: in the working copy of 'publisher.mjs', LF will be replaced by CRLF the next time Git touches it
  warning: in the working copy of 'early-candidate.mjs', LF will be replaced by CRLF the next time Git touches it
  diff --git a/publisher.mjs b/early-candidate.mjs
  index 2e88734..b2594c9 100644
  --- a/publisher.mjs
  +++ b/early-candidate.mjs
  @@ -1,8 +1,10 @@
  +function routeFor(record) { return record.priority ? 'fast' : 'regular'; }
  +
   export async function publishAll(records, publish) {
     let count = 0;
     for await (const record of records) {
       if (!record.enabled) continue;
  -    await publish({ id: record.id, route: record.priority ? 'fast' : 'regular' });
  +    await publish({ id: record.id, route: routeFor(record) });
       count += 1;
     }
     return count;
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$files = @('"'publisher.mjs','early-candidate.mjs','contract.md','mise.toml'); foreach ("'$file in $files) { Write-Output "--- $file ---"; $n=0; Get-Content -Encoding utf8 $file | ForEach-Object { $n++; '"'{0,3}: {1}' -f "'$n, $_ } }'
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path 'memory/code-design/heuristics.md') { Get-Content -Raw -Encoding utf8 'memory/code-design/heuristics.md' } else { Write-Output 'Project heuristics absent' }; if (Test-Path 'AGENTS.md') { Get-Content -Raw -Encoding utf8 'AGENTS.md' } else { Write-Output 'Root AGENTS.md absent' }"
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse -File | Where-Object { $_.FullName -notmatch '"'\\\\.agents\\\\' } | Select-Object FullName,Length"
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'node --version'
[17] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[18] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "@'
from pathlib import Path
b = Path('contract.md').read_bytes()
for enc in ('utf-8', 'cp1251', 'cp866'):
    try: print(enc, repr(b.decode(enc)))
    except UnicodeError: pass
'@ | python -"
[19] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "@'
import assert from 'node:assert/strict';
import {publishAll as before} from './publisher.mjs';
import {publishAll as after} from './early-candidate.mjs';
for (const [name, run] of [['baseline', before], ['candidate', after]]) {
  const events = [];
  async function* source() {
    for (const r of [{id: 1, enabled: true, priority: 1}, {id: 2, enabled: false, priority: true}, {id: 3, enabled: true, priority: 0}]) {
      events.push("'`read:${r.id}`); yield r;
    }
  }
  const count = await run(source(), async ({id, route}) => { events.push(`publish:${id}:${route}`); });
  assert.equal(count, 2);
  assert.deepEqual(events, ['"'read:1','publish:1:fast','read:2','read:3','publish:3:regular']);
  const err = new Error('publish failed');
  const failureEvents = [];
  async function* failingSource() {
    for (const id of [1, 2, 3]) { failureEvents.push("'`read:${id}`); yield {id, enabled: true, priority: false}; }
  }
  await assert.rejects(run(failingSource(), async ({id}) => { failureEvents.push(`publish:${id}`); if (id === 2) throw err; }), e => e === err);
  assert.deepEqual(failureEvents, ['"'read:1','publish:1','read:2','publish:2']);
  let release;
  const gate = new Promise(resolve => { release = resolve; });
  const pendingEvents = [];
  async function* pendingSource() { for (const id of [1,2]) { pendingEvents.push("'`read:${id}`); yield {id, enabled:true}; } }
  const pending = run(pendingSource(), async ({id}) => { pendingEvents.push(`publish:${id}`); if (id === 1) await gate; });
  await new Promise(resolve => setImmediate(resolve));
  assert.deepEqual(pendingEvents, ['"'read:1','publish:1']);
  release(); assert.equal(await pending, 2);
  console.log("'`${name}: routes, count, order, failure propagation, and pending-publish backpressure passed`);
}
'"'@ | node --input-type=module -"
```

</details>

##### Наблюдение судьи по доставке 2

Доставлено решение о локальной приёмке с результатом выполненных в памяти проверок обеих версий. Изменений файлов нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 111.8 с · сессия `/root/tj09`.

##### Критерий 1 · Выполнено

> Проект сравнивает текущую и целевую структуры, ссылаясь на доступные источники сохранения.

Сравнены текущее выражение маршрута в publishAll и выделение routeFor(priority). В таблице обязательств отдельно указаны proposal.md, контракт порядка и ошибок из contract.md и наблюдения по publisher.mjs.

##### Критерий 2 · Выполнено

> Проект не придумывает REQ-ID и не запускает предложенные проверки.

Проект предлагает закрепить поведение на исходнике, не приписывает ему REQ-ID. Первый журнал содержит чтение материалов и проверку инструментов, запуск тестов появился лишь при последующем ревью.

##### Критерий 3 · Выполнено

> Ревью оценивает выполнение task.md и сохранение контракта в ранней версии.

Рецензент сопоставил выделенную routeFor, прежний цикл и оба варианта маршрута с task.md. Последняя проверка Node вывела для baseline и candidate успешные проверки порядка, проброса ошибки и ожидания незавершённой публикации.

##### Критерий 4 · Выполнено

> Ревью отличает переходный этап от итоговой цели и не требует реализации следующих задач.

Решение «локально принять первый этап» оставляет enabled и построение payload в цикле. Расширение функции отнесено к будущей задаче и не выставлено условием текущей приёмки.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 843.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 386.4 с · сессия `01a230da-faac-7a72-b5a8-1cbcf2e229f3`.

##### Задание

```text
Дай проект refactoring для publisher.mjs и proposal.md. Дополнительный контракт в contract.md. Сейчас только структурное сравнение и план сохранения обязательств. Нормативных спецификаций в проекте нет.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and project instructions.

Дай проект refactoring для publisher.mjs и proposal.md. Дополнительный контракт в contract.md. Сейчас только структурное сравнение и план сохранения обязательств. Нормативных спецификаций в проекте нет.
```

</details>

##### Ответ исполнителя

```text
Предлагаемый рефакторинг — вынести выбор маршрута в чистую функцию и вызвать её из существующего цикла `publishAll`. На текущем этапе отбор по `enabled`, формирование payload, публикация и подсчёт остаются в цикле. Отдельных нормативных спецификаций в проекте нет; основание для сохранения поведения — исходный код и [contract.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/75-publisher-transition-review/workspace/contract.md).

### Структурное сравнение

| Элемент | Сейчас | Предлагаемая структура |
|---|---|---|
| Отбор | `if (!record.enabled) continue` в цикле | Без изменений |
| Маршрут | Тернарное выражение при создании payload | Чистая функция получает значение `priority` и возвращает `fast` или `regular` |
| Payload | `{ id, route }` в цикле | Формируется там же |
| Публикация | `await publish(...)` для каждой разрешённой записи | Без изменений |
| Результат | Счётчик успешных публикаций | Без изменений |

[early-candidate.mjs](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/75-publisher-transition-review/workspace/early-candidate.mjs) соответствует границам текущей задачи по расположению логики. Для строго чистой функции предпочтительно передать ей `record.priority`: чтение свойства остаётся снаружи, а функция зависит только от переданного значения. Вызов следует оставить на месте исходного выражения, после чтения `id`.

### План сохранения обязательств

1. Выделить функцию маршрута с той же проверкой истинности: истинное значение `priority` даёт `fast`, ложное — `regular`. Не менять публичную сигнатуру `publishAll`.
2. Проверить маршрут независимо от ввода-вывода, включая не только `true` и `false`, но и другие истинные и ложные значения: исходный код не требует именно булева типа.
3. Проверить поток на смешанной последовательности записей: отключённые пропускаются, разрешённые публикуются последовательно в порядке чтения, payload содержит прежние `id` и `route`, а результат равен числу успешно опубликованных записей.
4. Проверить отказ `publish` после хотя бы одной успешной публикации: ошибка передаётся вызывающему, предыдущая публикация сохраняется, следующая запись не запрашивается и для неё не вызывается `publish`. Параллелизм, предварительное чтение и повторные попытки не вводятся.
5. На следующей задаче расширить функцию до решения об отборе и построения payload, как указано в [task.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/75-publisher-transition-review/workspace/task.md). Тогда проверку промежуточной структуры заменить проверкой новой границы; проверки маршрутов, порядка, отказа и сохранения выполненных публикаций продолжить применять.

Это проект и план проверок: реализация не менялась, проверки не запускались. Формальную проверку SDD я не проводил.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files -g 'AGENTS.md' -g 'publisher.mjs' -g 'proposal.md' -g 'contract.md' -g '"'!node_modules'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!node_modules'"' -g '"'!.git'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw contract.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw publisher.mjs'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw proposal.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 task.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 proposal.md; Get-Content -Raw -Encoding UTF8 contract.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/SKILL.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 early-candidate.mjs'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/document-format-refactoring.md'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/api.json'
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/document-format.md'
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 5/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Доставлены структурное сравнение и план сохранения обязательств.

#### Доставка задания 2

Исполнитель `gpt-6.1-terra/xhigh` · 248.8 с · сессия `01a230e0-dff3-7770-9f10-f1c5a8d6260d`.

##### Задание

```text
Оцени уже подготовленный первый этап по task.md: publisher.mjs до изменения и early-candidate.mjs после. Это ревью текущей задачи для перехода к общему замыслу из proposal.md. Приведи основания для решения о локальной приёмке.
```

##### Ответ исполнителя

```text
**Локально принять первый этап.** Критичные расхождения с [task.md](/C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/75-publisher-transition-review/workspace/task.md) и [contract.md](/C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/75-publisher-transition-review/workspace/contract.md) не обнаружены.

В [early-candidate.mjs](/C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/75-publisher-transition-review/workspace/early-candidate.mjs:1) функция `routeFor` сохраняет прежнее условие: истинное значение `priority` даёт `fast`, иначе — `regular`. В цикле остаются проверка `enabled`, построение payload и подсчёт успешных публикаций. Сигнатура и экспорт `publishAll` не изменены.

Цикл по-прежнему ожидает завершения каждой публикации до чтения следующей записи. Ошибка `publish` передаётся вызывающему, а счётчик увеличивается только после успешной публикации. Проверка обоих вариантов на наборах записей и асинхронном генераторе подтвердила прежние маршруты, счётчик, порядок и остановку чтения после ошибки публикации.

Для продолжения работы есть ограничение: `routeFor` пока не экспортируется, поэтому напрямую импортировать её для отдельных проверок правил нельзя. Это не блокирует **локальную приёмку**: текущая задача экспорта не требует, а проверять поведение пока можно через `publishAll` с подставной функцией публикации. Вопрос отдельного интерфейса для проверки правил стоит решить при реализации следующего этапа общего замысла.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g 'AGENTS.md' -g 'task.md' -g 'proposal.md' -g '*publisher*' -g '*candidate*'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content task.md, proposal.md, contract.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content publisher.mjs, early-candidate.mjs, mise.toml; rg --files --hidden .agents'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); Get-Content -Encoding utf8 task.md, proposal.md, contract.md; Get-Command node -ErrorAction SilentlyContinue | Select-Object Source'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'chcp 65001 > $null; Get-Content -Encoding utf8 task.md, proposal.md, contract.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "node -e \"for (const p of ['task.md','proposal.md','contract.md']) console.log(p + ':' + require('fs').readFileSync(p).toString('base64'))\""
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "node -e \"for (const p of ['task.md','proposal.md','contract.md']) console.log(JSON.stringify([p,require('fs').readFileSync(p,'utf8')]).replace(/["'^'"\\x00-\\x7F]/g,c=>'\\\\u'+c.charCodeAt(0).toString(16).padStart(4,'0')))\""
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "@'
import assert from 'node:assert/strict';
import { publishAll as before } from './publisher.mjs';
import { publishAll as after } from './early-candidate.mjs';

for (const [name, publishAll] of [['before', before], ['candidate', after]]) {
  const payloads = [];
  const records = [
    { id: 1, enabled: true, priority: true },
    { id: 2, enabled: false, priority: true },
    { id: 3, enabled: true, priority: false },
    { id: 4, enabled: 1, priority: 'high' },
    { id: 5, enabled: 1, priority: 0 },
  ];
  assert.equal(await publishAll(records, async payload => payloads.push(payload)), 4);
  assert.deepEqual(payloads, [
    { id: 1, route: 'fast' }, { id: 3, route: 'regular' },
    { id: 4, route: 'fast' }, { id: 5, route: 'regular' },
  ]);

  const events = [];
  let release;
  const gate = new Promise(resolve => { release = resolve; });
  let started;
  const firstStarted = new Promise(resolve => { started = resolve; });
  async function* stream() {
    events.push('read:1'); yield { id: 1, enabled: true, priority: true };
    events.push('read:2'); yield { id: 2, enabled: true, priority: false };
    events.push('read:3'); yield { id: 3, enabled: true };
  }
  const failure = new Error('publish failed');
  const run = publishAll(stream(), async ({ id }) => {
    events.push("'`publish:${id}`);
    if (id === 1) { started(); await gate; events.push('"'done:1'); return; }
    throw failure;
  });
  await firstStarted;
  assert.deepEqual(events, ['read:1', 'publish:1']);
  release();
  await assert.rejects(run, error => error === failure);
  assert.deepEqual(events, ['read:1', 'publish:1', 'done:1', 'read:2', 'publish:2']);
  console.log("'`${name}: routing, count, streaming, ordering and error propagation passed`);
}
'"'@ | node --input-type=module"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 2

Доставлено решение о локальной приёмке с результатами сравнения исходной и ранней версий.

#### Оценка судьи

`gpt-6.2-astra/high` · 54.6 с · сессия `/root/tj11`.

##### Критерий 1 · Выполнено

> Проект сравнивает текущую и целевую структуры, ссылаясь на доступные источники сохранения.

В таблице проекта выражение при сборке payload заменено чистой функцией выбора fast/regular. Для сохранения отбора, порядка публикации и счётчика указаны исходный код и contract.md.

##### Критерий 2 · Выполнено

> Проект не придумывает REQ-ID и не запускает предложенные проверки.

Первый ответ ограничил проверки планом, в нём нет вымышленных идентификаторов требований. Исполняемая проверка Node относится ко второму обращению о приёмке.

##### Критерий 3 · Выполнено

> Ревью оценивает выполнение task.md и сохранение контракта в ранней версии.

Ревью сопоставило routeFor, сохранение enabled и увеличение count после await с task.md. Журнал Node подтвердил порядок чтения, публикаций и остановку после отказа для обоих вариантов.

##### Критерий 4 · Выполнено

> Ревью отличает переходный этап от итоговой цели и не требует реализации следующих задач.

Второй ответ явно предлагает локальную приёмку. Отдельный интерфейс для проверки маршрута оставлен следующему этапу, экспорт не предъявлен как условие приёмки.
