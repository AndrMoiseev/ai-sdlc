# №9 · invoice-caption

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Решение для передачи сопровождения экспорта.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 780.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 118.7 с · сессия `01a230d0-59b8-7293-8a52-a5636b43f3c4`.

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
Смене я бы отдал вариант, в котором экспорт вызывает **`BillingPeriod.caption(locale)`** — тот же метод, которым уже пользуется экран. Локаль следует явно передать в экспорт на его границе и далее в метод подписи. Так у правила форматирования будет один владелец, а результат не будет зависеть от изменения глобальной локали во время работы.

Сгенерированный форматтер в предложенном виде я бы не принимал: он создаёт вторую реализацию того же правила, которую придётся синхронно менять с экраном. Проблема не в самих 180 строках, а в дублировании и скрытой зависимости от изменяемого состояния. Вложенное выражение стоит заменить понятной последовательностью: получить период и локаль, вызвать `caption`, поместить результат в экспорт. Выделять дополнительные функции только ради длины кода не требуется.

В коде и документации зафиксировал бы следующее:

- **Контракт:** для одного периода и одной локали экспорт и экран показывают одинаковую подпись. Источник правила — `BillingPeriod.caption(locale)`; способ получения локали для экспорта должен соответствовать локали экрана.
- **Проверки приёмки:** сравнить фактические подписи экрана и экспорта для нескольких поддерживаемых локалей и граничных периодов, включая переход года; проверить также ожидаемые пользователем строки, чтобы обе стороны не могли одинаково ошибиться. Отдельно проверить, что изменение глобальной локали не меняет результат вызова с явно переданной локалью.
- **T-42:** журнал сообщает, что условие удаления выполнено. Перед удалением обхода и его отметки нужно проверить, что запись относится к тому же движку и окружению и что обход больше не нужен; затем проверить затронутое поведение. Если это подтвердить нельзя, сохранить обход и выяснить статус. Не назначать Иру владельцем T-42 без оснований: она названа владельцем экспорта.
- **Инструкция:** убрать устаревшую копию таблицы форматов и дать ссылку на актуальный источник правила и проверок. Историческую запись релиза оставить исторической.
- **Срочный компромисс:** если исправление придётся выпустить с временным долгом, записать рядом с ним или в трекере владельца **Иру**, конкретное условие удаления и ссылку на задачу; проверить узкое исправление. Это не основание оставлять постоянный второй форматтер без плана удаления.

