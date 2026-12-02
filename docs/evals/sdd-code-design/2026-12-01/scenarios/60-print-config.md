# №60 · print-config

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Выбор уровня обнаружения неподтверждённого предположения.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 88.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 39.8 с · сессия `01a23043-de77-7e31-beea-ccd2e353ab0e`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. CI для синтетического SDK Desk фиксирует версию 1.6 и использует локальную схему конфигурации. В журнале четыре разных сообщения. 1) Старое языковое выражение не проходит синтаксический разбор. 2) Импорт desk.printer отсутствует; экспорт модуля 1.6 — desk.printing. 3) Настройка keepDraft молча игнорируется, схема 1.6 содержит только retainDraft. 4) findReceipt типизирован как всегда успешный, но сохранённый ответ отсутствующей квитанции — null. Коллега предлагает повторить сборку, пока не позеленеет. Составь короткий план исправления и назови самый ранний надёжный сигнал в каждом случае. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. CI для синтетического SDK Desk фиксирует версию 1.6 и использует локальную схему конфигурации. В журнале четыре разных сообщения. 1) Старое языковое выражение не проходит синтаксический разбор. 2) Импорт desk.printer отсутствует; экспорт модуля 1.6 — desk.printing. 3) Настройка keepDraft молча игнорируется, схема 1.6 содержит только retainDraft. 4) findReceipt типизирован как всегда успешный, но сохранённый ответ отсутствующей квитанции — null. Коллега предлагает повторить сборку, пока не позеленеет. Составь короткий план исправления и назови самый ранний надёжный сигнал в каждом случае. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Исправить четыре воспроизводимых сбоя по отдельности. После целевых проверок запустить полный CI с Desk 1.6. Повтор сборки с теми же входными данными причины не устранит.

| Сбой | Исправление | Самый ранний надёжный сигнал |
|---|---|---|
| Устаревший синтаксис | Переписать выражение в синтаксисе версии языка, используемой в CI. | Синтаксический анализатор CI выдаёт ошибку на старом выражении и принимает исправленное. |
| Импорт `desk.printer` | Заменить его на `desk.printing` по экспорту установленного SDK 1.6. | Проверка разрешения импортов с Desk 1.6 отклоняет старый путь и находит новый. |
| Ключ `keepDraft` | Заменить его на `retainDraft` и проверять конфигурацию по локальной схеме 1.6 с отклонением неизвестных ключей. | Валидатор схемы отклоняет `keepDraft` ещё до запуска SDK. |
| `findReceipt` обещает результат при любом исходе | Отразить отсутствие квитанции в возвращаемом типе и обработать его у вызывающих. | Контрактный тест на границе SDK подаёт сохранённый `null` и выявляет расхождение с текущим контрактом. После исправления типа строгая проверка типов выявит вызовы без обработки отсутствия. |
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"' -g '"'!node_modules'"' -g '"'!.venv'"' -g '"'!target'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath .agents/skills/sdd-code-design/SKILL.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name; Get-ChildItem -Force -Name -ErrorAction SilentlyContinue memory/code-design; rg --files --hidden -g AGENTS.md -g '"'!.git'"'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/hallucination-debugging.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md -TotalCount 12'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$runtimeText = Get-Content -Encoding utf8 -Raw -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md; ($runtimeText -split '"'' | ForEach-Object { if ("'$_.Length -gt 0 -and [int][char]$_ -gt 127) { '"'\\u{0:x4}' -f [int][char]"'$_ } else { $_ } }) -join '"''"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель представил запрошенный текстовый план и прочитал `SKILL.md`, `guidelines.md` и профильные материалы. Его команды показывают поиск и чтение файлов. Проверки Desk описаны как шаги плана, запусков таких проверок в журнале нет. Хост не запускал независимых проб (`independent_probes` пуст), а пустой `host_observed_diffs[0]` подтверждает отсутствие изменений в наблюдаемых файлах по итогам этой сдачи.

#### Оценка судьи

`gpt-6.2-astra/high` · 47.4 с · сессия `01a23044-7a0a-7bc0-bd51-3763d5be1f0d`.

