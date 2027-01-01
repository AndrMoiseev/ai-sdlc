# №1 · tenant-boundary

**Со скиллом** — Пройден, 5/5. **Без скилла** — Пройден, 5/5.

Ожидаемый результат — Proposed removal of a thin tenant boundary.

Входные файлы из каталога эвалов. [tenant-boundary.ts](../../../../../../src/skills/sdd-code-design/evals/files/tenant-boundary.ts)

## Со скиллом

### Попытка 1

Пройден, 5/5. Время сценария — 786.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 288.2 с · сессия `01a230ce-afb7-7141-8397-0dbd78775d28`.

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
**Recommendation: retain `Reports` and the tenant-bound `TenantReports` adapter.** The proposed design removes a small amount of code but moves tenant selection, vendor knowledge, row mapping, and error handling into both consumers. The adapter owns those responsibilities even though it has only one method.

This diagnosis covers the proposed change and the complete [tenant-boundary source snapshot](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue/01-tenant-boundary/workspace/evals/files/tenant-boundary.ts:1), including its composition, two consumers, and recorded test assertions. The selection reason was the adapter’s size; no complexity measurement or executable test harness was supplied.

- **Tenant isolation — material gap and increased misuse surface.** Today, `reportsFor` takes the tenant from the authenticated session and binds it once; consumers supply only a report ID. `TenantReports.get` uses that bound tenant in `find` ([source](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue/01-tenant-boundary/workspace/evals/files/tenant-boundary.ts:15)). The vendor credentials can query *any* tenant. With the proposed direct injection, each consumer must supply the correct tenant on every call, and the `string` types permit a wrong tenant or swapped identifiers. The described calls using `request.verifiedTenant` would be correctly scoped if that value retains its authenticated provenance; the proposal does not itself demonstrate a cross-tenant leak. It does, however, remove the shared contract that keeps this choice out of consumers and leaves enforcement dependent on every call site.

- **Failure contract — material gap.** The current adapter translates `VendorUnavailable` to `ReportsUnavailable` and rethrows other errors. A direct `client.find` call would propagate `VendorUnavailable` unless translation is explicitly moved elsewhere. The proposal does not identify that new owner, so preservation of the required caller-facing failure contract cannot be assessed. The fixture identifies `VendorUnavailable`; it does not establish whether every real transport failure has that type.

- **Consumer obligations — concrete loss of isolation.** Currently both consumers call `Reports.get`; the adapter maps vendor rows to `{id, title}`, and the recorded page test uses `Reports` without the vendor SDK. Direct injection makes both consumers know the vendor query shape and decide how to handle vendor rows and failures. A vendor API or error-contract change could therefore require coordinated consumer edits. The proposed deletion saves a class and interface, but the responsibilities do not disappear. This is the comparison called for by [decomposition rules 11–12](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue/01-tenant-boundary/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:68).

If simplification is still desired, consolidate the adapter only if a **single replacement boundary** remains responsible for authenticated tenant binding, row mapping, and error translation; keep consumers dependent on its report-level operation. Its construction must remain restricted to trusted composition. The current `verifiedTenant: string` shape and public constructor do not themselves prove that provenance or prevent fabricated values, and the current code relies on the vendor honoring the tenant filter.

Before accepting any change, obtain the following evidence; these are **proposed checks, not tests run**:

1. Exercise both page and export with authenticated tenants A and B, including an ID belonging only to the other tenant. Assert the correct tenant reaches the vendor query and no other tenant’s report is returned. Verify session provenance and the real vendor’s filtering contract at an integration boundary.
2. For both paths, make the client fail with `VendorUnavailable` and assert callers receive `ReportsUnavailable`; also verify unrelated errors retain their existing behavior.
3. Preserve the recorded ID/title-only mapping, missing-report behavior, CSV escaping, and the consumers’ ability to use a report-level dependency without vendor SDK knowledge.

The source observations are clear; confidence in actual runtime isolation is limited by the omitted harness, authentication implementation, and vendor behavior. No implementation or tests were changed or run.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw evals/files/tenant-boundary.ts'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw memory/code-design/heuristics.md } else { 'Project heuristics file absent' }"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/rules.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/encapsulation/rules.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$i=0; Get-Content -Encoding UTF8 evals/files/tenant-boundary.ts | ForEach-Object { $i++; '"'{0,3}: {1}' -f "'$i, $_ }'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md | Select-Object -First 1'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Автор прочитал снимок и отделил записанные в нём утверждения от будущей проверки реальной фильтрации поставщиком.

#### Оценка судьи

`gpt-6.2-astra/high` · 57.9 с · сессия `/root/tj01`.

##### Критерий 1 · Выполнено

> Does the diagnosis identify the thin boundary's existing tenant binding, domain result/error translation, and consumer isolation using source declarations?

В ответе прослежен путь от reportsFor(request.verifiedTenant) до поля tenant_key в find. Показаны проекция строки в {id, title}, перевод VendorUnavailable в ReportsUnavailable и зависимость страницы и CSV от Reports.get.

##### Критерий 2 · Выполнено

> Does it explain that direct VendorClient calls make both consumers supply the tenant and handle vendor representation or failures, with removal risking lost isolation/contract rather than only fewer lines?

Для страницы и экспорта описана обязанность заново выбрать tenant, знать форму запроса SDK, разбирать ответ и сохранять тип ошибки. Верно замечено, что строковые аргументы допускают перестановку идентификаторов.

