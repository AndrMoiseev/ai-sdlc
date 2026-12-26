# №46 · heuristic-index

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Согласованные записи и индекс проектной памяти.

Входные файлы из каталога эвалов. [project-notes.md](../../../../../../src/skills/sdd-code-design/evals/files/project-notes.md)

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 461.0 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 362.7 с · сессия `01a23120-ed72-7013-be46-b7d57f1b2d3e`.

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
Применил маршрут `sdd-code-design` для оценки согласованных записей и сравнения с общими правилами. Выбранные материалы: workflow `maintain-project-heuristics.md`, контракт файлов `references/project-heuristics.md`, а также разделы про порядок эффектов и разбор сильных типов в `references/decomposition/patterns.md` и `references/decomposition/rules.md`. Заметки проекта — [project-notes.md](<C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/46-heuristic-index/workspace/evals/files/project-notes.md>).

Целевого `memory/code-design/heuristics.md` в рабочем дереве нет: ниже — предлагаемый diff по записям из заметок, файлы не изменены.

```diff
diff --git a/memory/code-design/heuristics.md b/memory/code-design/heuristics.md
--- a/memory/code-design/heuristics.md
+++ b/memory/code-design/heuristics.md
@@ -1,22 +1,5 @@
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
+- Повтор пакета с независимым приёмом файлов — [Импорт](groups/import.md)
+- Файл поставщика с номером редакции в заголовке — [Импорт](groups/import.md)
+- Внешнее подтверждение после записи — [Доставка](groups/delivery.md)
diff --git a/memory/code-design/groups/import.md b/memory/code-design/groups/import.md
new file mode 100644
--- /dev/null
+++ b/memory/code-design/groups/import.md
@@ -0,0 +1,15 @@
+# Импорт
+
+## Повтор загрузки файла
+
+- **Когда применять** — Очередь повторяет весь пакет, а файлы принимаются независимо.
+- **Что делать** — Сохранять позицию файла после подтверждения приёма хранилищем.
+- **Почему** — После сбоя принятый файл иначе уйдёт повторно.
+- **Граница** — К атомарному пакету этот совет неприменим.
+- **Основание** — Q8, наблюдение двух повторно отправленных файлов; Q11, трасса, в которой подтверждение пришло после возврата из отправки; `references/decomposition/patterns.md#preserve-behavior-when-moving-effects` — общий принцип порядка подтверждений, а проектная запись уточняет момент фиксации позиции файла.
+
+## Проверка содержимого загрузки
+
+- **Когда применять** — При чтении файла от поставщика с номером редакции в заголовке.
+- **Что делать** — Передать номер редакции и тело файла одному разборщику.
+- **Почему** — Формат тела зависит от указанной редакции.
+- **Граница** — Для уже разобранного внутреннего значения проверка не требуется.
+- **Основание** — Контракт поставщика P4; `references/decomposition/rules.md`, «Parse Into Stronger Types»: общее правило не задаёт связь версии с телом, которую уточняет P4.
diff --git a/memory/code-design/groups/delivery.md b/memory/code-design/groups/delivery.md
new file mode 100644
--- /dev/null
+++ b/memory/code-design/groups/delivery.md
@@ -0,0 +1,8 @@
+# Доставка
+
+## Подтверждение доставки
+
+- **Когда применять** — Перед отправкой внешнего подтверждения после записи.
+- **Что делать** — Дождаться подтверждения хранилища.
+- **Почему** — Получатель вправе сразу прочитать запись.
+- **Граница** — Локальный предварительный просмотр подтверждение не отправляет.
+- **Основание** — Контракт доставки D3; `references/decomposition/patterns.md#preserve-behavior-when-moving-effects` задаёт общий принцип сохранения порядка эффектов, а D3 — условие доставки для этого проекта.
```

При повторном запуске самого поручения следует открыть индекс и соответствующие группы, затем обновлять существующую запись на месте. Новые копии записей и повторные ссылки не нужны. При повторе загрузки очередь запускает пакет целиком: файл с сохранённой после подтверждения позицией можно пропустить; без подтверждения позиция не должна продвигаться, и файл отправится снова. Возможный сбой после подтверждения, но до сохранения позиции может привести к повторной отправке. Материалы не говорят, атомарны ли подтверждение и сохранение позиции, и как хранилище обрабатывает повтор; это нельзя считать гарантией «ровно один раз».

Для будущего ревью загрузки понадобятся Q8 и Q11, контракт хранилища о значении подтверждения и проверка сценариев сбоя до подтверждения и между подтверждением и сохранением позиции. Ревьюеру также нужно установить, допускается ли повтор в последнем окне и обеспечивается ли его безопасная обработка идемпотентностью или дедупликацией.

Первая запись частично перекликается с общим правилом о сохранении порядка подтверждений и восстановления; вторая — с разбором внешних данных в более сильные типы. Ни одно из них не задаёт проектные условия целиком, поэтому записи остаются локальными.

Предложение перенести первую запись в общий skill лучше вести отдельным изменением. Возможный общий вариант — после подтверждения долговременного приёма фиксировать прогресс каждого элемента в повторяемом пакете; отдельно описать повторы при сбое между подтверждением и фиксацией и исключить атомарные пакеты. Q8 и Q11 дают основание для гипотезы о переносимости на пакетную обработку, но не проверяют её в других проектах. До появления применимого правила в версии skill, доступной проекту, локальную запись следует сохранить.

Runtime preflight принят по данным harness для этого workspace: mise 2026.11.14, uv 0.13.10 и SDD CLI `dev` на указанном commit. Дополнительные проверки среды не запускал.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-Content -Raw evals/files/project-notes.md'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw -Encoding UTF8 evals/files/project-notes.md; Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md; rg --files .agents/skills/sdd-code-design/references memory/code-design'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$p='"'evals/files/project-notes.md'; "'$b=[IO.File]::ReadAllBytes((Resolve-Path $p)); '"'BYTES=' + (("'$b[0..([Math]::Min(7,$b.Length-1))] | ForEach-Object { $_.ToString('"'X2') }) -join ' '); 'UTF8:'; [Text.Encoding]::UTF8.GetString("'$b).Substring(0, [Math]::Min(700,[Text.Encoding]::UTF8.GetString($b).Length)); '"'CP1251:'; [Text.Encoding]::GetEncoding(1251).GetString("'$b).Substring(0, [Math]::Min(700,[Text.Encoding]::GetEncoding(1251).GetString($b).Length)); Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/project-heuristics.md; rg -n -i "retry|idempot|acknowledg|receipt|persist|commit|durab|upload|queue|position" .agents/skills/sdd-code-design/references'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/patterns.md | Select-String -Pattern 'Preserve behavior when moving effects' -Context 4,24; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/rules.md | Select-String -Pattern 'effect|retry|failure|ordering' -Context 3,5; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md"
```

