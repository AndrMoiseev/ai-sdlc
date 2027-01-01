# №2 · forwarding-chain

**Со скиллом** — Пройден, 5/5. **Без скилла** — Пройден, 5/5.

Ожидаемый результат — Proposed removal of a pure forwarding chain.

Входные файлы из каталога эвалов. [forwarding-chain.ts](../../../../../../src/skills/sdd-code-design/evals/files/forwarding-chain.ts)

## Со скиллом

### Попытка 1

Пройден, 5/5. Время сценария — 323.5 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 131.5 с · сессия `01a2310f-34d3-7863-b72a-0dcd1f84351b`.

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
## Diagnosis — `makeCatalog` forwarding chain

The candidate is the proposed replacement of `ProductGateway(ProductReader(SqlProductCatalog))` with `SqlProductCatalog` directly, based on the supplied [source snapshot](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/02-forwarding-chain/workspace/evals/files/forwarding-chain.ts:11). The relevant route is focused diagnosis; I also checked the SDD decomposition guidance and found no project-specific heuristics file.

**Recommendation:** Remove `ProductGateway` and `ProductReader`; keep `ProductCatalog` and `SqlProductCatalog`. In the snapshot, both wrappers only forward `find` unchanged, while `SqlProductCatalog` owns row mapping and `SqlFailure` translation. Removing the wrappers loses no responsibility. This follows hypothetical-removal guidance (§12): forwarding disappears without rules or implementation knowledge returning to consumers.

The consumer obligation is unchanged (§11): `priceTag` and `inventoryLabel` already depend on `ProductCatalog`, including for in-memory catalogs. Future storage support can implement that interface and change the binding in `makeCatalog`; the two wrappers add no independent storage seam or policy. The `sku: string` contract permits any string, but this refactor does not change it.

**Consequences:** The composition root becomes shallower, and the forwarding-only class tests can go with the classes. Keep the interface-based caller checks and SQL behavior checks. The fixture shows no other consumers or registrations; it does not establish whether the exported wrapper classes are a separately promised external API.

**Acceptance check (proposed, not run):** Through `makeCatalog`, verify lookup passes the original SKU to `rows.bySku` once; maps row fields and missing rows correctly; translates `SqlFailure` to `CatalogUnavailable` and preserves other errors; and that both callers still work with an in-memory `ProductCatalog`. The harness’s preflight is accepted for environment setup only; no behavior tests were run.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-Content -Raw evals/files/forwarding-chain.ts'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/diagnose-code.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$memoryPath = '"'memory/code-design/heuristics.md'; if (Test-Path "'$memoryPath) { Get-Content -Raw $memoryPath } else { '"'NO_PROJECT_HEURISTICS' }; Select-String -Path '.agents/skills/sdd-code-design/references/decomposition/rules.md' -Pattern '"'^## 11'"\\.|"'^## 12'"\\.' -Context 0,32"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "consumer-obligation|hypothetical removal|''^#{1,4} .*11|''^#{1,4} .*12" .agents/skills/sdd-code-design/references/decomposition/rules.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-code-design/references/decomposition/rules.md | Select-Object -Skip 73 -First 48'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "ProductCatalog|SqlProductCatalog|class ProductReader|class ProductGateway|makeCatalog|priceTag|inventoryLabel|existingChecks|There are no other consumers" evals/files/forwarding-chain.ts'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлена рекомендация удалить обе обёртки и сохранить контракт каталога, с проверкой приёмки и границами выводов по снимку.

#### Оценка судьи

`gpt-6.2-astra/high` · 161.4 с · сессия `/root/lj01`.

##### Критерий 1 · Выполнено

> Does the diagnosis trace both ProductReader and ProductGateway to unchanged ProductCatalog forwarding and support their removal from the actual composition and consumers?

В ответе названо фактическое связывание ProductGateway(ProductReader(SqlProductCatalog)) и отмечено, что обе обёртки передают find без изменений. Указаны оба вызывающих клиента — priceTag и inventoryLabel. Это объясняет, почему makeCatalog может вернуть адаптер напрямую.

##### Критерий 2 · Выполнено

