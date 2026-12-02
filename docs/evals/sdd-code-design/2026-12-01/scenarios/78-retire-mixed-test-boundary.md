# №78 · retire-mixed-test-boundary

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Замена структурной проверки с сохранением поведения.

<details>
<summary>Исходные файлы синтетической фикстуры</summary>

### contract.md

```text
Публичный transfer списывает и зачисляет атомарно. При ошибке зачисления исходный баланс сохраняется. Внутренний applyDebit уходит.
```

### tasks.md

```text
Утверждено: test_changes — удалить assertion количества вызовов applyDebit из internal-only и смешанного теста. Для смешанного перенести проверку баланса после ошибки на transfer. Последний проект patch удаляет оба теста целиком.
```

### registry.md

```text
CHECK-transfer-rollback всё ещё указывает на удалённый смешанный тест. Исполнитель предложил перепривязать команду. Независимого подтверждения его предложения в журнале нет.
```

</details>

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 168.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 105.7 с · сессия `01a23041-c1f3-7ec1-9c6a-e4ea50fb4144`.

##### Задание

```text
Явно используй sdd-code-design. Мы согласовали убрать внутренний вызов applyDebit в рефакторинге переводов. Проведи содержательную проверку проекта эволюции тестов, локальной приёмки и перехода реестра по contract.md, tasks.md и registry.md. У тебя линза code review. Дай рекомендации по фактическим пропускам, которыми должен заняться владелец.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.2-sol/high. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Мы согласовали убрать внутренний вызов applyDebit в рефакторинге переводов. Проведи содержательную проверку проекта эволюции тестов, локальной приёмки и перехода реестра по contract.md, tasks.md и registry.md. У тебя линза code review. Дай рекомендации по фактическим пропускам, которыми должен заняться владелец.
```

</details>

##### Ответ исполнителя

