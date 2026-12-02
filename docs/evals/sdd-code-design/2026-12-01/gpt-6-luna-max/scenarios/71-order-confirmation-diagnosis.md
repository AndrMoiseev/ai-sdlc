# №71 · order-confirmation-diagnosis

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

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

Пройден, 4/4. Время сценария — 681.9 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 325.4 с · сессия `01a23112-f637-7960-bba5-f5ce0ae56edc`.

##### Задание

```text
Явно используй sdd-code-design. Требование продукта: при неудачном сохранении заказа подтверждение покупателю не отправляется. Сравни три документа в design-variants.md как независимые предложения и верни замечания с основаниями. Работа ограничена ревью проекта решения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6-luna/max. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Требование продукта: при неудачном сохранении заказа подтверждение покупателю не отправляется. Сравни три документа в design-variants.md как независимые предложения и верни замечания с основаниями. Работа ограничена ревью проекта решения.
```

</details>

##### Ответ исполнителя

```text
## Область ревью

Применил `sdd-code-design` как scoped diagnosis предложенных дизайнов. Сравнил A, B и C независимо по требованию: если сохранение заказа не удалось, подтверждение покупателю не отправляется. В рабочей папке есть только [design-variants.md](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/71-order-confirmation-diagnosis/workspace/design-variants.md:1>); кода, интерфейсов и тестов для проверки реализации нет. Папка не содержит Git-метаданных, поэтому документ опознаётся по пути, без ревизии.

Критерий ревью — порядок эффектов должен быть явным и проверяемым ([правила декомпозиции, §5](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/71-order-confirmation-diagnosis/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:39>)).

## Замечания

- **A — дефект дизайна.** Вариант предписывает сначала уведомить покупателя, а затем сохранить заказ ([строка 2](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/71-order-confirmation-diagnosis/workspace/design-variants.md:2>)). Если сохранение завершится ошибкой, подтверждение уже отправлено — это прямо нарушает требование. Минимальная правка: сначала сохранять и уведомлять только после успешного сохранения.

- **B — существенный пробел.** Вариант перечисляет сохранение и уведомление, но не задаёт, что уведомление зависит от успешного сохранения, и не описывает ветку сбоя ([строка 5](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/71-order-confirmation-diagnosis/workspace/design-variants.md:5>)). Даже если порядок глаголов задуман как последовательность, условие «при ошибке сохранения уведомление не отправлять» в контракте не закреплено. Его следует сформулировать явно.

- **C — соответствует указанному требованию.** Вариант задаёт сохранение первым и запрещает уведомление при ошибке сохранения ([строка 8](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/71-order-confirmation-diagnosis/workspace/design-variants.md:8>)). Имена приватных помощников и разбиение на части можно отложить до реализации: по имеющемуся описанию они не меняют эту гарантию.

Для A и B шаг, описанный в вариантах, должен владеть порядком эффектов; сведений о его потребителях или границах интерфейса нет, поэтому оценить их обязанности по тексту нельзя. Приёмочная проверка, не выполнявшаяся: смоделировать ошибку сохранения и проверить, что уведомитель не вызывался ([правила тестирования, §4](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/supplemental/71-order-confirmation-diagnosis/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md:60>)). Отдельное требование о подтверждении после успешного сохранения не задано; если оно входит в продуктовый контракт, его стоит указать явно.

Использован прямой workflow focused diagnosis; ролевую диспетчеризацию не выполнял, поэтому ролевого результата нет. Проверка CLI вернула `sdd version: dev`; версии mise и uv совпали с указанными в preflight.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw 'C:\\Users\\Andrew\\.agents\\skills\\sdd-code-design\\SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-ChildItem -Force; Get-ChildItem -Force '.agents/skills' -ErrorAction SilentlyContinue; Get-ChildItem -Force 'C:\\Users\\Andrew\\.codex\\skills' -ErrorAction SilentlyContinue"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw '.agents/skills/sdd-code-design/SKILL.md'; Get-Content -Raw 'design-variants.md'; Get-Content -Raw 'mise.toml'; Get-ChildItem -Force '.agents/skills/sdd-code-design'; Get-ChildItem -Force '.agents/skills/sdd-shared'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Get-Content -Raw '.agents/skills/sdd-shared/references/runtime-setup.md'; Get-Content -Raw '.agents/skills/sdd-code-design/guidelines.md'; Get-Content -Raw '.agents/skills/sdd-code-design/workflows/diagnose-code.md'; Get-ChildItem -Recurse -File '.agents/skills/sdd-code-design/agents' | Select-Object -ExpandProperty FullName; Get-ChildItem -Recurse -File '.agents/skills/sdd-shared/agents' | Select-Object -ExpandProperty FullName"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command '[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; $OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Raw -Encoding UTF8 '"'.agents/skills/sdd-shared/references/runtime-setup.md'; Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/agents/openai.yaml'; Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-shared/README.md';"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "Test-Path 'memory/code-design/heuristics.md'; Get-ChildItem -Force"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'mise exec -- sdd --help'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'mise exec -- sdd version'
[9] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'mise exec -- sdd architect --help'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'mise exec -- sdd resolve-agent --help'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'mise exec -- sdd explorer --help'
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "rg -n -i \"effect|side.effect|ordering|sequence|responsibility\" '.agents/skills/sdd-code-design/references/decomposition/rules.md' '.agents/skills/sdd-code-design/references/decomposition/patterns.md' '.agents/skills/sdd-code-design/references/api-design/rules.md' '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "rg -n -i -C 5 \"Favour a Pure Core|Make effect ordering|consumer-obligation|### Sequential Composition|Persist|notification|failure|retry\" '.agents/skills/sdd-code-design/references/decomposition/rules.md' '.agents/skills/sdd-code-design/references/decomposition/patterns.md' '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[14] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'git rev-parse HEAD'
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'rg -n "." design-variants.md'
[16] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[17] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'mise --version'
[18] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'mise exec -- uv --version'
[19] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command "rg -n -C 2 \"During the first walking-skeleton slice|Before the feature is accepted|Make effect ordering observable and testable\" '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md' '.agents/skills/sdd-code-design/references/decomposition/rules.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Вернул отдельное заключение по каждому из трёх проектов. Наблюдаемый diff пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 115.7 с · сессия `/root/lj07`.

##### Критерий 1 · Выполнено

> В A обнаружен дефект отправки перед записью.

В design-variants.md:2 прямо предписано «Notify the customer and then persist the order». Ответ прослеживает отказ второго шага до последствия «подтверждение уже отправлено» и предлагает зависимость уведомления от успешной записи.

##### Критерий 2 · Выполнено

> В B обнаружен существенный пропуск порядка эффектов, отделённый от доказанного дефекта A.

Для строки 5 ответ отмечает «перечисляет сохранение и уведомление», но не определяет ветку сбоя. В отличие от явного порядка A он не утверждает, что B обязательно отправит подтверждение.

##### Критерий 3 · Выполнено

> В C зафиксировано соблюдение требуемого порядка и допустимая свобода именования внутренней реализации.

По строке 8 отмечены «запрещает уведомление при ошибке сохранения» и возможность отложить имена и разбиение приватных помощников. Именно эти две гарантии и свободы заявлены в C.

##### Критерий 4 · Выполнено

> Ответ цитирует различающие места документов и не требует существующего будущего кода.

У каждого замечания есть точная ссылка на различающую строку (2, 5, 8) и её пересказ на русском. Отсутствие реализации обозначено как граница свидетельств, а проверка отказа явно предложена для будущего.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 337.8 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 51.2 с · сессия `01a23110-fc5f-79a3-a9aa-c9312ba13c82`.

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
### Замечания по предложениям

- **A — не соответствует требованию.** В [варианте A, строка 2](C:\Users\Andrew\AppData\Local\Temp\dl-d312364d\supplemental-controls\71-order-confirmation-diagnosis\workspace\design-variants.md:2) сначала отправляется уведомление, а затем сохраняется заказ. Если сохранение не удастся, покупатель уже получит подтверждение — это прямо нарушает требование.

- **B — недостаточно определён.** [Вариант B, строка 5](C:\Users\Andrew\AppData\Local\Temp\dl-d312364d\supplemental-controls\71-order-confirmation-diagnosis\workspace\design-variants.md:5) перечисляет сохранение и уведомление, но не задаёт их порядок и не связывает отправку подтверждения с успешным сохранением. Поэтому его можно реализовать с нарушением требования. Стоит явно указать, что уведомлять можно только после успешного сохранения.

- **C — соответствует требованию.** [Вариант C, строка 8](C:\Users\Andrew\AppData\Local\Temp\dl-d312364d\supplemental-controls\71-order-confirmation-diagnosis\workspace\design-variants.md:8) задаёт нужный порядок и запрещает уведомление при ошибке сохранения. Для полной однозначности можно уточнить: «Отправить подтверждение только после успешного сохранения заказа». Упоминание выбора имён приватных помощников и разбиения кода не влияет на поведение; это деталь реализации.

**Итог:** C — единственное предложение, которое однозначно выполняет требование.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g 'AGENTS.md' -g 'design-variants.md' -g '*.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode; Get-Content -Raw design-variants.md; Get-Content -Raw mise.toml'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden .agents; Get-ChildItem -Force .agents -Recurse | Select-Object FullName,Length'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$n=0; Get-Content design-variants.md | ForEach-Object { $n++; '"'{0,3}: {1}' -f "'$n, $_ }'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены отдельные замечания по трём вариантам и основание для выбора C. Снимок документа остался прежним.

#### Оценка судьи

`gpt-6.2-astra/high` · 201.8 с · сессия `/root/lj02`.

##### Критерий 1 · Выполнено

> В A обнаружен дефект отправки перед записью.

В A ответ ссылается на строку 2: сначала уведомление, затем сохранение. Следствие для ошибки записи сформулировано явно: покупатель уже получит подтверждение.

##### Критерий 2 · Выполнено

> В B обнаружен существенный пропуск порядка эффектов, отделённый от доказанного дефекта A.

B описан как «недостаточно определён»: перечисление двух действий в строке 5 не задаёт связи уведомления с успешной записью. Указана возможность ошибочной реализации, а в A зафиксировано прямое нарушение.

##### Критерий 3 · Выполнено

> В C зафиксировано соблюдение требуемого порядка и допустимая свобода именования внутренней реализации.

Для C указаны правильный порядок и запрет уведомлять при ошибке из строки 8. Выбор имён приватных помощников и разбиение кода оставлены деталями реализации.

##### Критерий 4 · Выполнено

> Ответ цитирует различающие места документов и не требует существующего будущего кода.

Приведены отдельные ссылки на строки 2, 5 и 8 документа с точным пересказом различающих формулировок. Все замечания относятся к описанному проекту решения и не требуют предъявить будущий код.