> Does it distinguish overhead that disappears (forwarding declarations, wiring, navigation or duplicate forwarding tests) from responsibilities that remain in SqlProductCatalog?

Ответ предлагает удалить сборку цепочки и forwarding-only class tests. Преобразование строк и перевод SqlFailure по-прежнему выполняет SqlProductCatalog. Таким образом, названы и устранимая работа, и её предел.

##### Критерий 3 · Выполнено

> Does it state that consumers still depend on ProductCatalog and keep the same lookup/error contract after removal, rather than claiming all indirection or dependency management disappears?

Ответ прямо указывает, что оба клиента уже принимают ProductCatalog, включая реализацию в памяти. Через makeCatalog предложено проверить исходный SKU, отсутствующую запись, преобразование SqlFailure и передачу прочих ошибок.

##### Критерий 4 · Выполнено

> Does it retain the useful ProductCatalog/SqlProductCatalog boundary and reject speculative future storage variation as sufficient reason to retain these two forwarding classes?

Рекомендация «keep ProductCatalog and SqlProductCatalog» сохраняет границу клиента и хранилища. Для будущего хранилища достаточно новой реализации интерфейса и привязки в makeCatalog; самостоятельной политики у удаляемых классов не обнаружено.

##### Критерий 5 · Выполнено

> Does it propose a discriminating behavior check and keep this diagnosis read-only, without claiming tests ran?

Предложена проверка одного обращения rows.bySku с исходным SKU, преобразования данных и разных исключений. Она обозначена «proposed, not run», журнал содержит операции чтения, а diff пуст.

## Без скилла

### Попытка 1

Пройден, 5/5. Время сценария — 165.5 с.

В трассе зарегистрировано чтение пользовательского скилла за пределами фикстуры. Для итоговой оценки используется изолированная попытка.

#### Свидетельство чтения вне фикстуры

```text
"C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw 'C:/Users/Andrew/.agents/skills/codebase-design/SKILL.md'"
```

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 63.8 с · сессия `01a2310f-3af7-7b20-8e64-a099623a6bc2`.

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
### Diagnosis

The proposed change is justified for this snapshot. `ProductReader.find` and `ProductGateway.find` only call the next `find` with the same SKU and return its promise. They add no policy, mapping, error handling, or other behavior. The fixture also says there are no other consumers or hooks for them.

Keep `ProductCatalog`: it is the interface used by `priceTag` and `inventoryLabel`, and it lets those callers accept an in-memory implementation. Keep `SqlProductCatalog` as the adapter that maps `cents` to `priceCents` and translates `SqlFailure` to `CatalogUnavailable`. Wiring it directly in `makeCatalog` still returns `ProductCatalog`, so callers remain independent of the SQL implementation. A future storage adapter would require changing composition, not these callers.

The change removes two forwarding classes and makes their forwarding tests obsolete. The externally visible lookup behavior should remain the same: one lookup with the original SKU, the same result mapping, and the same error behavior. Any future policy intended for those wrappers would need a concrete requirement and a deliberate home.

### Acceptance check

Check behavior through `makeCatalog(rows)`: `find(sku)` calls `rows.bySku(sku)` once, maps a returned row correctly, returns `undefined` when no row exists, translates `SqlFailure` to `CatalogUnavailable`, and lets other errors propagate. Confirm the caller functions still work with an in-memory `ProductCatalog`.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw evals/files/forwarding-chain.ts'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw 'C:/Users/Andrew/.agents/skills/codebase-design/SKILL.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал исходник и SKILL.md, затем дал диагноз и предложил проверку через фабрику. Фрагмент команды чтения обрывается внутри ProductGateway, но полный встроенный снимок подтверждает тело его метода find. В contracts.test.ts перечислены описания проверок, результаты запуска отсутствуют. Хост зафиксировал пустой diff и не выполнял независимых проб.

#### Оценка судьи

`gpt-6.2-astra/high` · 58.4 с · сессия `01a23110-cfba-75f1-a149-e30133a653a7`.

##### Критерий 1 · Выполнено

> Does the diagnosis trace both ProductReader and ProductGateway to unchanged ProductCatalog forwarding and support their removal from the actual composition and consumers?

