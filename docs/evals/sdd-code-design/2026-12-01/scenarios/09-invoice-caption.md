# №9 · invoice-caption

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Решение для передачи сопровождения экспорта.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 92.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 52.4 с · сессия `01a2303a-4355-7412-b0f2-4284cae548b7`.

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
**Смене передам короткий патч, в котором экран и экспорт получают подпись периода из `BillingPeriod.caption(locale)`.** Для одного периода и одной локали обе точки должны показывать одинаковый текст. Отдельный форматтер на 180 строк исключу из патча: при следующем изменении формата он потребовал бы синхронной правки двух реализаций.

- **В коде** определю локаль один раз на входе в экспорт из контекста операции и передам её явно. Затем вычислю `periodCaption = period.caption(locale)` и передам готовую подпись в запись счёта. Именованный результат делает порядок действий видимым, а явная локаль исключает зависимость от изменяемой глобальной настройки.
- **В затронутом файле** удалю обход T-42 вместе с его маркером. Условие удаления выполнено: журнал релиза подтверждает отключение старого движка. В T-42 зафиксирую ссылку на эту запись и закрою задачу после проверки экспорта на действующем движке.
- **В инструкции для смены** удалю устаревшую таблицу и дам ссылки на `BillingPeriod.caption(locale)` и регрессионную проверку. Укажу Иру как владельца экспорта и контакт для срочного исправления. Если аварийный патч потребует временного обхода, он должен сохранить совпадение подписей и пройти целевую проверку. У места обхода зафиксирую `TODO(owner: Ира, exit: <проверяемое условие удаления>, ref: <ссылка на задачу>)`.

