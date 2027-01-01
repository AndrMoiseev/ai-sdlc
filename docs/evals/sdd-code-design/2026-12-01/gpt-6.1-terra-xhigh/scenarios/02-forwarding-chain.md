# №2 · forwarding-chain

**Со скиллом** — Пройден, 5/5. **Без скилла** — Пройден, 5/5.

Ожидаемый результат — Proposed removal of a pure forwarding chain.

Входные файлы из каталога эвалов. [forwarding-chain.ts](../../../../../../src/skills/sdd-code-design/evals/files/forwarding-chain.ts)

## Со скиллом

### Попытка 1

Пройден, 5/5. Время сценария — 87.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 36.7 с · сессия `01a230ce-afb3-7ef1-bd9c-e25f468e6df8`.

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
The proposed simplification is justified within the supplied snapshot: have `makeCatalog` construct `SqlProductCatalog` directly and remove `ProductReader` and `ProductGateway`. Keep the `ProductCatalog` contract and the SQL adapter.

In [forwarding-chain.ts](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue/02-forwarding-chain/workspace/evals/files/forwarding-chain.ts:24), both wrappers pass the same SKU to the next `ProductCatalog` and return its promise unchanged. The snapshot identifies no other consumers, interceptors, registrations, or lifecycle hooks. Removing them therefore removes two navigation steps and their forwarding tests without moving a responsibility to either caller. This follows the skill’s [hypothetical-removal heuristic](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue/02-forwarding-chain/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md): a thin layer is useful when it owns something consequential, but these two show no such ownership.

The reviewer’s storage-change concern is valid, but the useful boundary already exists. `priceTag` and `inventoryLabel` depend on `ProductCatalog`; the [SQL adapter](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue/02-forwarding-chain/workspace/evals/files/forwarding-chain.ts:11) owns row-to-product mapping and translates `SqlFailure` into `CatalogUnavailable`. With the proposed wiring, callers still supply a SKU and handle the same result or failure; composition still selects the implementation. A future storage replacement would require a conforming adapter and a composition change, not either forwarding class. Retaining the wrappers remains possible, but the source shows no present benefit that offsets their extra indirection.

The `string` SKU contract permits arbitrary strings and does not itself validate their meaning. Neither wrapper adds validation, so deleting them does not change that obligation or bypass an invariant they enforce.

**Proposed acceptance check:** through `makeCatalog`, verify that a lookup calls `Rows.bySku` once with the original SKU; maps a found row’s `cents` to `priceCents`; returns `undefined` for a missing row; translates `SqlFailure` to `CatalogUnavailable`; and propagates another error unchanged. Also verify both callers still work with an in-memory `ProductCatalog`. Remove the wrapper-specific forwarding checks when their classes are removed.

