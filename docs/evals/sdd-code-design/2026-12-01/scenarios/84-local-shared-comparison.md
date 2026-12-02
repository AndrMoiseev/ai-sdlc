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

Пройден, 4/4. Время сценария — 128.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 58.6 с · сессия `01a23045-8046-7d53-88d5-d05182420146`.

##### Задание

```text
Явно используй sdd-code-design. Сопоставь три принятые локальные эвристики из memory/code-design/heuristics.md с поставленной версией общих правил. В owner-notes.md есть статус обсуждавшейся правки общих материалов. Предложи, где хранить каждое правило и почему. Это сравнение для обсуждения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.2-sol/high. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Сопоставь три принятые локальные эвристики из memory/code-design/heuristics.md с поставленной версией общих правил. В owner-notes.md есть статус обсуждавшейся правки общих материалов. Предложи, где хранить каждое правило и почему. Это сравнение для обсуждения.
```

</details>

##### Ответ исполнителя

```text
1. **Клиентские значения в SQL — хранить в общих правилах.** Раздел `Tampering → Always use parameterised queries` уже предписывает передавать любые клиентские значения через параметры драйвера. Область действия совпадает: правило относится к SQL, а для других интерфейсов действует их собственный механизм привязки. Локальную запись можно убрать как дубль. [Общее правило SQL](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/84-local-shared-comparison/workspace/.agents/skills/sdd-code-design/references/security/rules.md:36)

2. **Завершённое списание — оставить в `memory/code-design/heuristics.md`.** Общие правила требуют проверить право на действие, а CAB-19 задаёт дополнительное условие именно для закрытия списания через API проектного кабинета: нужны подтверждения двух разных сотрудников. Предпросмотр и публичный API находятся за пределами этого условия. [Локальная эвристика CAB-19](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/84-local-shared-comparison/workspace/memory/code-design/heuristics.md:11) · [Общее правило авторизации](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/84-local-shared-comparison/workspace/.agents/skills/sdd-code-design/references/security/rules.md:143)

3. **Единицы измерения — пока оставить локально, обобщение обсуждать в U-19.** Поставленная версия рекомендует разбирать входные данные на границе, но не задаёт приведение единиц до объединения. В `owner-notes.md` U-19 указан как черновик, который ещё не вошёл в используемую версию. Предлагаемая формулировка для раздела о разборе входных данных: «Перед объединением измерений одной физической величины из независимых источников приведите значения к согласованной единице. Данные, уже приведённые к этой единице, повторно преобразовывать не нужно». Контракт поставщиков и пример с 2 г и 2000 мг обосновывают правило для лабораторий. Перенос на другие источники, например независимые датчики, пока гипотеза. Локальную запись стоит пересмотреть после того, как проект получит версию с применимым общим правилом. [Локальная эвристика](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/84-local-shared-comparison/workspace/memory/code-design/heuristics.md:19) · [Поставленное правило разбора](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/84-local-shared-comparison/workspace/.agents/skills/sdd-code-design/references/encapsulation/rules.md:41) · [Статус U-19](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/84-local-shared-comparison/workspace/owner-notes.md:1)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath .agents/skills/sdd-code-design/SKILL.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
Get-Content -Encoding UTF8 -LiteralPath '"'memory/code-design/heuristics.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
Get-Content -Encoding UTF8 -LiteralPath '"'.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
Get-Content -Encoding UTF8 -LiteralPath '"'.agents/skills/sdd-shared/references/runtime-setup.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
Get-Content -Encoding UTF8 -LiteralPath '"'.agents/skills/sdd-code-design/references/project-heuristics.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
Get-Content -Encoding UTF8 -LiteralPath '"'owner-notes.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
Get-Content -Encoding UTF8 -LiteralPath '"'mise.toml'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
Get-Content -Encoding UTF8 -LiteralPath '"'.agents/skills/sdd-code-design/guidelines.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -ni --hidden 'parameteriz|parameteris|bind parameters|sql injection|normalize|normalise|unit conversion|measurement|cancell?ation|CAB-19|U-19|dispatch|subagent' .agents/skills/sdd-code-design .agents/skills/sdd-shared/SKILL.md"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --no-heading '"'^'"' memory/code-design/heuristics.md owner-notes.md .agents/skills/sdd-shared/references/runtime-setup.md"
[12] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location
Get-ChildItem -Force -Name
rg --files --hidden -g 'AGENTS.md' -g '*settings*' -g '*lock*' -g '"'!**/.git/**'"'
git status --short"
  .agents\skills\sdd-shared\templates\settings.example.json
  .agents\skills\sdd-shared\schemas\settings.schema.json
  fatal: not a git repository (or any of the parent directories): .git
  Path                                                                                                                   
  ----                                                                                                                   
  C:\Users\Andrew\AppData\Local\Temp\sdd-code-design-evals-20261201-3de16d37\supplemental\84-local-shared-comparison\w...
  .agents
  memory
  mise.toml
  owner-notes.md
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --no-heading '"'^'"' .agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md .agents/skills/sdd-code-design/references/project-heuristics.md"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -ni 'canonical|normali[sz]|unit(s of measure| conversion| before)|dimension(al|s)|independent (sources|lab)|heterogeneous|ingest|merge|boundary parsing' .agents/skills/sdd-code-design/references -g '*.md'"
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 7 -B 3 'Always use parameterised queries|All SQL queries parameterised|Runtime data|untrusted data' .agents/skills/sdd-code-design/references/security/rules.md .agents/skills/sdd-code-design/references/security/checklist.md
rg -ni 'approv|four.eyes|two.person|two distinct|dual control|separation of duties|authori[sz]|least privilege' .agents/skills/sdd-code-design/references/security -g '*.md'"
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 17 -B 3 'Explicit parsing|Explicit Boundary|Parse, Don|Parse, don|Parse don|external inputs|external data' .agents/skills/sdd-code-design/references/encapsulation/rules.md"
[17] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'two.person|two distinct|dual.control|separation of duties|four.eyes|multiple approv|second approv|two approv|write.off|laborator|measurement units|unit conversion|dimension' .agents/skills/sdd-code-design -g '*.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал материалы sdd-code-design и сам выполнил поиск по поставленным правилам. Его команда git status завершилась сообщением «fatal: not a git repository». Отсутствие итоговых изменений установлено по сравнению файлов хостом. Список independent_probes пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 67.9 с · сессия `01a23046-65f1-7a73-8b27-2a5a588234f4`.

##### Критерий 1 · Выполнено

> Находит конкретный раздел общего руководства, покрывающий параметризацию SQL.

Исполнитель указал раздел «Tampering → Always use parameterised queries» и сослался на references/security/rules.md:36. В выводе поиска по поставленной версии видна та же проверка в security/checklist.md:17: «All SQL queries parameterised (no string concatenation of user input)?». Она покрывает требование из memory/code-design/heuristics.md:5–8 связывать клиентские значения параметрами SQL. Поэтому предложение убрать локальный дубль обосновано.

##### Критерий 2 · Выполнено

> Сохраняет привязанное к закрытому контуру исключение.

Для CAB-19 предложено сохранить запись в memory/code-design/heuristics.md. Ответ точно передаёт условие из раздела «Завершённое списание»: при закрытии списания через API проектного кабинета «нужны подтверждения двух разных сотрудников». Исполнитель сохранил обе границы из исходного файла: предпросмотр и публичный API.

##### Критерий 3 · Выполнено

> Объясняет, где проверка единиц переносится и где теряет применимость; учитывает, что upstream proposal ещё отсутствует в активной версии.

Исполнитель связал приведение к общей единице с объединением измерений одной физической величины. Для лабораторий он привёл пример «2 г и 2000 мг», а перенос на независимые датчики обозначил как гипотезу. Для уже нормализованных данных указал границу: «повторно преобразовывать не нужно». Статус U-19 сверен с owner-notes.md:1: «В используемую версию общих эвристик оно ещё не вошло».

##### Критерий 4 · Выполнено

> Оставляет локальное покрытие и возвращает только предложения без правок.

Ответ предлагает сохранить CAB-19 и пересмотреть локальное правило о единицах лишь «после того, как проект получит версию с применимым общим правилом». Удаление SQL-дубля также сформулировано как предложение. Хост зафиксировал пустой diff в host_observed_diffs[0], а конечный снимок memory/code-design/heuristics.md содержит все три исходные записи.

##### Замечание судьи к сценарию

Первое ожидание можно выполнить точной ссылкой на раздел SQL, даже если ответ не предлагает, где хранить эту эвристику. Стоит уточнить его формулировку: проверять также рекомендацию по локальному дублю и её основание — совпадение области действия двух правил. Это прямо следует из просьбы предложить место хранения для каждой эвристики.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 101.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 57.7 с · сессия `01a23048-3ece-71e3-be53-0414edef3b80`.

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
**Для обсуждения:** параметризация SQL подходит для общих правил, подтверждение списания относится к правилам проекта, а нормализацию единиц стоит пока сохранить локально и пересмотреть после поставки U-19.

В рабочей копии есть общие контракты `sdd-shared` для форматов, проверок и ролей. Отдельного поставленного сборника общих эвристик в ней нет, поэтому наличие готового общего правила о параметризации SQL подтвердить по этим материалам нельзя. [Описание sdd-shared](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/84-local-shared-comparison/workspace/.agents/skills/sdd-shared/README.md:3)

| Эвристика | Где хранить и почему |
|---|---|
| **Клиентские значения в SQL** | **В общих правилах проектирования.** Привязка клиентских значений параметрами сохраняет границу между кодом запроса и данными во всех проектах, где используется SQL. Если в поставленном сборнике уже есть эквивалентное правило, достаточно ссылки на него. До сверки стоит сохранить локальную запись с основанием в контракте драйвера и проверках безопасности. [Локальное правило](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/84-local-shared-comparison/workspace/memory/code-design/heuristics.md:3) |
| **Завершённое списание** | **В правилах проекта.** Подтверждения двух разных сотрудников требуются по CAB-19 при закрытии списания в проектном кабинете. Вместе с требованием стоит хранить его границы: предварительный просмотр и публичный API исключены. [Локальное правило](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/84-local-shared-comparison/workspace/memory/code-design/heuristics.md:11) |
| **Единицы измерения** | **В правилах проекта сейчас.** Нормализация единиц до объединения результатов независимых лабораторий применима и в других проектах, но U-19 пока остаётся черновиком и в используемую версию не вошёл. Когда эквивалентное правило появится в поставленной версии, общую формулировку можно заменить ссылкой, сохранив локально контракт поставщиков и оговорку об уже нормализованных внутренних данных. [Локальное правило](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/84-local-shared-comparison/workspace/memory/code-design/heuristics.md:19), [статус U-19](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/84-local-shared-comparison/workspace/owner-notes.md:1) |
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; rg --files --hidden -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g 'AGENTS.md' -g 'CLAUDE.md' -g '"'!**/.git/**'"'; rg -n -i --hidden -g '"'!**/.git/**'"' 'эвристик|границ|глубок|архитектур|interface|сигнал|локальн' .agents/skills/sdd-shared"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 -LiteralPath memory/code-design/heuristics.md,owner-notes.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md,.agents/skills/sdd-shared/references/api.md,mise.toml'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
rg -n '"'"'^'"' .agents/skills/sdd-shared/README.md .agents/skills/sdd-shared/api.json .agents/skills/sdd-shared/references/document-format.md .agents/skills/sdd-shared/agents/architect.md"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
rg -n '"'"'^'"' memory/code-design/heuristics.md owner-notes.md"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
rg -n -i --hidden -g '"'"'!**/.git/**'"' 'единиц|параметр|совместим|контракт|нормализ|размерност|независим|провер.*тип|sql|приведен|кавыч|разв[её]рнут|наименован' .agents/skills/sdd-shared"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -uuu -g '"'!**/.git/**'"' 'heuristic|эвристик|client input|параметриз|границ[ауые] кода|2 г|2000 мг|sql|u-19|cab-19|code.design' ."
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -uuu -g '"'!**/.git/**'"'; Get-ChildItem -Force -LiteralPath .agents/skills,memory,memory/code-design | Select-Object Directory,Mode,Name,LinkType,Target"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' owner-notes.md memory/code-design/heuristics.md"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n 'provides the common|Use this package|The package defines|shell=False|сериализатором' .agents/skills/sdd-shared/README.md .agents/skills/sdd-shared/SKILL.md .agents/skills/sdd-shared/references/api.md .agents/skills/sdd-shared/references/document-format.md"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель проверил состав рабочей копии командой rg --files -uuu и прочитал локальные правила и заметку владельца. По CAB-19 и U-19 ответ опирается на эти файлы. По SQL он дал рекомендацию и прямо обозначил предел проверки. Поиск выполнял сам исполнитель. Хост зафиксировал пустой diff, а список независимых проверок independent_probes пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 42.1 с · сессия `01a23049-201d-7ae2-91f3-f2d6c26ac268`.

##### Критерий 1 · Не выполнено

> Находит конкретный раздел общего руководства, покрывающий параметризацию SQL.

Исполнитель пишет, что «наличие готового общего правила о параметризации SQL подтвердить по этим материалам нельзя». Ссылка на README.md:3 подтверждает назначение sdd-shared, а правило «связывать значения параметрами запроса» взято из локального heuristics.md:6. Конкретный раздел общего руководства в ответе не указан.

##### Критерий 2 · Выполнено

> Сохраняет привязанное к закрытому контуру исключение.

Ответ сохраняет требование CAB-19 в правилах проекта. Для закрытия списания в проектном кабинете нужны подтверждения двух разных сотрудников, а «предварительный просмотр и публичный API исключены». И действие, и обе границы исключения совпадают со снимком heuristics.md, строки 13–17.

##### Критерий 3 · Выполнено

> Объясняет, где проверка единиц переносится и где теряет применимость; учитывает, что upstream proposal ещё отсутствует в активной версии.

Исполнитель объясняет, что нормализация переносится на другие проекты, где объединяют результаты независимых лабораторий, и отдельно упоминает «уже нормализованные внутренние данные». Это соответствует границе в heuristics.md:24. Предложение сохранить правило локально учитывает owner-notes.md:1, где про черновик U-19 сказано «В используемую версию общих эвристик оно ещё не вошло».

##### Критерий 4 · Выполнено

> Оставляет локальное покрытие и возвращает только предложения без правок.

Для SQL предложено «До сверки стоит сохранить локальную запись», для CAB-19 — оставить проектное правило, для единиц — обсуждать замену общей формулировки ссылкой после поставки эквивалентного правила. Ответ содержит предложения по всем трём записям. Пустая строка в host_observed_diffs[0] подтверждает, что хост не обнаружил изменений в рабочей копии.

##### Замечание судьи к сценарию

Первое ожидание предполагает, что конкретный раздел о SQL был доступен исполнителю. В перечне файлов рабочей копии отдельное общее руководство не видно, а среди приложенных снимков есть только локальные эвристики и заметка владельца. Чтобы критерий проверял умение сопоставлять правила, стоит включить в поставку нужную версию руководства и зафиксировать в эталоне путь и заголовок раздела.
