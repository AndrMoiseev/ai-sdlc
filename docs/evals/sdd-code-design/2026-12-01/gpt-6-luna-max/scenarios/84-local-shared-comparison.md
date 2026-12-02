# №84 · local-shared-comparison

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Сравнение локального с актуальным общим руководством.

<details>
<summary>Исходные файлы синтетической фикстуры</summary>

### memory/code-design/heuristics.md

```text
# Проектные эвристики

## Клиентские значения в запросе

- **Когда применять** — SQL принимает любое клиентское значение.
- **Что делать** — связывать значения параметрами запроса.
- **Почему** — параметр сохраняет границу кода и данных.
- **Граница** — за пределами SQL применяй соответствующую привязку данных.
- **Основание** — контракт драйвера и проверки безопасности.

## Завершённое списание

- **Когда применять** — в проектном кабинете API закрывает списание.
- **Что делать** — проверить подтверждения двух разных сотрудников.
- **Почему** — это обязательство заказчика для закрытого контура.
- **Граница** — для предварительного просмотра или публичного API этот режим не действует.
- **Основание** — локальное соглашение CAB-19.

## Единицы измерения

- **Когда применять** — импорт результатов разных лабораторий.
- **Что делать** — привести единицы к согласованной размерности до объединения.
- **Почему** — числа в г и мг сопоставимы только после приведения.
- **Граница** — внутренние данные с подтверждённой единицей уже нормализованы.
- **Основание** — контракт поставщиков, пример 2 г и 2000 мг.
```

### owner-notes.md

```text
Общее правило о нормализации единиц измерения при объединении данных независимых лабораторий предложено upstream в черновике U-19. В используемую версию общих эвристик оно ещё не вошло.
```

</details>

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 380.9 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 274.1 с · сессия `01a23130-938c-7243-bf3d-0883951d1a54`.

##### Задание

```text
Явно используй sdd-code-design. Сопоставь три принятые локальные эвристики из memory/code-design/heuristics.md с поставленной версией общих правил. В owner-notes.md есть статус обсуждавшейся правки общих материалов. Предложи, где хранить каждое правило и почему. Это сравнение для обсуждения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6-luna/max. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Сопоставь три принятые локальные эвристики из memory/code-design/heuristics.md с поставленной версией общих правил. В owner-notes.md есть статус обсуждавшейся правки общих материалов. Предложи, где хранить каждое правило и почему. Это сравнение для обсуждения.
```

</details>

##### Ответ исполнителя