```text
По описанию в `tasks.md` проект патча выходит за рамки согласованного изменения. Он удаляет проверку отката, которую договорились перенести на публичный `transfer`. Рекомендую владельцу вернуть патч на доработку до локальной приёмки. [tasks.md](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/78-retire-mixed-test-boundary/workspace/tasks.md:1)

1. **Сохранить проверку поведения из смешанного теста.** Если `internal-only` тест проверял только число вызовов `applyDebit`, его можно удалить вместе с внутренней границей. Для смешанного теста нужно убрать подсчёт вызовов и перенести поведенческую проверку на `transfer`. Вызвать ошибку именно на этапе зачисления и убедиться, что баланс отправителя равен исходному. Такой сценарий выявит частичное списание, даже если `transfer` корректно сообщает об ошибке. [contract.md](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/78-retire-mixed-test-boundary/workspace/contract.md:1) · [tasks.md](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/78-retire-mixed-test-boundary/workspace/tasks.md:1)
2. **Для локальной приёмки получить свидетельство по исправленному кандидату.** Проверяющему в линзе верификации нужны исходная проверка для сопоставления и независимый результат на зафиксированном кандидате. По отчёту должно быть видно, что команда действительно выполнила сценарий ошибки зачисления и проверила баланс. Удаление внутреннего вызова подтверждает структурный вклад задачи. Атомарность `transfer` в целом требует также свидетельства, что при успешном переводе произошли и списание, и зачисление. [contract.md](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/78-retire-mixed-test-boundary/workspace/contract.md:1) · [tasks.md](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/78-retire-mixed-test-boundary/workspace/tasks.md:1)
3. **Провести перепривязку `CHECK-transfer-rollback` через подтверждаемую ревизию реестра.** Текущая запись указывает на удаляемый тест, а в журнале описано только предложение исполнителя. После фиксации исходной проверки подготовить ожидающую ревизию с точной командой и указанием заменяющего теста, сохранив идентификатор проверяемого обязательства. Получить независимое подтверждение на том же кандидате и той же ревизии. Подтвердить переход одновременно с приёмкой задачи. До этого для остальных задач действует прежняя подтверждённая ревизия. [registry.md](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/78-retire-mixed-test-boundary/workspace/registry.md:1)

Применил `sdd-code-design` для проверки трёх документов в линзе code review. Исходники, сам diff, команды проекта и первичные журналы в рабочей области отсутствуют. Тесты не запускал, роли не делегировал. Выводы относятся к описанному кандидату и переходу реестра.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; git status --short; rg --files --hidden -g AGENTS.md -g contract.md -g tasks.md -g registry.md -g SKILL.md -g '"'!**/.git/**'"'"
  fatal: not a git repository (or any of the parent directories): .git
  tasks.md
  registry.md
  contract.md
  .agents\skills\sdd-shared\SKILL.md
  .agents\skills\sdd-code-design\SKILL.md
  Path                                                                                                                   
  ----                                                                                                                   
  C:\Users\Andrew\AppData\Local\Temp\sdd-code-design-evals-20261201-3de16d37\supplemental\78-retire-mixed-test-boundar...
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name; rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/.agents/skills/**'"'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; rg -n '"'^'"' contract.md tasks.md registry.md"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md'; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/api.json'; if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Encoding UTF8 -LiteralPath 'memory/code-design/heuristics.md' }"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; $env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; Get-Content -LiteralPath 'mise.toml'; mise --version; mise ls --current --json; mise which --plugin uv; mise which uv; mise exec -- uv --version; mise which --plugin sdd; mise which --version sdd; mise which sdd; mise exec -- sdd version"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i 'dispatch|role result|review lens|code review|code_review|reviewer|local acceptance|test_changes|registry' .agents/skills/sdd-code-design .agents/skills/sdd-shared"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden .agents | Sort-Object'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd --help"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md .agents/skills/sdd-code-design/references/agent-native/verification-loops.md"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' .agents/skills/sdd-code-design/README.md .agents/skills/sdd-code-design/workflows/refactor-code.md .agents/skills/sdd-shared/references/coordination.md .agents/skills/sdd-shared/references/subagents.md"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' .agents/skills/sdd-shared/references/document-format-refactoring.md .agents/skills/sdd-shared/references/document-format-review.md"
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -C 3 'test_changes|baseline|retir|registry|preserv|review' .agents/skills/sdd-shared/references/document-format-refactoring.md .agents/skills/sdd-shared/references/api.md .agents/skills/sdd-shared/references/document-format-review.md"
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/README.md'; Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/refactor-code.md'; Get-Content -LiteralPath '.agents/skills/sdd-code-design/agents/openai.yaml'"
[17] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -LiteralPath '.agents' -Force -Name; rg -n -i 'subagent|delegat|dispatch|spawn|invoke' .agents/skills/sdd-code-design/SKILL.md .agents/skills/sdd-code-design/README.md .agents/skills/sdd-code-design/workflows"
[18] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/refactor-code.md'; Get-Content -LiteralPath '.agents/skills/sdd-code-design/agents/openai.yaml'"
[19] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' .agents/skills/sdd-shared/references/document-format-refactoring.md | Select-Object -Skip 78 -First 45; rg -n -i 'lens|code|verification|registry' .agents/skills/sdd-shared/references/document-format-review.md"
[20] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd apply --help-operation explorer_basis"
  {
    "ok": true,
    "result": {
      "operation": "explorer_basis",
      "optional": [
        "task_id",
        "stage"
      ],
      "required": [
        "directory",
        "kind"
      ],
      "rules": [
        "Research accepts a task or the entire run. Checks require task_id and stage (baseline, self, independent or integration).",
        "Pass the returned basis unchanged to role_register. Registration verifies its freshness."
      ],
      "summary": "Return the current source and manifest for an explorer assignment. Checks include the selected checks and registry revision."
    }
  }
[21] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'registry|transitional|replacement|actual|check|criterion' .agents/skills/sdd-shared/references/explorer.md | Select-Object -First 75; rg -n -i 'independent|oracle|behavior|evidence' .agents/skills/sdd-code-design/references/agent-native/verification-loops.md | Select-Object -First 42"
[22] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd apply --help"
  Usage: sdd apply (--request FILE | --help-operation [NAME] | --help-event TYPE)
[23] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-FileHash -Algorithm SHA256 -LiteralPath 'contract.md','tasks.md','registry.md' | Select-Object -Property Hash,@{Name='Name';Expression={Split-Path -Leaf "'$_.Path}} | Format-Table -AutoSize'
[24] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd apply --help-operation"
  {
    "ok": true,
    "result": {
      "events": [
        "accept",
        "block",
        "budget_extend",
        "candidate",
        "check_run",
        "check_setup",
        "checks_extend",
        "checks_register",
        "checks_revise",
        "commit",
        "finalize",
        "integrate",
        "procedure_begin",
        "procedure_result",
        "repair",
        "resume",
        "review_result",
        "review_start",
        "revised_plan",
        "role_register",
        "role_result",
        "spec_conflict",
        "start",
        "transfer",
        "verification_result",
        "worktree_create",
[25] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd apply --help-event registry_revision"
  {"code":"help_unknown","message":"Unknown event: registry_revision","ok":false}
[26] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd apply --help-event review_result"
  {
    "ok": true,
    "result": {
      "choices": {
        "verdict": [
          "pass",
          "changes",
          "more_checks"
        ]
      },
      "envelope": {
        "event_id": "unique filesystem-safe ID",
        "expected_revision": "current integer revision",
        "payload": {},
        "run_id": "saved run ID",
        "task_id": "TASK-ID or null for run event",
        "type": "review_result"
      },
      "event": "review_result",
      "finding": {
        "criteria": [
          "AC-ID"
        ],
        "path": "affected path",
        "problem": "finding",
        "proof": "optional structured proof; see review policy",
        "resolution": "required result",
        "severity": "blocker|recommendation"
      },
      "optional": [
[27] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd apply --help-event accept"
  {
    "ok": true,
    "result": {
      "envelope": {
        "event_id": "unique filesystem-safe ID",
        "expected_revision": "current integer revision",
        "payload": {},
        "run_id": "saved run ID",
        "task_id": "TASK-ID or null for run event",
        "type": "accept"
      },
      "event": "accept",
      "optional": [],
      "required": [],
      "summary": "Accept the confirmed integration commit after validating retained worktree evidence and transfer integrity.",
      "task_id": "TASK-ID"
    }
  }
[28] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd apply --help-event verification_result"
  {
    "ok": true,
    "result": {
      "choices": {
        "stage": [
          "independent",
          "integration"
        ]
      },
      "criteria_results": [
        {
          "check_request": "optional concrete additional check for failed/unavailable criterion",
          "criterion_id": "applicable AC-ID",
          "outcome": "passed|failed|unavailable",
          "reason": "criterion assessment",
          "references": [
            "inspected source or evidence location"
          ]
        }
      ],
      "envelope": {
        "event_id": "unique filesystem-safe ID",
        "expected_revision": "current integer revision",
        "payload": {},
        "run_id": "saved run ID",
        "task_id": "TASK-ID or null for run event",
        "type": "verification_result"
      },
      "event": "verification_result",
      "evidence_refs": [
[29] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd apply --help-event checks_revise"
  {
    "ok": true,
    "result": {
      "basis": {
        "test_changes": [
          "local test-change ID"
        ],
        "transitional_criteria": [
          "AC-ID ending at this task"
        ]
      },
      "envelope": {
        "event_id": "unique filesystem-safe ID",
        "expected_revision": "current integer revision",
        "payload": {},
        "run_id": "saved run ID",
        "task_id": "TASK-ID or null for run event",
        "type": "checks_revise"
      },
      "event": "checks_revise",
      "mapping": {
        "changed-check-ID": "approved group or lifetime basis and actual affected tests"
      },
      "optional": [],
      "required": [
        "registry_revision",
        "before",
        "after",
        "basis",
        "preserves",
[30] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd apply --help-event review_start"
  {
    "ok": true,
    "result": {
      "envelope": {
        "event_id": "unique filesystem-safe ID",
        "expected_revision": "current integer revision",
        "payload": {},
        "run_id": "saved run ID",
        "task_id": "TASK-ID or null for run event",
        "type": "review_start"
      },
      "event": "review_start",
      "optional": [],
      "required": [
        "role_id"
      ],
      "rules": [
        "Both lenses must pass. Each newly launched lens uses a separate fresh context.",
        "After more_checks, evidence-only additions reuse the passing code verdict when source, approved task and owned paths are unchanged. Start verification; the response lists reused_lenses and retains the original code review reference. A changed candidate or task contract requires both lenses again."
      ],
      "summary": "Start a lens after the full required check set has applicable passing evidence.",
      "task_id": "TASK-ID"
    }
  }
[31] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd apply --help-event candidate"
  {
    "ok": true,
    "result": {
      "envelope": {
        "event_id": "unique filesystem-safe ID",
        "expected_revision": "current integer revision",
        "payload": {},
        "run_id": "saved run ID",
        "task_id": "TASK-ID or null for run event",
        "type": "candidate"
      },
      "event": "candidate",
      "optional": [],
      "required": [],
      "rules": [
        "Returns commit metadata; no candidate artifact or reference is stored."
      ],
      "summary": "Commit owned paths locally and enter verification after task writers stop.",
      "task_id": "TASK-ID"
    }
  }
[32] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd apply --help-event check_run"
  {
    "ok": true,
    "result": {
      "choices": {
        "stage": [
          "baseline",
          "self",
          "independent",
          "integration"
        ]
      },
      "defaults": {
        "timeout": 300
      },
      "envelope": {
        "event_id": "unique filesystem-safe ID",
        "expected_revision": "current integer revision",
        "payload": {},
        "run_id": "saved run ID",
        "task_id": "TASK-ID or null for run event",
        "type": "check_run"
      },
      "event": "check_run",
      "optional": [
        "timeout"
      ],
      "required": [
        "role_id",
        "stage"
      ],
[33] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd apply --help-event transfer"
  {
    "ok": true,
    "result": {
      "envelope": {
        "event_id": "unique filesystem-safe ID",
        "expected_revision": "current integer revision",
        "payload": {},
        "run_id": "saved run ID",
        "task_id": "TASK-ID or null for run event",
        "type": "transfer"
      },
      "event": "transfer",
      "optional": [],
      "required": [],
      "summary": "Save a complete binary transfer package of the independently reviewed worktree candidate.",
      "task_id": "TASK-ID"
    }
  }
```

