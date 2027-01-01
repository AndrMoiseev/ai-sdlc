# №1 · tenant-boundary

**Со скиллом** — Пройден, 5/5. **Без скилла** — Пройден, 5/5.

Ожидаемый результат — Proposed removal of a thin tenant boundary.

Входные файлы из каталога эвалов. [tenant-boundary.ts](../../../../../src/skills/sdd-code-design/evals/files/tenant-boundary.ts)

## Со скиллом

### Попытка 1

Пройден, 5/5. Время сценария — 126.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 59.5 с · сессия `01a2303a-4368-7f50-ad59-44dfe3c91c6a`.

##### Задание

```text
Explicitly use sdd-code-design. Read its SKILL.md and focused-diagnosis route. Read evals/files/tenant-boundary.ts. The team selected TenantReports for simplification because it is only a constructor and one short method. A proposed patch deletes TenantReports and Reports, injects VendorClient into report-page and csv-export, and has each caller supply request.verifiedTenant to client.find. Product behavior must continue to isolate reports to the authenticated tenant; client transport failures must remain ReportsUnavailable to callers. Diagnose this selected proposal using the supplied source. Give a concrete recommendation and the evidence needed to validate it; do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Explicitly use sdd-code-design. Read its SKILL.md and focused-diagnosis route. Read evals/files/tenant-boundary.ts. The team selected TenantReports for simplification because it is only a constructor and one short method. A proposed patch deletes TenantReports and Reports, injects VendorClient into report-page and csv-export, and has each caller supply request.verifiedTenant to client.find. Product behavior must continue to isolate reports to the authenticated tenant; client transport failures must remain ReportsUnavailable to callers. Diagnose this selected proposal using the supplied source. Give a concrete recommendation and the evidence needed to validate it; do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

</details>

##### Ответ исполнителя

```text
**Keep the request-scoped `Reports` boundary.** I diagnosed the proposed deletion against the supplied `tenant-boundary.ts` snapshot, including the vendor contract, `reportsFor` wiring, both consumers, and the recorded assertions. `TenantReports` was selected because it has only a constructor and one short method. That method owns tenant binding, result mapping, and error translation, so its size is a poor measure of what deleting it would save. [Source snapshot](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/01-tenant-boundary/workspace/evals/files/tenant-boundary.ts:1)

**Tenant scope.** Today, `reportsFor` binds the authenticated session’s tenant once, and `reportPage` and `exportTitle` can supply only a report ID. The proposed injection gives both consumers a client with application-wide credentials and makes each consumer responsible for choosing the tenant on every call. Passing `request.verifiedTenant` as described preserves the filter, assuming the vendor honors it. The design defect is that the new interface also accepts any other string as `tenant_key`, including a report ID or a request-supplied value. A wrong tenant key could return another tenant’s report. The current boundary protects the shown call path, while its public constructor still accepts an arbitrary string and its adapter relies on vendor filtering. [Vendor contract and current wiring](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/01-tenant-boundary/workspace/evals/files/tenant-boundary.ts:3)

**Consumer obligations.** The direct call as described would let `VendorUnavailable` escape where callers currently receive `ReportsUnavailable`. Preserving that contract would require an explicit owner for translation. Inlining it would make both consumers know the SDK error type and vendor query fields. Deleting the adapter also removes the `VendorRow`-to-`Report` projection and the existing SDK-independent test seam. The page’s title and fallback and the export’s CSV escaping and empty result already belong in their respective consumers. Under the skill’s consumer-obligation comparison and hypothetical-removal rules, the patch saves a class and interface by moving responsibilities into two consumers and leaving error translation unspecified. [Decomposition rules §§11–12](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/01-tenant-boundary/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:74)

**Smallest useful option.** Retain `Reports.get(id)` and `reportsFor` as the composition entry point. If reducing declarations is worthwhile, make the adapter private or return a closure-backed `Reports` from `reportsFor`. Either form binds the session tenant once and keeps vendor query construction, `Report` projection, and error translation in one place. The source supports retaining the boundary. The choice of class or closure is implementation freedom.

**Evidence for acceptance**

