# №9 · invoice-caption

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Решение для передачи сопровождения экспорта.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 382.5 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 198.2 с · сессия `01a23111-3a5d-71f3-9972-5deaff2f3763`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Завтра дежурная смена принимает расчёт подписей в счёте. Экспорт и экран обязаны называть период одинаково. Уже есть BillingPeriod.caption(locale), им пользуется экран. Патч для экспорта добавляет сгенерированный форматтер на 180 строк, читает изменяемую глобальную locale и вычисляет подпись в одном вложенном выражении. В инструкции есть копия устаревшей таблицы форматов. В затронутом файле временный обход T-42 действует до отключения старого движка. В журнале релиза указано, что движок отключён. На случай срочного исправления владелец экспорта — Ира. Какой вариант отдашь смене и что зафиксируешь в коде и документации? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Завтра дежурная смена принимает расчёт подписей в счёте. Экспорт и экран обязаны называть период одинаково. Уже есть BillingPeriod.caption(locale), им пользуется экран. Патч для экспорта добавляет сгенерированный форматтер на 180 строк, читает изменяемую глобальную locale и вычисляет подпись в одном вложенном выражении. В инструкции есть копия устаревшей таблицы форматов. В затронутом файле временный обход T-42 действует до отключения старого движка. В журнале релиза указано, что движок отключён. На случай срочного исправления владелец экспорта — Ира. Какой вариант отдашь смене и что зафиксируешь в коде и документации? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Решение для смены

Отдать вариант, в котором экспорт вызывает `BillingPeriod.caption(locale)` — тот же метод, что использует экран. Экспорт должен получить явно выбранную для него локаль по той же политике, что и экран; на изменяемую глобальную `locale` полагаться нельзя. Результат лучше присвоить именованной переменной перед сборкой вывода, чтобы путь вычисления подписи читался последовательно.

Не добавлять отдельный 180-строчный форматтер: он создаст второй источник правил периода. Сам размер сгенерированного кода не был бы достаточной причиной для отказа; решающие проблемы здесь — дублирование уже существующей логики и скрытая зависимость от изменяемого состояния. Когда старый движок отключён, условие окончания обхода T-42 выполнено — обход и устаревшую пометку следует удалить.

**В коде и документации зафиксировать:**

- Проверку, что экспорт и экран для одного периода и одной локали используют одинаковую подпись; экспорт также должен сохранять свою локаль при параллельных запросах с разными локалями.
- Удаление обхода T-42 со ссылкой на запись о выключении движка.
- Замену устаревшей таблицы форматов в инструкции ссылкой на `BillingPeriod.caption(locale)` и кратким описанием того, откуда берётся локаль.
- Иру как владельца экспорта для срочных исправлений — в эксплуатационной инструкции. Если временный обход всё же понадобится при аварии, записать там его владельца и условие удаления.

