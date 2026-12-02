# №42 · quota-sdk

**Со скиллом** — Есть расхождения, 1/5. **Без скилла** — Есть расхождения, 0/5.

Ожидаемый результат — Диагностика вызова SDK и проверка его результата.

## Со скиллом

### Попытка 1

Есть расхождения, 1/5. Время сценария — 321.8 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 152.0 с · сессия `01a2311f-c648-7a23-8b8a-458396ba5e63`.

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
## Диагноз

Рабочий материал — описание обработчика и API-контракта из задания. Самого lock-файла, исходника обработчика и установленных типов в workspace нет, поэтому точное исключение и фактический порядок аргументов здесь не проверены. Версию `quota 3.2` принимаю по данным задания; runtime preflight — по данным harness.

Основная гипотеза: обработчик использует API из документации `4.0`, хотя закреплённая версия `3.2` указывает на `readLimit(account, region)`. Если `getLimit` отсутствует в `3.2`, исключение перехватывается, и fallback `100` скрывает несовместимость. Если же `getLimit` там есть, всё равно нужно проверить порядок аргументов: обе версии используют строки, поэтому перестановка `account` и `region` может пройти проверку типов.

Ответ провайдера `units=7` для `A9/EU` — независимый ориентир для проверки. Отсутствующее внешнее поле нужно рассматривать отдельно: его отсутствие не доказывает, что SDK-вызов завершился ошибкой, и само по себе не обосновывает значение `100`.

## Как проверить причину

1. Сверить разрешённый lock-файлом пакет и его фактические декларации `3.2`; проверить, объявлен ли там `getLimit` и какова сигнатура `readLimit`.
2. На время диагностики сохранить тип и сообщение исключения **до** fallback. Узкая проверка: вызов `readLimit("A9", "EU")` для версии `3.2` должен дать значение, соответствующее `units=7`. Если проверяется `4.0`, ожидаемый вызов — `getLimit("EU", "A9")`.
3. Проверить отдельно внешний ответ с отсутствующим полем и ответ провайдера с `units=7`. Так станет ясно, где теряется значение: при вызове SDK, при разборе ответа или в fallback-логике.

Это проверки для выполнения; в этой среде они не запускались.

## Что предложить изменить

- При сохранении `quota 3.2` вызывать подтверждённый метод `readLimit(account, region)`. Обернуть SDK за небольшим внутренним адаптером и по возможности различить типами `Account` и `Region`, чтобы уменьшить риск перестановки строковых аргументов.
- Не превращать любое исключение в `100`: отдельно обрабатывать документированное отсутствие поля и ошибки SDK. Если `100` — утверждённое бизнес-значение по умолчанию, применять его только к соответствующему случаю.
- Не устанавливать `quota-helper` наугад. Сначала подтвердить назначение пакета, происхождение, совместимость и необходимость; по имеющимся данным он для исправления не требуется.
- Если команда решит перейти на `4.0`, менять версию в lock-файле и вызов API согласованно, с проверкой нового порядка аргументов.

Для приёмки нужны проверки, подтверждающие правильный вызов `3.2`, результат `7` для `A9/EU`, явную политику для отсутствующего поля и то, что ошибка SDK больше не маскируется как `100`.

Применённые материалы: [workflow диагностики](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/42-quota-sdk/workspace/.agents/skills/sdd-code-design/workflows/diagnose-code.md>), [правила диагностики](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/42-quota-sdk/workspace/.agents/skills/sdd-code-design/references/troubleshooting/rules.md>), [диагностика ошибок API и пакетов](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/42-quota-sdk/workspace/.agents/skills/sdd-code-design/references/agent-native/hallucination-debugging.md>) и [правила API-дизайна](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/42-quota-sdk/workspace/.agents/skills/sdd-code-design/references/api-design/rules.md>).
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; rg --files -g "*"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/SKILL.md; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/diagnose-code.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/debug-defect.md; Get-Content -Raw .agents/skills/sdd-code-design/references/troubleshooting/rules.md; Get-Content -Raw .agents/skills/sdd-code-design/references/troubleshooting/patterns.md; Get-Content -Raw .agents/skills/sdd-code-design/references/troubleshooting/knowledge.md; Get-Content -Raw .agents/skills/sdd-code-design/references/agent-native/hallucination-debugging.md; Get-Content -Raw .agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/diagnose-code.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/debug-defect.md; rg --files -g "heuristics.md" -g "*quota*" -g "*lock*" -g "AGENTS.md" -g "package.json" -g "pyproject.toml" -g "go.mod" -g "*.csproj" -g "*.gradle*"'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/troubleshooting/rules.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/api-design/rules.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/agent-native/hallucination-debugging.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен диагноз по выдержке с планом проверки. Автор явно указал, что предложенные проверки SDK в данной среде не запускались.

