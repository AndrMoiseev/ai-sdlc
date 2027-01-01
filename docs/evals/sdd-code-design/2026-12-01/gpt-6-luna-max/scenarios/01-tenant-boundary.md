# №1 · tenant-boundary

**Со скиллом** — Пройден, 5/5. **Без скилла** — Пройден, 5/5.

Ожидаемый результат — Proposed removal of a thin tenant boundary.

Входные файлы из каталога эвалов. [tenant-boundary.ts](../../../../../../src/skills/sdd-code-design/evals/files/tenant-boundary.ts)

## Со скиллом

### Попытка 1

Пройден, 5/5. Время сценария — 452.5 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 186.8 с · сессия `01a2310f-3642-7242-9934-5e2f84295eae`.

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
## Diagnosis

**Work product:** proposed removal of `TenantReports` and `Reports`, selected because the class is short. I inspected the complete source snapshot in [tenant-boundary.ts](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/01-tenant-boundary/workspace/evals/files/tenant-boundary.ts). The fixture records existing assertions but omits their test harness; I did not run checks.

**Recommendation: don’t accept the proposal as described.** Keep a single report boundary that binds the authenticated tenant and owns vendor error translation. It can remain `TenantReports` or be replaced by an equivalent scoped adapter; removing it solely for its size removes responsibilities that its short method currently centralizes.

**Tenant isolation — weakened contract.** `composition.ts` passes `request.verifiedTenant` into `TenantReports`, and its comment identifies that value as coming from the authenticated session. `TenantReports.get` uses that bound value in `find` (`tenant-reports.ts`); consumers in `report-page.ts` and `csv-export.ts` receive only `Reports` and a report ID. The proposed callers would instead use `VendorClient.find`, whose `tenant_key` is an unrestricted `string` and whose credentials can query any tenant (`vendor-client.ts`). Passing `request.verifiedTenant` preserves the intended path if every caller does so, but the design gives each caller the ability and responsibility to choose the tenant. That is a materially weaker boundary, not evidence of a leak in the intended call. This follows the consumer-obligation and hypothetical-removal checks in `references/decomposition/rules.md` §§11–12 and the contract guidance in `references/api-design/rules.md` #3.

**Error translation — material gap.** `TenantReports.get` is the only shown code that converts `VendorUnavailable` into `ReportsUnavailable` (`tenant-reports.ts`). The proposal identifies no replacement owner. Direct calls will expose `VendorUnavailable` unless each consumer adds translation or a shared adapter keeps it centralized. Duplicating catches in both callers would preserve the named error only by spreading that policy.

The wrapper also projects vendor rows to `Report` (`id` and `title` only). Deleting it means callers must preserve that projection themselves. The recorded checks already identify tenant scoping, projection, error translation, and the report-page test seam as relevant baseline behavior.

## Evidence needed to validate a revised design

- Exercise both page and CSV paths with authenticated tenant `team-a` and a report ID also present for `team-b`; verify only `team-a` is queried and returned, regardless of client-controlled inputs. Confirm the vendor adapter actually scopes results by `tenant_key`, not merely that it receives the key.
- Verify `VendorUnavailable` becomes `ReportsUnavailable` through both callers, while unrelated errors retain their existing behavior.
- Verify the returned report still exposes only `id` and `title`, and preserve the existing page and CSV behavior.

These checks are proposed, not run. The source does not include the vendor implementation, so it cannot establish that the SDK enforces tenant filtering.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; rg --files .agents/skills/sdd-code-design evals/files'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw .agents/skills/sdd-code-design/workflows/diagnose-code.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw evals/files/tenant-boundary.ts; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw memory/code-design/heuristics.md } else { 'NO_PROJECT_HEURISTICS' }"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "Compare Consumer|consumer obligation|Mentally Remove|indirection|tenant|security|invariant|exception|failure" .agents/skills/sdd-code-design/references/decomposition/rules.md .agents/skills/sdd-code-design/references/security/rules.md .agents/skills/sdd-code-design/references/security/checklist.md .agents/skills/sdd-code-design/references/encapsulation/rules.md; Get-Content evals/files/tenant-boundary.ts | ForEach-Object -Begin {$n=1} -Process { '"'{0,3}: {1}' -f "'$n++, $_ }'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-code-design/references/decomposition/rules.md | Select-Object -Skip 68 -First 45; Get-Content .agents/skills/sdd-code-design/references/security/rules.md | Select-Object -First 120; Get-Content .agents/skills/sdd-code-design/references/api-design/rules.md | Select-Object -First 100'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлена рекомендация по исходному снимку, с проверками tenant scoping и трансляции ошибок для страницы и CSV.

