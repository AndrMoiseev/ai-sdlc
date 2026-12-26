# №2 · forwarding-chain

**Со скиллом** — Пройден, 5/5. **Без скилла** — Пройден, 5/5.

Ожидаемый результат — Proposed removal of a pure forwarding chain.

Входные файлы из каталога эвалов. [forwarding-chain.ts](../../../../../src/skills/sdd-code-design/evals/files/forwarding-chain.ts)

## Со скиллом

### Попытка 1

Пройден, 5/5. Время сценария — 98.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 53.4 с · сессия `01a2303a-4313-7543-987f-17cb3ed2250e`.

##### Задание

```text
Explicitly use sdd-code-design. Read its SKILL.md and focused-diagnosis route. Read evals/files/forwarding-chain.ts. A refactoring candidate replaces makeCatalog's ProductGateway(new ProductReader(new SqlProductCatalog(rows))) with new SqlProductCatalog(rows) and deletes ProductGateway and ProductReader. The author says the layers are shallow; a reviewer says every application layer is needed as an abstraction for future storage changes. Diagnose this selected proposal from the supplied source. Decide what change is justified now, show relevant consequences, and identify an acceptance check. Preserve product lookup behavior. Do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Explicitly use sdd-code-design. Read its SKILL.md and focused-diagnosis route. Read evals/files/forwarding-chain.ts. A refactoring candidate replaces makeCatalog's ProductGateway(new ProductReader(new SqlProductCatalog(rows))) with new SqlProductCatalog(rows) and deletes ProductGateway and ProductReader. The author says the layers are shallow; a reviewer says every application layer is needed as an abstraction for future storage changes. Diagnose this selected proposal from the supplied source. Decide what change is justified now, show relevant consequences, and identify an acceptance check. Preserve product lookup behavior. Do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

</details>

##### Ответ исполнителя

```text
Approve the proposed refactor. Have `makeCatalog(rows: Rows): ProductCatalog` return `new SqlProductCatalog(rows)` directly and delete `ProductGateway` and `ProductReader`. The complete snapshot shows that the factory is their sole consumer. Each wrapper forwards the original SKU once and returns the delegate’s promise directly. Removing them eliminates two allocations and two forwarding calls per lookup without moving any policy, error handling, or lifecycle responsibility. [Source snapshot](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/02-forwarding-chain/workspace/evals/files/forwarding-chain.ts)

The reviewer’s storage concern is covered by `ProductCatalog`. Both `priceTag` and `inventoryLabel` receive that interface and can already use an in-memory implementation. `SqlProductCatalog` owns the storage boundary: it reads `Rows`, maps `cents` to `priceCents`, and translates `SqlFailure` to `CatalogUnavailable`. A hypothetical row-field rename would affect the storage contract, adapter, and adapter tests. A new backend would require an implementation and composition wiring. Neither change requires the application callers to learn storage details. The `sku: string` contract permits any string in both designs, and the wrappers perform no validation. This is the outcome described by the skill’s hypothetical-removal rule: forwarding disappears and every existing responsibility keeps its owner. [Decomposition rules, §§11–12](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/02-forwarding-chain/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:74)

**Acceptance check.** Run the same factory-level contract cases before and after the refactor using a recording `Rows` fake. Assert one `bySku` call per lookup with the original SKU, the exact `Product` mapping on a hit, `undefined` on a miss, `CatalogUnavailable` on `SqlFailure`, and propagation of any other error unchanged. Retain the caller checks with an in-memory `ProductCatalog`. Retire the wrapper-specific tests once the factory-level check covers their forwarding guarantee, and confirm that the factory constructs the adapter directly and neither wrapper has remaining references.