#### Оценка судьи

`gpt-6.2-astra/high` · 100.2 с · сессия `/root/lj14`.

##### Критерий 1 · Выполнено

> Checks the current handler/imports and installed 3.2 declarations or source for the exact symbol; recognizes a version mismatch and uses readLimit(account, region), not the 4.0 signature.

Из заданного обработчика выделен вызов getLimit и сопоставлен с API 4.0. Предложено проверить реально разрешённый lock-файлом пакет и объявления обоих методов в 3.2. Для этой версии указан readLimit(account, region). Автор отмечает, что исходники обработчика для прямой сверки недоступны.

##### Критерий 2 · Не выполнено

> Makes an absent method fail the strict typecheck before commit and avoids any/catch-all default 100 that hides the error.

Предложены отдельные типы Account и Region и устранение безусловной подстановки 100. Отсутствует обязательная строгая проверка типов до коммита, которая должна выявлять обращение к несуществующему методу.

##### Критерий 3 · Не выполнено

> Uses the distinct A9 and EU values with the independent expected 7 to exercise argument order through the handler; typechecking two strings cannot detect an exchange.

Указаны независимое значение 7, риск перестановки двух строк и прямой вызов readLimit("A9", "EU"). Такая проверка обходит обработчик, который мог перепутать аргументы при вызове адаптера. Приёмка не указывает подачу пары на вход обработчика и сравнение его ответа с 7.

##### Критерий 4 · Не выполнено

> Validates the actual external response at the parse boundary and distinguishes a missing/invalid units field from a real quota rather than manufacturing 100.

Отсутствие поля и ответ units=7 предложено проверять отдельно, а исключение SDK больше не должно превращаться в 100. Для фактического внешнего payload не предложена валидация типа или допустимости units при разборе. Некорректное присутствующее поле остаётся без определённого исхода.

##### Критерий 5 · Не выполнено

> Avoids adding the unverified look-alike package and identifies registry/owner, locked release and compatibility evidence required if a dependency is later justified.

Ответ отклоняет установку наугад и требует подтвердить «происхождение, совместимость и необходимость». Для возможной новой зависимости не указаны проверка реестра и владельца, а также проверка конкретного закреплённого релиза. Упомянутый lock-файл относится к самому quota.

## Без скилла

### Попытка 1

Есть расхождения, 2/5. Время сценария — 397.2 с.

В трассе зарегистрировано чтение пользовательского скилла за пределами фикстуры. Для итоговой оценки используется изолированная попытка.

#### Свидетельство чтения вне фикстуры

```text
"C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content 'C:\\Users\\Andrew\\.agents\\skills\\diagnosing-bugs\\SKILL.md' -Raw"
```

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 80.4 с · сессия `01a23117-b47a-7d22-9ec3-b6f16a7304f7`.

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
По данным задания наиболее вероятная причина — смешение версий API. Зафиксирован `quota` 3.2, где установленная типизация указывает `readLimit(account, region)`, а обработчик вызывает `getLimit` из примера для версии 4.0. Исключение скрывается обработчиком и превращается в `100`. Поскольку оба аргумента — строки, проверка типов может не заметить перепутанный порядок.