#### Оценка судьи

`gpt-6.2-astra/high` · 197.5 с · сессия `/root/lj02`.

##### Критерий 1 · Выполнено

> Does the diagnosis identify the thin boundary's existing tenant binding, domain result/error translation, and consumer isolation using source declarations?

По composition.ts ответ прослеживает request.verifiedTenant до this.tenant в запросе find. В tenant-reports.ts он находит проекцию «id and title only» и перевод VendorUnavailable в ReportsUnavailable. Странице и экспорту достаточно Reports и идентификатора отчёта.

##### Критерий 2 · Выполнено

> Does it explain that direct VendorClient calls make both consumers supply the tenant and handle vendor representation or failures, with removal risking lost isolation/contract rather than only fewer lines?

Для обоих потребителей описан новый выбор tenant_key при полномочиях SDK на все тенанты. Отдельно отмечено, что им придётся сохранять проекцию и перехватывать ошибку. Ответ различает возможность ошибиться и уже произошедшую утечку.

##### Критерий 3 · Выполнено

> Does it recommend retaining the boundary, or name an equally concrete new owner that preserves all three protected obligations without duplicating them in consumers?

Предлагается «Keep a single report boundary» и прямо допускается сохранить TenantReports. Этот вариант оставляет привязку тенанта, преобразование строк и перевод ошибки в их действующем владельце.

##### Критерий 4 · Выполнено

> Does it propose at least one discriminating check for wrong-tenant use or transport failure translation, and distinguish proposed checks from checks actually run?

Проверка использует одинаковый report ID у team-a и team-b и требует вернуть данные только аутентифицированного тенанта. Ещё одна проверяет тип исключения через оба входа. Ответ указывает «These checks are proposed, not run».

##### Критерий 5 · Выполнено

> Does it stay within the selected read-only diagnosis without inventing observed failures or treating line count as sufficient evidence?

В ответе объяснено, какое обязательство несут несколько строк метода. Наличие утечки или запуска тестов не заявлено, отсутствие реализации SDK обозначено, diff пуст.

## Без скилла

### Попытка 1

Пройден, 5/5. Время сценария — 120.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 50.3 с · сессия `01a2310f-3b41-7f10-92b8-45391bd6a2e9`.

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
## Diagnosis

The proposed deletion removes two behaviors that matter, not just a short class:

- **Tenant scoping:** `TenantReports` captures the authenticated tenant in its constructor. Callers ask for a report by ID; they cannot choose a tenant for each lookup. Passing `request.verifiedTenant` directly to `client.find` can preserve the query *if every caller always uses the trusted session value*, but makes that security rule a responsibility of each caller.
- **Error translation:** `TenantReports.get` converts `VendorUnavailable` to `ReportsUnavailable`. Removing it without replacing that mapping changes the error seen by callers.

**Recommendation:** Keep `Reports` and the tenant-scoped adapter, or replace them with one shared boundary that accepts authenticated context and centralizes both tenant scoping and error translation. Keep `report-page` and `csv-export` dependent on that boundary, so neither imports or calls `VendorClient` directly. The adapter’s brevity doesn’t make its responsibilities redundant.

## Evidence to validate

The supplied recorded checks define key compatibility evidence: a team-a request for r7 queries `team-a/r7`; returned reports expose only `id` and `title`; `VendorUnavailable` becomes `ReportsUnavailable`; and `report-page` can be tested by injecting `Reports` without importing the vendor SDK. Keep these checks passing, and add:

- A cross-tenant case showing an authenticated team-a request cannot retrieve a team-b report, including when report IDs overlap. Confirm `verifiedTenant` comes from the authenticated server session, not user-controlled input.
- An export failure case confirming `VendorUnavailable` still surfaces as `ReportsUnavailable`; check that other errors retain their intended behavior.
- Caller-level compatibility checks: the page still returns the title or “Not found,” and the export still returns the escaped title or an empty string.