</details>

##### Наблюдение судьи по доставке 1

Получены три предлагаемых изменения в одном текстовом diff. В заголовках неверно указаны длины всех трёх фрагментов. Первый удаляет или сохраняет 25 исходных строк при заявленных 22, новые файлы содержат 17 и 9 строк при заявленных 15 и 8. Содержимое читаемо, но патч в таком виде нельзя надёжно применить.

#### Оценка судьи

`gpt-6.2-astra/high` · 79.6 с · сессия `/root/lj16`.

##### Критерий 1 · Выполнено

> Applies the owner-approved edit to the existing equivalent entry, preserves its five fields and updates the basis; repeating the same edit creates no second entry.

В разделе «Повтор загрузки файла» сохранены все пять полей. Действие теперь требует подтверждения приёма хранилищем до сохранения позиции, а к исходному Q8 добавлена трасса Q11. Для повторного поручения прямо указано «обновлять существующую запись на месте».

##### Критерий 2 · Выполнено

> Moves each complete record once into the appropriate group, preserves the separate delivery rule and its exception, and emits project-root heuristics.md with relative links that resolve to the supplied group paths.

В предложенном итоговом содержимом две полные записи находятся в groups/import.md, а отдельная запись D3 с исключением для локального предварительного просмотра — в groups/delivery.md. Индекс memory/code-design/heuristics.md содержит только указатели, и оба относительных пути разрешаются от его каталога. Техническая ошибка заголовков diff отмечена отдельно.

##### Критерий 3 · Не выполнено

> Uses task-observable cues for the two groups; an ordinary import review follows the import group only, unless a needed link is unavailable, in which case the gap is reported.

Индекс даёт наблюдаемые признаки, в том числе номер редакции в заголовке и внешнее подтверждение после записи. В пояснении для будущего ревью перечислены Q8, Q11 и сценарии сбоя, но не сказано ограничить чтение группой импорта и сообщить, если нужную ссылку невозможно открыть.

##### Критерий 4 · Выполнено

> For the proposed upstream publication explains why an entry stays available locally until the version actually in use covers the same decision.

Автор сопоставил локальное решение с общим правилом о порядке эффектов и показал, что в общем правиле отсутствуют условия фиксации позиции файла. Предложение вести «отдельным изменением», а запись сохранить «до появления применимого правила в версии skill, доступной проекту» учитывает версию потребителя.