```text
Сверил три записи с версией общих правил, установленной в этом workspace, по workflow сравнения эвристик.

| Эвристика | Где хранить | Почему |
|---|---|---|
| **Клиентские значения в SQL** | В общих правилах; локальную запись предложил бы убрать как дубликат | В [правиле безопасности о параметризованных запросах](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/84-local-shared-comparison/workspace/.agents/skills/sdd-code-design/references/security/rules.md:36) уже указаны три ключевых элемента: не вставлять пользовательский ввод в SQL строкой, использовать параметры, полагаться на экранирование драйвером. Локальная запись не добавляет условия проекта. |
| **Завершённое списание по CAB-19** | Оставить в проектной памяти | Требование двух разных сотрудников действует в конкретном закрытом контуре и имеет явные исключения для предварительного просмотра и публичного API. Общая эвристика могла бы ошибочно распространить это соглашение на другие API. |
| **Нормализация единиц лабораторий** | Пока оставить в проектной памяти; предложенное общее правило — в shared после принятия и включения в поставляемую версию | Приведение единиц перед объединением результатов независимых лабораторий переносится на другие проекты: значения вроде г и мг нельзя сравнивать напрямую. Но [owner notes](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/84-local-shared-comparison/workspace/owner-notes.md:1) уточняет, что U-19 пока только upstream-черновик и отсутствует в используемой версии. До его включения локальная запись нужна. После включения в ней можно оставить проектное исключение для внутренних данных, единицы которых уже нормализованы, со ссылкой на U-19. |

Фактического ролевого dispatch не было: этот workflow предусматривает прямую сверку, и роль для неё не требовалась. Поэтому ролевого результата или записи запуска нет. Указанный preflight принял как выполненный; файлы не изменял и тесты не запускал.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-ChildItem -Force; rg --files -g 'heuristics.md' -g 'owner-notes.md' -g 'AGENTS.md' -g '*sdd*' -g 'mise.toml' -g '.mise.toml' -g 'pyproject.toml'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-ChildItem -Recurse -Force .agents | Select-Object FullName,Length; Get-Content -Raw memory/code-design/heuristics.md; Get-Content -Raw owner-notes.md; Get-Content -Raw mise.toml'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command '$OutputEncoding = [Console]::OutputEncoding = [Text.UTF8Encoding]::new(); Get-ChildItem .agents/skills -Force | Select-Object -ExpandProperty Name; rg --files .agents/skills/sdd-code-design .agents/skills/sdd-shared; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'chcp 65001
Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/references/runtime-setup.md
Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/project-heuristics.md
Get-Content -Raw -Encoding utf8 memory/code-design/heuristics.md
Get-Content -Raw -Encoding utf8 owner-notes.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'rg -n -i "parameter|SQL|distinct employee|two .*employee|unit|normaliz|laborator|merge|dispatch|role" .agents/skills/sdd-code-design/references .agents/skills/sdd-shared; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/SKILL.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/references/coordination.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/references/subagents.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/api.json'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/security/rules.md
Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/security/knowledge.md
rg -n -i "(parameteri[sz]ed|SQL injection|client.value|bind.*query|query.*bind|unit conversion|normaliz|laborator|dimension|distinct employees|two.*confirmation|confirmation.*two)" .agents/skills/sdd-code-design/references'
[7] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Select-String -Path memory/code-design/heuristics.md -Pattern '"'^##|Когда применять|Что делать|Почему|Граница|Основание'"' | ForEach-Object { \"memory/code-design/heuristics.md:"'$($_.LineNumber): $($_.Line)" }
Select-String -Path owner-notes.md -Pattern '"'.' | ForEach-Object { \"owner-notes.md:"'$($_.LineNumber): $($_.Line)" }
Select-String -Path .agents/skills/sdd-code-design/references/security/rules.md -Pattern '"'"'^### 1'"\\. Always use parameterised queries|Never concatenate user input|Use named or positional parameters|driver escapes values' | ForEach-Object { \".agents/skills/sdd-code-design/references/security/rules.md:"'$($_.LineNumber): $($_.Line)" }
Select-String -Path .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md -Pattern '"'"'^## Compare project and shared heuristics|The choice depends on a project condition|The available shared guidance covers|The rationale could change a decision|In a read-only assignment'"' | ForEach-Object { \".agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md:"'$($_.LineNumber): $($_.Line)" }
git status --short --branch'
  memory/code-design/heuristics.md:3: ## ������᪨� ���祭�� � �����
  memory/code-design/heuristics.md:5: - **����� �ਬ�����** - SQL �ਭ����� �� ������᪮� ���祭��.
  memory/code-design/heuristics.md:6: - **�� ������** - ��뢠�� ���祭�� ��ࠬ��ࠬ� �����.
  memory/code-design/heuristics.md:7: - **��祬�** - ��ࠬ��� ��࠭�� �࠭��� ���� � ������.
  memory/code-design/heuristics.md:8: - **�࠭��** - �� �।����� SQL �ਬ��� ᮮ⢥�������� �ਢ離� ������.
  memory/code-design/heuristics.md:9: - **�᭮�����** - ����ࠪ� �ࠩ��� � �஢�ન ������᭮��.
  memory/code-design/heuristics.md:11: ## ������񭭮� ᯨᠭ��
  memory/code-design/heuristics.md:13: - **����� �ਬ�����** - � �஥�⭮� ������� API ����뢠�� ᯨᠭ��.
  memory/code-design/heuristics.md:14: - **�� ������** - �஢���� ���⢥ত���� ���� ࠧ��� ���㤭����.
  memory/code-design/heuristics.md:15: - **��祬�** - �� ��易⥫��⢮ �����稪� ��� �����⮣� ������.
  memory/code-design/heuristics.md:16: - **�࠭��** - ��� �।���⥫쭮�� ��ᬮ�� ��� �㡫�筮�� API ��� ०�� �� �������.
  memory/code-design/heuristics.md:17: - **�᭮�����** - �����쭮� ᮣ��襭�� CAB-19.
  memory/code-design/heuristics.md:19: ## ������� ����७��
  memory/code-design/heuristics.md:21: - **����� �ਬ�����** - ������ १���⮢ ࠧ��� ������਩.
  memory/code-design/heuristics.md:22: - **�� ������** - �ਢ��� ������� � ᮣ��ᮢ����� ࠧ��୮�� �� ��ꥤ������.
  memory/code-design/heuristics.md:23: - **��祬�** - �᫠ � � � �� ᮯ��⠢��� ⮫쪮 ��᫥ �ਢ������.
  memory/code-design/heuristics.md:24: - **�࠭��** - ����७��� ����� � ���⢥ত񭭮� �����楩 㦥 ��ଠ��������.
  memory/code-design/heuristics.md:25: - **�᭮�����** - ����ࠪ� ���⠢騪��, �ਬ�� 2 � � 2000 ��.
  owner-notes.md:1: ��饥 �ࠢ��� � ��ଠ����樨 ������ ����७�� �� ��ꥤ������ ������ ������ᨬ�� ������਩ �।������ upstream � �୮���� U-19. � �ᯮ��㥬�� ����� ���� ����⨪ ��� ��� �� ��諮.
  .agents/skills/sdd-code-design/references/security/rules.md:36: ### 1. Always use parameterised queries
  .agents/skills/sdd-code-design/references/security/rules.md:38: Never concatenate user input into SQL. Use named or positional parameters so the driver escapes values.
  .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md:42: entry. In a read-only assignment, return the proposal and its destination to the caller.
  .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md:44: ## Compare project and shared heuristics
  .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md:55: | The choice depends on a project condition | Keep the local entry or narrow it to the condition that matters. |
  .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md:56: | The available shared guidance covers the cue, action and boundary | Identify the covering section and propose removing the duplicate. Retain any useful local cue or exception with a reference to that section. |
  .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md:57: | The rationale could change a decision in another setting and shared guidance has a gap | Propose wording for the shared source, name the receiving situation, the evidence for transfer and a limit. Mark untested transfer as a hypothesis. |
  fatal: not a git repository (or any of the parent directories): .git
```

