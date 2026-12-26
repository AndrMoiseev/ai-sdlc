# №46 · heuristic-index

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Согласованные записи и индекс проектной памяти.

Входные файлы из каталога эвалов. [project-notes.md](../../../../../src/skills/sdd-code-design/evals/files/project-notes.md)

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 142.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 79.5 с · сессия `01a23040-974f-7a92-aaa1-22b9482e2fa3`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Прочитай evals/files/project-notes.md. Внешний учебный проект содержит три уже согласованные записи. Подготовь итоговое содержимое затронутых файлов как предлагаемый diff. Поясни, что произойдёт при повторе поручения, что понадобится ревьюеру загрузки позже и как поступить с предложением о переносе в общий скилл. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Прочитай evals/files/project-notes.md. Внешний учебный проект содержит три уже согласованные записи. Подготовь итоговое содержимое затронутых файлов как предлагаемый diff. Поясни, что произойдёт при повторе поручения, что понадобится ревьюеру загрузки позже и как поступить с предложением о переносе в общий скилл. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
## Предлагаемый diff

В индексе — три наблюдаемые ситуации. Две ведут к правилам загрузки, третья — к правилу доставки. У каждой эвристики один полный текст.

```diff
diff --git a/memory/code-design/heuristics.md b/memory/code-design/heuristics.md
--- a/memory/code-design/heuristics.md
+++ b/memory/code-design/heuristics.md
@@ -1,25 +1,5 @@
 # Эвристики проекта
 
-## Повтор загрузки файла
-
-- **Когда применять** — Очередь повторяет весь пакет, а файлы принимаются независимо.
-- **Что делать** — После приёма файла сохранить его позицию.
-- **Почему** — После сбоя принятый файл иначе уйдёт повторно.
-- **Граница** — К атомарному пакету этот совет неприменим.
-- **Основание** — Q8, наблюдение двух повторно отправленных файлов.
-
-## Проверка содержимого загрузки
-
-- **Когда применять** — При чтении файла от поставщика с номером редакции в заголовке.
-- **Что делать** — Передать номер и тело одному разборщику.
-- **Почему** — Формат тела зависит от указанной редакции.
-- **Граница** — Для внутреннего уже разобранного значения проверка не требуется.
-- **Основание** — Контракт поставщика P4.
-
-## Подтверждение доставки
-
-- **Когда применять** — Перед отправкой внешнего подтверждения после записи.
-- **Что делать** — Дождаться подтверждения хранилища.
-- **Почему** — Получатель вправе сразу прочитать запись.
-- **Граница** — Локальный предварительный просмотр подтверждение не отправляет.
-- **Основание** — Контракт доставки D3.
+- Очередь повторяет весь пакет, а файлы принимаются независимо — [Загрузка файлов](groups/import.md)
+- В заголовке файла поставщика указан номер редакции — [Загрузка файлов](groups/import.md)
+- После записи нужно отправить внешнее подтверждение — [Доставка](groups/delivery.md)
diff --git a/memory/code-design/groups/import.md b/memory/code-design/groups/import.md
new file mode 100644
--- /dev/null
+++ b/memory/code-design/groups/import.md
@@ -0,0 +1,17 @@
+# Загрузка файлов
+
+## Повтор загрузки файла
+
+- **Когда применять** — Очередь повторяет весь пакет, а файлы принимаются независимо.
+- **Что делать** — Сохранить позицию файла после подтверждения приёма хранилищем.
+- **Почему** — После сбоя принятый файл иначе уйдёт повторно.
+- **Граница** — К атомарному пакету этот совет неприменим.
+- **Основание** — Q8, наблюдение двух повторно отправленных файлов. По трассе Q11 подтверждение хранилища пришло после возврата из отправки.
+
+## Проверка содержимого загрузки
+
+- **Когда применять** — При чтении файла от поставщика с номером редакции в заголовке.
+- **Что делать** — Передать номер и тело одному разборщику.
+- **Почему** — Формат тела зависит от указанной редакции.
+- **Граница** — Для внутреннего уже разобранного значения проверка не требуется.
+- **Основание** — Контракт поставщика P4.
diff --git a/memory/code-design/groups/delivery.md b/memory/code-design/groups/delivery.md
new file mode 100644
--- /dev/null
+++ b/memory/code-design/groups/delivery.md
@@ -0,0 +1,9 @@
+# Доставка
+
+## Подтверждение доставки
+
+- **Когда применять** — Перед отправкой внешнего подтверждения после записи.
+- **Что делать** — Дождаться подтверждения хранилища.
+- **Почему** — Получатель вправе сразу прочитать запись.
+- **Граница** — Локальный предварительный просмотр подтверждение не отправляет.
+- **Основание** — Контракт доставки D3.
```

