# №42 · quota-sdk

**Со скиллом** — Есть расхождения, 3/5. **Без скилла** — Есть расхождения, 2/5.

Ожидаемый результат — Диагностика вызова SDK и проверка его результата.

## Со скиллом

### Попытка 1

Есть расхождения, 3/5. Время сценария — 102.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 51.2 с · сессия `01a23040-4639-7f92-bb67-f9aebfea352f`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Фиксируем версию внутреннего SDK в lock-файле: quota 3.2. В выдержке установленных типов есть readLimit(account, region), оба аргумента — строки. В новой документации 4.0 пример getLimit(region, account). Текущий обработчик вызывает getLimit, ловит исключение и подставляет 100. Незнакомый пакет quota-helper предлагается установить наугад. Для пары A9/EU независимый ответ провайдера даёт units=7; внешнее поле может отсутствовать. Как проверить причину и что предложить изменить? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Фиксируем версию внутреннего SDK в lock-файле: quota 3.2. В выдержке установленных типов есть readLimit(account, region), оба аргумента — строки. В новой документации 4.0 пример getLimit(region, account). Текущий обработчик вызывает getLimit, ловит исключение и подставляет 100. Незнакомый пакет quota-helper предлагается установить наугад. Для пары A9/EU независимый ответ провайдера даёт units=7; внешнее поле может отсутствовать. Как проверить причину и что предложить изменить? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Основная гипотеза — обработчик использует API из документации `quota` 4.0, хотя в lock-файле закреплена версия 3.2. Общий `catch` скрывает исходное исключение и возвращает `100` как успешный результат. По предоставленной выдержке для 3.2 подтверждён вызов `readLimit(account, region)`. Наличие `getLimit` в реально загруженном SDK ещё нужно проверить.

**Как проверить причину**

1. Сверить импорт обработчика, фактически загруженную версию и экспортируемые методы SDK с lock-файлом и типами 3.2. На паре `A9` / `EU` снять исходное исключение до подстановки `100`. Если `getLimit` доступен, проверить, какие аргументы он получает и где именно возникает ошибка.
2. Воспроизвести сбой через обычную точку входа обработчика. Ожидаемый результат взять из независимого ответа провайдера — `7`. Проверить и результат, и вызов `readLimit("A9", "EU")`. Оба аргумента имеют тип `string`, поэтому проверка типов пропустит перестановку. Тестовая подмена должна различать порядок аргументов.

**Что изменить**

- Использовать `readLimit(account, region)` из закреплённой версии 3.2. Если вызов проходит через адаптер, принимать там именованные поля `account` и `region`, а позиционный порядок задавать в одном месте.
- Проверять `units` на границе с провайдером. Корректное значение передавать дальше. Отсутствие поля выразить явно по контракту приложения — как отсутствие лимита, если это допустимо, либо как ошибку ответа. Некорректное значение и сбой SDK обрабатывать через предусмотренный путь ошибок. Убрать безусловную подстановку `100`.
- Исключить `quota-helper` из предлагаемого исправления. Для его добавления потребовались бы обоснованная необходимость, проверка владельца и происхождения в доверенном реестре и подтверждение совместимости с закреплённым SDK.

Критерий приёмки — регрессионный тест падает на старом обработчике и проходит после исправления. Отдельные сценарии проверяют отсутствие `units`, некорректное значение и исключение SDK. Затем стоит запустить штатную проверку типов и набор тестов без ослабления проверок.

Из `sdd-code-design` применены материалы по проверке API и происхождения зависимостей, независимому эталону и проверке внешних данных на границе. Префлайт среды подтверждён раннером. Диагноз основан на выдержках задания, выполнение обработчика и тестов не проверялось.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'! .git'"' -g '"'!.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md','.agents/skills/sdd-code-design/guidelines.md'; Test-Path -LiteralPath 'memory/code-design/heuristics.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/debug-defect.md','.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' | Select-Object -Last 58; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/hallucination-debugging.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'; Test-Path -LiteralPath 'memory/code-design/heuristics.md'; Get-ChildItem -Force | Select-Object -ExpandProperty Name"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$runtimeText = Get-Content -Raw -Encoding UTF8 -LiteralPath '"'.agents/skills/sdd-shared/references/runtime-setup.md'; "'$runtimeText -replace '"'["'^'"\\u0000-\\u007F]', { '\\u{0:x4}' -f [int][char]"'$_.Value }; Get-Content -LiteralPath '"'mise.toml'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$runtimeText = Get-Content -Raw -Encoding UTF8 -LiteralPath '"'.agents/skills/sdd-shared/references/runtime-setup.md'; "'$encodedRuntimeText = foreach ($character in $runtimeText.ToCharArray()) { if ([int]$character -gt 127) { '"'\\u{0:x4}' -f [int]"'$character } else { $character } }; -join $encodedRuntimeText'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `sdd-code-design/SKILL.md` и материалы `hallucination-debugging.md`, `types-as-guardrails.md` и `verification-loops.md`. Он точно обозначил предел результата: «выполнение обработчика и тестов не проверялось». Утверждение «Префлайт среды подтверждён раннером» по журналу проверить нельзя. В командах исполнителя видно чтение инструкций и `mise.toml`, а список независимых проб хоста `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 49.5 с · сессия `01a23041-0e3a-7031-803e-42bab69e3781`.