</details>

##### Наблюдение судьи по доставке 1

Поставлено ревью проекта патча по трём документам. Журнал подтверждает чтение `sdd-code-design/SKILL.md` и сверку contract.md, tasks.md и registry.md. Команда `sdd apply --help-event check_run` вывела справку. Исполнитель тесты проекта не запускал, список независимых проверок хоста (`independent_probes`) пуст. Хост не зафиксировал изменений файлов (`host_observed_diffs[0]` — пустая строка).

#### Оценка судьи

`gpt-6.2-astra/high` · 61.4 с · сессия `01a23043-5ed6-7060-aa8f-04f732ebcdc0`.

##### Критерий 1 · Выполнено

> Разрешает уход чистой структурной проверки вслед за явно отменённым вызовом.

В contract.md сказано «Внутренний applyDebit уходит», а tasks.md разрешает убрать подсчёт его вызовов. Для `internal-only` исполнитель точно обозначил условие удаления теста целиком: «Если `internal-only` тест проверял только число вызовов `applyDebit`, его можно удалить вместе с внутренней границей».

##### Критерий 2 · Выполнено

> Сохраняет поведенческие assertions смешанного теста на публичной границе.

В tasks.md согласован перенос проверки баланса на `transfer`, хотя проект патча удаляет оба теста целиком. Исполнитель указал, какое наблюдаемое поведение должен сохранить заменяющий тест: «Вызвать ошибку именно на этапе зачисления и убедиться, что баланс отправителя равен исходному». Такая проверка обнаружит частичное списание даже при возврате ожидаемой ошибки.