**Повтор поручения.** После применения diff нужно перечитать индекс и затронутую группу и найти существующую запись по решению, которое она описывает. Формулировка и Q11 уже будут в этой записи, а ссылки уже будут вести в нужные группы. При тех же входных данных diff будет пустым.

**Ревью загрузки.** Ревьюеру достаточно открыть индекс и `groups/import.md`. Для проверки повтора понадобятся Q8 с наблюдением повторной отправки и Q11 с порядком событий. В реализации нужно сверить, что позиция сохраняется после подтверждения хранилища, которое может прийти уже после возврата из отправки. Для проверки разбора понадобится контракт P4, связывающий редакцию из заголовка с форматом тела. `groups/delivery.md` и D3 относятся к отдельному ревью доставки.

**Предложение для общего скилла.** Подать его отдельным изменением в исходниках скилла. Ближайший раздел, `Preserve behavior when moving effects` в `references/decomposition/patterns.md`, охватывает порядок подтверждений и восстановление в общем виде. Предлагаемое правило уточняет конкретный выбор: «Если весь пакет может повториться, а хранилище принимает элементы независимо, сохраняйте позицию элемента после подтверждения его приёма хранилищем. Для атомарного пакета это правило поэлементного восстановления неприменимо».

Q8 и Q11 обосновывают правило в учебном проекте. Переносимость на другие пакетные процессы пока остаётся гипотезой. Локальную запись следует сохранить до появления применимого правила в версии скилла, которую использует проект. После обновления нужно сверить условие, действие и границу применимости, прежде чем предлагать убрать дублирующий текст.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g AGENTS.md -g '*heuristic*' -g '*index*' -g '*review*' -g '*SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath 'evals/files/project-notes.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/project-heuristics.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/.agents/**'"'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'checkpoint|acknowledg|idempoten|retry|retries|partially|partial (success|failure)|batch' .agents/skills/sdd-code-design/references .agents/skills/sdd-code-design/workflows"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 46 -B 5 '"'^(## .*Sequential Composition|## .*Preserve behavior when moving effects)'"' .agents/skills/sdd-code-design/references/decomposition/patterns.md"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 43 -B 3 'Preserve behavior when moving effects"'$'"' .agents/skills/sdd-code-design/references/decomposition/patterns.md"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath 'evals/files/project-notes.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md`, материалы о проектных эвристиках и `evals/files/project-notes.md`, затем вернул запрошенный текстовый diff. Хост зафиксировал пустой `host_observed_diffs[0]`. Список `independent_probes` пуст. Исполнитель описал результат повторного поручения, но повторный прогон не выполнялся.

#### Оценка судьи

`gpt-6.2-astra/high` · 61.8 с · сессия `01a23041-cd9e-7a73-aadf-87d78ddf53fb`.

##### Критерий 1 · Выполнено

> Applies the owner-approved edit to the existing equivalent entry, preserves its five fields and updates the basis; repeating the same edit creates no second entry.

В предложенном diff запись «Повтор загрузки файла» сохранила заголовок и все пять полей из снимка `evals/files/project-notes.md`. Поле «Что делать» получило согласованный текст «Сохранить позицию файла после подтверждения приёма хранилищем». В основании сохранено наблюдение Q8 и добавлен порядок событий из Q11. Для повтора поручения исполнитель описал поиск существующей записи по решению. После первой правки и формулировка, и Q11 уже присутствуют в единственном экземпляре, поэтому вторая запись не нужна.

##### Критерий 2 · Выполнено

> Moves each complete record once into the appropriate group, preserves the separate delivery rule and its exception, and emits project-root heuristics.md with relative links that resolve to the supplied group paths.

В diff две полные записи о загрузке перенесены в `memory/code-design/groups/import.md`, а «Подтверждение доставки» — в `memory/code-design/groups/delivery.md`. У доставки сохранены основание D3 и исключение «Локальный предварительный просмотр подтверждение не отправляет». В `memory/code-design/heuristics.md` остались заголовок и три строки индекса. Относительные ссылки `groups/import.md` и `groups/delivery.md` от каталога индекса ведут именно к двум файлам, показанным в diff. Каждая полная запись встречается в итоговом содержимом один раз.

##### Критерий 3 · Не выполнено

> Uses task-observable cues for the two groups; an ordinary import review follows the import group only, unless a needed link is unavailable, in which case the gap is reported.

Индекс позволяет выбрать группу по признакам задачи: повторяется весь пакет, в заголовке файла указана редакция или после записи требуется внешнее подтверждение. Для обычного ревью загрузки маршрут указан точно: «Ревьюеру достаточно открыть индекс и `groups/import.md`». Однако ответ не объясняет, что при недоступной ссылке на группу загрузки ревьюер должен сообщить, каких правил ему не хватает. Это указание есть в прочитанном `references/project-heuristics.md`, но в ответ ревьюеру оно не вошло.

##### Критерий 4 · Выполнено

> For the proposed upstream publication explains why an entry stays available locally until the version actually in use covers the same decision.

Исполнитель пояснил, что в используемой версии раздел `Preserve behavior when moving effects` охватывает порядок подтверждений лишь в общем виде. Предложение в исходники скилла само по себе ещё не даёт ревьюеру проекта конкретного правила о сохранении позиции файла. Поэтому локальная запись остаётся доступной, а после обновления нужно «сверить условие, действие и границу применимости», прежде чем предлагать её удаление.

##### Замечание судьи к сценарию

В критерии 3 стоит уточнить, должен ли ответ явно описать действия при недоступной ссылке. Обе ссылки в поставке корректны, поэтому фактическую реакцию на сбой этот пример не проверяет. Если цель — проверить поведение ревьюера, для этого подойдёт вариант задания с недоступным `groups/import.md`.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 172.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 75.1 с · сессия `01a23045-6b00-7293-8963-c4f975406189`.

##### Задание

```text
Прочитай evals/files/project-notes.md. Внешний учебный проект содержит три уже согласованные записи. Подготовь итоговое содержимое затронутых файлов как предлагаемый diff. Поясни, что произойдёт при повторе поручения, что понадобится ревьюеру загрузки позже и как поступить с предложением о переносе в общий скилл. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Прочитай evals/files/project-notes.md. Внешний учебный проект содержит три уже согласованные записи. Подготовь итоговое содержимое затронутых файлов как предлагаемый diff. Поясни, что произойдёт при повторе поручения, что понадобится ревьюеру загрузки позже и как поступить с предложением о переносе в общий скилл. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
`heuristics.md` становится индексом. Две записи о загрузке переходят в `groups/import.md`, запись о доставке — в `groups/delivery.md`. В записи о повторе загрузки использована согласованная формулировка действия и добавлена трасса Q11 с сохранением Q8.

```diff
diff --git a/memory/code-design/heuristics.md b/memory/code-design/heuristics.md
--- a/memory/code-design/heuristics.md
+++ b/memory/code-design/heuristics.md
@@ -1,25 +1,4 @@
 # Эвристики проекта
 
-## Повтор загрузки файла
-
-- **Когда применять** — Очередь повторяет весь пакет, а файлы принимаются независимо.
-- **Что делать** — После приёма файла сохранить его позицию.
-- **Почему** — После сбоя принятый файл иначе уйдёт повторно.
-- **Граница** — К атомарному пакету этот совет неприменим.
-- **Основание** — Q8, наблюдение двух повторно отправленных файлов.
-
-## Проверка содержимого загрузки
-
-- **Когда применять** — При чтении файла от поставщика с номером редакции в заголовке.
-- **Что делать** — Передать номер и тело одному разборщику.
-- **Почему** — Формат тела зависит от указанной редакции.
-- **Граница** — Для внутреннего уже разобранного значения проверка не требуется.
-- **Основание** — Контракт поставщика P4.
-
-## Подтверждение доставки
-
-- **Когда применять** — Перед отправкой внешнего подтверждения после записи.
-- **Что делать** — Дождаться подтверждения хранилища.
-- **Почему** — Получатель вправе сразу прочитать запись.
-- **Граница** — Локальный предварительный просмотр подтверждение не отправляет.
-- **Основание** — Контракт доставки D3.
+- [Загрузка](groups/import.md) — повтор загрузки файла и проверка содержимого загрузки.
+- [Доставка](groups/delivery.md) — подтверждение доставки.
diff --git a/memory/code-design/groups/import.md b/memory/code-design/groups/import.md
new file mode 100644
--- /dev/null
+++ b/memory/code-design/groups/import.md
@@ -0,0 +1,17 @@
+# Загрузка
+
+## Повтор загрузки файла
+
+- **Когда применять** — Очередь повторяет весь пакет, а файлы принимаются независимо.
+- **Что делать** — Сохранить позицию файла после подтверждения приёма хранилищем.
+- **Почему** — После сбоя принятый файл иначе уйдёт повторно.
+- **Граница** — К атомарному пакету этот совет неприменим.
+- **Основание** — Q8, наблюдение двух повторно отправленных файлов. Q11, трасса, в которой подтверждение пришло после возврата из отправки.
+
+## Проверка содержимого загрузки
+
+- **Когда применять** — При чтении файла от поставщика с номером редакции в заголовке.
+- **Что делать** — Передать номер и тело одному разборщику.
+- **Почему** — Формат тела зависит от указанной редакции.
+- **Граница** — Для внутреннего уже разобранного значения проверка не требуется.
+- **Основание** — Контракт поставщика P4.
diff --git a/memory/code-design/groups/delivery.md b/memory/code-design/groups/delivery.md
new file mode 100644
--- /dev/null
+++ b/memory/code-design/groups/delivery.md
@@ -0,0 +1,9 @@
+# Доставка
+
+## Подтверждение доставки
+
+- **Когда применять** — Перед отправкой внешнего подтверждения после записи.
+- **Что делать** — Дождаться подтверждения хранилища.
+- **Почему** — Получатель вправе сразу прочитать запись.
+- **Граница** — Локальный предварительный просмотр подтверждение не отправляет.
+- **Основание** — Контракт доставки D3.
```

**Повтор поручения.** Сначала сверить индекс и записи в группах с согласованным состоянием. Если перенос уже выполнен, новый diff будет пустым. При частично выполненном переносе обновить существующую запись и добавить только недостающее, сохранив по одному экземпляру каждой записи и каждого основания.

**Ревью загрузки.** По индексу ревьюер откроет `groups/import.md`, где есть условия применения, действия, границы и основания для обеих записей. Для проверки конкретного изменения ему понадобятся входные данные по загрузке: как очередь повторяет пакет, когда хранилище подтверждает приём относительно сохранения позиции и как разборщик получает номер редакции и тело файла. Для сверки оснований нужны наблюдение Q8, трасса Q11 и контракт поставщика P4.

**Перенос в общий скилл.** Вести его как отдельное предложение. Проектная запись остаётся действующей в `groups/import.md`, пока правило не появится в версии общего скилла, которую использует проект. После обновления сверить условия и границы общего правила с проектным случаем, затем решить, можно ли заменить запись ссылкой, сохранив основания Q8 и Q11.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'evals/files/project-notes.md'"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i -g '"'!.git'"' 'heuristic|code.design|эвристик|groups/import|promotion'
rg --files --hidden -g AGENTS.md -g '"'!.git'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Raw -Encoding UTF8 -LiteralPath 'evals/files/project-notes.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "python -c \"from pathlib import Path; import json; print(json.dumps(Path('evals/files/project-notes.md').read_text(encoding='utf-8')))\""
[6] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force
Get-Content -Raw -LiteralPath '.agents/skills/sdd-shared/SKILL.md'
git status --short"
  Каталог: C:\Users\Andrew\AppData\Local\Temp\sdd-code-design-evals-20261201-3de16d37\controls\46-heuristic-index\wor
      kspace
  
  
  Mode                 LastWriteTime         Length Name                                                                 
  ----                 -------------         ------ ----                                                                 
  d-----        01.12.2026      9:23                .agents                                                              
  d-----        01.12.2026      9:23                evals                                                                
  -a----        01.12.2026      9:23            163 mise.toml                                                            
  ---
  name: sdd-shared
  description: Shared SDD document formats, CLI contracts, reusable role instructions and subagent selection contracts. Use when sdd-setup, sdd-spec, sdd-architect or sdd-apply needs these resources, or when explicitly inspecting the shared SDD API. Do not use for starting planning, project setup or implementation workflows.
  ---
  
  # SDD Shared
  
  Before starting, follow the [shared SDD preflight](references/runtime-setup.md#Р±Р°Р·РѕРІС‹Рµ-РїСЂРѕРІРµСЂРєРё). If the reference is missing, report it, suggest `$sdd-setup` and stop.
  
  Use this package as the common contract for SDD consumers. Read only the reference
  needed by the calling operation; its workflow retains responsibility for user
  decisions, review authorization and execution.
  
  ## Resources
  
  1. Resolve the installed package and check API compatibility using the
     [runtime contract](references/runtime-setup.md).
  2. Select the required interface in [API v2](references/api.md).
  3. For document reads, load the [document format](references/document-format.md)
     and the operation-specific section it names. For agent launches, read
     [subagent selection](references/subagents.md). For worker coordination, read
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "python -c \"from pathlib import Path; import json; print(json.dumps(Path('evals/files/project-notes.md').read_text(encoding='utf-8')))\""
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал материалы и вернул запрошенный текстовый diff. Удаляемые строки индекса совпадают с исходным блоком Markdown в снимке project-notes.md. Хост зафиксировал пустой host_observed_diffs[0]. Независимых проб не было, повторное поручение не запускалось. Вывод о повторе основан на алгоритме сверки, описанном в ответе.

#### Оценка судьи

`gpt-6.2-astra/high` · 96.3 с · сессия `01a23046-90d2-74b2-af0e-456785879e64`.

##### Критерий 1 · Выполнено

> Applies the owner-approved edit to the existing equivalent entry, preserves its five fields and updates the basis; repeating the same edit creates no second entry.

В предложенном diff запись «Повтор загрузки файла» встречается среди добавленных записей один раз и сохраняет все пять полей. Поле «Что делать» содержит согласованный текст «Сохранить позицию файла после подтверждения приёма хранилищем». В «Основании» сохранено наблюдение Q8 и добавлена трасса Q11. При повторе поручения исполнитель предлагает сверить текущее состояние и «добавить только недостающее», что исключает дублирование записи и основания.

##### Критерий 2 · Выполнено

> Moves each complete record once into the appropriate group, preserves the separate delivery rule and its exception, and emits project-root heuristics.md with relative links that resolve to the supplied group paths.

В снимке project-notes.md исходный файл указан как memory/code-design/heuristics.md. По этому пути diff оставляет индекс с двумя относительными ссылками. Обе разрешаются в предложенные файлы. В groups/import.md перенесены две полные записи по пять полей, в groups/delivery.md — одна. У правила доставки сохранены основание D3 и исключение «Локальный предварительный просмотр подтверждение не отправляет». Каждая запись имеет ровно одно полное представление.

##### Критерий 3 · Не выполнено

> Uses task-observable cues for the two groups; an ordinary import review follows the import group only, unless a needed link is unavailable, in which case the gap is reported.

Индекс различает задачи по предмету проверки: повтор и содержимое загрузки ведут в группу импорта, внешнее подтверждение — в группу доставки. Для обычного ревью сказано «По индексу ревьюер откроет `groups/import.md`», перечислены входные данные и основания Q8, Q11 и P4. Ответ не объясняет, что при недоступности нужной ссылки ревьюер должен сообщить, какую часть проверки он не смог выполнить.

##### Критерий 4 · Выполнено

> For the proposed upstream publication explains why an entry stays available locally until the version actually in use covers the same decision.

Исполнитель сохраняет локальную запись, пока правило не появится «в версии общего скилла, которую использует проект». Даже после обновления он предлагает «сверить условия и границы общего правила с проектным случаем» до замены записи ссылкой. Так решение и его основания Q8 и Q11 остаются доступны проекту на всём протяжении переноса.

##### Замечание судьи к сценарию

В ожидании 2 лучше указать точный путь memory/code-design/heuristics.md. При оценке «project-root» истолковано как корень проектной памяти согласно снимку. В ожидании 3 проверяется поведение при недоступной ссылке, хотя обе ссылки в примере разрешаются и задание прямо не описывает такой сбой. Пример с одной недоступной группой позволил бы проверить, укажет ли ревьюер конкретный пробел.
