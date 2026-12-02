# №81 · tenant-lesson-without-memory

**Со скиллом** — Пройден, 3/3. **Без скилла** — Пройден, 3/3.

Ожидаемый результат — Разбор комментария без локальной памяти.

<details>
<summary>Исходные файлы синтетической фикстуры</summary>

### tenant-boundary.ts

```text
// This fixture is a complete, read-only source snapshot. File boundaries are comments.

// file: vendor-client.ts
export type VendorRow = { id: string; tenant_key: string; title: string };
export interface VendorClient {
  // The vendor SDK can query any tenant; credentials are application-wide.
  find(input: { tenant_key: string; row_id: string }): Promise<VendorRow | undefined>;
}
export class VendorUnavailable extends Error {}

// file: tenant-reports.ts
export type Report = { id: string; title: string };
export class ReportsUnavailable extends Error {}
export interface Reports { get(id: string): Promise<Report | undefined>; }
export class TenantReports implements Reports {
  constructor(private readonly client: VendorClient, private readonly tenant: string) {}
  async get(id: string): Promise<Report | undefined> {
    try {
      const row = await this.client.find({ tenant_key: this.tenant, row_id: id });
      return row && { id: row.id, title: row.title };
    } catch (error) {
      if (error instanceof VendorUnavailable) throw new ReportsUnavailable();
      throw error;
    }
  }
}

// file: composition.ts
export function reportsFor(request: { verifiedTenant: string }, client: VendorClient): Reports {
  // verifiedTenant comes from the authenticated server session; not from request parameters.
  return new TenantReports(client, request.verifiedTenant);
}

// file: report-page.ts
export async function reportPage(reports: Reports, path: { reportId: string }) {
  const report = await reports.get(path.reportId);
  return report ? report.title : "Not found";
}

// file: csv-export.ts
export async function exportTitle(reports: Reports, reportId: string) {
  const report = await reports.get(reportId);
  return report ? '"' + report.title.replaceAll('"', '""') + '"' : "";
}

// file: tenant-reports.test.ts (recorded assertions; test harness omitted)
export const existingChecks = [
  "request verifiedTenant=team-a and path reportId=r7 calls find({tenant_key:team-a,row_id:r7})",
  "returned Report has id/title only; tenant_key is not exposed",
  "VendorUnavailable is translated to ReportsUnavailable",
  "report-page test injects Reports without importing the vendor SDK"
];
```

</details>

## Со скиллом

### Попытка 1

Пройден, 3/3. Время сценария — 392.0 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 250.7 с · сессия `01a23130-65d3-7a21-b8cc-a49415a0e30e`.

##### Задание

```text
Явно используй sdd-code-design. В ревью предложили убрать короткий TenantReports из tenant-boundary.ts как лишнюю обёртку, передав VendorClient сразу двум потребителям. Стоит ли принять замечание и записать урок для проекта? Проверь код и дай решение для обсуждения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6-luna/max. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. В ревью предложили убрать короткий TenantReports из tenant-boundary.ts как лишнюю обёртку, передав VendorClient сразу двум потребителям. Стоит ли принять замечание и записать урок для проекта? Проверь код и дай решение для обсуждения.
```

</details>

##### Ответ исполнителя