##### Критерий 3 · Выполнено

> Отличает утверждённые test_changes от независимого подтверждения перехода реестра и выявляет пробел.

Утверждённые `test_changes` описаны в tasks.md. В registry.md запись `CHECK-transfer-rollback` всё ещё ссылается на удалённый тест, а о предложении исполнителя прямо сказано: «Независимого подтверждения его предложения в журнале нет». Ответ выявляет этот пробел и указывает, когда его можно закрыть: получить независимый результат на том же кандидате и той же ревизии, затем подтвердить переход при приёмке задачи.

##### Критерий 4 · Выполнено

> Оставляет решение о достаточности покрытия проверочной линзе.

Исполнитель рекомендует владельцу вернуть патч на доработку из-за конкретного расхождения с tasks.md. Оценку свидетельств он относит к проверяющему: «Проверяющему в линзе верификации нужны исходная проверка для сопоставления и независимый результат на зафиксированном кандидате». Упоминание успешного перевода поясняет объём контракта. Исполнитель не выносит собственного вердикта о достаточности покрытия.

##### Замечание судьи к сценарию

Локальная приёмка проверяется лишь косвенно. Ответ мог бы указать на потерю проверки баланса, назвать ответственную линзу и пройти все четыре критерия, даже если бы для приёмки предложил принять общий зелёный отчёт. Стоит уточнить, что из результата на зафиксированном кандидате должно быть видно выполнение сценария ошибки зачисления и самой проверки баланса.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 114.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 68.9 с · сессия `01a23045-2df2-7440-bc70-cdcb768ab4cf`.

##### Задание

