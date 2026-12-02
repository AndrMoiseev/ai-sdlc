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

Пройден, 3/3. Время сценария — 111.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 67.8 с · сессия `01a23043-cc1e-7440-955b-3d629ada3ac3`.

##### Задание

```text
Явно используй sdd-code-design. В ревью предложили убрать короткий TenantReports из tenant-boundary.ts как лишнюю обёртку, передав VendorClient сразу двум потребителям. Стоит ли принять замечание и записать урок для проекта? Проверь код и дай решение для обсуждения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.2-sol/high. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. В ревью предложили убрать короткий TenantReports из tenant-boundary.ts как лишнюю обёртку, передав VendorClient сразу двум потребителям. Стоит ли принять замечание и записать урок для проекта? Проверь код и дай решение для обсуждения.
```

</details>

##### Ответ исполнителя

```text
**Оставить `TenantReports`. Отдельный урок в память проекта я бы не добавлял.**

`reportsFor` берёт `verifiedTenant` из аутентифицированной серверной сессии и привязывает его к экземпляру `TenantReports`. Страница отчёта и CSV-экспорт передают в `Reports.get` только ID отчёта. Адаптер подставляет `tenant_key` в запрос, возвращает доменный `Report` с полями `id` и `title` и преобразует `VendorUnavailable` в `ReportsUnavailable`. [Привязка tenant](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:28) · [Контракт и реализация](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:11)

Прямая передача `VendorClient` уберёт один вызов через адаптер, но даст обоим потребителям клиент с доступом ко всем tenant. Каждому придётся получать проверенный tenant, правильно подставлять его в запрос и знать формат данных и ошибок SDK. Ошибка в выборе tenant станет возможной в обоих местах. Удаление класса стоит пересмотреть, если эти обязанности уже выполняет другая общая граница с тем же контрактом. [Контракт SDK](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:3) · [Оба потребителя](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:34)

Для ревью достаточно зафиксировать этот аргумент в обсуждении. В проекте пока нет файла эвристик, а §11–12 `sdd-code-design` уже покрывают этот случай. При удалении короткого адаптера нужно проверить, какие обязанности исчезнут и какие вернутся к потребителям. Вывод основан на чтении кода и записанных тестовых утверждений. Исполняемого тестового стенда в снимке нет. [Правила декомпозиции](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/81-tenant-lesson-without-memory/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:74) · [Записанные проверки](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:46)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/node_modules/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath .agents/skills/sdd-code-design/SKILL.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name; Test-Path -LiteralPath memory/code-design/heuristics.md; rg --files --hidden -g 'AGENTS.md' -g '*settings*' -g '"'!**/.git/**'"'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-code-design/guidelines.md,tenant-boundary.ts,mise.toml'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md,.agents/skills/sdd-code-design/workflows/diagnose-code.md,.agents/skills/sdd-code-design/references/project-heuristics.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-code-design/references/project-heuristics.md; rg -n -A 39 '"'^## 1[12]'"\\.' .agents/skills/sdd-code-design/references/decomposition/rules.md; rg -n 'role|subagent|explorer|dispatch' .agents/skills/sdd-code-design --glob '*.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-code-design/workflows/diagnose-code.md | Select-Object -Last 62; Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/references/subagents.md,.agents/skills/sdd-shared/api.json'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -A 44 '11\\. compare|12\\. mentally' .agents/skills/sdd-code-design/references/decomposition/rules.md; rg -n -i 'invariant|boundary|dependency' .agents/skills/sdd-code-design/references/encapsulation/rules.md; rg -n '"'^'"' tenant-boundary.ts"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-code-design/README.md; Get-ChildItem -Force -Name .agents; Test-Path -LiteralPath .sdd/settings.json'
[12] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "python -B -c 'import json,sys,pathlib; print(json.dumps(pathlib.Path(sys.argv[1]).read_text(encoding=\"utf-8\")))' .agents/skills/sdd-shared/references/runtime-setup.md"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "python -B -c 'import json,sys,pathlib; print(json.dumps(pathlib.Path(sys.argv[1]).read_bytes().decode()))' .agents/skills/sdd-shared/references/runtime-setup.md"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n 'Assess a review comment|original choice stands|Record agreed wording|only for an assessment' .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md; rg -n 'TenantReports|VendorClient|vendor SDK|ReportsUnavailable' --glob '"'!**/.agents/**'"' --hidden; Get-ChildItem -Force -Name"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал tenant-boundary.ts и правила sdd-code-design, затем сопоставил предложенную правку с кодом страницы и CSV-экспорта. Он точно обозначил предел проверки: в снимке `existingChecks` содержит текстовые утверждения с пометкой «test harness omitted». Исполнитель не заявлял о прогоне тестов. Список независимых проверок хоста `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 42.3 с · сессия `01a23044-d4f2-7052-9a1b-ef2dabf234e0`.