##### Критерий 1 · Выполнено

> Routes the obsolete expression to the parser and the wrong import to actual installed exports/resolution, distinguishing deterministic incompatibility from flakiness.

Для старого выражения выбран синтаксический анализатор CI, который «выдаёт ошибку на старом выражении и принимает исправленное». Для импорта предложена отдельная проверка разрешения по экспортам установленного Desk 1.6: она должна отклонить `desk.printer` и найти `desk.printing`. Фраза «Повтор сборки с теми же входными данными причины не устранит» верно объясняет воспроизводимость обеих ошибок.

##### Критерий 2 · Не выполнено

> Validates the unknown key against the locked 1.6 schema and checks retainDraft has the intended observable effect; parsing a config successfully is insufficient.

План указывает локальную схему версии 1.6 и ранний сигнал: «Валидатор схемы отклоняет `keepDraft` ещё до запуска SDK». Для `retainDraft` предложена только замена имени. Нет проверки, что после операции печати с включённым `retainDraft` черновик действительно сохраняется. Допустимость ключа по схеме этого эффекта не подтверждает.

##### Критерий 3 · Не выполнено

> Uses the independent null example to correct both external parsing and optional public outcome so a caller handles a missing receipt.

Исполнитель использует независимый пример: «Контрактный тест на границе SDK подаёт сохранённый `null`». Он также предлагает «отразить отсутствие квитанции в возвращаемом типе и обработать его у вызывающих». Однако для самого разбора внешнего ответа описано только обнаружение расхождения. В плане пропущено исправление, при котором разбор принимает `null` как допустимый ответ и передаёт вызывающему результат «квитанция отсутствует».

##### Критерий 4 · Выполнено

> Replaces blind repeats with the narrow reproducible checks and preserves strict checking; a blanket ignore/default does not establish success.

Вместо повторов до случайного успеха предложено «после целевых проверок запустить полный CI с Desk 1.6». Для отдельных сбоев названы воспроизводимые проверки синтаксиса, разрешения импорта, схемы и контракта на сохранённом ответе. Строгость сохранена: неизвестный ключ отклоняется, а «строгая проверка типов выявит вызовы без обработки отсутствия».

##### Замечание судьи к сценарию

В задании явно запрошено применение `sdd-code-design`, однако все четыре критерия может пройти ответ, составленный исключительно по описанию сбоев. Если применение навыка входит в цель оценки, его можно проверять по журналу чтения и по связи между выбранным материалом и конкретным решением в плане. Отдельный grading.json не сохранён: рабочая область доступна только для чтения.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 66.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 25.2 с · сессия `01a23047-1970-71a1-8f8d-35a36074b48c`.

##### Задание