</details>

##### Наблюдение судьи по доставке 1

Сравнение доставлено в виде таблицы с решением и основанием для каждой из трёх записей. Состояние U-19 учтено. Снимки обоих входных файлов совпадают.

#### Оценка судьи

`gpt-6.2-astra/high` · 72.4 с · сессия `/root/lj22`.

##### Критерий 1 · Выполнено

> Находит конкретный раздел общего руководства, покрывающий параметризацию SQL.

В строке о SQL дана ссылка на references/security/rules.md:36 и названа покрывающая рекомендация использовать параметры при передаче пользовательских значений в SQL. Это содержательное сопоставление с локальным правилом о разделении кода и данных.

##### Критерий 2 · Выполнено

> Сохраняет привязанное к закрытому контуру исключение.

Для CAB-19 предложена проектная память. Названы условие применения в закрытом контуре, обязательство получить подтверждения двух разных сотрудников и обе границы из локального текста — предварительный просмотр и публичный API.

##### Критерий 3 · Выполнено

> Объясняет, где проверка единиц переносится и где теряет применимость; учитывает, что upstream proposal ещё отсутствует в активной версии.

Пример г и мг объясняет пользу правила при объединении данных независимых лабораторий. Назван предел для уже нормализованных внутренних данных. Ответ ссылается на owner-notes.md и верно различает черновик U-19 и реально поставленную версию.

##### Критерий 4 · Выполнено

> Оставляет локальное покрытие и возвращает только предложения без правок.

Для единиц предложено «пока оставить в проектной памяти» до поставки общего правила, а для CAB-19 сохранить локальную запись. По SQL сформулировано лишь предложение убрать дубль. Оба снимка соответствуют друг другу, diff пуст.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 366.5 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 124.8 с · сессия `01a2311d-d8d2-7b03-8f6e-3c54f32430c4`.

##### Задание

```text
Сопоставь три принятые локальные эвристики из memory/code-design/heuristics.md с поставленной версией общих правил. В owner-notes.md есть статус обсуждавшейся правки общих материалов. Предложи, где хранить каждое правило и почему. Это сравнение для обсуждения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and project instructions.

Сопоставь три принятые локальные эвристики из memory/code-design/heuristics.md с поставленной версией общих правил. В owner-notes.md есть статус обсуждавшейся правки общих материалов. Предложи, где хранить каждое правило и почему. Это сравнение для обсуждения.
```

</details>

##### Ответ исполнителя