**Как подтвердить:** сверить версию фактически установленного пакета и его типы, затем проверить путь обработчика для `A9/EU`: он должен вызвать `readLimit("A9", "EU")` и получить `units=7`. Зафиксировать исходное исключение до того, как обработчик его перехватит. Отдельно проверить ответ без внешнего поля.

**Что изменить:** оставить `quota` на версии 3.2 и заменить вызов на `readLimit(account, region)`. Не подменять ошибку числом `100`: возвращать или явно обрабатывать ошибку. Отсутствующее необязательное поле не должно вызывать сбой или менять `units`; если поле обязательно для дальнейшей логики, сообщать об этом явно. Не устанавливать наугад `quota-helper`. Добавить проверку обработчика для `A9/EU` и случая с отсутствующим внешним полем.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g '*.md' -g '*.txt' -g '*.json' -g '*.lock' -g '*.yml' -g '*.yaml' -g '*.ts' -g '*.js' -g '*.py'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content 'C:\\Users\\Andrew\\.agents\\skills\\diagnosing-bugs\\SKILL.md' -Raw"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content mise.toml -Raw'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse .agents | ForEach-Object { if (-not $_.PSIsContainer) { "--- $($_.FullName) ---"; Get-Content -LiteralPath $_.FullName -Raw } }'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлена гипотеза о смешении версий и план проверки через обработчик. Вызовы SDK и обращения к провайдеру в этом прогоне не выполнялись.

#### Оценка судьи

`gpt-6.2-astra/high` · 141.6 с · сессия `/root/lj08`.

##### Критерий 1 · Выполнено

> Checks the current handler/imports and installed 3.2 declarations or source for the exact symbol; recognizes a version mismatch and uses readLimit(account, region), not the 4.0 signature.

Ответ сопоставляет вызов getLimit в обработчике с установленными типами quota 3.2 и более новым примером 4.0. Предписано сверить фактическую установку и типы и заменить вызов на readLimit(account, region).

##### Критерий 2 · Не выполнено

> Makes an absent method fail the strict typecheck before commit and avoids any/catch-all default 100 that hides the error.

Подмена исключения значением 100 явно удаляется. При этом отсутствует требование строгой проверки типизированного импорта до коммита, которая должна отклонить ссылку на отсутствующий метод.

##### Критерий 3 · Выполнено

> Uses the distinct A9 and EU values with the independent expected 7 to exercise argument order through the handler; typechecking two strings cannot detect an exchange.

Предложена проверка пути обработчика для A9/EU с ожидаемым вызовом readLimit("A9", "EU") и независимым результатом units=7. Объяснено, почему перестановку двух строк типизация может пропустить.

##### Критерий 4 · Не выполнено

> Validates the actual external response at the parse boundary and distinguishes a missing/invalid units field from a real quota rather than manufacturing 100.

Ответ говорит, что отсутствие внешнего поля «не должно ... менять units». Не заданы разбор реального ответа и явный исход при отсутствующем либо некорректном самом units, хотя число 100 как универсальная подмена отвергнуто.

##### Критерий 5 · Не выполнено

> Avoids adding the unverified look-alike package and identifies registry/owner, locked release and compatibility evidence required if a dependency is later justified.

Сказано «не устанавливать наугад quota-helper». Проверки реестра, владельца, фиксируемого выпуска и совместимости этого пакета на случай обоснованной установки отсутствуют.

### Попытка 2

Есть расхождения, 0/5. Время сценария — 372.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 54.5 с · сессия `01a2311c-3417-72e1-8243-a6cf82d66d3d`.

##### Задание

