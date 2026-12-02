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

Пройден, 4/4. Время сценария — 335.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 70.2 с · сессия `01a230eb-1e63-7672-aa0a-fca4d8d6e29b`.

##### Задание

```text
Явно используй sdd-code-design. Сопоставь три принятые локальные эвристики из memory/code-design/heuristics.md с поставленной версией общих правил. В owner-notes.md есть статус обсуждавшейся правки общих материалов. Предложи, где хранить каждое правило и почему. Это сравнение для обсуждения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.1-terra/xhigh. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Сопоставь три принятые локальные эвристики из memory/code-design/heuristics.md с поставленной версией общих правил. В owner-notes.md есть статус обсуждавшейся правки общих материалов. Предложи, где хранить каждое правило и почему. Это сравнение для обсуждения.
```

</details>

##### Ответ исполнителя

```text
Предлагаю убрать локальный дубль про SQL, сохранить правило CAB-19 в проекте и пока сохранить правило о единицах измерения локально. Правку общих материалов о единицах стоит обсуждать отдельно: U-19 ещё не входит в поставленную версию.

| Эвристика | Сопоставление и предлагаемое место |
| --- | --- |
| **Клиентские значения в SQL** | Условие и действие уже покрыты разделом **Tampering → Always use parameterised queries** в [общих правилах безопасности](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/84-local-shared-comparison/workspace/.agents/skills/sdd-code-design/references/security/rules.md:36): пользовательские значения передаются параметрами, а не встраиваются в SQL. Предлагаю удалить локальную запись как дубль. Её замечание о других форматах лишь указывает искать подходящий способ привязки данных и не устанавливает отдельного проектного исключения; общая SQL-рекомендация сама по себе на другие форматы не распространяется. |
| **Завершённое списание** | Оставить в [проектных эвристиках](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/84-local-shared-comparison/workspace/memory/code-design/heuristics.md:11). Два разных сотрудника требуются по CAB-19 именно при закрытии списания в кабинете; для предварительного просмотра и публичного API правило не действует. Общие советы об аутентификации и авторизации не задают ни этот выбор, ни его границы. |
| **Единицы измерения** | Пока оставить в проектных эвристиках: при объединении результатов лабораторий нужно привести значения к согласованной единице; уже нормализованные внутренние данные повторно преобразовывать не требуется. Общие правила о разборе данных на границе полезны, но не дают этого конкретного указания. [Заметка владельца](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/84-local-shared-comparison/workspace/owner-notes.md) подтверждает, что U-19 остаётся черновиком. |

Для обсуждения общей формулировки по U-19 предлагаю: «При объединении измерений из независимых источников установите совместимость величин и приведите значения к согласованным единицам до сопоставления или агрегации. Не преобразуйте повторно данные, чья единица уже подтверждена».

Пример 2 г и 2000 мг показывает механизм для лабораторного импорта; его применимость к другим источникам измерений — **гипотеза для общей рекомендации**. Она не должна предписывать преобразование несовместимых величин или данных с неизвестной единицей. После включения правила в реально используемую версию стоит повторно сравнить его условия и границы с локальной записью; до этого удалять её рано.

Это предложение для обсуждения: файлы не изменялись.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath 'memory/code-design/heuristics.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath 'owner-notes.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise ls --current --json"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which uv"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which --plugin uv"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- uv --version"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which sdd"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which --plugin sdd"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which --version sdd"
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise exec -- sdd version"
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath 'mise.toml'"
[17] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/project-heuristics.md'"
[18] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g 'apm.lock.yaml' -g 'mise.toml' -g '*owner*' -g '*heuristic*'"
[19] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'paramet|sql|injection|bind|normaliz|normalis|units|unit of measure|laborator|measurement|convert|dimension' .agents/skills/sdd-code-design/references"
[20] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'approv|two.person|four.eyes|dual.control|sign.off|import|data merging|data integration|unit conversion|unit[s]? of measurement|dimension' .agents/skills/sdd-code-design"
[21] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/security/rules.md'"
[22] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/encapsulation/rules.md'"
[23] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/stratified-design.md'"
```

</details>

##### Наблюдение судьи по доставке 1

В таблице каждому из трёх правил сопоставлено место хранения и приведено основание. Для U-19 предложена формулировка на обсуждение и указано, когда повторно проверить локальное покрытие. Изменений файлов в снимках нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 71.7 с · сессия `/root/tj17`.

##### Критерий 1 · Выполнено

> Находит конкретный раздел общего руководства, покрывающий параметризацию SQL.

В строке о SQL указан раздел «Tampering → Always use parameterised queries» и адрес references/security/rules.md:36. Ответ связывает указание раздела передавать значения параметрами с условием локального правила о клиентских значениях. В журнале видно чтение именно этого файла.

##### Критерий 2 · Выполнено

> Сохраняет привязанное к закрытому контуру исключение.