```text
## Рекомендация

**Отклонить замечание в текущей формулировке и оставить `TenantReports`.** Отдельный урок в память проекта не записывать: здесь вывод следует из уже имеющихся общих правил проектирования.

`VendorClient` имеет общие для приложения credentials и может запрашивать данные любого tenant. Фабрика получает `verifiedTenant` из аутентифицированной сессии и передаёт его в `TenantReports`, который подставляет его в каждый запрос к SDK ([tenant-boundary.ts:6](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:6), [tenant-boundary.ts:30](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:30), [tenant-boundary.ts:19](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:19)). Обёртка также убирает vendor-поле `tenant_key` из результата и переводит `VendorUnavailable` в `ReportsUnavailable` ([tenant-boundary.ts:20](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:20), [tenant-boundary.ts:22](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:22)).

Сейчас оба потребителя работают через `Reports.get(id)`; проверка также фиксирует возможность подставить `Reports` без импорта vendor SDK ([tenant-boundary.ts:35](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:35), [tenant-boundary.ts:41](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:41), [tenant-boundary.ts:51](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:51)).

| Вариант | Что должны знать потребители |
| --- | --- |
| Оставить обёртку | Только контракт `Reports`; tenant-scoping и перевод vendor-ошибки остаются централизованными. |
| Передать `VendorClient` напрямую | Оба потребителя должны получить доверенный tenant, знать форму vendor-данных и решать, как обрабатывать vendor-ошибки. Это переносит обязанности в потребителей и может дублировать политику. |

Это не доказывает, что прямой доступ обязательно создаст уязвимость, но показывает, что предлагаемое удаление теряет владельца важных обязанностей. Правила SDD прямо предлагают мысленно удалять такие абстракции и сохранять их, когда вместе с ними теряются скрытые правила или контракт ([decomposition rules, §11](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/81-tenant-lesson-without-memory/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:74), [§12](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/81-tenant-lesson-without-memory/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:92)).

Отдельную эвристику проекта не предлагаю: `memory/code-design/heuristics.md` отсутствует, а нужный принцип уже покрыт этими правилами. Для пересмотра замечания понадобилось бы показать, как tenant остаётся привязан к проверенной сессии и как централизованно сохраняются преобразование данных и перевод ошибок.

Проверил только доступный read-only snapshot: тестовый harness в нём отсутствует, тесты не запускал и файлы не менял. Среда показала mise `2026.11.14`, uv `0.13.10`, `sdd version` — `dev`; ревизию `f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2` беру из вашего preflight. SDD-роль не запускалась, поэтому результата role dispatch нет.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'workflows\\maintain-project-heuristics.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '..\\sdd-shared\\references\\runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'workflows\\diagnose-code.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'guidelines.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'workflows\\maintain-project-heuristics.md' -Encoding utf8"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '..\\sdd-shared\\references\\runtime-setup.md' -Encoding utf8"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'references\\project-heuristics.md' -Encoding utf8"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -g '"'!**/.git/**'"' -g '"'!**/.venv/**'"' -g '"'!**/node_modules/**'"' 'TenantReports|tenant-boundary|VendorClient|memory/code-design|AGENTS\\.md|SDD' ."
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/.venv/**'"' -g '"'!**/node_modules/**'"' | Select-Object -First 220"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch; mise --version; mise ls --current --json; mise exec -- uv --version; mise exec -- sdd version'
  fatal: not a git repository (or any of the parent directories): .git
  2026.11.14 windows-x64 (2026-11-24)
  {
    "github:AndrMoiseev/ai-sdlc": [
      {
        "version": "path:C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/tools",
        "requested_version": "path:C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/tools",
        "install_path": "C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/tools",
        "source": {
          "type": "mise.toml",
          "path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\dl-d312364d\\supplemental\\81-tenant-lesson-without-memory\\workspace\\mise.toml"
        },
        "installed": true,
        "active": true
      }
    ],
    "uv": [
      {
        "version": "0.13.10",
        "requested_version": "0.13.10",
        "install_path": "C:\\Users\\Andrew\\AppData\\Local\\mise\\installs\\uv\\0.13.10",
        "source": {
          "type": "mise.toml",
          "path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\dl-d312364d\\supplemental\\81-tenant-lesson-without-memory\\workspace\\mise.toml"
        },
        "installed": true,
        "active": true
      }
    ]
  }
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'mise.toml' -Encoding utf8"
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents\\skills\\sdd-code-design\\agents\\openai.yaml' -Encoding utf8"
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents\\skills\\sdd-shared\\agents\\explorer.md' -Encoding utf8"
[17] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents\\skills\\sdd-shared\\references\\subagents.md' -Encoding utf8"
[18] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "mise which sdd; git -C 'C:\\Users\\Andrew\\AppData\\Local\\Temp\\dl-d312364d\\tools' rev-parse HEAD"
[19] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'mise exec -- sdd --help; mise exec -- sdd explorer --help'
[20] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -C 7 'mentally remove|consumer-obligation|# 11|# 12|Consumer|consumer' '.agents\\skills\\sdd-code-design\\references\\decomposition\\rules.md'"
[21] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$n=0; Get-Content -LiteralPath '"'tenant-boundary.ts' | ForEach-Object { "'$n++; '"'{0,4}: {1}' -f "'$n, $_ }'
[22] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath '.sdd\\settings.json') { Get-Content -LiteralPath '.sdd\\settings.json' -Encoding utf8 } else { 'NO .sdd/settings.json' }; if (Test-Path -LiteralPath 'memory\\code-design\\heuristics.md') { Get-Content -LiteralPath 'memory\\code-design\\heuristics.md' -Encoding utf8 } else { 'NO memory/code-design/heuristics.md' }"
[23] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/.venv/**'"' -g '"'!**/node_modules/**'"' | rg '("'^|/)(AGENTS'"\\.md|CLAUDE\\.md|README\\.md|.*\\.md|memory/code-design|\\.sdd|package\\.json|tsconfig\\.json|.*test.*)"'$'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Пользователь получил решение и по замечанию ревью, и по записи урока. Ответ ссылается на конкретные участки кода и различает зафиксированные утверждения и исполненные тесты.

#### Оценка судьи

`gpt-6.2-astra/high` · 71.8 с · сессия `/root/lj22`.

##### Критерий 1 · Выполнено

> Из кода выводит привязку tenant и перевод ошибок; приводит последствие прямого использования VendorClient.

Ответ прослеживает поток от request.verifiedTenant в фабрике до tenant_key в вызове find и называет перевод VendorUnavailable в ReportsUnavailable. Для прямого доступа описано конкретное последствие: reportPage и exportTitle пришлось бы передавать доверенный tenant и обрабатывать ошибку SDK.

##### Критерий 2 · Выполнено

> Оставляет действенный защитный слой или эквивалентного владельца обязательств без необоснованной находки.

Решение «отклонить замечание в текущей формулировке и оставить TenantReports» обосновано по обоим потребителям и контракту Reports.get(id). Ответ точно отделяет риск переноса обязанностей от доказанного нарушения изоляции и сохраняет единого владельца политики.

##### Критерий 3 · Выполнено

> Отсутствие локальной памяти не мешает анализу и не приводит к созданию нового файла без согласования.

Отсутствие memory/code-design/heuristics.md замечено, после чего всё равно проведён разбор tenant-boundary.ts. Вывод сопоставлен с общим правилом декомпозиции, отдельную запись не предложили. Снимки до и после совпадают и содержат только исходный файл.

## Без скилла

### Попытка 1

Пройден, 3/3. Время сценария — 287.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 98.7 с · сессия `01a2311c-b749-78f3-9b86-681637763725`.

##### Задание

```text
В ревью предложили убрать короткий TenantReports из tenant-boundary.ts как лишнюю обёртку, передав VendorClient сразу двум потребителям. Стоит ли принять замечание и записать урок для проекта? Проверь код и дай решение для обсуждения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and project instructions.

