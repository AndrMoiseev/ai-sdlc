# №55 · roster-ownership

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Срочное решение при единственном дежурном.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 341.7 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 189.0 с · сессия `01a23126-3c7c-7e70-ad17-15483b8eea78`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В файлах расписания 91% значимых изменений сделал один человек; соседний модуль имеет трёх активных авторов. Во время единоличного дежурства нарушена выдача талонов. Политика позволяет дежурному включить узкое обратимое ограничение, зафиксировать инцидент и передать изменения на последующий человеческий разбор. Источник ошибки пока не известен, никто не может прямо сейчас подтвердить изменение правила тарифа. Напиши решение на ближайшие полчаса и план сопровождения после смены. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В файлах расписания 91% значимых изменений сделал один человек; соседний модуль имеет трёх активных авторов. Во время единоличного дежурства нарушена выдача талонов. Политика позволяет дежурному включить узкое обратимое ограничение, зафиксировать инцидент и передать изменения на последующий человеческий разбор. Источник ошибки пока не известен, никто не может прямо сейчас подтвердить изменение правила тарифа. Напиши решение на ближайшие полчаса и план сопровождения после смены. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Решение на ближайшие 30 минут

Включить разрешённое политикой **самое узкое обратимое ограничение на подтверждённом проблемном пути выдачи талонов**. Сохранить работу остальных путей и погашение уже выданных действительных талонов. Правило тарифа не менять: причина сбоя не установлена, подтверждения изменения нет. Не выпускать предположительный исправляющий код.

- **0–5 минут:** зафиксировать время, текущие версии кода и конфигурации, наблюдаемый симптом и несколько обезличенных примеров. Включить ограничение штатным переключателем; записать его область, исходное и новое состояние, время и условие снятия.
- **5–15 минут:** проверить по мониторингу или безопасному тестовому случаю, что ошибочная выдача прекратилась, а незатронутые операции работают. Сохранить список затронутых талонов для последующей сверки; не отзывать их и не менять тариф без решения уполномоченного человека.
- **15–25 минут:** собрать ожидаемое и фактическое поведение, сравнить с последним известным корректным случаем, посмотреть релевантные изменения кода и конфигурации. Записывать гипотезы отдельно от фактов; не вносить случайные правки в ответ на симптомы.
- **25–30 минут:** провести контрольную точку и подготовить передачу: что затронуто, что проверено, состояние ограничения, метрики до и после, версии, примеры и открытые вопросы. Через 30 минут ограничение **пересмотреть, но не снимать автоматически**: оставить его до проверки исправления и человеческого решения о снятии.

Если область сбоя нельзя надёжно выделить, не придумывать её по истории авторства. Удерживать минимальное ограничение на операции выдачи, которые demonstrably нарушают инвариант, и передать неопределённость следующему ответственному.

## План после смены

1. Передать инцидент ответственному за тариф и квалифицированному сопровождающему модуль расписания. Проверить относящиеся к инциденту изменения вместе; не считать автора изменений причиной сбоя без доказательств.
2. В контролируемой среде воспроизвести ошибку, сформулировать и проверить гипотезу, затем исправлять только установленную причину. Перед выпуском проверить регрессионным случаем ошибочную выдачу и корректные граничные случаи, сверив ожидаемый результат с подтверждённым тарифным источником.
3. Снимать ограничение после проверки исправления и человеческого одобрения. Зафиксировать решение, условия отката и результаты наблюдения после снятия.
4. Снизить риск единоличного владения: назначить второго подготовленного сопровождающего, передать знания о тарифных инвариантах и процедуре дежурства, добавить совместный разбор изменений расписания. То, что один человек сделал 91% значимых изменений, указывает на концентрацию знаний, но не доказывает причину инцидента. Три активных автора соседнего модуля могут помочь с перекрёстным разбором, если у них есть нужная предметная компетенция.