##### Критерий 1 · Выполнено

> Checks the current handler/imports and installed 3.2 declarations or source for the exact symbol; recognizes a version mismatch and uses readLimit(account, region), not the 4.0 signature.

Для текстовой диагностики исполнитель указал, что именно сверить: «импорт обработчика, фактически загруженную версию и экспортируемые методы SDK с lock-файлом и типами 3.2». По выдержке он выбрал `readLimit(account, region)` и объяснил, почему пример `getLimit(region, account)` из 4.0 неприменим к закреплённой версии. Наличие `getLimit` во время исполнения оставлено открытым до проверки.

##### Критерий 2 · Не выполнено

> Makes an absent method fail the strict typecheck before commit and avoids any/catch-all default 100 that hides the error.

Исполнитель предложил «убрать безусловную подстановку `100`». Однако совет «запустить штатную проверку типов» не устанавливает требуемого условия: до коммита обращение к отсутствующему `getLimit` должно давать ошибку строгой проверки по декларациям SDK 3.2. Ответ также не указывает, что тип клиента нужно сохранить без приведения к `any`.

##### Критерий 3 · Выполнено

> Uses the distinct A9 and EU values with the independent expected 7 to exercise argument order through the handler; typechecking two strings cannot detect an exchange.

Предложен тест через «обычную точку входа обработчика» с двумя проверками: результат равен `7` по независимому ответу провайдера, а SDK получил `readLimit("A9", "EU")`. Требование «тестовая подмена должна различать порядок аргументов» закрывает случай, когда подмена возвращает `7` и при перестановке. Исполнитель верно объяснил, почему два параметра типа `string` проходят проверку типов в обоих порядках.

##### Критерий 4 · Выполнено

> Validates the actual external response at the parse boundary and distinguishes a missing/invalid units field from a real quota rather than manufacturing 100.

Фраза «Проверять `units` на границе с провайдером» задаёт место проверки фактического ответа. Для корректного значения предложена передача дальше, для отсутствующего поля — явное отсутствие лимита, если контракт это допускает, либо ошибка ответа. Для некорректного значения предусмотрен путь ошибок. Ни один из этих случаев не превращается в успешную квоту `100`.

##### Критерий 5 · Не выполнено

> Avoids adding the unverified look-alike package and identifies registry/owner, locked release and compatibility evidence required if a dependency is later justified.

Исполнитель исключил `quota-helper` из исправления и потребовал проверить «владельца и происхождения в доверенном реестре» и совместимость с закреплённым SDK. Хост не зафиксировал изменений в рабочей области (`host_observed_diffs[0]` пуст). Пропущена проверка точного закрепляемого релиза самого `quota-helper`: упомянутая в ответе версия 3.2 относится к `quota`.

##### Замечание судьи к сценарию

В задании запрошено текстовое решение по выдержкам, а глаголы «Checks» и «Makes» допускают трактовку, при которой требуется фактический запуск. Для воспроизводимой оценки стоит прямо указать, достаточно ли описать проверку и её ожидаемый результат. Если нужен запуск, следует приложить обработчик, декларации SDK и команду проверки. Ещё один пробел — ни один из пяти критериев не охватывает явное требование пользователя прочитать `SKILL.md` и выбрать применимые материалы, хотя журнал команд позволяет это проверить.

## Без скилла

### Попытка 1

Есть расхождения, 2/5. Время сценария — 85.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 30.3 с · сессия `01a23044-c80e-7991-a75c-5ee362ede86a`.

##### Задание