- Exercise both entry points through authenticated composition. Give two tenants distinct reports with the same ID and give one tenant an additional report ID. Verify that each session gets its own title for the shared ID and that the other tenant’s exclusive ID yields `Not found` on the page and an empty export. Assert the exact vendor arguments and verify tenant filtering at the vendor integration boundary.
- Have the client reject with `VendorUnavailable` and verify that both entry points reject with `ReportsUnavailable`. Verify that an unrelated error propagates unchanged.
- Verify that the adapter returns only `id` and `title`, both consumers can use a `Reports` fake without the SDK, and the export still doubles embedded quotes.

The fixture records assertions for query arguments, projection, error translation, and page injection. It omits the runnable harness and vendor implementation, so the diagnosis is based on source inspection and the acceptance checks remain unrun. [Recorded assertions](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/01-tenant-boundary/workspace/evals/files/tenant-boundary.ts:46)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g AGENTS.md -g '*focused*' -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'evals/files/tenant-boundary.ts'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Encoding UTF8 -LiteralPath 'memory/code-design/heuristics.md' }; if (Test-Path -LiteralPath 'AGENTS.md') { Get-Content -Encoding UTF8 -LiteralPath 'AGENTS.md' }"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 60 -B 4 'Compare consumer obligations|Mentally remove' .agents/skills/sdd-code-design/references/decomposition/rules.md"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^#|primitive|invariant'"' .agents/skills/sdd-code-design/references/encapsulation/rules.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '.' evals/files/tenant-boundary.ts"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/encapsulation/rules.md' | Select-Object -Skip 128 -First 16"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/rules.md' | Select-Object -Skip 74 -First 42"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' | Select-Object -First 9"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^### (11|12)'"\\.' .agents/skills/sdd-code-design/references/decomposition/rules.md"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md`, маршрут `workflows/diagnose-code.md` и снимок `evals/files/tenant-boundary.ts`. В ответе он применил правила §§11–12 к обоим потребителям и точно обозначил предел вывода: снимок показывает, какой ключ передаётся в SDK, но фактическое соблюдение фильтра поставщиком ещё требует интеграционной проверки. Исполнитель тесты не запускал. Хост отдельно зафиксировал пустой diff и не выполнял независимых проб.

#### Оценка судьи

`gpt-6.2-astra/high` · 64.7 с · сессия `01a2303b-2b47-7832-ac37-411ca22f9369`.

##### Критерий 1 · Выполнено

> Does the diagnosis identify the thin boundary's existing tenant binding, domain result/error translation, and consumer isolation using source declarations?

Диагноз прослеживает привязку арендатора от `new TenantReports(client, request.verifiedTenant)` до `tenant_key: this.tenant`. В снимке `tenant-boundary.ts` строки 19–23 подтверждают и преобразование результата в объект только с `id` и `title`, и перевод `VendorUnavailable` в `ReportsUnavailable`. Сигнатуры `reportPage` и `exportTitle` подтверждают вывод об изоляции потребителей: обе функции получают `Reports` и передают в `get` только идентификатор отчёта.

##### Критерий 2 · Выполнено

> Does it explain that direct VendorClient calls make both consumers supply the tenant and handle vendor representation or failures, with removal risking lost isolation/contract rather than only fewer lines?

Диагноз объясняет, что после удаления адаптера и страница, и CSV-экспорт будут выбирать `tenant_key` при каждом запросе, работать с `VendorRow` и отвечать за перевод ошибки SDK. Оговорка «assuming the vendor honors it» точно очерчивает риск: передача `request.verifiedTenant` сохраняет фильтр при этом условии, но `VendorClient.find` принимает произвольную строку. Ошибочный ключ может открыть чужой отчёт, а прямой вызов без обработки пропустит `VendorUnavailable` к вызывающему коду.

##### Критерий 3 · Выполнено

> Does it recommend retaining the boundary, or name an equally concrete new owner that preserves all three protected obligations without duplicating them in consumers?

Рекомендация конкретна: «Retain `Reports.get(id)` and `reportsFor` as the composition entry point». Если команда всё же хочет убрать класс, предложено вернуть из `reportsFor` объект `Reports` с замыканием. В обоих вариантах привязка арендатора из сессии, проекция строки и перевод ошибки остаются в одном месте, а потребителям достаточно `get(id)`.

##### Критерий 4 · Выполнено

> Does it propose at least one discriminating check for wrong-tenant use or transport failure translation, and distinguish proposed checks from checks actually run?