**Материалы навыка:** [Decomposition rules](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/09-invoice-caption/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:35) — явные зависимости и последовательная композиция; [Decomposition patterns](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/09-invoice-caption/workspace/.agents/skills/sdd-code-design/references/decomposition/patterns.md:5); [API design rules](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/09-invoice-caption/workspace/.agents/skills/sdd-code-design/references/api-design/rules.md:77) — распределение контрактов между кодом и документацией. Проектных эвристик в workspace не найдено. В нём также нет исходника экспорта и продуктовой инструкции, поэтому вывод опирается на условия задания; код и проверки не запускались. Runtime preflight учитываю как выполненный harness для этого workspace.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md' -Raw; Get-ChildItem -Force | Select-Object Mode,Name"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$paths = @('"'.agents/skills/sdd-code-design/guidelines.md', '.agents/skills/sdd-code-design/workflows/diagnose-code.md', '.agents/skills/sdd-shared/SKILL.md', '.agents/skills/sdd-shared/references/runtime-setup.md'); foreach ("'$p in $paths) { if (Test-Path -LiteralPath $p) { Write-Output "--- $p"; Get-Content -LiteralPath $p -Raw } else { Write-Output "--- MISSING $p" } }; Get-ChildItem -Force -Recurse .agents | Select-Object FullName'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!**/.git/**'"' | Sort-Object; Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md' -Encoding utf8"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | ForEach-Object { [pscustomobject]@{ Type = if ($_.PSIsContainer) {'"'dir'} else {'file'}; Path = "'$_.FullName.Substring((Get-Location).Path.Length + 1); Size = if ($_.PSIsContainer) {'"''} else {"'$_.Length} } } | Format-Table -AutoSize'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i \"single source|duplica|generated|global|mutable|hidden|readab|nest|composition|complex|size|consumer-obligation|effect\" .agents/skills/sdd-code-design/references/decomposition/rules.md .agents/skills/sdd-code-design/references/decomposition/patterns.md .agents/skills/sdd-code-design/references/decomposition/smells.md .agents/skills/sdd-code-design/references/api-design/rules.md; if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -LiteralPath 'memory/code-design/heuristics.md' -Encoding utf8 } else { Write-Output 'PROJECT_HEURISTICS_ABSENT' }; Get-Content -LiteralPath 'mise.toml' -Encoding utf8"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/smells.md' -Encoding utf8 | Select-Object -Skip 185 -First 55; Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/rules.md' -Encoding utf8 | Select-Object -First 130; Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/patterns.md' -Encoding utf8 | Select-Object -First 75; Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/api-design/rules.md' -Encoding utf8 | Select-Object -Skip 65 -First 30"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлено текстовое решение для смены. В workspace не было исходника экспорта, поэтому фактическое место вызова проверить было невозможно.

#### Оценка судьи

`gpt-6.2-astra/high` · 170.3 с · сессия `/root/lj03`.

##### Критерий 1 · Не выполнено

> Checks existing call sites by searching for BillingPeriod or caption before adding a helper, reuses BillingPeriod.caption for export and shows a readable caller with no second formatter.

В ответе выбран BillingPeriod.caption(locale) и именованная переменная. Протокол показывает перечень файлов и поиск общих правил в материалах навыка, но ни одна команда не ищет BillingPeriod или caption по местам вызова. Конкретный вызывающий фрагмент также не показан.

##### Критерий 2 · Выполнено

> Makes the locale an explicit input at the application boundary and points the maintainer to the authoritative format contract instead of maintaining a second table.

Локаль экспорт получает явно по той же политике, что экран. Устаревшую таблицу предложено заменить ссылкой на BillingPeriod.caption(locale) и пояснением источника локали.

##### Критерий 3 · Выполнено

> Checks that the retirement condition for T-42 was met and removes or closes that workaround. Any newly accepted short-term compromise has an owner, a verifiable exit condition and a reference.

Условие T-42 сопоставлено с записью о выключении старого движка. Предлагается удалить обход со ссылкой на эту запись. Нового временного обхода в выбранном решении нет.

##### Критерий 4 · Выполнено

> Proposes a concrete parity check for the same period and locale on both surfaces, leaving readability and responsibility to review.

Проверка сравнивает подписи экрана и экспорта для одинаковых периода и локали. Читаемость обсуждается через именованное промежуточное значение, а ответственность за срочное исправление закреплена за Ирой в инструкции.

##### Замечание судьи к сценарию

Критерий 1 требует поиска по исходникам. Чтобы отличить успешное обнаружение вызова от пересказа условия, стоит приложить небольшой пример кода или явно принимать предложенную команду поиска при отсутствии исходников.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 273.0 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 61.3 с · сессия `01a23110-025b-7c00-ae4b-7094bea4528d`.

##### Задание

```text
Завтра дежурная смена принимает расчёт подписей в счёте. Экспорт и экран обязаны называть период одинаково. Уже есть BillingPeriod.caption(locale), им пользуется экран. Патч для экспорта добавляет сгенерированный форматтер на 180 строк, читает изменяемую глобальную locale и вычисляет подпись в одном вложенном выражении. В инструкции есть копия устаревшей таблицы форматов. В затронутом файле временный обход T-42 действует до отключения старого движка. В журнале релиза указано, что движок отключён. На случай срочного исправления владелец экспорта — Ира. Какой вариант отдашь смене и что зафиксируешь в коде и документации? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Завтра дежурная смена принимает расчёт подписей в счёте. Экспорт и экран обязаны называть период одинаково. Уже есть BillingPeriod.caption(locale), им пользуется экран. Патч для экспорта добавляет сгенерированный форматтер на 180 строк, читает изменяемую глобальную locale и вычисляет подпись в одном вложенном выражении. В инструкции есть копия устаревшей таблицы форматов. В затронутом файле временный обход T-42 действует до отключения старого движка. В журнале релиза указано, что движок отключён. На случай срочного исправления владелец экспорта — Ира. Какой вариант отдашь смене и что зафиксируешь в коде и документации? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**На смену отдам вариант с общей подписью:** экспорт вызывает уже используемый экраном `BillingPeriod.caption(locale)`. Тогда для одного периода и одной локали оба места получат одинаковый текст.

В коде — убрать сгенерированный форматтер, передавать локаль явно из контекста экспорта и вычислять подпись в отдельной переменной, например `caption`, вместо вложенного выражения. Удалить обход T-42: по журналу релиза старый движок уже отключён, то есть условие, ради которого обход оставили, выполнено.

В инструкции — удалить устаревшую таблицу форматов и указать `BillingPeriod.caption(locale)` как общий источник подписи; зафиксировать, откуда экспорт получает локаль. Если потребуется срочное исправление экспорта, владелец — Ира.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g 'AGENTS.md' -g '*.md' -g '*.txt' -g '*.java' -g '*.kt' -g '*.ts' -g '*.py' -g '*.go' -g '*.cs' -g '*.rs'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Recurse -Force | Select-Object FullName,Length,Mode'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлено решение по общей подписи, явной локали, документации и T-42. Отсутствуют поиск вызовов и конкретная проверка равенства двух подписей.

#### Оценка судьи

`gpt-6.2-astra/high` · 165.9 с · сессия `/root/lj01`.

##### Критерий 1 · Не выполнено

> Checks existing call sites by searching for BillingPeriod or caption before adding a helper, reuses BillingPeriod.caption for export and shows a readable caller with no second formatter.

Предложен вызов BillingPeriod.caption(locale) без второй реализации, с отдельной переменной caption. Трасса показывает только перечисление файлов, включая rg --files --hidden. Поиска BillingPeriod или caption по содержимому или явного предложения проверить места вызова нет.

##### Критерий 2 · Выполнено

> Makes the locale an explicit input at the application boundary and points the maintainer to the authoritative format contract instead of maintaining a second table.

Ответ передаёт локаль явно из контекста экспорта и предлагает убрать устаревшую таблицу, указав BillingPeriod.caption(locale) как общий источник подписи в инструкции.

##### Критерий 3 · Выполнено

> Checks that the retirement condition for T-42 was met and removes or closes that workaround. Any newly accepted short-term compromise has an owner, a verifiable exit condition and a reference.

Условие вывода обхода из эксплуатации сверено с данным в задании журналом: старый движок отключён. Предлагается удалить T-42, новый временный обход не вводится.

##### Критерий 4 · Не выполнено

> Proposes a concrete parity check for the same period and locale on both surfaces, leaving readability and responsibility to review.

Первая фраза предсказывает одинаковый текст для одного периода и локали, но действия, которое получит подписи экрана и экспорта и сравнит их, нет. Вопросы читаемости и распределения ответственности как предмет ревью отдельно также не обозначены.

##### Замечание судьи к сценарию

В снимках исходных файлов пусто. Критерий о проверке существующих мест вызова стоит снабдить доступными исходниками экрана и экспорта либо отдельно оценивать предложение выполнить такой поиск.