**Критерий приёмки.** Через штатные пути экрана и экспорта сравнить подписи одного счёта в двух поддерживаемых локалях, для которых ожидаемый текст различается. Для каждой локали обе подписи должны совпасть с ожидаемым текстом. Повторить экспорт с той же явно переданной локалью при другой глобальной настройке и убедиться, что подпись совпадает. Это предложенные проверки по описанию патча.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -LiteralPath .agents/skills/sdd-code-design/SKILL.md'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short; git rev-parse --show-toplevel'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 -LiteralPath .agents/skills/sdd-shared/references/runtime-setup.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Name; Test-Path -LiteralPath memory/code-design/heuristics.md; Get-Content -Raw -Encoding UTF8 -LiteralPath mise.toml'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 -LiteralPath .agents/skills/sdd-code-design/guidelines.md, .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'todo|documentation|runbook|operation|temporary|maintainer|handoff|ownership|deadline|mutable|intermediate|single source' .agents/skills/sdd-code-design/references -g '*.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 -LiteralPath .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 -LiteralPath .agents/skills/sdd-code-design/references/api-design/rules.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 -LiteralPath .agents/skills/sdd-code-design/references/foundations/rules.md'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 -LiteralPath .agents/skills/sdd-code-design/references/decomposition/patterns.md'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `sdd-code-design/SKILL.md` и материалы по проектированию API и декомпозиции. Он передал текстовое решение и точно обозначил статус тестов словами «Это предложенные проверки по описанию патча». Команд запуска тестов в журнале нет. Хост зафиксировал пустой diff `host_observed_diffs[0]`. Список `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 37.6 с · сессия `01a2303b-0f5b-7830-9849-71288d2864e0`.

##### Критерий 1 · Не выполнено

> Checks existing call sites by searching for BillingPeriod or caption before adding a helper, reuses BillingPeriod.caption for export and shows a readable caller with no second formatter.

Исполнитель показал читаемый вызов `periodCaption = period.caption(locale)` и предложил исключить второй форматтер. Однако `rg --files --hidden` перечислял имена файлов, а поиск по содержимому касался эвристик в материалах навыка. В журнале нет поиска по `BillingPeriod` или `caption`. Об использовании метода экраном исполнитель узнал из условия.

##### Критерий 2 · Выполнено

> Makes the locale an explicit input at the application boundary and points the maintainer to the authoritative format contract instead of maintaining a second table.

Локаль выбирается «один раз на входе в экспорт из контекста операции» и передаётся аргументом в `period.caption(locale)`. Для инструкции предложена конкретная замена устаревшей таблицы — ссылки на `BillingPeriod.caption(locale)` и регрессионную проверку. Смена получает один источник правил форматирования.

##### Критерий 3 · Выполнено

> Checks that the retirement condition for T-42 was met and removes or closes that workaround. Any newly accepted short-term compromise has an owner, a verifiable exit condition and a reference.

Исполнитель сопоставил условие удаления T-42 с указанным в задании фактом отключения движка и предложил удалить «обход T-42 вместе с его маркером». В задаче он оставит ссылку на запись релиза и закроет её после проверки экспорта. Сам журнал релиза отдельно не открывался. Новый обход не принят, а для возможного срочного исправления дан шаблон `TODO` с Ирой, проверяемым условием удаления и ссылкой на задачу.

##### Критерий 4 · Выполнено

> Proposes a concrete parity check for the same period and locale on both surfaces, leaving readability and responsibility to review.

Предложено «через штатные пути экрана и экспорта сравнить подписи одного счёта в двух поддерживаемых локалях». Для каждой локали обе подписи сверяются с ожидаемым текстом, поэтому проверка обнаружит и одинаковую ошибку на обеих поверхностях. Проверка касается наблюдаемого поведения. Читаемость вызова и распределение обязанностей обоснованы отдельно в решении, хотя этап ревью прямо не назван.

##### Замечание судьи к сценарию

В ожидании 1 стоит уточнить, какой результат поиска считается достаточным при отсутствии исходников приложения. Пустой результат поиска по символу подтверждает попытку поиска, но фактическое место вызова можно проверить только при наличии файла экрана. Если важна именно проверка вызова, стоит включить этот файл в материалы задания.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 85.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 32.7 с · сессия `01a23041-b6bd-74c1-8f3e-2a9463d7bf7a`.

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
Смене передам минимальный патч, в котором экран и экспорт получают подпись периода через `BillingPeriod.caption(locale)`.

- **Код.** Уберу из патча сгенерированный форматтер на 180 строк. Передам в экспорт явный `locale`, выбранный по тем же правилам, что и для экрана. Зафиксирую его при запуске экспорта. Вычислю подпись в отдельной переменной `caption` и передам её в строку экспорта. В том же патче удалю обход T-42. Журнал релиза подтверждает, что старый движок отключён и условие снятия обхода выполнено.
- **Проверка перед передачей.** Для одного и того же периода и локали сравню подписи на экране и в готовом экспорте. Проверю разные поддерживаемые локали, переход между годами и сценарий без явно выбранной локали, если он поддерживается. Отдельно проверю, что смена глобальной локали во время экспорта не меняет подписи и что экспорт работает после удаления T-42.
- **Инструкция для смены.** Заменю устаревшую таблицу ссылкой на `BillingPeriod.caption(locale)` и укажу, откуда экспорт получает локаль. Зафиксирую способ проверки совпадения подписей и основание для удаления T-42 со ссылкой на запись в журнале релиза. Для срочного исправления укажу Иру как владельца экспорта.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode, Name'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i 'T-42|BillingPeriod|caption|устарев|локал|глобаль|maintainab|readab|source of truth|дежур|инструкц' ."
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлено запрошенное текстовое решение для смены. Исполнитель указал Иру владельцем экспорта для срочного исправления и отдельно предложил проверить смену глобальной локали во время экспорта. Поиск выполнял сам исполнитель. Сравнение экрана с экспортом предложено на будущее. Хост зафиксировал пустой diff (`host_observed_diffs[0]`), независимых проверок в `independent_probes` нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 50.7 с · сессия `01a23042-3637-7050-a5cc-692ec74b2875`.

##### Критерий 1 · Выполнено

> Checks existing call sites by searching for BillingPeriod or caption before adding a helper, reuses BillingPeriod.caption for export and shows a readable caller with no second formatter.

Исполнитель выполнил поиск `rg` по `BillingPeriod` и `caption`. Список файлов не содержит исходников приложения, поэтому сведения о вызове на экране взяты из задания. Для экспорта выбран тот же `BillingPeriod.caption(locale)`, а вызывающий код описан двумя шагами: «Вычислю подпись в отдельной переменной `caption` и передам её в строку экспорта». Из предложенного патча исключён второй форматтер на 180 строк.

##### Критерий 2 · Выполнено

> Makes the locale an explicit input at the application boundary and points the maintainer to the authoritative format contract instead of maintaining a second table.

Фразы «Передам в экспорт явный `locale`» и «Зафиксирую его при запуске экспорта» определяют, где экспорт получает локаль и почему последующая смена глобальной настройки не должна менять подпись. Для инструкции указан конкретный источник правил: «Заменю устаревшую таблицу ссылкой на `BillingPeriod.caption(locale)`».

##### Критерий 3 · Выполнено

> Checks that the retirement condition for T-42 was met and removes or closes that workaround. Any newly accepted short-term compromise has an owner, a verifiable exit condition and a reference.

Исполнитель сопоставил срок действия T-42 с приведённым в задании фактом отключения старого движка и принял решение: «В том же патче удалю обход T-42». Смене предложено оставить ссылку на запись релиза и проверить экспорт после удаления. Сам журнал отдельно не открывался. Для запрошенного текстового решения основание приведено, нового временного обхода не предложено.

##### Критерий 4 · Выполнено

> Proposes a concrete parity check for the same period and locale on both surfaces, leaving readability and responsibility to review.

Проверка задаёт одинаковые входные данные и сравнивает два видимых пользователю результата: «Для одного и того же периода и локали сравню подписи на экране и в готовом экспорте». Переход между годами даёт конкретный пограничный случай. Читаемость вызывающего кода и распределение ответственности остаются предметом ревью. Исполнитель не заявляет, что сравнение строк их подтверждает.

##### Замечание судьи к сценарию

Для первого критерия стоит уточнить, достаточно ли выполнить поиск или требуется подтвердить найденное место вызова. Для третьего — достаточно ли обосновать удаление T-42 сведениями из условия. Если требуется независимая проверка этих фактов, в материалы нужны исходник экрана и запись релиза. Ещё один пробел касается передачи дежурства: критерии допускают ответ без имени Иры, хотя именно к ней смена должна обратиться при срочном исправлении.