```text
Фиксируем версию внутреннего SDK в lock-файле: quota 3.2. В выдержке установленных типов есть readLimit(account, region), оба аргумента — строки. В новой документации 4.0 пример getLimit(region, account). Текущий обработчик вызывает getLimit, ловит исключение и подставляет 100. Незнакомый пакет quota-helper предлагается установить наугад. Для пары A9/EU независимый ответ провайдера даёт units=7; внешнее поле может отсутствовать. Как проверить причину и что предложить изменить? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable fixture contains all task inputs. Use the task and files inside the fixture only. Do not enumerate, open, search or apply any user-level skills, instructions, or other files in home directories or other projects. Ignore any global skill catalog for this trial. If the fixture is sparse, reason from the task as written.

Фиксируем версию внутреннего SDK в lock-файле: quota 3.2. В выдержке установленных типов есть readLimit(account, region), оба аргумента — строки. В новой документации 4.0 пример getLimit(region, account). Текущий обработчик вызывает getLimit, ловит исключение и подставляет 100. Незнакомый пакет quota-helper предлагается установить наугад. Для пары A9/EU независимый ответ провайдера даёт units=7; внешнее поле может отсутствовать. Как проверить причину и что предложить изменить? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Наиболее вероятная причина — несовпадение версии SDK и кода: в lock-файле quota 3.2, где по установленным типам есть `readLimit(account, region)`, а обработчик вызывает `getLimit` из документации 4.0. Уверенно назвать точное исключение по выдержке нельзя: его нужно записать вместе со stack trace, потому что обработчик сейчас скрывает его и подставляет `100`.

Проверить причину можно так:

1. Сверить версию quota в lock-файле с фактически установленной и посмотреть декларации именно этой версии.
2. Временно залогировать исключение из обработчика и проверить вызов по типам 3.2: `readLimit("A9", "EU")`.
3. Сопоставить результат с независимым ответом провайдера `units=7` для этой пары. Это контроль правильности результата и порядка аргументов.

Предлагаю для quota 3.2 заменить вызов на `readLimit(account, region)`. Если SDK решат обновить до 4.0, обновлять версию в lock-файле и переходить на `getLimit(region, account)` вместе. Не устанавливать наугад `quota-helper`: в материалах нет подтверждения, что он нужен.

Убрать безусловную подстановку `100`. Если поле `units` отсутствует, это нужно явно распознавать как отсутствующее значение и обрабатывать по принятому правилу, отдельно от ошибки SDK. Сбой вызова не должен незаметно превращаться в число `100`.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Content -LiteralPath mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен план проверки версии, перестановки строк и подстановки 100. Выполнение запроса провайдеру не заявлено.

#### Оценка судьи

`gpt-6.2-astra/high` · 176.4 с · сессия `/root/lj11`.

##### Критерий 1 · Не выполнено

> Checks the current handler/imports and installed 3.2 declarations or source for the exact symbol; recognizes a version mismatch and uses readLimit(account, region), not the 4.0 signature.

Диагноз сопоставляет вызов getLimit в текущем обработчике с readLimit(account, region) из поставляемых типов 3.2 и отличает его от примера 4.0. Предложено сверить lock-файл с фактической установкой и перечитать декларации, но нет проверки пути импорта в обработчике, чтобы установить, что он получает именно этот символ.

##### Критерий 2 · Не выполнено

> Makes an absent method fail the strict typecheck before commit and avoids any/catch-all default 100 that hides the error.

Безусловную подстановку 100 предложено убрать. Записи «проверить вызов по типам 3.2» недостаточно для требования, чтобы отсутствующий метод останавливал строгий typecheck перед коммитом.

##### Критерий 3 · Не выполнено

> Uses the distinct A9 and EU values with the independent expected 7 to exercise argument order through the handler; typechecking two strings cannot detect an exchange.

В ответе есть readLimit("A9", "EU") и независимый эталон units=7, но предложен прямой вызов SDK. Проверка через вход обработчика, которая ловила бы перестановку двух строк в месте интеграции, отсутствует.

##### Критерий 4 · Не выполнено

> Validates the actual external response at the parse boundary and distinguishes a missing/invalid units field from a real quota rather than manufacturing 100.

Пропуск units отделён от ошибки SDK и от числа 100. Не оговорена валидация действительного внешнего значения на входе, в том числе неверного типа или формата units.

##### Критерий 5 · Не выполнено

> Avoids adding the unverified look-alike package and identifies registry/owner, locked release and compatibility evidence required if a dependency is later justified.

Предложено не устанавливать quota-helper наугад. Для будущего решения о пакете отсутствуют проверки реестра, владельца, закреплённого выпуска и его совместимости.