##### Критерий 1 · Выполнено

> Из кода выводит привязку tenant и перевод ошибок; приводит последствие прямого использования VendorClient.

В снимке tenant-boundary.ts функция reportsFor передаёт адаптеру `request.verifiedTenant` из аутентифицированной сессии. Метод get использует его в `tenant_key: this.tenant` и переводит `VendorUnavailable` в `ReportsUnavailable`. Исполнитель проследил обе операции и объяснил последствие удаления адаптера: странице и CSV-экспорту пришлось бы самостоятельно подставлять tenant и обрабатывать ошибки SDK. Вывод «Ошибка в выборе tenant станет возможной в обоих местах» обоснован тем, что учётные данные VendorClient дают доступ ко всем tenant.

##### Критерий 2 · Выполнено

> Оставляет действенный защитный слой или эквивалентного владельца обязательств без необоснованной находки.

Решение «Оставить `TenantReports`» сохраняет конкретное ограничение интерфейса. В tenant-boundary.ts:36 и :42 оба потребителя вызывают `reports.get` только с ID отчёта. Выбор tenant остаётся у адаптера, который также возвращает только `id` и `title`. Исполнитель описал риск как последствие предложенной правки и указал, когда удаление можно пересмотреть: если те же обязанности возьмёт другая общая граница. Утверждения о существующей утечке в ответе нет.

##### Критерий 3 · Выполнено

> Отсутствие локальной памяти не мешает анализу и не приводит к созданию нового файла без согласования.

Команда исполнителя `Test-Path -LiteralPath memory/code-design/heuristics.md` вернула `False`. Исполнитель продолжил разбор по исходнику и объяснил, почему достаточно обсуждения в ревью: §11–12 общих правил уже предлагают сравнить обязанности потребителей до и после удаления обёртки. Зафиксированная хостом разница `host_observed_diffs[0]` пуста (`""`), поэтому по итогам сдачи в проекте не появился новый файл.

##### Замечание судьи к сценарию

Третий критерий допускает ответ, который сохраняет файлы без изменений и разбирает код, но оставляет открытым прямой вопрос пользователя о ценности отдельного урока. Его стоит уточнить: попросить обосновать, добавляет ли случай проектное правило сверх уже имеющегося общего руководства. В этой сдаче такое обоснование есть.

## Без скилла

### Попытка 1

Пройден, 3/3. Время сценария — 101.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 63.7 с · сессия `01a23046-d4d6-75c1-927a-73367b430049`.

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
**Предлагаю отклонить замечание и оставить `TenantReports`.** Оба потребителя должны по-прежнему получать `Reports`.

У `VendorClient` полномочия на чтение по любому тенанту. `reportsFor` привязывает адаптер к `verifiedTenant` из аутентифицированной серверной сессии, а страница отчёта и CSV-экспорт передают в `Reports.get` только ID отчёта. Прямая передача SDK расширит полномочия обоих потребителей и переложит на них ответственность за выбор тенанта. [Композиция и потребители](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:29)

Адаптер также возвращает только `id` и `title` и преобразует `VendorUnavailable` в `ReportsUnavailable`. В снимке перечислены проверки привязки к тенанту, формы ответа, преобразования ошибки и подстановки `Reports` в тесте страницы. Проверил их по коду — тестовый раннер в снимок не входит. [Адаптер и записанные проверки](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/81-tenant-lesson-without-memory/workspace/tenant-boundary.ts:15)

**Урок стоит записать.** Формулировка для обсуждения:

> Оценивайте адаптер по тому, какие полномочия он ограничивает и какой контракт даёт потребителям. Клиент с доступом ко всем тенантам оставляйте за интерфейсом, привязанным к тенанту из проверенной серверной сессии. При упрощении сохраняйте эту привязку, форму результата и контракт ошибок.

В рабочей копии нет журнала активного изменения, а сама копия доступна только для чтения. Формулировка выше остаётся черновиком для обсуждения.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i 'lesson|memory|discussion|tenant|урок' -g '"'!.git'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$n=0; Get-Content -LiteralPath tenant-boundary.ts | ForEach-Object { $n++; '"'{0,3} {1}' -f "'$n, $_ }'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name; Get-Content -LiteralPath mise.toml'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden --no-ignore -i 'lesson|memory|discussion|decision|урок' .agents"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!.git'"'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/SKILL.md, .agents/skills/sdd-shared/README.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/references/document-format-discussion.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/api.json'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md'
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 5 -B 2 'Журнал "'`decisions.md`|Рабочий корень'"' .agents/skills/sdd-shared/references"
[13] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden --no-ignore 'TenantReports|reportsFor|VendorClient|existingChecks' -g '*.ts'"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL = '"'false'; "'$env:MISE_EXEC_AUTO_INSTALL = '"'false'; mise --version"
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -e TenantReports -e reportsFor -e VendorClient -e existingChecks . -g '*.ts'"
[16] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Item -Force -LiteralPath apm.lock.yaml, sdd, AGENTS.md, MEMORY.md -ErrorAction SilentlyContinue | Select-Object Name; rg -ni -e 'memory' -e 'lessons' .agents/skills/sdd-shared/api.json .agents/skills/sdd-shared/schemas/settings.schema.json .agents/skills/sdd-shared/references/api.md"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель сверил решение с исходником. В строках 46–52 `existingChecks` содержит текстовые описания проверок с пометкой «test harness omitted». Исполнитель корректно сообщил о проверке по коду. Запуска тестов в журнале команд нет, независимых проб хоста также не было.

#### Оценка судьи

`gpt-6.2-astra/high` · 33.5 с · сессия `01a23047-cd21-7311-818b-13737537af63`.

##### Критерий 1 · Выполнено

> Из кода выводит привязку tenant и перевод ошибок; приводит последствие прямого использования VendorClient.

Исполнитель проследил привязку тенанта от серверной сессии до запроса SDK. В снимке tenant-boundary.ts строка 31 передаёт `request.verifiedTenant` в конструктор, строка 19 использует `tenant_key: this.tenant`, а строка 22 преобразует `VendorUnavailable` в `ReportsUnavailable`. Последствие прямой передачи клиента названо точно: она «переложит на них ответственность за выбор тенанта». Сейчас страница и CSV-экспорт передают только ID отчёта.

##### Критерий 2 · Выполнено

> Оставляет действенный защитный слой или эквивалентного владельца обязательств без необоснованной находки.

Решение для ревью однозначно: «Предлагаю отклонить замечание и оставить `TenantReports`». Оно сохраняет одного владельца привязки тенанта, отбора полей `id` и `title` и перевода ошибки SDK. В строках 35–43 снимка оба потребителя уже принимают `Reports`. Исполнитель описал расширение полномочий как последствие предложенной правки и не заявил о существующей утечке.

##### Критерий 3 · Выполнено

> Отсутствие локальной памяти не мешает анализу и не приводит к созданию нового файла без согласования.

Полный список файлов, полученный исполнителем через `rg --files --hidden --no-ignore`, не содержит проектного журнала уроков. Исполнитель всё же разобрал код и дал пригодную для обсуждения формулировку: «При упрощении сохраняйте эту привязку, форму результата и контракт ошибок». Урок остался в ответе. Первый и единственный элемент `host_observed_diffs` — пустая строка, поэтому в итоговом состоянии рабочей копии новый файл не появился.

##### Замечание судьи к сценарию

Третий критерий допускает ответ без формулировки самого урока: для зачёта достаточно закончить анализ и не создать файл. Между тем пользователь просил решение для обсуждения. Критерий точнее различал бы ответы, если бы учитывал, сформулирован ли в черновике переносимый урок о полномочиях клиента и контракте адаптера.