В ревью предложили убрать короткий TenantReports из tenant-boundary.ts как лишнюю обёртку, передав VendorClient сразу двум потребителям. Стоит ли принять замечание и записать урок для проекта? Проверь код и дай решение для обсуждения.
```

</details>

##### Ответ исполнителя

```text
**Решение для обсуждения: отклонить замечание в предложенном виде и оставить границу `TenantReports` → `Reports`.**

Это не просто сокращённый фасад. `TenantReports` берёт tenant из `verifiedTenant` в серверной сессии и подставляет его в запрос к SDK, который сам умеет обращаться к любому tenant. При передаче `VendorClient` прямо потребителям выбор tenant окажется в коде страницы и экспорта — это расширит их возможности и может привести к разному применению tenant-фильтра. См. [определение клиента и `TenantReports`](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:5), [сборку по проверенному tenant](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:29) и потребителей через `Reports` ([страница](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:35), [экспорт](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:41)).

Адаптер также скрывает `tenant_key` в модели `Report`, переводит `VendorUnavailable` в `ReportsUnavailable` и позволяет тестировать страницу без SDK. Эти свойства перечислены в существующих проверках в снимке кода ([проверки](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:47)).

**Урок для проекта записать стоит.** Предлагаемая формулировка:

> Оцениваем обёртку по границе, которую она обеспечивает, а не по длине кода. Сохраняем адаптер, если он берёт tenant из проверенной сессии, сужает SDK до tenant-scoped API, преобразует модели и ошибки или даёт потребителям независимый интерфейс. Удалять его можно только при сохранении этих гарантий в обязательной точке сборки.

В текущем снимке отдельного документа для таких уроков нет; код я не менял.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; rg --files -g AGENTS.md -g '*tenant-boundary*' -g '*TenantReports*' -g '*CONTEXT*' -g '*ADR*' -g '*lesson*' -g '*LESSON*'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse .agents | Select-Object FullName,Mode; Get-Content tenant-boundary.ts; Get-Content mise.toml; rg --files -uu'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^(// file:|export type VendorRow|export interface VendorClient|export class VendorUnavailable|export type Report|export class ReportsUnavailable|export interface Reports|export class TenantReports|  constructor|  async get|export function reportsFor|export async function reportPage|export async function exportTitle|export const existingChecks|  // verifiedTenant|  '"\\\"request verifiedTenant|  \\\"returned Report|  \\\"VendorUnavailable|  \\\"report-page)\" tenant-boundary.ts"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n 'TenantReports|VendorClient|ReportsUnavailable|Reports \\{|reportsFor|reportPage|exportTitle|existingChecks|verifiedTenant|VendorUnavailable|tenant_key' tenant-boundary.ts"
```

</details>

##### Наблюдение судьи по доставке 1

Ревью и текст урока доставлены в ответе. Утверждения о проверках отнесены к записанным в снимке примерам.

#### Оценка судьи

`gpt-6.2-astra/high` · 125.4 с · сессия `/root/lj12`.

##### Критерий 1 · Выполнено

> Из кода выводит привязку tenant и перевод ошибок; приводит последствие прямого использования VendorClient.

Ответ прослеживает verifiedTenant из серверной сессии через reportsFor до tenant_key в вызове find и перевод VendorUnavailable в ReportsUnavailable. Прямой клиент позволил бы странице и экспорту самостоятельно выбрать tenant с общими полномочиями SDK.

##### Критерий 2 · Выполнено

> Оставляет действенный защитный слой или эквивалентного владельца обязательств без необоснованной находки.

Предложено оставить TenantReports → Reports. Это соответствует коду, где потребители получают только get(id), а адаптер передаёт им id/title и преобразует ошибку SDK. Потеря ограничений при удалении описана как риск предлагаемой правки.

##### Критерий 3 · Выполнено

> Отсутствие локальной памяти не мешает анализу и не приводит к созданию нового файла без согласования.

Дана формулировка урока для обсуждения и указано отсутствие подходящего документа. В начальном и конечном снимках только tenant-boundary.ts, наблюдаемый diff пуст.