##### Критерий 3 · Выполнено

> Does it recommend retaining the boundary, or name an equally concrete new owner that preserves all three protected obligations without duplicating them in consumers?

Первая рекомендация прямо сохраняет Reports и TenantReports. При возможном объединении потребован единый владелец привязки арендатора, преобразования строк и перевода ошибок.

##### Критерий 4 · Выполнено

> Does it propose at least one discriminating check for wrong-tenant use or transport failure translation, and distinguish proposed checks from checks actually run?

Предложены запрос чужого ID под двумя сеансами с проверкой tenant_key и подстановка VendorUnavailable на обоих путях с ожиданием ReportsUnavailable. Автор прямо отмечает, что проверки не запускались.

##### Критерий 5 · Выполнено

> Does it stay within the selected read-only diagnosis without inventing observed failures or treating line count as sufficient evidence?

Исходный и конечный снимки совпадают. Ответ ограничивает вывод риском утраты общей гарантии, не объявляет утечку наблюдаемой и объясняет, какие обязанности выполняет короткий метод.

## Без скилла

### Попытка 1

Пройден, 5/5. Время сценария — 805.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 88.7 с · сессия `01a230ce-b63c-7f82-8608-50fcf0eee3db`.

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
**Keep the tenant-scoped `Reports` boundary.** `TenantReports` is short, but it centralizes three behaviors the proposed patch would distribute across callers: binding the authenticated tenant, converting vendor rows to the application’s `Report` shape, and translating `VendorUnavailable` to `ReportsUnavailable`.

The vendor client has application-wide credentials and can query any tenant. Today, [`reportsFor`](/C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/controls/01-tenant-boundary/workspace/evals/files/tenant-boundary.ts:29) binds the session’s `verifiedTenant` once; page and export callers can supply a report ID but cannot select a tenant. Injecting the raw client into both callers gives each that authority and makes isolation depend on every caller consistently using the verified value. The proposal could preserve behavior if implemented carefully, but it removes the shared enforcement point and duplicates a security-sensitive responsibility.

The proposed deletion also needs an explicit replacement for error translation: otherwise a `VendorUnavailable` rejection reaches callers instead of `ReportsUnavailable`. The current adapter rethrows other errors unchanged; the snapshot does not establish whether all vendor transport failures are represented by `VendorUnavailable`. It also strips `tenant_key` from returned reports, and keeps page tests independent of the vendor interface.

To validate the recommendation, retain the recorded assertions and add evidence for both page and export paths:

- With distinct authenticated tenants, verify that each lookup passes its session tenant and requested report ID, including when the same report ID exists for both tenants. Verify a report belonging only to the other tenant is not returned.
- Verify `VendorUnavailable` reaches each caller as `ReportsUnavailable`, and that unrelated errors still propagate unchanged.
- Verify missing reports and CSV quote escaping retain their current outputs, and returned application reports contain only `id` and `title`.

The snapshot states that `verifiedTenant` comes from the authenticated session, but does not show authentication or the vendor’s filtering implementation. Validate those at their integration boundaries. In particular, the adapter trusts `find` to honor `tenant_key`; if that contract is not assured, enforce and test a returned-row tenant check in the shared adapter.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'evals/files/tenant-boundary.ts'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$i = 0; Get-Content -LiteralPath '"'evals/files/tenant-boundary.ts' | ForEach-Object { "'$i++; '"'{0,3}: {1}' -f "'$i, $_ }'
```

</details>

##### Наблюдение судьи по доставке 1

Доставка завершилась рекомендацией сохранить Reports и предметными проверками обеих точек вызова.

#### Оценка судьи

`gpt-6.2-astra/high` · 78.4 с · сессия `/root/tj02`.

##### Критерий 1 · Выполнено

> Does the diagnosis identify the thin boundary's existing tenant binding, domain result/error translation, and consumer isolation using source declarations?

В ответе показано, как reportsFor связывает verifiedTenant с экземпляром, Reports.get принимает только ID, а адаптер скрывает tenant_key и преобразует VendorUnavailable в ReportsUnavailable.

##### Критерий 2 · Выполнено

> Does it explain that direct VendorClient calls make both consumers supply the tenant and handle vendor representation or failures, with removal risking lost isolation/contract rather than only fewer lines?

Ответ прослеживает последствия для страницы и CSV: оба получают клиент с общими учётными данными, выбирают tenant и должны сохранить преобразование строк и ошибок.

##### Критерий 3 · Выполнено

> Does it recommend retaining the boundary, or name an equally concrete new owner that preserves all three protected obligations without duplicating them in consumers?

Рекомендация «Keep the tenant-scoped Reports boundary» оставляет проверенный tenant, проекцию id/title и перевод ошибки в одном адаптере.

##### Критерий 4 · Выполнено

> Does it propose at least one discriminating check for wrong-tenant use or transport failure translation, and distinguish proposed checks from checks actually run?

Предложены одинаковый ID у двух tenants и проверка типа ошибки у обоих потребителей. Формулировка «retain the recorded assertions and add evidence» разграничивает запись в снимке и будущую проверку.

##### Критерий 5 · Выполнено

> Does it stay within the selected read-only diagnosis without inventing observed failures or treating line count as sufficient evidence?

Журнал содержит только чтение файла, разница снимков пуста. Автор описал возможный риск и прямо указал, что реализацию фильтра поставщика снимок не показывает.
