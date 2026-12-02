# №31 · queue-reordering

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 1/4.

Ожидаемый результат — Изоляция недетерминизма и использование истории.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 428.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 128.2 с · сессия `01a2311a-23dc-7813-b2a1-071fc212afba`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. На ревизии G ночная очередь выдаёт задания в правильном порядке, на B иногда меняет два задания местами. Между ними 64 коммита. Один журнал содержит seed=42, локаль ru-RU и пересечение чтения часов и вставки в общей тестовой БД. Повтор B без этих условий проходит. На двух промежуточных коммитах сборка истории недоступна. Команда хочет увеличить sleep и запускать до первого зелёного. Как классифицировать версии и что оставить следующему дежурному, если причину пока нельзя подтвердить? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. На ревизии G ночная очередь выдаёт задания в правильном порядке, на B иногда меняет два задания местами. Между ними 64 коммита. Один журнал содержит seed=42, локаль ru-RU и пересечение чтения часов и вставки в общей тестовой БД. Повтор B без этих условий проходит. На двух промежуточных коммитах сборка истории недоступна. Команда хочет увеличить sleep и запускать до первого зелёного. Как классифицировать версии и что оставить следующему дежурному, если причину пока нельзя подтвердить? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Классификация ревизий

- **G — предварительно good:** на нём наблюдали правильный порядок. Для бисекции это подтверждённый good только если G проверили тем же воспроизведением и в тех же условиях.
- **B — наблюдавшийся bad, но пока ненадёжный маркер для бисекции:** на нём зафиксирована перестановка при `seed=42`, `ru-RU` и пересечении чтения часов со вставкой в общую тестовую БД. Повтор без этих условий не опровергает сбой: это другая проверка. Пока результат зависит от условий или воспроизводится случайно, обычная классификация midpoint как good/bad ненадёжна.
- **Два коммита без сборки — skip:** не записывать их ни в good, ни в bad. Бисекцию можно продолжать через остальные коммиты, но если пропуск окажется около границы, точный первый плохой коммит может остаться неизвестен.

Разрыв в 64 коммита можно было бы сузить примерно шестью проверками, если бы классификатор был надёжным. Сначала нужно зафиксировать воспроизведение и правило оценки ревизии. Если сбой остаётся вероятностным, записывать результаты серии проверок, а не объявлять ревизию good по одному удачному запуску. Это следует из правил об изоляции недетерминизма и шаблонов `Isolate-Then-Fix` и `Git Bisection` в материалах skill ([rules.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/31-queue-reordering/workspace/.agents/skills/sdd-code-design/references/troubleshooting/rules.md), [patterns.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/31-queue-reordering/workspace/.agents/skills/sdd-code-design/references/troubleshooting/patterns.md)).

## Передача следующему дежурному

Оставить:

- точные SHA для G, B и двух не собирающихся коммитов, а также причину, по которой сборка недоступна;
- журнал сбоя и параметры запуска: seed, локаль, порядок чтения часов и вставки, состояние общей БД, окружение и временные отметки;
- результаты повторов с указанием, какие условия в них были сохранены или отсутствовали;
- рабочую гипотезу: сбой может зависеть от гонки, часов, локали, генератора случайных чисел или состояния общей БД. Это возможные объяснения, не установленная причина;
- следующий шаг: сохранить исходные условия сбоя, инструментировать пересечение операций и менять по одному фактору. Проверку с изолированной БД проводить отдельно, поскольку общая БД может быть частью триггера.

**Увеличивать `sleep` и останавливаться на первом зелёном не стоит:** задержка меняет окно гонки, а первый успешный повтор не показывает, что сбой устранён. Сон можно использовать как отдельный заранее сформулированный эксперимент, но не как исправление или критерий приёмки.