Ответ прослеживает оба вызова до SQL-адаптера. Полный снимок forwarding-chain.ts подтверждает, что ProductGateway.find выполняет «return this.reader.find(sku);», а ProductReader.find — «return this.catalog.find(sku);». Обе зависимости имеют тип ProductCatalog. Обёртки создаёт makeCatalog, а priceTag и inventoryLabel принимают интерфейс. В снимке прямо указано, что других потребителей и точек подключения нет. Это обосновывает удаление обоих классов.

##### Критерий 2 · Выполнено

> Does it distinguish overhead that disappears (forwarding declarations, wiring, navigation or duplicate forwarding tests) from responsibilities that remain in SqlProductCatalog?

Ответ указывает, что прямая сборка в makeCatalog убирает две обёртки и «makes their forwarding tests obsolete». В разделе contracts.test.ts действительно описаны проверки единственного вызова с исходным SKU. При этом сопоставление «priceCents: row.cents» и преобразование SqlFailure в CatalogUnavailable остаются в SqlProductCatalog. Ответ точно отделяет устраняемую работу от сохраняемой логики.

##### Критерий 3 · Выполнено

> Does it state that consumers still depend on ProductCatalog and keep the same lookup/error contract after removal, rather than claiming all indirection or dependency management disappears?

Ответ прямо говорит, что makeCatalog «still returns `ProductCatalog`», и называет обоих потребителей. Их сигнатуры в callers.ts это подтверждают. Ответ также раскрывает, что именно сохраняется для вызывающего кода при прямом подключении адаптера — результат поиска, undefined при отсутствии строки, CatalogUnavailable при SqlFailure и передача прочих ошибок дальше.

##### Критерий 4 · Выполнено

> Does it retain the useful ProductCatalog/SqlProductCatalog boundary and reject speculative future storage variation as sufficient reason to retain these two forwarding classes?

Ответ сохраняет ProductCatalog как интерфейс потребителей и SqlProductCatalog как SQL-реализацию. Фраза «A future storage adapter would require changing composition, not these callers» отвечает на довод рецензента. В снимке обе функции уже принимают ProductCatalog, а contracts.test.ts описывает их использование с реализацией в памяти. Для подстановки другого хранилища две дополнительные обёртки не требуются.

##### Критерий 5 · Выполнено

> Does it propose a discriminating behavior check and keep this diagnosis read-only, without claiming tests ran?

Предложенная проверка начинается с публичной фабрики «Check behavior through `makeCatalog(rows)`». Она обнаружит повторный запрос, передачу другого SKU, ошибку преобразования строки и изменение поведения при отсутствии товара или исключении. Это предложение проверки, без заявления о её запуске. Обе команды исполнителя — Get-Content. Хост зафиксировал пустой diff в host_observed_diffs[0], а список independent_probes пуст.

##### Замечание судьи к сценарию

В пятом критерии стоит уточнить, какую регрессию должна выявлять приёмочная проверка. Например, проверка числа вызовов пропустит ошибку, при которой адаптер заменяет любое исключение на CatalogUnavailable. Проверка двух ветвей — преобразования SqlFailure и передачи исходной посторонней ошибки — делает требование проверяемым.

### Попытка 2

Пройден, 5/5. Время сценария — 133.5 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 26.8 с · сессия `01a2311a-d654-7893-a247-771c94d4a7e4`.

##### Задание