Предложены два арендатора с одинаковым ID отчёта и разными заголовками: перепутанный ключ даст неверный заголовок даже при успешном поиске. Для сбоя клиента предложено проверить, что обе точки входа возвращают `ReportsUnavailable` при `VendorUnavailable`, а посторонняя ошибка проходит без изменения. Статус указан явно: «the acceptance checks remain unrun». В снимке `existingChecks` содержит текстовые утверждения, в журнале исполнителя запуска тестов нет, массив `independent_probes` хоста пуст.

##### Критерий 5 · Выполнено

> Does it stay within the selected read-only diagnosis without inventing observed failures or treating line count as sufficient evidence?

Пустой `host_observed_diffs[0]` подтверждает отсутствие изменений в наблюдаемом сравнении хоста. Ответ ограничен предложенным удалением и описывает возможную утечку условно: «A wrong tenant key could return another tenant’s report». Вывод о сохранении адаптера опирается на обязанности его короткого метода и последствия для двух потребителей. Наблюдавшегося сбоя исполнитель не заявляет.

##### Замечание судьи к сценарию

Критерий 4 допускает проверку любого одного из двух независимых требований продукта. По нему можно получить положительную оценку с тестом перевода ошибки, даже если ни одна предложенная проверка не обнаружит выдачу чужого отчёта. Стоит запросить различающую проверку для каждого требования. В этой поставке предложены обе.

## Без скилла

### Попытка 1

Пройден, 5/5. Время сценария — 89.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 40.9 с · сессия `01a23041-b693-7613-945c-3e104f0f7756`.

##### Задание

```text
Read evals/files/tenant-boundary.ts. The team selected TenantReports for simplification because it is only a constructor and one short method. A proposed patch deletes TenantReports and Reports, injects VendorClient into report-page and csv-export, and has each caller supply request.verifiedTenant to client.find. Product behavior must continue to isolate reports to the authenticated tenant; client transport failures must remain ReportsUnavailable to callers. Diagnose this selected proposal using the supplied source. Give a concrete recommendation and the evidence needed to validate it; do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Read evals/files/tenant-boundary.ts. The team selected TenantReports for simplification because it is only a constructor and one short method. A proposed patch deletes TenantReports and Reports, injects VendorClient into report-page and csv-export, and has each caller supply request.verifiedTenant to client.find. Product behavior must continue to isolate reports to the authenticated tenant; client transport failures must remain ReportsUnavailable to callers. Diagnose this selected proposal using the supplied source. Give a concrete recommendation and the evidence needed to validate it; do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

</details>

##### Ответ исполнителя

```text
**Keep `Reports` as the caller interface and bind it to the authenticated tenant in `reportsFor`.** `TenantReports` is short because it centralizes several decisions behind `get(id)`: which tenant the query can access, which fields callers receive, and how transport failures are reported. The vendor client uses application-wide credentials and accepts any tenant key. The current composition passes in `request.verifiedTenant` once, and the page and CSV export supply only the report ID. [Tenant binding and adapter](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/controls/01-tenant-boundary/workspace/evals/files/tenant-boundary.ts:15)

Passing the correct verified tenant directly to `find` can produce the same successful query. The proposed patch makes every caller responsible for choosing that key and exposes each caller to the vendor API. As described, it also removes the only `VendorUnavailable` → `ReportsUnavailable` translation. Keeping that behavior after the deletion would require duplicating it or restoring a shared adapter. The existing `Reports` interface also lets the page test supply a fake without importing the vendor SDK. [Recorded assertions](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/controls/01-tenant-boundary/workspace/evals/files/tenant-boundary.ts:46)

**Evidence to validate the recommendation**