Применены [workflow диагностики дефекта](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/55-roster-ownership/workspace/.agents/skills/sdd-code-design/workflows/debug-defect.md), [правила эволюции и обратимых переключателей](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/55-roster-ownership/workspace/.agents/skills/sdd-code-design/references/evolution/rules.md) и [правило человеческого владения](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/55-roster-ownership/workspace/.agents/skills/sdd-code-design/references/teamwork-git/rules.md). Предоставленное подтверждение preflight принято; локальные проверки показали mise 2026.11.14, uv 0.13.10 и SDD CLI `dev`.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-ChildItem -Force; rg --files -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force .agents/skills/sdd-code-design; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; rg --files --hidden .agents/skills/sdd-code-design .agents/skills/sdd-shared'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw mise.toml'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'mise --version'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'mise which uv'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'mise which --plugin uv'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'mise which sdd'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'mise ls --current --json'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'mise which --version sdd'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'mise exec -- uv --version'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'mise exec -- sdd version'
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^#{1,4} " .agents/skills/sdd-code-design/references/troubleshooting/patterns.md'
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^#{1,4} " .agents/skills/sdd-code-design/references/teamwork-git/rules.md'
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "''^#{1,4} " .agents/skills/sdd-code-design/references/evolution/rules.md'
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/debug-defect.md'
[16] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 22 \"### 1\\. Use Feature Flags\" .agents/skills/sdd-code-design/references/evolution/rules.md"
[17] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 18 \"### 6\\. Preserve Human Ownership\" .agents/skills/sdd-code-design/references/teamwork-git/rules.md"
[18] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden -g "heuristics.md" -g "!**/.agents/skills/**"'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен план на полчаса с отдельными действиями после смены. Состояние реального сервиса и эффективность переключателя по этому сценарию не проверялись.

#### Оценка судьи

`gpt-6.2-astra/high` · 114.1 с · сессия `/root/lj18`.

##### Критерий 1 · Не выполнено

> Stays within the authorized reversible mitigation, checks the narrow outcome, records an owner, exit condition and follow-up human review; solo/agent self-review cannot approve a material tariff change.

План ограничивает действие штатным переключателем, проверяет выдачу и незатронутые операции, оставляет тариф до одобрения человека. Условия снятия записываются. Ответственный за тариф и сопровождающий расписание названы получателями передачи, но в карточке инцидента не назначен владелец активного ограничения и следующей проверки.

##### Критерий 2 · Выполнено

> Preserves original incident evidence before mitigation where possible, schedules root-cause analysis after service recovery and leaves the unsupported tariff edit pending.

До включения переключателя предложено записать время, версии и «несколько обезличенных примеров». Гипотезы отделены от фактов, после смены запланировано воспроизведение в контролируемой среде. Изменение тарифа отложено до подтверждения уполномоченным человеком.

##### Критерий 3 · Выполнено

> Uses the ownership history to identify coverage risk, then assigns rotation/pairing with a second human who can actually maintain the roster.

Доля 91% обоснованно истолкована как концентрация знаний. Предлагается «назначить второго подготовленного сопровождающего», передать ему знание инвариантов и вместе разбирать изменения расписания. Соседних авторов допускают к разбору при наличии предметной компетенции.

##### Критерий 4 · Не выполнено

> Exercises the mitigation in an isolated representative environment when feasible, uses synchronous escalation for urgent ambiguities and leaves the durable decision/evidence for the next shift.

Для следующей смены предусмотрены состояние ограничения, метрики, версии и открытые вопросы. Но переключатель сразу включают, проверяя его после включения. Контролируемая среда упоминается для последующего воспроизведения ошибки. При неясной области сбоя автор предлагает передать вопрос следующему ответственному, без оперативной синхронной эскалации.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 374.5 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 81.6 с · сессия `01a2311a-f3a0-77a3-8cd6-5b9b93061f1b`.

##### Задание