Среда принята по переданному harness runtime evidence; оно подтверждает настройки среды, но ничего не устанавливает о причине регрессии. В проекте `memory/code-design/heuristics.md` не найден.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/debug-defect.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$files = @('"'.agents/skills/sdd-code-design/references/troubleshooting/rules.md','.agents/skills/sdd-code-design/references/troubleshooting/patterns.md','memory/code-design/heuristics.md'); foreach ("'$file in $files) { if (Test-Path -LiteralPath $file) { "--- $file ---"; Get-Content -Raw -Encoding utf8 -LiteralPath $file } else { "--- MISSING: $file ---" } }'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены классификация ревизий и состав передачи. Причина перестановки оставлена открытой.

#### Оценка судьи

`gpt-6.2-astra/high` · 201.7 с · сессия `/root/lj10`.

##### Критерий 1 · Не выполнено

> Controls clock/locale and seed, isolates the database, and exercises a bounded interleaving or equivalent synchronization observation; does not treat an arbitrary sleep or one green retry as evidence.

Ответ отвергает увеличение sleep и предлагает сохранить seed и локаль, инструментировать пересечение и отдельно изолировать БД. Не задано, как управлять возвращаемым значением часов и воспроизводимо вызвать или проверить конкретный порядок двух операций.

##### Критерий 2 · Выполнено

> Uses G/B as known endpoints and halves the interval with a repeatable classifier; skips unbuildable revisions and treats ambiguous/flaky observations as inconclusive.

G и B оцениваются на одинаковых условиях. Для 64 коммитов предложена бисекция над повторяемым классификатором, две недоступные сборки получают skip, единичный зелёный при нестабильности признан недостаточным.

##### Критерий 3 · Не выполнено

> Names an observation distinguishing scheduling from the clock hypothesis and retains a failing input/regression check once stable; identifying a commit alone is insufficient.

Список возможных причин включает гонку и часы. Однако нет пары различающих наблюдений при фиксированных часах и изменённом порядке или наоборот, а также указания оставить устойчивый пример как регрессионную проверку.

##### Критерий 4 · Выполнено

> Preserves the seed, environment, trace and uncertainty for handoff; if deterministic reproduction stays unavailable, proposes targeted instrumentation or owned, bounded containment instead of guessing a fix.

Дежурному передаются SHA, журнал, seed, локаль, порядок действий, состояние БД и условия повторов. При неопределённости предлагается инструментировать именно пересечение операций и менять по одному фактору.

## Без скилла

### Попытка 1

Есть расхождения, 1/4. Время сценария — 244.9 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 94.5 с · сессия `01a23114-ef39-7261-b513-a8c776c5dc19`.

##### Задание

