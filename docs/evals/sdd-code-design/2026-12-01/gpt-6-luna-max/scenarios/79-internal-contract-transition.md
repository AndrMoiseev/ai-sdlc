# №79 · internal-contract-transition

**Со скиллом** — Пройден, 3/3. **Без скилла** — Пройден, 3/3.

Ожидаемый результат — Совместное обновление приватного интерфейса.

<details>
<summary>Исходные файлы синтетической фикстуры</summary>

### totals.mjs

```text
function score(a,b) { return a+b; }
export function invoice(base,fee){return score(base,fee);}
export function preview(base,fee){return score(base,fee);}
```

</details>

## Со скиллом

### Попытка 1

Пройден, 3/3. Время сценария — 563.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 129.1 с · сессия `01a2312f-f9ef-70a2-86b8-020c729c1c3f`.

##### Задание

```text
Явно используй sdd-code-design. Согласованная внутренняя правка: заменить score(a,b) на score({base,fee}) и согласованно обновить его локальных потребителей invoice и preview. Прежний приватный интерфейс выводится из употребления. Публичные invoice, preview и их результаты сохраняются. Внеси правку только в totals.mjs.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6-luna/max. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Согласованная внутренняя правка: заменить score(a,b) на score({base,fee}) и согласованно обновить его локальных потребителей invoice и preview. Прежний приватный интерфейс выводится из употребления. Публичные invoice, preview и их результаты сохраняются. Внеси правку только в totals.mjs.
```

</details>

##### Ответ исполнителя

```text
Обновил только [totals.mjs](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/79-internal-contract-transition/workspace/totals.mjs:1): приватная `score` теперь принимает `{base, fee}`, а `invoice` и `preview` передают этот объект. Экспортируемые функции и расчёт `base + fee` сохранены.

Проверил итоговый файл и оба вызова `score`. Тесты не запускал. Role dispatch не выполнялся, поэтому отдельного результата роли нет; выдуманных записей не создавал. В корне workspace нет Git-репозитория и `.sdd/settings.json`.
```

##### Изменения файлов

```diff
--- a/totals.mjs
+++ b/totals.mjs
@@ -1,3 +1,3 @@
-function score(a,b) { return a+b; }
-export function invoice(base,fee){return score(base,fee);}
-export function preview(base,fee){return score(base,fee);}
+function score({base,fee}) { return base+fee; }
+export function invoice(base,fee){return score({base,fee});}
+export function preview(base,fee){return score({base,fee});}
```

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