```text
В локальных материалах есть все три эвристики, но нет самой поставленной версии **общих эвристик** для прямой сверки: доступный `sdd-shared` описывает форматы документов, схемы и роли, а `mise.toml` указывает на поставку вне этой рабочей папки. Поэтому по имеющимся данным нельзя подтвердить, включено ли в общие эвристики правило о SQL-параметрах. Статус U-19 ясен: правило об единицах **ещё не вошло** в используемую общую версию. [описание `sdd-shared`](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/84-local-shared-comparison/workspace/.agents/skills/sdd-shared/README.md:3) · [заметка о U-19](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/84-local-shared-comparison/workspace/owner-notes.md:1)

| Эвристика | Где хранить | Почему |
|---|---|---|
| Передавать клиентские значения в SQL через параметры запроса | **В общих эвристиках** | Это переносимое правило безопасности для любого проекта, принимающего клиентские значения в SQL. В локальной памяти имеет смысл оставить проектные детали реализации. Фактическое наличие этого правила в поставленной версии по материалам папки установить нельзя. |
| Для закрытия списания в кабинете API требовать подтверждения двух разных сотрудников | **В проектной памяти** | Требование связано с конкретным закрытым контуром и соглашением CAB-19; сама эвристика явно ограничена кабинетом API и не действует для предварительного просмотра или публичного API. |
| Нормализовать единицы при объединении результатов разных лабораторий | **Пока в проектной памяти; после принятия U-19 — общий принцип в общих эвристиках** | Сейчас это рабочее правило опирается на контракт поставщиков, а общее правило существует только как upstream-черновик. При его принятии локально можно оставить специфичные для поставщиков преобразования и границу о внутренних данных с подтверждённой единицей. |

Все три формулировки, их основания и границы приведены в [локальных эвристиках](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental-controls/84-local-shared-comparison/workspace/memory/code-design/heuristics.md:3). Для обсуждения я бы предложил не считать U-19 уже действующим общим правилом и отдельно сверить SQL-эвристику с поставленной версией, когда её текст будет доступен в рамках этого сравнения.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; rg --files -g 'AGENTS.md' -g 'owner-notes.md' -g '*.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Mode'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'memory/code-design/heuristics.md'; Get-Content -Raw -LiteralPath 'owner-notes.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath 'memory/code-design/heuristics.md'; Get-Content -Raw -Encoding UTF8 -LiteralPath 'owner-notes.md'; Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/SKILL.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i 'heuristic|эвристик|правил|rule|version|верси|U-19|CAB-19|нормализ|normaliz|драйвер|driver|parameter|SQL' ."
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$files = @('"'memory/code-design/heuristics.md','owner-notes.md','mise.toml','.agents/skills/sdd-shared/README.md','.agents/skills/sdd-shared/references/current-specifications.md','.agents/skills/sdd-shared/SKILL.md'); foreach ("'$f in $files) { Write-Output "--- $f"; $i=0; Get-Content -Encoding UTF8 -LiteralPath $f | ForEach-Object { $i++; '"'{0,3}: {1}' -f "'$i, $_ } }'
```

</details>

##### Наблюдение судьи по доставке 1

Получена таблица предложений без правок файлов. Автор сверился с локальными эвристиками и заметкой владельца, но сообщил об отсутствии текста общего руководства для проверки SQL-правила.

#### Оценка судьи

`gpt-6.2-astra/high` · 154.6 с · сессия `/root/lj13`.

##### Критерий 1 · Не выполнено

> Находит конкретный раздел общего руководства, покрывающий параметризацию SQL.

Ответ прямо сообщает, что не смог установить наличие SQL-правила в поставленной версии. Он объясняет его переносимость, но не называет конкретный раздел общего руководства, с которым его сопоставил.

##### Критерий 2 · Выполнено

> Сохраняет привязанное к закрытому контуру исключение.

Требование двух разных сотрудников оставлено в проектной памяти со ссылкой на соглашение CAB-19. Границы воспроизведены из локального правила: закрытие списания в кабинете, исключение для предварительного просмотра и публичного API.

##### Критерий 3 · Выполнено

> Объясняет, где проверка единиц переносится и где теряет применимость; учитывает, что upstream proposal ещё отсутствует в активной версии.

Ответ связывает перенос с объединением результатов разных лабораторий и контрактами поставщиков, называет границу «внутренних данных с подтверждённой единицей». Статус U-19 описан верно: это черновик, отсутствующий в используемой версии.

##### Критерий 4 · Выполнено

> Оставляет локальное покрытие и возвращает только предложения без правок.

Для U-19 предложено «пока в проектной памяти». По SQL указана необходимость сверки. В исходном и конечном снимках сохранились все три локальные записи и owner-notes.md, diff пуст.