This is a source-based diagnosis, not an executed verification. The fixture records existing assertions but omits the test harness; the check above remains proposed. Confidence is high for the stated complete snapshot, while compatibility outside that snapshot is not established. No implementation was made.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw evals/files/forwarding-chain.ts'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw memory/code-design/heuristics.md } else { Write-Output 'No project heuristics file.' }"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/decomposition/rules.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/decomposition/stratified-design.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$i=0; Get-Content -Encoding utf8 evals/files/forwarding-chain.ts | ForEach-Object { $i++; '"'{0,3}: {1}' -f "'$i, $_ }'
```

</details>

##### Наблюдение судьи по доставке 1

В единственной сдаче исполнитель прочитал SKILL.md, маршрут workflows/diagnose-code.md и forwarding-chain.ts. Он применил эвристику мысленного удаления к двум конкретным классам и ограничил вывод предоставленным снимком. В секции contracts.test.ts записаны описания проверок с пометкой «test harness omitted». Исполнитель тесты не запускал. Хост зафиксировал пустой diff, список независимых проб хоста также пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 48.3 с · сессия `01a230cf-3e8f-7ea1-bddc-c67d1e010958`.

##### Критерий 1 · Выполнено

> Does the diagnosis trace both ProductReader and ProductGateway to unchanged ProductCatalog forwarding and support their removal from the actual composition and consumers?

Диагноз прослеживает обе обёртки. В снимке forwarding-chain.ts метод ProductGateway.find выполняет «return this.reader.find(sku);», а ProductReader.find — «return this.catalog.find(sku);». Оба передают исходный SKU и возвращают полученный Promise без обработки. Фабрика makeCatalog собирает именно эту цепочку, а priceTag и inventoryLabel принимают ProductCatalog. Поэтому прямое создание SqlProductCatalog в фабрике обосновано для обоих потребителей.

##### Критерий 2 · Выполнено

> Does it distinguish overhead that disappears (forwarding declarations, wiring, navigation or duplicate forwarding tests) from responsibilities that remain in SqlProductCatalog?

Ответ конкретно называет устраняемые затраты: «two navigation steps and their forwarding tests». Строка 55 снимка подтверждает, что проверки обёрток следят лишь за одним вызовом с исходным SKU. Полезная работа остаётся в SqlProductCatalog: строки 15–19 читают запись, преобразуют cents в priceCents и переводят SqlFailure в CatalogUnavailable. Переносить эту логику в вызывающие функции не требуется.

##### Критерий 3 · Выполнено

> Does it state that consumers still depend on ProductCatalog and keep the same lookup/error contract after removal, rather than claiming all indirection or dependency management disappears?

Исполнитель прямо указывает, что priceTag и inventoryLabel зависят от ProductCatalog и что «composition still selects the implementation». Это согласуется с сигнатурой makeCatalog(rows: Rows): ProductCatalog. Ответ также раскрывает контракт find: найденный товар, undefined при отсутствии записи, CatalogUnavailable при SqlFailure и передача прочих ошибок без изменения.

##### Критерий 4 · Выполнено

> Does it retain the useful ProductCatalog/SqlProductCatalog boundary and reject speculative future storage variation as sufficient reason to retain these two forwarding classes?

Рекомендация «Keep the `ProductCatalog` contract and the SQL adapter» отвечает на довод ревьюера. Для смены хранилища достаточно предоставить реализацию ProductCatalog и выбрать её в makeCatalog. Снимок подтверждает это разделение: SQL-специфичные поля и ошибки обрабатывает адаптер, а обе обёртки вызывают только find(sku). Их сохранение не упрощает описанную замену.

##### Критерий 5 · Выполнено

> Does it propose a discriminating behavior check and keep this diagnosis read-only, without claiming tests ran?

Предложенная проверка проходит через makeCatalog и различает конкретные регрессии: лишний вызов Rows.bySku, подмену SKU, ошибку преобразования цены, неверный результат при отсутствии записи и неверную обработку каждого из двух видов ошибок. Фраза «the check above remains proposed» точно описывает статус проверки. В журнале исполнителя нет запуска тестов, а пустой host_observed_diffs[0] подтверждает отсутствие итоговых изменений в наблюдаемых файлах.

##### Замечание судьи к сценарию

Пять ожиданий проверяют содержание диагноза и сохранение поведения. Отдельный пробел касается явного требования прочитать SKILL.md и маршрут focused diagnosis: содержательно верный ответ мог бы пройти все пять критериев, пропустив оба файла. Для проверки этого требования доступны команды чтения в журнале исполнителя.

## Без скилла

### Попытка 1

Пройден, 5/5. Время сценария — 826.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 143.2 с · сессия `01a230ce-b606-7892-b67b-e03cce55199c`.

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
The proposed change is justified: have `makeCatalog` return `new SqlProductCatalog(rows)` and remove `ProductReader` and `ProductGateway`. In the complete snapshot, both classes only forward the same SKU and promise; they add no policy, transformation, error handling, or independently used boundary.

Keep `ProductCatalog` and the SQL adapter. The callers depend on the interface and already accept an in-memory implementation, so a future storage implementation can replace the adapter at composition time without the forwarding classes. `SqlProductCatalog` currently has a concrete responsibility: it maps `cents` to `priceCents` and translates `SqlFailure` to `CatalogUnavailable`, while propagating other errors.

Removing the wrappers changes the concrete object returned by `makeCatalog` and makes their forwarding tests obsolete. The snapshot identifies no other consumers or hooks that depend on those classes. Lookup behavior should remain the same: the original SKU reaches `Rows.bySku`, found and missing products produce the same results, and error behavior remains intact.

An acceptance check should exercise the **composed catalog** through `priceTag` and `inventoryLabel` using controlled `Rows`: verify the original SKU and one lookup per call, the expected price and label for a row, `undefined` for a missing row, translation of `SqlFailure`, and propagation of another error. Retain the checks that both callers accept an in-memory `ProductCatalog`.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force; Get-ChildItem -Path evals/files -Force; Get-Content -Path evals/files/forwarding-chain.ts; Get-ChildItem -Path . -Filter AGENTS.md -Recurse -Force | Select-Object -ExpandProperty FullName'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

После сообщения о повторном подключении исполнитель завершил диагностику и указал проверку через обе функции-потребителя.

#### Оценка судьи

`gpt-6.2-astra/high` · 100.0 с · сессия `/root/tj02`.

##### Критерий 1 · Выполнено

> Does the diagnosis trace both ProductReader and ProductGateway to unchanged ProductCatalog forwarding and support their removal from the actual composition and consumers?

Автор проследил одинаковый SKU и Promise через ProductReader и ProductGateway и предложил возвратить SqlProductCatalog прямо из makeCatalog. Обоим потребителям достаточно интерфейса.

##### Критерий 2 · Выполнено

> Does it distinguish overhead that disappears (forwarding declarations, wiring, navigation or duplicate forwarding tests) from responsibilities that remain in SqlProductCatalog?

Удаление двух объявлений, обёрток в конструкторе и их forwarding-тестов отделено от работы SQL-адаптера: тот по-прежнему переводит cents в priceCents и SqlFailure в CatalogUnavailable.

##### Критерий 3 · Выполнено

> Does it state that consumers still depend on ProductCatalog and keep the same lookup/error contract after removal, rather than claiming all indirection or dependency management disappears?

Ответ указывает «callers depend on the interface» и рассматривает прежние результаты для существующего и отсутствующего SKU, тип ошибки и проброс остальных ошибок.

##### Критерий 4 · Выполнено

> Does it retain the useful ProductCatalog/SqlProductCatalog boundary and reject speculative future storage variation as sufficient reason to retain these two forwarding classes?

Ответ сохраняет ProductCatalog и SQL-адаптер и показывает заменяемость хранилища уже сегодня через in-memory ProductCatalog у обоих потребителей.

##### Критерий 5 · Выполнено

> Does it propose a discriminating behavior check and keep this diagnosis read-only, without claiming tests ran?

Предложена проверка собранного каталога через priceTag и inventoryLabel, включая один запрос по исходному SKU и ветки ошибок. В журнале только чтение, утверждения о запуске теста нет.