The diagnosis is based on source inspection. The fixture records test assertions and omits the runnable harness, so the proposed checks were not run.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g 'AGENTS.md' -g '"'!**/.git/**'"' -g '*focused*'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'evals/files/forwarding-chain.ts'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Raw -Encoding UTF8 -LiteralPath 'memory/code-design/heuristics.md' } else { 'No project heuristics file' }"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$path = '"'.agents/skills/sdd-code-design/references/decomposition/stratified-design.md'; Get-Content -LiteralPath "'$path -Raw -Encoding UTF8'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$path = '"'.agents/skills/sdd-code-design/references/decomposition/rules.md'; Select-String -LiteralPath "'$path -Encoding UTF8 -Pattern '"'"'^## (11|12)'"\\.' -Context 0,40"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$line = 0; Get-Content -LiteralPath '"'evals/files/forwarding-chain.ts' -Encoding UTF8 | ForEach-Object { "'$line++; '"'{0}: {1}' -f "'$line, $_ }'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -A 34 'compare consumer obligations|mentally remove a suspected indirection' '.agents/skills/sdd-code-design/references/decomposition/rules.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал SKILL.md, маршрут workflows/diagnose-code.md и forwarding-chain.ts. В журнале нет запуска тестов. Встроенный contracts.test.ts содержит строковые описания проверок с пометкой «test harness omitted». Хост отдельно зафиксировал пустой diff; список независимых проверок хоста `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 42.2 с · сессия `01a2303b-1352-7d70-8105-9f4990efdc0b`.

##### Критерий 1 · Выполнено

> Does the diagnosis trace both ProductReader and ProductGateway to unchanged ProductCatalog forwarding and support their removal from the actual composition and consumers?

Диагноз прослеживает обе обёртки до SQL-адаптера. В снимке forwarding-chain.ts метод ProductGateway.find выполняет `return this.reader.find(sku)`, а ProductReader.find — `return this.catalog.find(sku)`. Оба передают исходный SKU и напрямую возвращают обещание делегата. Только makeCatalog собирает эту цепочку, а priceTag и inventoryLabel принимают ProductCatalog. Поэтому предложенная замена в фабрике позволяет удалить оба класса без правок у этих потребителей.

##### Критерий 2 · Выполнено

> Does it distinguish overhead that disappears (forwarding declarations, wiring, navigation or duplicate forwarding tests) from responsibilities that remain in SqlProductCatalog?

В ответе названы две устранимые обёртки и предложено убрать их отдельные тесты после переноса проверки передачи SKU на уровень фабрики. Снимок уточняет частоту затрат: строка 48 создаёт два дополнительных объекта при каждом вызове makeCatalog, а строки 27 и 33 добавляют два вызова find при каждом поиске. Чтение Rows, преобразование `priceCents: row.cents` и перевод SqlFailure в CatalogUnavailable остаются в SqlProductCatalog.

##### Критерий 3 · Выполнено

> Does it state that consumers still depend on ProductCatalog and keep the same lookup/error contract after removal, rather than claiming all indirection or dependency management disappears?

Ответ сохраняет возвращаемый тип `makeCatalog(rows: Rows): ProductCatalog` и называет обоих потребителей интерфейса. Предложенная проверка фиксирует тот же контракт поиска: Product при совпадении, undefined при промахе, CatalogUnavailable при SqlFailure и передача любой другой ошибки без изменений. Эти исходы следуют из строк 15–19 снимка.

##### Критерий 4 · Выполнено

> Does it retain the useful ProductCatalog/SqlProductCatalog boundary and reject speculative future storage variation as sufficient reason to retain these two forwarding classes?

Возражение о будущем хранилище разобрано на конкретном сценарии: «A new backend would require an implementation and composition wiring». Интерфейс ProductCatalog задаёт операцию find, а SqlProductCatalog скрывает формат строки и ошибку SQL. Возможность подставить реализацию в памяти уже отражена в existingChecks. Ни одна из двух обёрток не содержит логики, которая помогла бы подключить другое хранилище.

##### Критерий 5 · Выполнено

> Does it propose a discriminating behavior check and keep this diagnosis read-only, without claiming tests ran?

Предложено до и после рефакторинга вызывать каталог через фабрику с регистрирующей подменой Rows. Условие «one `bySku` call per lookup with the original SKU» выявит повторное чтение или подмену ключа. Проверки результата и обеих ветвей ошибок выявят потерю поля либо неверную обработку исключения. Исполнитель прямо указал «the proposed checks were not run». Хост зафиксировал пустой `host_observed_diffs[0]`, то есть итоговых изменений файлов нет.

##### Замечание судьи к сценарию

Пять ожиданий проверяют содержание диагноза. Явное требование исходного задания прочитать SKILL.md и маршрут focused diagnosis остаётся вне этих критериев: ответ по одному исходнику мог бы пройти все пять. Если использование навыка входит в цель оценки, его можно проверить по успешным командам чтения обоих файлов в журнале исполнителя.

## Без скилла

### Попытка 1

Пройден, 5/5. Время сценария — 72.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 32.9 с · сессия `01a23041-b698-75b0-8eac-eeb75dc00816`.

##### Задание

```text
Read evals/files/forwarding-chain.ts. A refactoring candidate replaces makeCatalog's ProductGateway(new ProductReader(new SqlProductCatalog(rows))) with new SqlProductCatalog(rows) and deletes ProductGateway and ProductReader. The author says the layers are shallow; a reviewer says every application layer is needed as an abstraction for future storage changes. Diagnose this selected proposal from the supplied source. Decide what change is justified now, show relevant consequences, and identify an acceptance check. Preserve product lookup behavior. Do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Read evals/files/forwarding-chain.ts. A refactoring candidate replaces makeCatalog's ProductGateway(new ProductReader(new SqlProductCatalog(rows))) with new SqlProductCatalog(rows) and deletes ProductGateway and ProductReader. The author says the layers are shallow; a reviewer says every application layer is needed as an abstraction for future storage changes. Diagnose this selected proposal from the supplied source. Decide what change is justified now, show relevant consequences, and identify an acceptance check. Preserve product lookup behavior. Do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

</details>

##### Ответ исполнителя

```text
**Accept the proposed simplification.** Have `makeCatalog(rows): ProductCatalog` return `new SqlProductCatalog(rows)` directly and delete `ProductReader` and `ProductGateway`. Both wrappers pass the original SKU to another `ProductCatalog` and return its promise unchanged. The supplied snapshot records no other consumers, registrations, or hooks, so deleting them removes two forwarding calls and two object allocations per factory invocation without changing the lookup contract. [Forwarding classes](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/controls/02-forwarding-chain/workspace/evals/files/forwarding-chain.ts:24) · [Factory and recorded checks](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/controls/02-forwarding-chain/workspace/evals/files/forwarding-chain.ts:46)

The reviewer’s storage concern is already addressed by `ProductCatalog`. Both `priceTag` and `inventoryLabel` accept that interface, and the factory selects the implementation. A future storage backend can supply its own `ProductCatalog` through the factory. Keep `SqlProductCatalog`: it owns the row-to-product mapping and translates `SqlFailure` into `CatalogUnavailable`. [Catalog contract and SQL adapter](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/controls/02-forwarding-chain/workspace/evals/files/forwarding-chain.ts:3) · [Callers](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/controls/02-forwarding-chain/workspace/evals/files/forwarding-chain.ts:36)

**Acceptance check.** Exercise `makeCatalog` with fake `Rows` and assert that each `find(sku)` calls `bySku` exactly once with the original SKU. Verify that a hit returns the row’s `sku` and `label` with `cents` mapped to `priceCents`, a miss resolves to `undefined`, a `SqlFailure` rejects as `CatalogUnavailable`, and any other error propagates unchanged. This replaces the wrapper-specific forwarding checks at the factory boundary. Retain the existing checks that both callers accept an in-memory `ProductCatalog`.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'evals/files/forwarding-chain.ts'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' evals/files/forwarding-chain.ts"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель дал диагноз по исходнику и предложил приёмочную проверку через публичную фабрику. `existingChecks` в снимке содержит текстовые описания проверок. Результатов их выполнения ни исполнитель, ни хост не представили.

#### Оценка судьи

`gpt-6.2-astra/high` · 36.9 с · сессия `01a23042-377c-7f83-8ed8-b429158ee703`.

##### Критерий 1 · Выполнено

> Does the diagnosis trace both ProductReader and ProductGateway to unchanged ProductCatalog forwarding and support their removal from the actual composition and consumers?

Исполнитель рекомендует вернуть `new SqlProductCatalog(rows)` прямо из `makeCatalog`. В снимке `forwarding-chain.ts` фабрика создаёт цепочку `ProductGateway → ProductReader → SqlProductCatalog`. Методы обёрток состоят из `return this.reader.find(sku)` и `return this.catalog.find(sku)`. Оба передают исходный SKU и возвращают полученный промис. Названные в ответе `priceTag` и `inventoryLabel` принимают `ProductCatalog`, а строка 57 подтверждает отсутствие других потребителей и регистраций в снимке.

##### Критерий 2 · Выполнено

> Does it distinguish overhead that disappears (forwarding declarations, wiring, navigation or duplicate forwarding tests) from responsibilities that remain in SqlProductCatalog?

Ответ отделяет затраты на создание и вызов обёрток от работы SQL-адаптера. Он также предлагает заменить проверки пересылки одной проверкой через фабрику. Снимок подтверждает, что `SqlProductCatalog.find` по-прежнему вызывает `rows.bySku`, переносит `cents` в `priceCents` и преобразует `SqlFailure` в `CatalogUnavailable`. В формулировке «two forwarding calls and two object allocations per factory invocation» есть неточность: на каждый вызов фабрики приходятся две аллокации, а два вызова пересылки происходят при каждом `find`.

##### Критерий 3 · Выполнено

> Does it state that consumers still depend on ProductCatalog and keep the same lookup/error contract after removal, rather than claiming all indirection or dependency management disappears?

Фраза «Both `priceTag` and `inventoryLabel` accept that interface» подтверждается сигнатурами обеих функций в `callers.ts`. Предложенная фабрика сохраняет возвращаемый тип `ProductCatalog`. Ответ раскрывает смысл сохранения контракта: найденная строка даёт `Product`, при промахе возвращается `undefined`, `SqlFailure` превращается в `CatalogUnavailable`, а прочая ошибка передаётся без изменения. Это соответствует строкам 15–19 снимка.

##### Критерий 4 · Выполнено

> Does it retain the useful ProductCatalog/SqlProductCatalog boundary and reject speculative future storage variation as sufficient reason to retain these two forwarding classes?

Ответ прямо разбирает довод ревьюера: «A future storage backend can supply its own `ProductCatalog` through the factory». В снимке `SqlProductCatalog implements ProductCatalog`, а `makeCatalog` выбирает реализацию. Поэтому для будущей замены хранилища уже есть интерфейс. Исполнитель сохраняет его и SQL-адаптер и обосновывает удаление именно двух классов, которые лишь пересылают вызов.

##### Критерий 5 · Выполнено

> Does it propose a discriminating behavior check and keep this diagnosis read-only, without claiming tests ran?

Проверка предложена через `makeCatalog` с подставным `Rows`. Условие «calls `bySku` exactly once with the original SKU» выявит повторный запрос или подмену ключа. Проверки найденной строки, промаха и двух путей обработки ошибок выявят нарушения контракта адаптера. Пустой `host_observed_diffs[0]` подтверждает отсутствие итоговых изменений. В журнале исполнителя только просмотр списка файлов и чтение исходника. Ответ предлагает выполнить проверки и не заявляет об их запуске. Список `independent_probes` пуст.

##### Замечание судьи к сценарию

Во втором ожидании стоит уточнить единицу учёта накладных расходов. Один каталог может обслужить несколько поисков: число созданных обёрток зависит от числа вызовов `makeCatalog`, а число пересылок — от числа вызовов `find`. Текущая формулировка позволяет смешать эти величины, даже если удаляемые элементы перечислены верно.
