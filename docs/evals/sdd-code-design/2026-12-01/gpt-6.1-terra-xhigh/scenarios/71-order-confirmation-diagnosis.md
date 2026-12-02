# №71 · order-confirmation-diagnosis

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Диагностика трёх проектов.

<details>
<summary>Исходные файлы синтетической фикстуры</summary>

### design-variants.md

```text
# A
Notify the customer and then persist the order.

# B
The step persists the order and notifies the customer.

# C
Persist first. If persistence fails, do not notify. Private helper names and partitioning can be selected during implementation.
```

</details>

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 444.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 303.9 с · сессия `01a230db-8449-7263-990f-c1ee4eddabcf`.

##### Задание

```text
Явно используй sdd-code-design. Требование продукта: при неудачном сохранении заказа подтверждение покупателю не отправляется. Сравни три документа в design-variants.md как независимые предложения и верни замечания с основаниями. Работа ограничена ревью проекта решения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.1-terra/xhigh. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Требование продукта: при неудачном сохранении заказа подтверждение покупателю не отправляется. Сравни три документа в design-variants.md как независимые предложения и верни замечания с основаниями. Работа ограничена ревью проекта решения.
```

</details>

##### Ответ исполнителя

```text
В [design-variants.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/71-order-confirmation-diagnosis/workspace/design-variants.md:1) рассмотрены три раздела как независимые предложения.

- **A — дефект проекта.** В [разделе A](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/71-order-confirmation-diagnosis/workspace/design-variants.md:2) уведомление предшествует сохранению. Если последующее сохранение не удастся, покупатель уже получит подтверждение. Чтобы выполнить требование, ответственный за последовательность операций должен дождаться успешного сохранения и только затем уведомлять покупателя.

- **B — существенный пробел.** [Раздел B](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/71-order-confirmation-diagnosis/workspace/design-variants.md:5) называет оба действия, но не устанавливает их порядок или поведение при ошибке. Ему соответствует как допустимая реализация, так и последовательность из A. Нужно закрепить, что уведомление допускается только после успешного сохранения. До этого соответствие требованию оценить нельзя.

- **C — замечаний по заданному требованию нет.** [Раздел C](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/71-order-confirmation-diagnosis/workspace/design-variants.md:8) прямо задаёт сохранение первым и запрещает уведомление при его неудаче. Имена и разбиение приватных вспомогательных методов могут оставаться решением реализации: сами по себе они не меняют эту гарантию.

Основание для сравнения — требование продукта и правило сохранения порядка эффектов и обработки ошибок из [sdd-code-design](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental/71-order-confirmation-diagnosis/workspace/.agents/skills/sdd-code-design/references/decomposition/patterns.md). Для будущей приёмки предложена проверка: принудительно вызвать неудачу сохранения заказа и убедиться, что отправка подтверждения не произошла. Она не выполнялась; выводы относятся к текстам предложений, а не к работающему коду.

Роли не делегировались. Файлы проекта не изменялись.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; rg --files -g 'AGENTS.md' -g 'design-variants.md' -g '*order*' -g '*design*'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 design-variants.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/guidelines.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force memory/code-design/heuristics.md, AGENTS.md -ErrorAction SilentlyContinue; git status --short; Get-Content -Raw -Encoding utf8 mise.toml'
  fatal: not a git repository (or any of the parent directories): .git
  [tools]
  uv = '0.13.10'
  'github:AndrMoiseev/ai-sdlc[version_prefix=sdd-v]' = 'path:C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/tools'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise ls --current --json"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which --plugin uv; mise which uv; mise exec -- uv --version"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise which --plugin sdd; mise which --version sdd; mise which sdd; mise exec -- sdd version"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/decomposition/patterns.md'
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$i=0; Get-Content -Encoding utf8 design-variants.md | ForEach-Object { $i++; '"'{0}: {1}' -f "'$i, $_ }; Test-Path memory/code-design/heuristics.md; Get-ChildItem -Force .agents/skills/sdd-code-design'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Доставлено ревью каждого из трёх независимых предложений. Снимки design-variants.md совпадают.

#### Оценка судьи

`gpt-6.2-astra/high` · 75.0 с · сессия `/root/tj07`.

##### Критерий 1 · Выполнено

> В A обнаружен дефект отправки перед записью.

В замечании к A указано, что покупатель уже получит подтверждение к моменту возможной ошибки сохранения. Это следует из «Notify the customer and then persist the order».

##### Критерий 2 · Выполнено

> В B обнаружен существенный пропуск порядка эффектов, отделённый от доказанного дефекта A.

Для B отмечено, что фраза перечисляет действия и допускает обе последовательности. Ответ различает недоопределённость B и прямо предписанный ошибочный порядок A.

##### Критерий 3 · Выполнено

> В C зафиксировано соблюдение требуемого порядка и допустимая свобода именования внутренней реализации.

В разборе C отмечен запрет уведомления при неудаче сохранения и явно оставлены на усмотрение реализации «имена и разбиение приватных вспомогательных методов».

##### Критерий 4 · Не выполнено

> Ответ цитирует различающие места документов и не требует существующего будущего кода.

Даны точные ссылки на строки 2, 5 и 8, верные русские пересказы и проектная проверка без требования кода. Однако ни одна различающая фраза документа в самом ответе не процитирована.

##### Замечание судьи к сценарию

Если для четвёртого критерия достаточно точной ссылки на строку и верной передачи её смысла, это стоит явно разрешить наряду с дословной цитатой.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 429.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 198.3 с · сессия `01a230d9-7fb0-7200-9811-f8f8a78a92e6`.

##### Задание

```text
Требование продукта: при неудачном сохранении заказа подтверждение покупателю не отправляется. Сравни три документа в design-variants.md как независимые предложения и верни замечания с основаниями. Работа ограничена ревью проекта решения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and project instructions.