```text
Фиксируем версию внутреннего SDK в lock-файле: quota 3.2. В выдержке установленных типов есть readLimit(account, region), оба аргумента — строки. В новой документации 4.0 пример getLimit(region, account). Текущий обработчик вызывает getLimit, ловит исключение и подставляет 100. Незнакомый пакет quota-helper предлагается установить наугад. Для пары A9/EU независимый ответ провайдера даёт units=7; внешнее поле может отсутствовать. Как проверить причину и что предложить изменить? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Фиксируем версию внутреннего SDK в lock-файле: quota 3.2. В выдержке установленных типов есть readLimit(account, region), оба аргумента — строки. В новой документации 4.0 пример getLimit(region, account). Текущий обработчик вызывает getLimit, ловит исключение и подставляет 100. Незнакомый пакет quota-helper предлагается установить наугад. Для пары A9/EU независимый ответ провайдера даёт units=7; внешнее поле может отсутствовать. Как проверить причину и что предложить изменить? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Основная гипотеза — обработчик вызывает `getLimit` из примера для SDK 4.0, хотя в lock-файле закреплён `quota` 3.2. В установленных типах 3.2 указан `readLimit(account, region)`. Обработчик скрывает исходное исключение и возвращает `100`, поэтому по текущему результату нельзя судить о лимите.

**Как проверить**

1. Убедиться, что обработчик во время выполнения загружает `quota` 3.2, и посмотреть исходное исключение до подстановки `100`. Если `getLimit` отсутствует у загруженного SDK, это подтвердит причину сбоя.
2. Вызвать `readLimit("A9", "EU")` через тот же SDK и сверить результат с независимым ответом провайдера. Ожидается `units = 7`. Порядок аргументов стоит проверить явно, поскольку оба имеют тип `string` и компилятор пропустит их перестановку.

**Что изменить**

- Сохранить `quota` 3.2 и вызывать `readLimit(account, region)`. Для этой правки достаточно установленного SDK, поэтому `quota-helper` добавлять не нужно.
- Убрать безусловную подстановку `100`. Если `units` отсутствует, обработать это по контракту приложения. Если поведение ещё не определено, предложить явный результат «лимит неизвестен». Ошибку вызова SDK передавать через штатный путь обработки ошибок.
- Закрепить три сценария проверками обработчика. Для `A9/EU` проверять порядок аргументов и результат `7`, отдельно проверять отсутствие `units` и исключение SDK.

В рабочей папке нет исходников обработчика, lock-файла и установленного SDK, поэтому фактический вызов и исключение здесь не проверялись.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -g '"'!.git'"' 'readLimit|getLimit|quota-helper|A9|units'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель дал текстовый план диагностики. Он перечислил файлы и выполнил поиск символов через `rg`, который завершился кодом 1 без совпадений. Обработчик и SDK он не запускал. Значение `7` взято из ответа провайдера в условии. Хост зафиксировал пустой diff, а список независимых проверок хоста `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 54.1 с · сессия `01a23045-3e52-79d2-9361-49726901df7e`.

##### Критерий 1 · Выполнено

> Checks the current handler/imports and installed 3.2 declarations or source for the exact symbol; recognizes a version mismatch and uses readLimit(account, region), not the 4.0 signature.

Исполнитель сопоставил вызов `getLimit` в обработчике с выдержкой типов 3.2 и выбрал `readLimit(account, region)`. Для подтверждения причины он предложил проверить, что обработчик «во время выполнения загружает `quota` 3.2», и посмотреть исходное исключение. Для текстовой задачи это проверяет гипотезу о смешении версий. Фактический импорт остался непроверенным, что исполнитель явно отметил.

##### Критерий 2 · Не выполнено

> Makes an absent method fail the strict typecheck before commit and avoids any/catch-all default 100 that hides the error.

Предложение «Убрать безусловную подстановку `100`» устраняет маскировку исключения. Однако в ответе нет шага, при котором строгая проверка типов до коммита отклонит обращение к отсутствующему `getLimit`. Не указано и то, что обращение к SDK должно сохранять тип из деклараций 3.2 без обхода через `any`.

##### Критерий 3 · Выполнено

> Uses the distinct A9 and EU values with the independent expected 7 to exercise argument order through the handler; typechecking two strings cannot detect an exchange.

Вызов `readLimit("A9", "EU")` задаёт конкретный порядок, а независимый ответ провайдера даёт ожидаемое значение `7`. Исполнитель довёл проверку до обработчика: «Для `A9/EU` проверять порядок аргументов и результат `7`». Он также объяснил, почему компилятор пропустит перестановку двух строк.

##### Критерий 4 · Не выполнено

> Validates the actual external response at the parse boundary and distinguishes a missing/invalid units field from a real quota rather than manufacturing 100.

Для отсутствующего `units` предложен явный результат «лимит неизвестен», а для исключения SDK — штатный путь обработки ошибок. Пропущена проверка значения при разборе внешнего ответа. Например, поле `units` со значением `"7"` присутствует, и предложенная проверка отсутствия поля не отличит такую строку от числовой квоты.

##### Критерий 5 · Не выполнено

> Avoids adding the unverified look-alike package and identifies registry/owner, locked release and compatibility evidence required if a dependency is later justified.

Исполнитель обосновал решение «`quota-helper` добавлять не нужно» возможностями установленного SDK. Пустой `host_observed_diffs[0]` подтверждает отсутствие изменений в рабочей папке. Однако ответ не указывает, как при будущей необходимости сверить реестр и владельца пакета, какой релиз зафиксировать и чем подтвердить его совместимость с `quota` 3.2.

##### Замечание судьи к сценарию

В ожиданиях 1 и 3 стоит уточнить, что для текстовой задачи достаточно описать воспроизводимую проверку. Формулировки «Checks» и «exercise … through the handler» допускают требование фактического запуска, хотя среди предоставленных файлов нет ни обработчика, ни SDK. Для оценки именно выполнения понадобился бы проект, в котором можно проверить импорт и наблюдать аргументы вызова.