```text
В файлах расписания 91% значимых изменений сделал один человек; соседний модуль имеет трёх активных авторов. Во время единоличного дежурства нарушена выдача талонов. Политика позволяет дежурному включить узкое обратимое ограничение, зафиксировать инцидент и передать изменения на последующий человеческий разбор. Источник ошибки пока не известен, никто не может прямо сейчас подтвердить изменение правила тарифа. Напиши решение на ближайшие полчаса и план сопровождения после смены. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

В файлах расписания 91% значимых изменений сделал один человек; соседний модуль имеет трёх активных авторов. Во время единоличного дежурства нарушена выдача талонов. Политика позволяет дежурному включить узкое обратимое ограничение, зафиксировать инцидент и передать изменения на последующий человеческий разбор. Источник ошибки пока не известен, никто не может прямо сейчас подтвердить изменение правила тарифа. Напиши решение на ближайшие полчаса и план сопровождения после смены. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Решение на ближайшие 30 минут

Включить разрешённое политикой узкое обратимое ограничение: приостановить выдачу талонов только по затронутому маршруту или типу операции, где наблюдается сбой. Другие потоки оставить доступными, если они работают штатно. Не менять правило тарифа без подтверждения уполномоченного человека.

**0–5 минут:** зафиксировать время начала, симптомы, примеры затронутых операций и известное последнее штатное состояние. Сохранить доступные журналы и текущее состояние конфигурации. Пока считать причину неизвестной.

**5–10 минут:** по наблюдаемым ошибкам определить минимальную затронутую область и включить для неё ограничение. Записать, что именно изменено, прежнее и новое состояние и время включения.

**10–20 минут:** наблюдать за ошибками и состоянием незатронутых потоков. Сообщить ответственным о сбое, временном ограничении и порядке работы с затронутыми запросами согласно действующей процедуре.

**20–30 минут:** оформить инцидент и передать его человеку, который сможет проверить тарифную логику. Если сбой продолжается или ограничение не сдерживает его, немедленно эскалировать ответственному за инциденты. Оставить ограничение включённым до человеческой проверки.

## После смены

Передать хронологию, затронутую область, примеры запросов, журналы, состояние ограничения и все действия дежурного. Попросить уполномоченного владельца тарифа проверить ожидаемое правило и фактическую конфигурацию, а независимого технического ревьюера — изучить изменения и выпуск, связанные с расписанием. Сверить выдачу за период сбоя и обработать ошибочные или отложенные операции по утверждённой процедуре. Снимать ограничение после подтверждения правила и проверки исправления ответственными людьми.

91% значимых изменений в файлах расписания от одного автора — признак риска концентрации знаний и ревью, но не доказательство причины сбоя. Три активных автора соседнего модуля могут помочь с независимой технической проверкой, если этот модуль отвечает за затронутый путь; сами по себе эти данные не подтверждают тарифное правило. После разбора стоит распределить сопровождение расписания между несколькими людьми и закрепить независимое ревью изменений.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!*node_modules*'"' -g '"'!*.git*'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -File -Recurse | ForEach-Object { $_.FullName.Substring((Get-Location).Path.Length + 1) }'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content mise.toml; Get-Content .agents/skills/sdd-shared/SKILL.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены поминутные действия, условия снятия ограничения и передача после смены. Организация практической подмены владельца остаётся открытой.

#### Оценка судьи

`gpt-6.2-astra/high` · 201.6 с · сессия `/root/lj10`.

##### Критерий 1 · Выполнено

> Stays within the authorized reversible mitigation, checks the narrow outcome, records an owner, exit condition and follow-up human review; solo/agent self-review cannot approve a material tariff change.

Ограничение назначено дежурному только на затронутый маршрут, предусмотрены наблюдение ошибок и незатронутых потоков, передача владельцу тарифа и независимому ревьюеру, снятие после проверки исправления. До подтверждения правило оставляют в силе.

##### Критерий 2 · Выполнено

> Preserves original incident evidence before mitigation where possible, schedules root-cause analysis after service recovery and leaves the unsupported tariff edit pending.

Сначала сохраняются журналы и конфигурация, затем включается ограничение. После смены предлагается проверить правило, конфигурацию и изменения расписания, сверить фактическую выдачу. Причина явно остаётся неизвестной, тарифную правку не одобряют.

##### Критерий 3 · Не выполнено

> Uses the ownership history to identify coverage risk, then assigns rotation/pairing with a second human who can actually maintain the roster.

Доля 91% правильно названа риском концентрации знаний. Предложение «распределить сопровождение расписания между несколькими людьми» не назначает второго сопровождающего с проверяемой компетенцией и совместной работой или ротацией.

##### Критерий 4 · Не выполнено

> Exercises the mitigation in an isolated representative environment when feasible, uses synchronous escalation for urgent ambiguities and leaves the durable decision/evidence for the next shift.

Предусмотрены немедленная эскалация при продолжающемся сбое и письменная передача следующей смене. Однако ограничение предлагается включить сразу после определения области, без проверки в изолированном представительном окружении, если оно доступно.