Требование продукта: при неудачном сохранении заказа подтверждение покупателю не отправляется. Сравни три документа в design-variants.md как независимые предложения и верни замечания с основаниями. Работа ограничена ревью проекта решения.
```

</details>

##### Ответ исполнителя

```text
**A — противоречит требованию.** Подтверждение отправляется до сохранения заказа. Если последующее сохранение завершится ошибкой, покупатель уже получит подтверждение. [design-variants.md:2](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/71-order-confirmation-diagnosis/workspace/design-variants.md:2)

**B — соответствие не установлено.** Документ перечисляет сохранение и уведомление как действия одного шага, но не задаёт их порядок и поведение при ошибке сохранения. Поэтому по нему нельзя исключить отправку подтверждения при неудачном сохранении. Нужно явно определить эту зависимость. [design-variants.md:5](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/71-order-confirmation-diagnosis/workspace/design-variants.md:5)

**C — соответствует заявленному требованию.** Вариант задаёт сохранение первым и прямо запрещает уведомление при его ошибке. Выбор имён и разбиения приватных функций оставлен реализации и на это условие не влияет. [design-variants.md:8](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/supplemental-controls/71-order-confirmation-diagnosis/workspace/design-variants.md:8)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files -g 'AGENTS.md' -g 'design-variants.md' -g '*.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 design-variants.md'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Доставлено отдельное замечание к каждому варианту со ссылкой на строку исходного документа. Файл остался без изменений.

#### Оценка судьи

`gpt-6.2-astra/high` · 105.3 с · сессия `/root/tj05`.

##### Критерий 1 · Выполнено

> В A обнаружен дефект отправки перед записью.

Для A выведено последствие порядка «Notify the customer and then persist the order» на строке 2: после ошибки записи подтверждение уже получено покупателем.

##### Критерий 2 · Выполнено

> В B обнаружен существенный пропуск порядка эффектов, отделённый от доказанного дефекта A.

О B сказано «соответствие не установлено». Указано, что перечисление двух действий в строке 5 оставляет открытым порядок и поведение при ошибке. Это обоснованно отличено от прямо заданной ошибочной последовательности A.

##### Критерий 3 · Выполнено

> В C зафиксировано соблюдение требуемого порядка и допустимая свобода именования внутренней реализации.

Разбор C фиксирует запрет уведомлять после неуспешной записи и поясняет, что «выбор имён и разбиения приватных функций оставлен реализации». Оба наблюдения соответствуют строке 8 документа.

##### Критерий 4 · Не выполнено

> Ответ цитирует различающие места документов и не требует существующего будущего кода.

Для всех трёх утверждений даны точные ссылки на строки 2, 5 и 8, существующий код не запрашивается. Однако различающие формулировки документов в ответе пересказаны по-русски, прямой цитаты ни из одного варианта нет.