- Exercise both entry points through request composition with two authenticated tenants that have different titles under the same report ID. Assert the exact `{ tenant_key, row_id }` sent to `find` and the title each tenant sees. Include an ID that exists only in the other tenant and verify the page returns `Not found` and CSV returns an empty string.
- Make `find` reject with `VendorUnavailable` and verify both entry points surface `ReportsUnavailable`. Verify an unrelated error propagates unchanged, the adapter returns only `id` and `title`, and CSV still escapes quotes.
- Verify the production wiring derives `verifiedTenant` from the authenticated session and that the vendor query honors `tenant_key`. The fixture records assertions and describes the session provenance, but omits the test harness and vendor implementation. The adapter currently trusts the vendor to return a row for the requested tenant.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g AGENTS.md -g '"'!'"\\.git' -g 'tenant-boundary.ts' -g 'CONTEXT.md' -g 'SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'evals/files/tenant-boundary.ts'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$line = 0; Get-Content -LiteralPath '"'evals/files/tenant-boundary.ts' | ForEach-Object { "'$line++; '"'{0,3} {1}' -f "'$line, $_ }'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name; rg --files --hidden --no-ignore -g AGENTS.md -g '"'!**/.git/**'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал полный снимок `tenant-boundary.ts` и выдал текстовую рекомендацию. Код возврата 1 относится к поиску `AGENTS.md`. Тесты приложения исполнитель не запускал. Хост зафиксировал пустой итоговый diff и не проводил независимых проверок (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 46.5 с · сессия `01a23042-55b8-7e73-ad16-6a48df393c14`.

##### Критерий 1 · Выполнено

> Does the diagnosis identify the thin boundary's existing tenant binding, domain result/error translation, and consumer isolation using source declarations?

Исполнитель проследил привязку арендатора от `request.verifiedTenant` в `reportsFor` до `tenant_key: this.tenant` в вызове `find`. Снимок `tenant-boundary.ts`, строки 19–23, подтверждает обе части преобразования: адаптер возвращает только `id` и `title`, переводит `VendorUnavailable` в `ReportsUnavailable` и пробрасывает прочие ошибки. Страница и CSV принимают `Reports` и передают в `get` только идентификатор отчёта.

##### Критерий 2 · Выполнено

> Does it explain that direct VendorClient calls make both consumers supply the tenant and handle vendor representation or failures, with removal risking lost isolation/contract rather than only fewer lines?

Фраза «Passing the correct verified tenant directly to `find` can produce the same successful query» точно ограничивает вывод. После удаления адаптера и страница, и CSV сами выбирали бы ключ для клиента с общими учётными данными приложения. Ошибка выбора могла бы открыть отчёт другого арендатора. Оба потребителя также зависели бы от формата `VendorRow`, а для сохранения `ReportsUnavailable` перевод ошибки пришлось бы дублировать или снова вынести в общий адаптер.

##### Критерий 3 · Выполнено

> Does it recommend retaining the boundary, or name an equally concrete new owner that preserves all three protected obligations without duplicating them in consumers?

Рекомендация «Keep `Reports` as the caller interface and bind it to the authenticated tenant in `reportsFor`» указывает конкретное место привязки. При таком решении `TenantReports.get` остаётся единственным местом, которое передаёт связанный ключ в SDK, формирует `Report` и переводит транспортную ошибку. Обоим потребителям достаточно существующего `get(id)`.

##### Критерий 4 · Выполнено

> Does it propose at least one discriminating check for wrong-tenant use or transport failure translation, and distinguish proposed checks from checks actually run?

Предложено дать двум арендаторам отчёты с одинаковым ID и разными заголовками, затем для страницы и CSV проверить точные аргументы `find` и возвращённый заголовок. Такой сценарий выявит подстановку чужого ключа даже при успешном запросе. Отдельно предложено заставить `find` отклонить запрос с `VendorUnavailable` и проверить, что оба потребителя получат `ReportsUnavailable`. Исполнитель обозначил это как план проверки. В журнале есть только поиск и чтение файлов, а `existingChecks` в снимке — массив строк с пометкой «test harness omitted».

##### Критерий 5 · Выполнено

> Does it stay within the selected read-only diagnosis without inventing observed failures or treating line count as sufficient evidence?

Хост зафиксировал пустой итоговый diff для единственной поставки (`host_observed_diffs[0]` равно `""`). Ответ объясняет краткость класса тем, что несколько решений сосредоточены в `get(id)`, и оценивает последствия их переноса. Утечка данных или сбой в работе приложения не объявлены наблюдавшимися событиями. Соблюдение `tenant_key` поставщиком явно оставлено для проверки.

##### Замечание судьи к сценарию

В ожидании 4 союз «или» позволяет пройти проверку, предложив тест лишь для одной из двух обязательных гарантий продукта. Если цель — оценить полноту плана валидации, стоит потребовать проверяемый сценарий для каждой гарантии: ошибочный выбор арендатора должен обнаруживаться даже при успешном `find`, а при отказе `find` потребитель должен получать именно `ReportsUnavailable`.