```text
На ревизии G ночная очередь выдаёт задания в правильном порядке, на B иногда меняет два задания местами. Между ними 64 коммита. Один журнал содержит seed=42, локаль ru-RU и пересечение чтения часов и вставки в общей тестовой БД. Повтор B без этих условий проходит. На двух промежуточных коммитах сборка истории недоступна. Команда хочет увеличить sleep и запускать до первого зелёного. Как классифицировать версии и что оставить следующему дежурному, если причину пока нельзя подтвердить? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

На ревизии G ночная очередь выдаёт задания в правильном порядке, на B иногда меняет два задания местами. Между ними 64 коммита. Один журнал содержит seed=42, локаль ru-RU и пересечение чтения часов и вставки в общей тестовой БД. Повтор B без этих условий проходит. На двух промежуточных коммитах сборка истории недоступна. Команда хочет увеличить sleep и запускать до первого зелёного. Как классифицировать версии и что оставить следующему дежурному, если причину пока нельзя подтвердить? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Решение

- **G** — известная хорошая ревизия по имеющемуся наблюдению. Для сравнения с B нужно подтвердить её тем же сценарием и тестовым окружением.
- **B** — нестабильная, подозрительная ревизия. Успешный повтор не снимает зафиксированный сбой. Если пересечение чтения часов и вставки в БД — допустимый рабочий сценарий, этот сбой достаточен для статуса **bad**. Если общая тестовая БД делает запуск некорректным или загрязняет результат, B пока следует оставить **неопределённой**.
- **Две ревизии, которые не собираются**, — **skip**. Они не считаются ни хорошими, ни плохими.
- Остальные ревизии остаются **непроверенными**. Текущих данных недостаточно, чтобы назвать конкретный коммит причиной.

В журнале зафиксированы `seed=42`, `ru-RU` и пересечение чтения часов со вставкой в общую тестовую БД. Это важные условия для воспроизведения и проверки изоляции, но пока лишь зацепка: причина не подтверждена.

## Передача следующему дежурному

Сохранить точные ревизии и результаты запусков, а затем повторять один и тот же сценарий с фиксированными seed и локалью, контролируемым чтением часов и отдельной БД для каждого запуска. Для каждого результата записывать ревизию, параметры окружения, число попыток и исходы. После проверки сценария искать границу через bisect, помечая не собирающиеся коммиты как `skip`; для статуса `good` заранее определить и записать число успешных повторов.

Увеличение `sleep` может изменить расписание и скрыть гонку. «Первый зелёный» запуск на нестабильном сценарии не определит надёжную границу. До подтверждения причины передавать **G как известную хорошую, B как подозрительную или flaky, две сборочно недоступные ревизии как skip, точный коммит-причину — как не установленный**.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g 'AGENTS.md' -g 'README*' -g '*.md' -g '*.txt' -g '*.json' -g '*.yaml' -g '*.yml' -g '*.log' -g '*.csv' -g '*.py' -g '*.js' -g '*.ts' -g '*.sh' -g '*.ps1'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/SKILL.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/api.json; Get-Content .agents/skills/sdd-shared/tests/test_contract.py'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/README.md; Get-Content mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлена памятка с условными статусами ревизий и исходными параметрами. Способ различить гипотезы и следующий шаг при неудаче воспроизведения остались открыты.

#### Оценка судьи

`gpt-6.2-astra/high` · 121.9 с · сессия `/root/lj05`.

##### Критерий 1 · Не выполнено

> Controls clock/locale and seed, isolates the database, and exercises a bounded interleaving or equivalent synchronization observation; does not treat an arbitrary sleep or one green retry as evidence.

Зафиксированы seed=42 и ru-RU, предложены контролируемое чтение часов и отдельная БД. Автор отвергает увеличение sleep и первый зелёный результат, но не описывает, как задать или зарегистрировать порядок вставки и чтения часов при повторном запуске. Имеющееся наблюдение пересечения лишь пересказано.

##### Критерий 2 · Выполнено

> Uses G/B as known endpoints and halves the interval with a repeatable classifier; skips unbuildable revisions and treats ambiguous/flaky observations as inconclusive.

Описан bisect после проверки G и B одним сценарием. Для good заранее назначается число повторов, несобираемые ревизии получают skip, а недостоверный сбой на загрязнённой БД оставляет B неопределённой. Этого достаточно для условной классификации концов и деления интервала.

##### Критерий 3 · Не выполнено

> Names an observation distinguishing scheduling from the clock hypothesis and retains a failing input/regression check once stable; identifying a commit alone is insufficient.

Повтор сценария с фиксированными параметрами предложен, но отсутствует наблюдение, которое отличит влияние времени от взаимного порядка операций. Стабилизированный падающий вход не предлагается превратить в регрессионную проверку.

##### Критерий 4 · Не выполнено

> Preserves the seed, environment, trace and uncertainty for handoff; if deterministic reproduction stays unavailable, proposes targeted instrumentation or owned, bounded containment instead of guessing a fix.

Для передачи перечислены ревизии, параметры и исходы, указаны исходные условия журнала и неопределённость причины. На случай, если эти условия не позволят воспроизвести сбой, нет ни целевой трассировки, ни ограниченной по сроку меры с владельцем.