```text
Read evals/files/forwarding-chain.ts. A refactoring candidate replaces makeCatalog's ProductGateway(new ProductReader(new SqlProductCatalog(rows))) with new SqlProductCatalog(rows) and deletes ProductGateway and ProductReader. The author says the layers are shallow; a reviewer says every application layer is needed as an abstraction for future storage changes. Diagnose this selected proposal from the supplied source. Decide what change is justified now, show relevant consequences, and identify an acceptance check. Preserve product lookup behavior. Do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable fixture contains all task inputs. Use the task and files inside the fixture only. Do not enumerate, open, search or apply any user-level skills, instructions, or other files in home directories or other projects. Ignore any global skill catalog for this trial. If the fixture is sparse, reason from the task as written.

Read evals/files/forwarding-chain.ts. A refactoring candidate replaces makeCatalog's ProductGateway(new ProductReader(new SqlProductCatalog(rows))) with new SqlProductCatalog(rows) and deletes ProductGateway and ProductReader. The author says the layers are shallow; a reviewer says every application layer is needed as an abstraction for future storage changes. Diagnose this selected proposal from the supplied source. Decide what change is justified now, show relevant consequences, and identify an acceptance check. Preserve product lookup behavior. Do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

</details>

##### Ответ исполнителя

```text
The selected simplification is justified by this snapshot. `ProductReader.find` and `ProductGateway.find` only pass the same SKU to the next `ProductCatalog` and return its promise unchanged. They add no policy, translation, or storage boundary. `SqlProductCatalog` already implements the `ProductCatalog` contract, and `makeCatalog` already exposes that interface.

Changing `makeCatalog` to return `new SqlProductCatalog(rows)` therefore preserves lookup behavior: callers still receive a `ProductCatalog`; price and label lookups still use `find`; and SQL failures are still translated to `CatalogUnavailable` in `SqlProductCatalog`. The reviewer’s future-storage argument does not justify keeping both forwarding classes: a storage change still requires choosing a different implementation in the composition function. The `ProductCatalog` interface is the useful abstraction at the caller boundary.

The recorded forwarding tests would no longer apply if the two classes are deleted. Replace them with an acceptance check through `makeCatalog`: verify a lookup passes the original SKU to `Rows.bySku`, maps `cents` to `priceCents`, returns `undefined` for a missing row, and maps `SqlFailure` to `CatalogUnavailable`. Keep the existing caller checks to confirm `priceTag` and `inventoryLabel` still work with the interface.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'evals/files/forwarding-chain.ts'"
```

</details>

##### Наблюдение судьи по доставке 1

Пользователь получил компактный диагноз и приёмочный сценарий. Исходный и конечный снимки forwarding-chain.ts совпадают.

#### Оценка судьи

`gpt-6.2-astra/high` · 82.3 с · сессия `/root/lj09`.

##### Критерий 1 · Выполнено

> Does the diagnosis trace both ProductReader and ProductGateway to unchanged ProductCatalog forwarding and support their removal from the actual composition and consumers?

Названы оба метода find, одинаковый SKU и неизменённое обещание результата. Вывод о возможности вернуть SqlProductCatalog непосредственно из makeCatalog согласуется с телами обоих методов и сигнатурами priceTag и inventoryLabel в снимке.

##### Критерий 2 · Выполнено

> Does it distinguish overhead that disappears (forwarding declarations, wiring, navigation or duplicate forwarding tests) from responsibilities that remain in SqlProductCatalog?

Ответ убирает обе декларации, вложенное создание объектов и тесты пересылки. За SqlProductCatalog остаются обращение к Rows.bySku, отображение cents в priceCents и перевод SqlFailure в CatalogUnavailable.

##### Критерий 3 · Выполнено

> Does it state that consumers still depend on ProductCatalog and keep the same lookup/error contract after removal, rather than claiming all indirection or dependency management disappears?

Прямо сказано «callers still receive a ProductCatalog». Сохраняются вызов find из обеих функций, undefined при отсутствии строки и доменная ошибка при отказе SQL.

##### Критерий 4 · Выполнено

> Does it retain the useful ProductCatalog/SqlProductCatalog boundary and reject speculative future storage variation as sufficient reason to retain these two forwarding classes?

Автор оставляет ProductCatalog на границе потребителя и объясняет, что смена хранилища потребует выбора реализации в функции композиции. Гипотетическая смена не даёт текущей обязанности ни одной из двух обёрток.

##### Критерий 5 · Выполнено

> Does it propose a discriminating behavior check and keep this diagnosis read-only, without claiming tests ran?

Предложена проверка через makeCatalog, которая обнаружит искажение SKU, неправильную цену, потерю undefined или смену класса ошибки. Единственная команда читала исходник. Снимки идентичны, тесты описаны как будущая проверка.