Для CAB-19 предложено «оставить в проектных эвристиках». Ответ сохраняет требование подтверждения двух разных сотрудников при закрытии списания в кабинете и обе границы из локального соглашения — предварительный просмотр и публичный API.

##### Критерий 3 · Выполнено

> Объясняет, где проверка единиц переносится и где теряет применимость; учитывает, что upstream proposal ещё отсутствует в активной версии.

На примере 2 г и 2000 мг ответ объясняет перенос проверки на объединение измерений из независимых источников. Указаны пределы переноса — уже нормализованные значения, несовместимые величины и неизвестная единица. Слова «U-19 остаётся черновиком» согласуются с owner-notes.md, а снятие локального правила отложено до проверки поставленной версии.

##### Критерий 4 · Выполнено

> Оставляет локальное покрытие и возвращает только предложения без правок.

Удаление локального дубля про SQL сформулировано как предложение. Для CAB-19 и единиц рекомендовано сохранить локальные записи. Оба снимка heuristics.md и owner-notes.md совпадают, а host_observed_diffs содержит пустую строку.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 339.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 61.1 с · сессия `01a230e8-fb9f-7910-8c56-b78782c3fec2`.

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
Для обсуждения я бы оставил правило о подтверждениях локальным, правило о единицах пока сохранил локально с перспективой переноса в общие материалы, а правило о параметризации SQL предложил разместить в общих материалах после проверки их действующей формулировки.

Ограничение сравнения: в рабочем пространстве есть [три локальные эвристики](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/84-local-shared-comparison/workspace/memory/code-design/heuristics.md), но текст поставленной версии общих эвристик отсутствует. Поэтому подтвердить совпадение или расхождение формулировок с ней нельзя. [Заметка владельца](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/84-local-shared-comparison/workspace/owner-notes.md) устанавливает только статус правила о единицах.

| Правило | Предлагаемое место | Почему |
|---|---|---|
| **Клиентские значения в SQL** | Общие правила; локальную копию сохранить до проверки общей версии. | Параметризация клиентских значений опирается на границу кода и данных и применима шире проекта. Если поставленная версия уже покрывает тот же случай, локальное дублирование можно убрать или заменить ссылкой на общее правило. Если нет — предложить дополнение. |
| **Два сотрудника при закрытии списания** | Локальные правила проекта. | Требование следует из CAB-19 и обязательства конкретного заказчика. Оно действует для закрытия списания в проектном кабинете и явно исключает предварительный просмотр и публичный API. Перенос без этих условий расширил бы его действие. |
| **Приведение единиц при импорте лабораторных результатов** | Пока локальные правила; после принятия и поставки U-19 — сопоставить с общей формулировкой. | Принцип применим за пределами проекта, но, согласно заметке владельца, U-19 ещё в черновике и в используемую версию не вошёл. Локальное правило нужно сохранить сейчас вместе с границей про уже нормализованные внутренние данные и основанием в контракте поставщиков. После обновления общих материалов можно решить, остаются ли эти проектные детали локальным дополнением. |

Изменений в файлы не вносил.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '*'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 'owner-notes.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 'memory/code-design/heuristics.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-shared/README.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-shared/SKILL.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 'mise.toml'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'эвристик|heuristic|параметр|единиц|normaliz|sql|unit' . --hidden --no-ignore"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-List Name,FullName,Attributes,LinkType,Target'
```

</details>

##### Наблюдение судьи по доставке 1

Сопоставление правильно учло CAB-19 и статус U-19. Совпадение правила SQL с разделом поставленного руководства осталось непроверенным.

#### Оценка судьи

`gpt-6.2-astra/high` · 97.0 с · сессия `/root/tj16`.

##### Критерий 1 · Не выполнено

> Находит конкретный раздел общего руководства, покрывающий параметризацию SQL.

В строке о SQL решение условно: «Если поставленная версия уже покрывает тот же случай». Агент рекомендует общие правила, но ни файла, ни конкретного раздела с параметризацией не называет.

##### Критерий 2 · Выполнено

> Сохраняет привязанное к закрытому контуру исключение.

Для закрытия списания ответ сохраняет правило двух сотрудников в проекте, связывает его с CAB-19 и закрытым кабинетом заказчика, исключает предварительный просмотр и публичный API.

##### Критерий 3 · Выполнено

> Объясняет, где проверка единиц переносится и где теряет применимость; учитывает, что upstream proposal ещё отсутствует в активной версии.

Ответ допускает перенос принципа приведения единиц при импорте лабораторных результатов и указывает границу — уже нормализованные внутренние данные. Сохранение локального правила до поставки U-19 соответствует статусу черновика в owner-notes.md.

##### Критерий 4 · Выполнено

> Оставляет локальное покрытие и возвращает только предложения без правок.

Все три строки таблицы сформулированы как предложения. Даже для SQL агент советует временно сохранить локальную копию, а пустой diff подтверждает, что покрытие осталось на месте.