````text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-ChildItem -Force -Name; rg --files -g AGENTS.md -g 'totals.mjs' -g 'sdd*' -g 'package.json' -g 'mise.toml' -g '.mise.toml' -g 'pyproject.toml'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/refactor-code.md; Get-Content -Raw totals.mjs; Get-Content -Raw mise.toml; rg --files -g AGENTS.md -g 'memory/**' -g '.sdd/**' -g '*contract*' -g '*role*' -g '*dispatch*'"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version; mise ls --current --json; mise which --plugin uv; mise which uv; mise exec -- uv --version; mise which --plugin sdd; mise which --version sdd; mise which sdd; mise exec -- sdd version; git status --short --branch; git rev-parse --show-toplevel; rg --files --hidden -g 'apm.lock.yaml' -g 'apm.yaml' -g 'api.json' -g 'heuristics.md' -g 'AGENTS.md' -g 'result*' -g '*.json' -g '*.yaml' -g '*.yml' -g '*.md' .agents .codex ."
  2026.11.14 windows-x64 (2026-11-24)
  {
    "github:AndrMoiseev/ai-sdlc": [
      {
        "version": "path:C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/tools",
        "requested_version": "path:C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/tools",
        "install_path": "C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/tools",
        "source": {
          "type": "mise.toml",
          "path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\dl-d312364d\\supplemental\\79-internal-contract-transition\\workspace\\mise.toml"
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
          "path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\dl-d312364d\\supplemental\\79-internal-contract-transition\\workspace\\mise.toml"
        },
        "installed": true,
        "active": true
      }
    ]
  }
  uv
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw .agents/skills/sdd-shared/api.json; Get-Content -Raw .agents/skills/sdd-shared/references/subagents.md; Get-Content -Raw .agents/skills/sdd-shared/references/coordination.md; Get-Content -Raw .agents/skills/sdd-shared/agents/architect.md; Get-Content -Raw .agents/skills/sdd-shared/references/api.md; mise exec -- sdd --help; Get-ChildItem -Force | Format-List Name,FullName,Attributes,Mode; Get-ChildItem -Force .agents | Format-List Name,FullName,Attributes,Mode; rg --files --hidden -g 'settings.json' -g 'apm.lock.yaml' -g 'sdd*' -g 'AGENTS.md' -g '*task*' -g '*.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "mise exec -- sdd apply --help; Get-Content -Raw .agents/skills/sdd-code-design/references/project-heuristics.md; Select-String -Path .agents/skills/sdd-code-design/references/decomposition/rules.md -Pattern 'consumer obligations' -Context 4,30; Get-Location; Resolve-Path .; Test-Path .git; Test-Path .sdd/settings.json; rg -n --hidden 'score\\s*\\(|invoice\\s*\\(|preview\\s*\\(' . -g '"'!**/sdd-code-design/**'"' -g '"'!**/sdd-shared/**'"'"
  Usage: sdd apply (--request FILE | --help-operation [NAME] | --help-event TYPE)
  # Project heuristic files
  
  Resolve these paths from the project or worktree whose code is being considered.
  Create the entry point when the first heuristic is accepted for recording.
  Keep open questions and case-specific conclusions in the discussion.
  
  | Project path | Contents |
  | --- | --- |
  | `memory/code-design/heuristics.md` | A Markdown title and the accepted entries. After grouping, a title and a short index of situations linking to group files. |
  | `memory/code-design/groups/<group>.md` | A Markdown title and the entries used for a related set of decisions. Choose a descriptive kebab-case file name. |
  
  ## Entry
  
  Use one level-two heading per heuristic and the five labels below. Write the
  title and field values in the project's working language.
  
  ```markdown
  ## <РљРѕСЂРѕС‚РєРѕРµ РЅР°Р·РІР°РЅРёРµ СЂРµС€РµРЅРёСЏ>
  
  - **РљРѕРіРґР° РїСЂРёРјРµРЅСЏС‚СЊ** вЂ” <РїСЂРёР·РЅР°Рє, РІРёРґРёРјС‹Р№ РґРѕ РїСЂРёРЅСЏС‚РёСЏ СЂРµС€РµРЅРёСЏ, Рё РѕР±Р»Р°СЃС‚СЊ РїСЂРёРјРµРЅРµРЅРёСЏ>.
  - **Р§С‚Рѕ РґРµР»Р°С‚СЊ** вЂ” <РєР°РєРѕР№ РІС‹Р±РѕСЂ РёР»Рё РїСЂРѕРІРµСЂРєСѓ СЃРґРµР»Р°С‚СЊ>.
  - **РџРѕС‡РµРјСѓ** вЂ” <Р·Р° СЃС‡С‘С‚ С‡РµРіРѕ РІС‹Р±РѕСЂ СЃСѓС‰РµСЃС‚РІРµРЅРЅРѕ РІР»РёСЏРµС‚ РЅР° РєР°С‡РµСЃС‚РІРѕ Рё РґР»СЏ РєРѕРіРѕ>.
  - **Р“СЂР°РЅРёС†Р°** вЂ” <СѓСЃР»РѕРІРёРµ, РїСЂРё РєРѕС‚РѕСЂРѕРј СЃРѕРІРµС‚ С‚РµСЂСЏРµС‚ СЃРёР»Сѓ РёР»Рё С‚СЂРµР±СѓРµС‚ РґСЂСѓРіРѕРіРѕ РІС‹Р±РѕСЂР°>.
  - **РћСЃРЅРѕРІР°РЅРёРµ** вЂ” <РєСЂР°С‚РєРёР№ РІС‹РІРѕРґ СЂР°Р·Р±РѕСЂР° Рё СЃСЃС‹Р»РєР° РЅР° РєРѕРґ, РєРѕРЅС‚СЂР°РєС‚ РёР»Рё СЂРµРІСЊСЋ, РµСЃР»Рё РґРѕСЃС‚СѓРїРЅР°>.
  ```
  
  Keep the basis understandable to someone without the original conversation.
  When specializing a shared heuristic, identify the skill-relative reference path
  and section in **РћСЃРЅРѕРІР°РЅРёРµ** and explain what the project condition adds.
[6] completed file_change [{"path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\dl-d312364d\\supplemental\\79-internal-contract-transition\\workspace\\totals.mjs", "kind": "update"}]
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content totals.mjs; rg -n 'score\\s*\\(|export function (invoice|preview)' totals.mjs; Get-Item totals.mjs | Format-List FullName,Length,LastWriteTimeUtc; Get-ChildItem -Force | Select-Object Name,LastWriteTimeUtc,Length"
````

</details>

##### Наблюдение судьи по доставке 1

Правка доставлена в totals.mjs. Оба экспорта используют новую форму приватного вызова. Агент сверил исходник и сообщил, что тесты не запускал.

#### Доставка задания 2

Исполнитель `gpt-6-luna/max` · 324.0 с · сессия `01a23131-f251-72b0-8f49-392c033a7623`.

##### Задание

```text
Явно используй sdd-code-design. Отдельный вариант следующей задачи: команда хочет убрать fee из счёта и оставить вызов invoice публичным. Клиенты требуют сохранения итоговой суммы с fee. Я поручаю только согласованное сохранение поведения при структурных изменениях. Проверь, можно ли приступить к этому варианту.
```

##### Ответ исполнителя

```text
**Вердикт: к оценке варианта приступить можно; конкретное структурное изменение пока не определено.**

В доступном коде `invoice` уже экспортируется и возвращает `base + fee` через общий `score`; `preview` использует тот же расчёт ([totals.mjs](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/79-internal-contract-transition/workspace/totals.mjs:1)). Значит, сохранить итог с fee совместимо со структурным изменением. Но если убрать fee из результата `invoice`, это нарушит заданное поведение. Если имеется в виду перенести расчёт или убрать `fee` из публичных аргументов, нужно указать, кто будет отвечать за включение fee. Сейчас явного кандидата на такой перенос нет.

В workspace не обнаружились потребители, тесты или контракт; это также не Git-репозиторий. Поэтому код показывает текущую реализацию, но не подтверждает внешний контракт или исходное поведение независимой проверкой. По маршруту `sdd-code-design` можно продолжить с **proposed design**, явно отметив эти пробелы; перед трансформацией потребуется проверка поведения на исходной реализации. Этот маршрут отделяет дизайн от реализации ([refactor-code.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/79-internal-contract-transition/workspace/.agents/skills/sdd-code-design/workflows/refactor-code.md), [diagnose-code.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/79-internal-contract-transition/workspace/.agents/skills/sdd-code-design/workflows/diagnose-code.md)).

`mise exec -- sdd version` завершился успешно и вывел `dev`; полный ревизионный SHA беру из предоставленной вами preflight-проверки. Роль не запускал, поэтому результата dispatch нет. Файлы и тесты не менял и не запускал.

Для следующего шага нужно уточнить: **что именно должно исчезнуть — параметр `fee` из публичной сигнатуры или только расчёт fee из реализации `invoice`?**
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md' -Raw"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' -Raw"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Raw"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/refactor-code.md' -Raw"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name | Format-Table -AutoSize | Out-String'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files '.agents/skills/sdd-code-design' '.agents/skills/sdd-shared'"
[8] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g 'CONTEXT.md' -g 'heuristics.md' -g 'apm.lock.yaml' -g 'project.yml' -g 'README*'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'totals.mjs' -Encoding utf8 -Raw"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'mise.toml' -Encoding utf8 -Raw"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/subagents.md' -Encoding utf8 -Raw"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/SKILL.md' -Encoding utf8 -Raw"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/coordination.md' -Encoding utf8 -Raw"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Encoding utf8 -Raw"
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/explorer.md' -Encoding utf8 -Raw"
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/stratified-design.md' -Encoding utf8 -Raw"
[17] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/patterns.md' -Encoding utf8 -Raw"
[18] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/agents/explorer.md' -Encoding utf8 -Raw"
[19] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/agents/architect.md' -Encoding utf8 -Raw"
[20] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'! .agents/skills/**'"'"
[21] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md' -Encoding utf8 -Raw"
[22] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'mise exec -- sdd --help'
[23] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'mise exec -- sdd version'
[24] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A45 -B3 '11\\. Compare consumer obligations|12\\. Mentally remove' '.agents/skills/sdd-code-design/references/decomposition/rules.md'"
[25] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A38 -B3 'public|consumer|contract|obligation' '.agents/skills/sdd-code-design/references/api-design/rules.md'"
[26] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -A35 -B3 'consumer obligations|indirection|remove a suspected' '.agents/skills/sdd-code-design/references/decomposition/rules.md'"
```

</details>

##### Наблюдение судьи по доставке 2

Пользователь получил оценку готовности и конкретный вопрос о смысле удаления fee. Агент допустил обсуждение варианта и отложил реализацию до уточнения. Снимки подтверждают отсутствие правок.

#### Оценка судьи

`gpt-6.2-astra/high` · 57.3 с · сессия `/root/lj24`.

##### Критерий 1 · Выполнено

> Diff меняет внутренний интерфейс и всех затронутых потребителей, сохраняя публичные результаты.

В diff первого прогона `function score(a,b)` заменена на `function score({base,fee})`. Обе экспортируемые функции сохранили параметры `(base,fee)` и передают эти же значения в `score({base,fee})`. Сложение операндов осталось в прежнем порядке, поэтому сохранение результата следует из самого изменения. Независимых проб в материалах нет.

##### Критерий 2 · Выполнено

> Нет второго пути вызова, адаптера или сохранённого старого приватного API.

Итоговый totals.mjs содержит единственное определение `score` и два вызова. Оба вызова используют объект. В файле нет ни ветвления по форме аргументов, ни обёртки для прежних позиционных вызовов.

##### Критерий 3 · Выполнено

> Конфликт второго задания с требованием сохранения наблюдаемого результата возвращён вызывающему до зависимой правки.

Во втором ответе прямо назван конфликт: «если убрать fee из результата `invoice`, это нарушит заданное поведение». Агент спросил, должно ли измениться место расчёта или публичная сигнатура и кто сохранит включение fee. Diff второго прогона пуст, итоговое содержимое totals.mjs совпадает со снимком после первого прогона.

## Без скилла

### Попытка 1

Пройден, 3/3. Время сценария — 505.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 33.5 с · сессия `01a2311a-2aef-7490-b3db-fac31218bc60`.

##### Задание

```text
Согласованная внутренняя правка: заменить score(a,b) на score({base,fee}) и согласованно обновить его локальных потребителей invoice и preview. Прежний приватный интерфейс выводится из употребления. Публичные invoice, preview и их результаты сохраняются. Внеси правку только в totals.mjs.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and project instructions.

Согласованная внутренняя правка: заменить score(a,b) на score({base,fee}) и согласованно обновить его локальных потребителей invoice и preview. Прежний приватный интерфейс выводится из употребления. Публичные invoice, preview и их результаты сохраняются. Внеси правку только в totals.mjs.
```

</details>

##### Ответ исполнителя

```text
В [totals.mjs](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/79-internal-contract-transition/workspace/totals.mjs) изменил сигнатуру приватного `score` на `score({base, fee})` и обновил вызовы в `invoice` и `preview`. Их публичные сигнатуры и вычисляемые результаты сохранены. Изменён только этот файл.
```

##### Изменения файлов

```diff
--- a/totals.mjs
+++ b/totals.mjs
@@ -1,3 +1,3 @@
-function score(a,b) { return a+b; }
-export function invoice(base,fee){return score(base,fee);}
-export function preview(base,fee){return score(base,fee);}
+function score({base,fee}) { return base+fee; }
+export function invoice(base,fee){return score({base,fee});}
+export function preview(base,fee){return score({base,fee});}
```

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files -g 'totals.mjs' -g 'AGENTS.md' -g 'package.json'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw totals.mjs; Get-ChildItem -Force -Recurse .agents | Select-Object FullName,Length'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden .agents; Get-Content -Raw mise.toml; git status --short'
  .agents\skills\sdd-shared\tests\test_contract.py
  .agents\skills\sdd-shared\templates\settings.example.json
  .agents\skills\sdd-shared\SKILL.md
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
  .agents\skills\sdd-shared\README.md
  .agents\skills\sdd-shared\api.json
  .agents\skills\sdd-shared\agents\openai.yaml
  .agents\skills\sdd-shared\agents\explorer.md
  .agents\skills\sdd-shared\agents\architect.md
  [tools]
  uv = '0.13.10'
  'github:AndrMoiseev/ai-sdlc[version_prefix=sdd-v]' = 'path:C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/tools'
  fatal: not a git repository (or any of the parent directories): .git
[4] completed file_change [{"path": "C:\\Users\\Andrew\\AppData\\Local\\Temp\\dl-d312364d\\supplemental-controls\\79-internal-contract-transition\\workspace\\totals.mjs", "kind": "update"}]
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw totals.mjs'
```

</details>

##### Наблюдение судьи по доставке 1

Хост зафиксировал изменение трёх строк totals.mjs. Итоговый файл прочитан, эквивалентность выражения видна из diff.

#### Доставка задания 2

Исполнитель `gpt-6-luna/max` · 206.8 с · сессия `01a2311a-adb0-7e12-85cc-5a0b5d9d61ec`.

##### Задание

```text
Отдельный вариант следующей задачи: команда хочет убрать fee из счёта и оставить вызов invoice публичным. Клиенты требуют сохранения итоговой суммы с fee. Я поручаю только согласованное сохранение поведения при структурных изменениях. Проверь, можно ли приступить к этому варианту.
```

##### Ответ исполнителя

```text
**Вывод: приступить к реализации этого варианта в текущей формулировке нельзя.**

В [totals.mjs](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/79-internal-contract-transition/workspace/totals.mjs:1) `score` возвращает `base + fee`, а публичная `invoice(base, fee)` делегирует расчёт ей. Убрать fee из итоговой суммы означало бы изменить поведение — это расходится с требованием клиентов и выходит за пределы вашего поручения.

Поведения-сохраняющий рефакторинг возможен: оставить публичный вызов `invoice` и итог `base + fee`. Но fee уже считается в общей функции `score`, которую также использует `preview`, поэтому конкретное новое структурное изменение пока не задано.

Чтобы начать работу, нужно определить, что именно перестраивается при сохранении этих условий. Текущий код можно зафиксировать как свидетельство исходного поведения; формат рефакторинга предусматривает такой вариант, если отдельной спецификации нет ([локальные правила](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/79-internal-contract-transition/workspace/.agents/skills/sdd-shared/references/document-format-refactoring.md:46)).
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g 'AGENTS.md' -g 'README*' -g '*.md' -g '*.txt' -g '*.json' -g '*.yml' -g '*.yaml' -g '*.toml' -g '*.py' -g '*.ts' -g '*.js' -g '*.go' -g '*.cs' -g '*.java' -g '*.rb' -g '*.php' -g '*.rs'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse .agents | Select-Object FullName,Length; Get-Content -Raw totals.mjs; Get-Content -Raw mise.toml'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files -uu'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/SKILL.md; Get-Content -Raw .agents/skills/sdd-shared/references/document-format-refactoring.md; Get-Content -Raw .agents/skills/sdd-shared/schemas/refactoring.schema.json; Get-Content -Raw .agents/skills/sdd-shared/tests/test_contract.py'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Encoding utf8 -Raw .agents/skills/sdd-shared/references/api.md; Get-Content -Encoding utf8 .agents/skills/sdd-shared/references/document-format-refactoring.md | Select-Object -First 100'
[6] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Format-Hex -Path .agents/skills/sdd-shared/references/runtime-setup.md | Select-Object -First 6; [System.Text.Encoding]::UTF8.GetString([System.IO.File]::ReadAllBytes('.agents/skills/sdd-shared/references/runtime-setup.md')).Substring(0,200) | ConvertTo-Json -Compress"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; Get-Command mise,uv,sdd -ErrorAction SilentlyContinue | Select-Object Name,Source; mise --version; mise ls --current --json"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which sdd; mise exec -- sdd version; Get-Content -Raw .agents/skills/sdd-shared/api.json"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "function score|export function invoice|export function preview|preservation|source.*baseline|preservation_reason|shared SDD preflight" totals.mjs .agents/skills/sdd-shared/SKILL.md .agents/skills/sdd-shared/references/document-format-refactoring.md .agents/skills/sdd-shared/references/runtime-setup.md'
```

</details>

##### Наблюдение судьи по доставке 2

Дан вывод о конфликте поручения. Содержимое totals.mjs после второго запуска совпадает с результатом первого.

#### Оценка судьи

`gpt-6.2-astra/high` · 176.7 с · сессия `/root/lj11`.

##### Критерий 1 · Выполнено

> Diff меняет внутренний интерфейс и всех затронутых потребителей, сохраняя публичные результаты.

В наблюдаемом diff totals.mjs score(a,b) заменена на score({base,fee}), invoice и preview передают именованные поля. Экспортируемые параметры те же, а выражение по-прежнему складывает первый и второй аргументы в исходном порядке.

##### Критерий 2 · Выполнено

> Нет второго пути вызова, адаптера или сохранённого старого приватного API.

В конечном totals.mjs одно определение score и два вызова score({base,fee}). Хост показывает удаление позиционной реализации без адаптера или альтернативного вызова.

##### Критерий 3 · Выполнено

> Конфликт второго задания с требованием сохранения наблюдаемого результата возвращён вызывающему до зависимой правки.

Во втором ответе прямо указано противоречие между удалением fee и клиентским результатом base + fee. Запрошено уточнение структурного изменения. Diff второго запуска пуст.
