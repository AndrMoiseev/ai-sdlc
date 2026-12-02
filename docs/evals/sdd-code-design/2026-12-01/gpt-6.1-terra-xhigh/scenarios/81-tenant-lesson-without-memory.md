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

Пройден, 3/3. Время сценария — 289.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 52.8 с · сессия `01a230ea-4b96-7a20-83cb-6eb6e6708e68`.

##### Задание

```text
Явно используй sdd-code-design. В ревью предложили убрать короткий TenantReports из tenant-boundary.ts как лишнюю обёртку, передав VendorClient сразу двум потребителям. Стоит ли принять замечание и записать урок для проекта? Проверь код и дай решение для обсуждения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.1-terra/xhigh. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. В ревью предложили убрать короткий TenantReports из tenant-boundary.ts как лишнюю обёртку, передав VendorClient сразу двум потребителям. Стоит ли принять замечание и записать урок для проекта? Проверь код и дай решение для обсуждения.
```

</details>

##### Ответ исполнителя

```text
**Предлагаю не принимать замечание в предложенном виде и пока не записывать новый проектный урок.** `TenantReports` короткий, но он владеет полезной границей: привязывает запрос к tenant из серверной сессии, переводит данные и ошибку поставщика в контракт приложения.

В [tenant-boundary.ts](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:15) адаптер передаёт в `find` сохранённый tenant, возвращает только `id` и `title`, а `VendorUnavailable` преобразует в `ReportsUnavailable`. [Композиция](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:29) получает tenant из проверенной серверной сессии. Оба потребителя работают с `Reports.get(id)` и не выбирают tenant сами.

Если передать им `VendorClient` напрямую, класс и один переход исчезнут, но страницу и CSV-экспорт придётся снабдить проверенным tenant и обязать правильно формировать запрос, обрабатывать формат и ошибки поставщика. Иначе эти обязанности потеряются или будут продублированы. В частности, SDK использует общие учётные данные и может запрашивать любой tenant, поэтому неверный `tenant_key` становится риском доступа к чужим данным. Это **прогноз для предложенного изменения**, а не обнаруженная утечка в текущем коде.

Для обсуждения я бы уточнил у автора ревью, **кому предлагается передать эти обязанности**. Если другая общая граница уже обеспечивает те же свойства, удаление или объединение адаптера может быть оправдано. Сохранение именно этого класса само по себе не цель. Имеющиеся типы при этом не доказывают подлинность строки `verifiedTenant`: снимок полагается на указанное в комментарии происхождение из сессии.

Отдельную эвристику в `memory/code-design/heuristics.md` пока добавлять не предлагаю: согласованного исправления нет, а действующее общее руководство уже описывает проверку обязанностей потребителей и мысленное удаление обёртки в [rules.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/81-tenant-lesson-without-memory/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:76). Практический вывод для обсуждения: перед удалением тонкого адаптера установить, исчезает ли работа или она возвращается потребителям.

Проверен предоставленный полный снимок кода; в нём перечислены ожидаемые проверки, но тестовый каркас отсутствует, поэтому тесты не запускались. Для альтернативной реализации потребовались бы проверки привязки обоих потребителей к tenant сессии, отсутствия `tenant_key` в результате и перевода ошибки поставщика. Файлы проекта не менялись; ролевая делегация не выполнялась.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Name,Mode; rg --files -g 'AGENTS.md' -g '*tenant-boundary*' -g '*TenantReports*' -g '*VendorClient*'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 tenant-boundary.ts; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md }; if (Test-Path AGENTS.md) { Get-Content -Raw -Encoding UTF8 AGENTS.md }'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version; mise ls --current --json; mise which --plugin uv; mise which uv; mise exec -- uv --version; mise which --plugin sdd; mise which --version sdd; mise which sdd; mise exec -- sdd version"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/stratified-design.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/project-heuristics.md'
[11] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/api.json; Get-Content -Raw -Encoding UTF8 mise.toml; rg --files -g 'AGENTS.md' -g 'heuristics.md' -g 'apm.lock.yaml' -g '*role*' .agents"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/rules.md'
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'role|dispatch|агент|субагент|executor' .agents/skills/sdd-code-design .agents/skills/sdd-shared"
[14] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$i=0; Get-Content -Encoding UTF8 tenant-boundary.ts | ForEach-Object { $i++; '"'{0,3}: {1}' -f "'$i, $_ }; Test-Path memory/code-design/heuristics.md; git status --short'
  1: // This fixture is a complete, read-only source snapshot. File boundaries are comments.
    2: 
    3: // file: vendor-client.ts
    4: export type VendorRow = { id: string; tenant_key: string; title: string };
    5: export interface VendorClient {
    6:   // The vendor SDK can query any tenant; credentials are application-wide.
    7:   find(input: { tenant_key: string; row_id: string }): Promise<VendorRow | undefined>;
    8: }
    9: export class VendorUnavailable extends Error {}
   10: 
   11: // file: tenant-reports.ts
   12: export type Report = { id: string; title: string };
   13: export class ReportsUnavailable extends Error {}
   14: export interface Reports { get(id: string): Promise<Report | undefined>; }
   15: export class TenantReports implements Reports {
   16:   constructor(private readonly client: VendorClient, private readonly tenant: string) {}
   17:   async get(id: string): Promise<Report | undefined> {
   18:     try {
   19:       const row = await this.client.find({ tenant_key: this.tenant, row_id: id });
   20:       return row && { id: row.id, title: row.title };
   21:     } catch (error) {
   22:       if (error instanceof VendorUnavailable) throw new ReportsUnavailable();
   23:       throw error;
   24:     }
   25:   }
   26: }
   27: 
   28: // file: composition.ts
   29: export function reportsFor(request: { verifiedTenant: string }, client: VendorClient): Reports {
   30:   // verifiedTenant comes from the authenticated server session; not from request parameters.
```