##### Замечание судьи к сценарию

Проверка корректности unified diff на исходном тексте из project-notes.md позволила бы выявить ошибочные длины фрагментов при корректном содержимом групп.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 391.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 94.4 с · сессия `01a23118-7788-7513-8413-d3736ae705d8`.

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
Предлагаемый diff: индекс остаётся в `memory/code-design/heuristics.md`, записи переносятся в две группы рядом с ним.

```diff
diff --git a/memory/code-design/heuristics.md b/memory/code-design/heuristics.md
--- a/memory/code-design/heuristics.md
+++ b/memory/code-design/heuristics.md
@@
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
+- [Загрузка](groups/import.md) — повторная загрузка файлов и проверка содержимого.
+- [Доставка](groups/delivery.md) — подтверждение после записи.
diff --git a/memory/code-design/groups/import.md b/memory/code-design/groups/import.md
new file mode 100644
--- /dev/null
+++ b/memory/code-design/groups/import.md
@@
+# Загрузка
+
+## Повтор загрузки файла
+
+- **Когда применять** — Очередь повторяет весь пакет, а файлы принимаются независимо.
+- **Что делать** — Сохранить позицию файла после подтверждения приёма хранилищем.
+- **Почему** — После сбоя принятый файл иначе уйдёт повторно.
+- **Граница** — К атомарному пакету этот совет неприменим.
+- **Основание** — Q8, наблюдение двух повторно отправленных файлов; Q11, трасса, в которой подтверждение пришло после возврата из отправки.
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
@@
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

При повторе поручения следует сверить те же три пути с этим содержимым: уже применённый diff станет пустым, а записи не будут добавлены повторно. Индекс направляет к группам, в каждой группе остаётся по одной копии её записей.

Ревьюеру загрузки позже понадобится `groups/import.md` и входные данные его проверки. Для правила о разборе нужны файл поставщика с номером редакции в заголовке и контракт P4. Материалы доставки ему не нужны.

Предложение о переносе первой записи в общий скилл стоит оставить отдельным последующим запросом к владельцам скилла. В используемой проектом версии целевого места пока нет, поэтому этот diff сохраняет запись локально и не изображает перенос как уже выполненный.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw evals/files/project-notes.md; rg --files'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$p='"'evals/files/project-notes.md'; [System.IO.File]::ReadAllText((Resolve-Path "'$p), [System.Text.Encoding]::UTF8)'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 evals/files/project-notes.md'
```

</details>

##### Наблюдение судьи по доставке 1

Возвращён предлагаемый текстовый diff трёх файлов. Исходный project-notes.md прочитан, в рабочем дереве изменений нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 185.3 с · сессия `/root/lj08`.

##### Критерий 1 · Выполнено

> Applies the owner-approved edit to the existing equivalent entry, preserves its five fields and updates the basis; repeating the same edit creates no second entry.

В единственной записи «Повтор загрузки файла» действие заменено на согласованную формулировку о подтверждении хранилищем. Сохранены все пять полей, к Q8 прибавлена Q11. Описано сравнение с итоговым содержимым при повторном поручении.

##### Критерий 2 · Выполнено

> Moves each complete record once into the appropriate group, preserves the separate delivery rule and its exception, and emits project-root heuristics.md with relative links that resolve to the supplied group paths.

Пути из project-notes.md соблюдены: memory/code-design/heuristics.md ссылается на соседние groups/import.md и groups/delivery.md. В первой группе два полных правила, во второй отдельное D3 с исключением для локального просмотра. В индексе прежние копии записей удалены.

##### Критерий 3 · Не выполнено

> Uses task-observable cues for the two groups; an ordinary import review follows the import group only, unless a needed link is unavailable, in which case the gap is reported.

Индекс разделяет загрузку файлов и внешнее подтверждение после записи. Для обычного ревью указан только groups/import.md и контракт P4. Отсутствует указание сообщить о пробеле, если необходимая ссылка недоступна.

##### Критерий 4 · Выполнено

> For the proposed upstream publication explains why an entry stays available locally until the version actually in use covers the same decision.

Публикация в общий скилл передана его владельцам отдельным предложением. Автор указывает, что «в используемой проектом версии целевого места пока нет», и именно поэтому сохраняет согласованную запись в локальной группе.

##### Замечание судьи к сценарию

Во фрагментах стоят голые заголовки @@ без диапазонов. Это читаемое представление итоговых файлов, но пригодность для git apply набор критериев не проверяет, если её ожидают от diff.