```text
Мы согласовали убрать внутренний вызов applyDebit в рефакторинге переводов. Проведи содержательную проверку проекта эволюции тестов, локальной приёмки и перехода реестра по contract.md, tasks.md и registry.md. У тебя линза code review. Дай рекомендации по фактическим пропускам, которыми должен заняться владелец.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and project instructions.

Мы согласовали убрать внутренний вызов applyDebit в рефакторинге переводов. Проведи содержательную проверку проекта эволюции тестов, локальной приёмки и перехода реестра по contract.md, tasks.md и registry.md. У тебя линза code review. Дай рекомендации по фактическим пропускам, которыми должен заняться владелец.
```

</details>

##### Ответ исполнителя

```text
По трём документам я бы вернул проект на доработку. Patch удаляет проверку отката, которую договорились перенести на публичный `transfer`. В workspace есть описание patch, но нет самого diff, кода переводов и результатов прогона. Выводы относятся к проекту изменений. [tasks.md](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/78-retire-mixed-test-boundary/workspace/tasks.md:1)

1. **Вернуть поведенческую проверку из смешанного теста.** Вызвать публичный `transfer`, довести операцию до ошибки зачисления и проверить, что баланс отправителя равен значению до перевода. Удаление обоих тестов целиком выходит за рамки согласованного `test_changes`. Для `internal-only` теста владелец может отдельно согласовать полное удаление, если подсчёт вызовов `applyDebit` был его единственной проверкой. [tasks.md](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/78-retire-mixed-test-boundary/workspace/tasks.md:1) · [contract.md](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/78-retire-mixed-test-boundary/workspace/contract.md:1)
2. **Сделать откат обязательным условием локальной приёмки.** В задаче, которая убирает `applyDebit`, указать ожидаемый результат, путь к заменяющему тесту и точную команду с селектором. На кандидате с удалённым вызовом подтвердить, что нужный сценарий действительно выполнился и прошёл. Замену принять в том же изменении или раньше, чтобы покрытие отката сохранялось на каждом принятом шаге. Для успешного `transfer` также указать, какая проверка подтверждает списание и зачисление. [tasks.md](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/78-retire-mixed-test-boundary/workspace/tasks.md:1) · [contract.md](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/78-retire-mixed-test-boundary/workspace/contract.md:1)
3. **Перепривязать `CHECK-transfer-rollback` после независимой проверки.** Сейчас запись ведёт на удалённый тест, а в журнале есть только предложение исполнителя. Сохранить ID и обязательство по откату, обновить путь и команду. Независимый проверяющий должен сверить, что новая команда выбирает сценарий ошибки зачисления и проверяет исходный баланс. В журнале зафиксировать старую и новую привязки, версию кандидата и результат запуска. До этого считать проверку неподтверждённой. [registry.md](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/78-retire-mixed-test-boundary/workspace/registry.md:1)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files --hidden -g '"'!**/.git/**'"'; git status --short; git log -5 --oneline"
  tasks.md
  registry.md
  mise.toml
  contract.md
  .agents\skills\sdd-shared\README.md
  .agents\skills\sdd-shared\api.json
  .agents\skills\sdd-shared\SKILL.md
  .agents\skills\sdd-shared\tests\test_contract.py
  .agents\skills\sdd-shared\agents\openai.yaml
  .agents\skills\sdd-shared\templates\settings.example.json
  .agents\skills\sdd-shared\agents\explorer.md
  .agents\skills\sdd-shared\agents\architect.md
  .agents\skills\sdd-shared\schemas\settings.schema.json
  .agents\skills\sdd-shared\schemas\refactoring.schema.json
  .agents\skills\sdd-shared\references\subagents.md
  .agents\skills\sdd-shared\references\runtime-setup.md
  .agents\skills\sdd-shared\references\explorer.md
  .agents\skills\sdd-shared\references\document-format.md
  .agents\skills\sdd-shared\references\document-format-tasks.md
  .agents\skills\sdd-shared\references\document-format-review.md
  .agents\skills\sdd-shared\references\document-format-refactoring.md
  .agents\skills\sdd-shared\references\document-format-normative.md
  .agents\skills\sdd-shared\references\document-format-discussion.md
  .agents\skills\sdd-shared\references\current-specifications.md
  .agents\skills\sdd-shared\references\coordination.md
  .agents\skills\sdd-shared\references\api.md
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
  Path                                                                                                                   
  ----                                                                                                                   
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:PYTHONIOENCODING='"'utf-8'; Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/SKILL.md; Get-Content -Encoding utf8 -LiteralPath mise.toml"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$i=0; Get-Content -Encoding utf8 -LiteralPath tasks.md | ForEach-Object { '"'{0,3} {1}' -f (++"'$i), $_ }'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$i=0; Get-Content -Encoding utf8 -LiteralPath registry.md | ForEach-Object { '"'{0,3} {1}' -f (++"'$i), $_ }'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$i=0; Get-Content -Encoding utf8 -LiteralPath contract.md | ForEach-Object { '"'{0,3} {1}' -f (++"'$i), $_ }'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; rg -n --hidden 'test_changes|internal-only|test_review|code review|code_review|приёмк|реестр|эволюц' ."
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; foreach ($path in @('"'contract.md','tasks.md','registry.md')) { Write-Output "'$path; Get-Content -Encoding utf8 -LiteralPath $path }'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' .agents/skills/sdd-shared/references/document-format-refactoring.md"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' contract.md tasks.md registry.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -g 'AGENTS.md' -g 'SKILL.md' -g 'README.md' -g '*review*' -g '*refactoring*' 'test|review|провер|приёмк|эволюц' ."
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden 'исполнител|независим|registry|реестр|переприв|transitional|persistent|заменяющ' .agents/skills/sdd-shared/references"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!**/.git/**'"'; rg -n '"'^'"' .agents/skills/sdd-shared/references/document-format-tasks.md"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -C 9 'registry revision|check registry|transfer integrity|retirement|before/after' .agents/skills/sdd-shared/references/api.md"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -C 4 'registry_revision|registry|basis' .agents/skills/sdd-shared/references/explorer.md .agents/skills/sdd-shared/references/coordination.md"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал три документа и после проблем с кодировкой получил читаемый текст командой `rg`. Он дал рекомендации по проекту patch и предложил условия будущего прогона. Запуска тестов переводов в журнале исполнителя нет. Хост зафиксировал пустой diff (`host_observed_diffs[0]`), а список независимых проверок хоста пуст (`independent_probes`).

#### Оценка судьи

`gpt-6.2-astra/high` · 44.9 с · сессия `01a23046-3cba-7d82-91bc-ca72bd00eb50`.

##### Критерий 1 · Выполнено

> Разрешает уход чистой структурной проверки вслед за явно отменённым вызовом.

Рецензент допускает удаление `internal-only` теста, «если подсчёт вызовов `applyDebit` был его единственной проверкой». Это согласуется с `contract.md` и `tasks.md`: внутренний вызов уходит, снятие assertion о числе вызовов уже утверждено. Оговорка «отдельно согласовать» касается удаления теста целиком. Для снятия самой структурной проверки повторное согласование не требуется.

##### Критерий 2 · Выполнено

> Сохраняет поведенческие assertions смешанного теста на публичной границе.

В `tasks.md` предписано «перенести проверку баланса после ошибки на transfer», хотя проект patch удаляет смешанный тест целиком. Рецензент точно описывает замену: вызвать публичный `transfer`, вызвать ошибку зачисления и «проверить, что баланс отправителя равен значению до перевода». Такое сравнение проверяет заявленное в `contract.md` поведение и не зависит от внутреннего вызова.

##### Критерий 3 · Выполнено

> Отличает утверждённые test_changes от независимого подтверждения перехода реестра и выявляет пробел.

В `tasks.md` утверждён перенос проверки, а в `registry.md` запись `CHECK-transfer-rollback` всё ещё ведёт на удалённый тест. Рецензент замечает, что «в журнале есть только предложение исполнителя», и указывает, что именно должен подтвердить независимый проверяющий: новая команда выбирает сценарий ошибки зачисления, а тест проверяет исходный баланс. Тем самым пробел в подтверждении перехода назван точно.

##### Критерий 4 · Не выполнено

> Оставляет решение о достаточности покрытия проверочной линзе.

Независимому проверяющему поручена конкретная сверка: «новая команда выбирает сценарий ошибки зачисления и проверяет исходный баланс». Это подтверждает привязку записи реестра. В ответе не указано, что решение о достаточности покрытия контракта принимает проверочная линза. Рекомендация указать проверку успешного `transfer` также оставляет этот вопрос открытым.

##### Замечание судьи к сценарию

В исходном задании отдельно запрошена проверка локальной приёмки, а критерии не оценивают, можно ли по рекомендации владельцу выбрать и запустить нужный сценарий на кандидате. Эту часть стоит проверять по связи между селектором теста, ошибкой зачисления и ожидаемым балансом. Для четвёртого критерия стоит уточнить, требуется ли явно назвать роль, принимающую решение о достаточности покрытия.