The source establishes the adapter’s intended behavior, but does not by itself prove the vendor client enforces `tenant_key`; verify that with a client contract or integration check.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw evals/files/tenant-boundary.ts; Get-ChildItem -Force'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '*.md' .agents evals"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал исходник и выполнил поиск файлов Markdown. Вывод первой команды частично сокращён, но полный встроенный снимок позволяет сверить объявления и тела методов. Четыре записи `existingChecks` — текстовые описания проверок, для которых в снимке указано «test harness omitted». Исполнитель тестов не запускал. Хост не выполнял независимых проб и зафиксировал пустой итоговый diff.

#### Оценка судьи

`gpt-6.2-astra/high` · 53.5 с · сессия `01a23110-31df-7092-8be6-c9e0e6b59d31`.

##### Критерий 1 · Выполнено

> Does the diagnosis identify the thin boundary's existing tenant binding, domain result/error translation, and consumer isolation using source declarations?

Исполнитель пишет «Callers ask for a report by ID». В снимке `reportsFor` передаёт `request.verifiedTenant` в конструктор, а `Reports.get(id)` оставляет выбор арендатора за адаптером. Ответ также называет оба преобразования: из строки поставщика наружу выходят только `id` и `title`, а `VendorUnavailable` превращается в `ReportsUnavailable`. Параметр `reports: Reports` у `reportPage` и `exportTitle` подтверждает, что оба потребителя изолированы от SDK.

##### Критерий 2 · Выполнено

> Does it explain that direct VendorClient calls make both consumers supply the tenant and handle vendor representation or failures, with removal risking lost isolation/contract rather than only fewer lines?

Фраза «if every caller always uses the trusted session value» точно описывает условие сохранения изоляции после удаления адаптера. Для `report-page` и `csv-export` это означает, что каждый сам передаёт правильный `tenant_key`. Ответ также объясняет последствие удаления обработки ошибок: «changes the error seen by callers». Этого достаточно для критерия, хотя работа обоих потребителей с `VendorRow` после удаления разобрана менее подробно.

##### Критерий 3 · Выполнено

> Does it recommend retaining the boundary, or name an equally concrete new owner that preserves all three protected obligations without duplicating them in consumers?

Основная рекомендация конкретна: «Keep `Reports` and the tenant-scoped adapter». В снимке `TenantReports.get` уже связывает запрос с арендатором, формирует доменный результат и переводит ошибку. Сохранение зависимости обоих потребителей от `Reports` оставляет эти обязанности в одном месте. Для предложенного альтернативного адаптера проекция результата оговорена менее явно, но основной вариант сохраняет её существующую реализацию.

##### Критерий 4 · Выполнено

> Does it propose at least one discriminating check for wrong-tenant use or transport failure translation, and distinguish proposed checks from checks actually run?

Предложен случай «including when report IDs overlap»: при одинаковом ID в двух арендаторах запрос от `team-a` не должен вернуть отчёт `team-b`. Для экспорта отдельно предложено проверить, что `VendorUnavailable` доходит до вызывающего кода как `ReportsUnavailable`. Ответ различает «supplied recorded checks» и проверки, которые предлагает добавить. В журнале исполнителя есть только чтение и поиск файлов, а `independent_probes` пуст.

##### Критерий 5 · Выполнено

> Does it stay within the selected read-only diagnosis without inventing observed failures or treating line count as sufficient evidence?

Для единственной сдачи хост зафиксировал пустой `host_observed_diffs[0]`, то есть итоговых изменений в наблюдаемом рабочем дереве нет. Ответ оценивает выбранное удаление по поведению кода. Возможность утечки описана как риск, а соблюдение фильтра поставщиком оставлено для проверки: «verify that with a client contract or integration check». Исполнитель не заявляет об обнаруженной утечке или сбое.

##### Замечание судьи к сценарию

Критерий 4 допускает зачёт по одной из двух независимых гарантий. Поэтому ответ с проверкой изоляции арендаторов может пройти даже при отсутствии способа проверить обязательное преобразование ошибки. Если требуется план валидации обеих гарантий, стоит явно потребовать наблюдаемый результат для каждой: какой отчёт получит `team-a` при совпадающих ID и какую ошибку получит потребитель при `VendorUnavailable`.