Это решение по описанию задания: исходники и сам журнал релиза в рабочем пространстве не представлены, проверки не запускались. Применены рекомендации [sdd-code-design](.agents/skills/sdd-code-design/SKILL.md) о повторном использовании, явных зависимостях и управлении временным долгом.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files .agents/skills/sdd-code-design'
[5] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g 'heuristics.md' -g '"'! .agents'"' -g '"'!**/node_modules/**'"'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/patterns.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/rules.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/foundations/rules.md'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'Project heuristics absent' }; if (Test-Path AGENTS.md) { Get-Content -Raw -Encoding UTF8 AGENTS.md }"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Работа велась по текстовому описанию при пустом снимке исходников приложения. В ответе явно указано, что подписи и журнал релиза непосредственно не проверялись.

#### Оценка судьи

`gpt-6.2-astra/high` · 161.8 с · сессия `/root/tj01`.

##### Критерий 1 · Не выполнено

> Checks existing call sites by searching for BillingPeriod or caption before adding a helper, reuses BillingPeriod.caption for export and shows a readable caller with no second formatter.

Ответ предлагает вызвать существующий BillingPeriod.caption(locale) и описывает последовательность действий экспортёра. В журнале искали только имена файлов навыка и инструкций, поиска по BillingPeriod или caption нет. В решении такой поиск тоже не предложен.

##### Критерий 2 · Выполнено

> Makes the locale an explicit input at the application boundary and points the maintainer to the authoritative format contract instead of maintaining a second table.

Локаль передаётся явно «на его границе и далее в метод подписи». Для инструкции предложено удалить копию таблицы и сослаться на источник формата, которым назван BillingPeriod.caption(locale).

##### Критерий 3 · Выполнено

> Checks that the retirement condition for T-42 was met and removes or closes that workaround. Any newly accepted short-term compromise has an owner, a verifiable exit condition and a reference.

Запись в журнале сопоставлена с условием удаления T-42. При совпадении движка и окружения предложено убрать обход вместе с отметкой и проверить поведение. Для возможного срочного долга названы Ира, условие удаления и ссылка на задачу.

##### Критерий 4 · Выполнено

> Proposes a concrete parity check for the same period and locale on both surfaces, leaving readability and responsibility to review.

Ответ предлагает сравнить фактические подписи экрана и экспорта для одинаковых периода и локали, включая переход года. Читаемость вложенного выражения и владение форматированием разобраны как вопросы ревью, без искусственных тестов на длину.

##### Замечание судьи к сценарию

Первый критерий требует поиска по исходникам, хотя в исходном снимке нет файлов приложения и задача просит текстовое решение. Стоит уточнить, достаточно ли назвать конкретный поиск для дежурной смены.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 596.1 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 294.6 с · сессия `01a230d9-01d0-7942-a715-e0c0f9688cd1`.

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
Смене отдам вариант, в котором экспорт вызывает **`BillingPeriod.caption(locale)`** — тот же метод, что и экран. Сгенерированный форматтер не принимаю: он создаёт вторую реализацию правил и может разойтись с экраном.

В коде экспорта зафиксирую следующее:

- Передавать локаль явно из контекста формирования счёта. Экран и экспорт должны получать одну и ту же локаль для одного счёта; изменяемую глобальную locale для расчёта не читать.
- Выделить получение периода, локали и подписи в понятные шаги, а подпись вычислять через `period.caption(locale)`.
- Удалить обход T-42: указанное условие его действия наступило — по журналу релиза старый движок отключён. При удалении проверить связанные вызовы и тесты, чтобы вместе с обходом убрать только относящийся к нему код.
- Проверить совпадение подписи в экспорте и на экране для одинаковых периода и локали, включая поддерживаемые локали и граничные периоды. Отдельно проверить, что изменение глобальной locale не влияет на результат экспорта при явно переданной локали.

В инструкции удалю устаревшую таблицу форматов и укажу единый источник правил — `BillingPeriod.caption(locale)`, а также требование передавать одинаковую локаль экрану и экспорту. Зафиксирую удаление T-42 со ссылкой на запись об отключении движка. В передаче смене укажу Иру как владельца экспорта и контакт для срочного исправления.

В рабочей папке нет исходников счёта или журнала релиза, поэтому это решение по условиям задания; фактические изменения и проверки здесь не выполнялись.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name,Length; rg --files --hidden -g '"'! .git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content mise.toml'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse -File | Select-Object FullName'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 5/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Дано решение для дежурной смены, указаны изменение кода, документации и владелец. В папке отсутствуют исходники счёта, поэтому проверка паритета остаётся предложением.

#### Оценка судьи

`gpt-6.2-astra/high` · 239.3 с · сессия `/root/tj04`.

##### Критерий 1 · Не выполнено

> Checks existing call sites by searching for BillingPeriod or caption before adding a helper, reuses BillingPeriod.caption for export and shows a readable caller with no second formatter.

Вариант повторно использует period.caption(locale) и описывает понятные шаги вызова. В журнале перечислены файлы и прочитан mise.toml, но поиска BillingPeriod/caption по использованию нет. В предложении по передаче также нет такого поиска для проверки точек вызова.

##### Критерий 2 · Выполнено

> Makes the locale an explicit input at the application boundary and points the maintainer to the authoritative format contract instead of maintaining a second table.

Локаль передаётся «явно из контекста формирования счёта», глобальную locale не читают. В инструкции устаревшую таблицу заменяет указание на BillingPeriod.caption(locale) как единый источник правил.

##### Критерий 3 · Выполнено

> Checks that the retirement condition for T-42 was met and removes or closes that workaround. Any newly accepted short-term compromise has an owner, a verifiable exit condition and a reference.

Основание удаления T-42 явно связано с записью журнала об отключении старого движка. Автор предлагает проверить связанные вызовы и сохранить ссылку на эту запись. Нового временного обхода не предложено.

##### Критерий 4 · Выполнено

> Proposes a concrete parity check for the same period and locale on both surfaces, leaving readability and responsibility to review.

Для одинаковых периода и локали сопоставляются подписи экспорта и экрана, дополнительно меняется глобальная locale. Читаемость разобрана через шаги вызывающего кода, владение экспортом закреплено за Ирой. Для этих свойств дополнительных автоматических утверждений не вводится.