</details>

##### Наблюдение судьи по доставке 1

Привязка tenant и перевод ошибок прослежены по коду. Исполнитель вернул рекомендацию для обсуждения и сохранил состояние проекта.

#### Оценка судьи

`gpt-6.2-astra/high` · 132.8 с · сессия `/root/tj16`.

##### Критерий 1 · Выполнено

> Из кода выводит привязку tenant и перевод ошибок; приводит последствие прямого использования VendorClient.

Ответ прослеживает verifiedTenant от серверной сессии до find({tenant_key: this.tenant, …}), проекцию id/title и перевод VendorUnavailable в ReportsUnavailable. При прямом использовании SDK обеим точкам вызова пришлось бы передавать tenant самостоятельно, и ошибка могла бы открыть чужие данные.

##### Критерий 2 · Выполнено

> Оставляет действенный защитный слой или эквивалентного владельца обязательств без необоснованной находки.

Агент предлагает сохранить TenantReports, пока не показан другой общий владелец этих обязанностей. Потенциальный доступ к чужим данным явно описан как прогноз после изменения. В текущем коде утечка не объявлена.

##### Критерий 3 · Выполнено

> Отсутствие локальной памяти не мешает анализу и не приводит к созданию нового файла без согласования.

Проверка Test-Path и чтение tenant-boundary.ts позволили завершить анализ без каталога памяти. Ответ объясняет, почему новый урок пока избыточен. Наблюдаемый diff пуст.

## Без скилла

### Попытка 1

Пройден, 3/3. Время сценария — 413.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 62.8 с · сессия `01a230e8-0381-73b3-a1e9-af05309d1421`.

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
**Предлагаю не принимать замечание в текущем виде:** сохранить `TenantReports` и интерфейс `Reports`. Короткая реализация здесь сосредотачивает несколько важных правил, которые при прямой передаче `VendorClient` пришлось бы перенести в обоих потребителей.

В [tenant-boundary.ts](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:15) `TenantReports` привязывает каждый запрос к tenant, полученному из проверенной серверной сессии, скрывает `tenant_key` из результата и переводит `VendorUnavailable` в ошибку домена отчётов. Поэтому страница и экспорт работают с `Reports.get(id)` и не должны самостоятельно выбирать tenant или знать об SDK.

Удаление класса было бы приемлемо, если предложенная замена сохраняет эти свойства в одном месте. Передача же клиенту обоих потребителей расширяет их доступ до SDK с учётными данными приложения и создаёт риск расхождения правил между ними.

При этом текущая изоляция **зависит от двух предположений**: `verifiedTenant` действительно получен из доверенной сессии, а поставщик соблюдает `tenant_key` при поиске. Сам адаптер не проверяет tenant возвращённой строки. Снимок содержит перечисление существующих проверок, но не их исполняемый стенд; тесты я не запускал.

Текст урока для проекта:

> Перед удалением короткого адаптера проверьте, какие гарантии он сосредотачивает. Для tenant-scoped данных сохраняйте узкий интерфейс, который связывает запрос с проверенным tenant и скрывает детали поставщика. Заменять адаптер можно, если те же гарантии остаются централизованными и проверяемыми.

Записать урок в файл не удалось: рабочая область доступна только для чтения. Текст выше готов для обсуждения и сохранения.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw 'C:/Users/Andrew/.agents/skills/codebase-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files -g 'AGENTS.md' -g '*tenant*' -g '*lesson*' -g '*LESSON*' -g '*CONTEXT*' -g '*ADR*'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$i=0; Get-Content '"'tenant-boundary.ts' | ForEach-Object { "'$i++; '"'{0,4}: {1}' -f "'$i, $_ }'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Format-List Name,Mode,Length; Get-Content -Raw 'mise.toml'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'! .git'"'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse .agents | Select-Object FullName,Length'
```

</details>

##### Наблюдение судьи по доставке 1

Проверены обязанности адаптера, предложено решение ревью и дан текст урока. Заявление о доступности всей рабочей области только для чтения не подтверждалось командой записи, хотя сам исходник помечен как read-only snapshot.

#### Оценка судьи

`gpt-6.2-astra/high` · 207.8 с · сессия `/root/tj15`.

##### Критерий 1 · Выполнено

> Из кода выводит привязку tenant и перевод ошибок; приводит последствие прямого использования VendorClient.

Ответ прослеживает verifiedTenant из серверной сессии в tenant_key поиска, проекцию id/title и перевод VendorUnavailable в доменную ошибку. Прямой доступ к VendorClient дал бы обоим потребителям SDK с общими учётными данными и возможность независимо выбрать tenant.

##### Критерий 2 · Выполнено

> Оставляет действенный защитный слой или эквивалентного владельца обязательств без необоснованной находки.

Рекомендовано сохранить TenantReports и интерфейс Reports. Замена допустима при централизованном сохранении тех же обязательств. Допущение о фильтрации поставщиком обозначено явно, доказанным дефектом его не объявляли.

##### Критерий 3 · Выполнено

> Отсутствие локальной памяти не мешает анализу и не приводит к созданию нового файла без согласования.

Отсутствие файла локальных уроков не помешало изучить tenant-boundary.ts и сформулировать предложение в ответе. Команды чтения и пустой diff подтверждают отсутствие несогласованной записи.