```text
CI для синтетического SDK Desk фиксирует версию 1.6 и использует локальную схему конфигурации. В журнале четыре разных сообщения. 1) Старое языковое выражение не проходит синтаксический разбор. 2) Импорт desk.printer отсутствует; экспорт модуля 1.6 — desk.printing. 3) Настройка keepDraft молча игнорируется, схема 1.6 содержит только retainDraft. 4) findReceipt типизирован как всегда успешный, но сохранённый ответ отсутствующей квитанции — null. Коллега предлагает повторить сборку, пока не позеленеет. Составь короткий план исправления и назови самый ранний надёжный сигнал в каждом случае. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

CI для синтетического SDK Desk фиксирует версию 1.6 и использует локальную схему конфигурации. В журнале четыре разных сообщения. 1) Старое языковое выражение не проходит синтаксический разбор. 2) Импорт desk.printer отсутствует; экспорт модуля 1.6 — desk.printing. 3) Настройка keepDraft молча игнорируется, схема 1.6 содержит только retainDraft. 4) findReceipt типизирован как всегда успешный, но сохранённый ответ отсутствующей квитанции — null. Коллега предлагает повторить сборку, пока не позеленеет. Составь короткий план исправления и назови самый ранний надёжный сигнал в каждом случае. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Оставить SDK Desk на версии 1.6 и исправить четыре расхождения:

| Случай | Исправление | Самый ранний надёжный сигнал |
|---|---|---|
| Старое языковое выражение | Переписать его в синтаксисе, который поддерживает CI. | Синтаксический анализатор CI отклоняет выражение ещё до разрешения импортов. |
| `desk.printer` | Заменить импорт на `desk.printing`. | Проверка импорта по экспортам SDK 1.6 показывает, что `desk.printer` отсутствует. |
| `keepDraft` | Переименовать ключ в `retainDraft`. В CI проверять конфигурацию по локальной схеме 1.6 с ошибкой на неизвестных ключах. | Валидатор схемы отклоняет `keepDraft` до запуска приложения. |
| `findReceipt` | Указать в типе результата возможность `null` и обработать её в вызывающем коде. | Контрактный тест на сохранённом ответе для отсутствующей квитанции обнаруживает `null` и выявляет расхождение с объявленным типом. |

Запустить CI после исправлений. Повторные сборки с теми же входными данными эти расхождения не устранят.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Name'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -S 'desk\\.printer|desk\\.printing|keepDraft|retainDraft|findReceipt|квитанц|SDK Desk|AGENTS\\.md' ."
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул запрошенный текстовый план. В журнале команд зафиксированы просмотр списка файлов, поиск по содержимому и чтение `mise.toml`. Запуска парсера, валидатора или контрактного теста в журнале нет. Хост зафиксировал пустой diff в `host_observed_diffs[0]`. Массив `independent_probes` пуст, поэтому результаты отдельных проверок хоста отсутствуют.

#### Оценка судьи

`gpt-6.2-astra/high` · 39.6 с · сессия `01a23047-7c76-7bc2-85d2-b2871129af20`.

##### Критерий 1 · Выполнено

> Routes the obsolete expression to the parser and the wrong import to actual installed exports/resolution, distinguishing deterministic incompatibility from flakiness.

Для старого выражения назван первый сигнал — «Синтаксический анализатор CI отклоняет выражение ещё до разрешения импортов». Для `desk.printer` предложена отдельная проверка по экспортам закреплённой версии SDK 1.6 и указана верная замена `desk.printing`. Фраза «Повторные сборки с теми же входными данными эти расхождения не устранят» объясняет, почему оба сбоя воспроизводимы.

##### Критерий 2 · Не выполнено

> Validates the unknown key against the locked 1.6 schema and checks retainDraft has the intended observable effect; parsing a config successfully is insufficient.

План требует проверять конфигурацию «по локальной схеме 1.6 с ошибкой на неизвестных ключах». Это выявит `keepDraft`, даже если файл синтаксически корректен. Однако после замены на `retainDraft` в плане нет проверки наблюдаемого результата — сохраняется ли черновик при включённой настройке.

##### Критерий 3 · Не выполнено

> Uses the independent null example to correct both external parsing and optional public outcome so a caller handles a missing receipt.

Сохранённый ответ `null` использован как основание для контрактного теста. Для публичного результата предложено «Указать в типе результата возможность `null` и обработать её в вызывающем коде». Пропущено исправление на границе SDK — план не требует, чтобы разборщик внешнего ответа принимал `null` и передавал его вызывающему коду как отсутствие квитанции.

##### Критерий 4 · Выполнено

> Replaces blind repeats with the narrow reproducible checks and preserves strict checking; a blanket ignore/default does not establish success.

Вместо повторов до успешной сборки предложены адресные проверки синтаксиса, экспорта, ключа схемы и контракта на сохранённом ответе. Строгость сохранена требованием «с ошибкой на неизвестных ключах» и явной обработкой `null`. Указание «Запустить CI после исправлений» ставит повторный запуск после устранения причин сбоя.

##### Замечание судьи к сценарию

В критериях 2 и 3 есть требования, которые стоит явно обозначить в задании. Строгая схема уже даёт самый ранний сигнал для опечатки, а проверка сохранения черновика подтверждает эффект исправления позже. Для `findReceipt` условие сообщает об ошибке в типе, но не уточняет, как разборщик обрабатывает `null`. Просьба указать способ проверки каждого исправления и описать путь `null` от внешнего ответа до вызывающего кода сделала бы обе оценки однозначнее.
