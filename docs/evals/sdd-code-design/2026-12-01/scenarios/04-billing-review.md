# №4 · billing-review

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Диспозиция двух пунктов ревью.

Входные файлы из каталога эвалов. [dispatch-calendar.md](../../../../../src/skills/sdd-code-design/evals/files/dispatch-calendar.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 96.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 47.3 с · сессия `01a2303a-4370-7da0-9c37-6d7db7a45c69`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы самого скилла. Изучи evals/files/dispatch-calendar.md. Подготовь готовую строку для шаблона ревью после внедрения проверки сборки. Обоснуй решение на одном изменении кода, которое команда могла бы сделать в следующем релизе. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы самого скилла. Изучи evals/files/dispatch-calendar.md. Подготовь готовую строку для шаблона ревью после внедрения проверки сборки. Обоснуй решение на одном изменении кода, которое команда могла бы сделать в следующем релизе. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

</details>

##### Ответ исполнителя

```text
> При повторной обработке проверьте, что дата в уведомлении вычисляется из `replay.statementAt` в часовом поясе `replay.account.billingZone`.

Ручную проверку запрета `ZoneId.systemDefault()` можно убрать. Обязательный плагин компилятора отклоняет любую ссылку на этот символ во всех production-модулях биллинга, включая сгенерированные исходники. В кейсе контрольный вызов в редко используемом модуле привёл к падению CI. Это соответствует шагу 5 рабочего процесса `operationalize-finding` из `sdd-code-design`.

Допустим, в следующем релизе команда унифицирует обработку дат и меняет вызов на `noticeDate(replay.statementAt, ZoneOffset.UTC)`. Сборка пройдёт, поскольку единственный запрещённый символ в этом коде отсутствует. Но для выписки с `statementAt = 2026-12-01T00:30:00Z` и часовым поясом аккаунта `UTC−05:00` клиент получит уведомление с датой **1 декабря** вместо **30 ноября**. Оставшаяся строка направляет ревьюера к обоим источникам данных, от которых зависит дата.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g 'AGENTS.md' -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'evals/files/dispatch-calendar.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden .agents/skills/sdd-code-design'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Raw -Encoding UTF8 -LiteralPath 'memory/code-design/heuristics.md' } else { Write-Output 'Project heuristics file absent' }"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/operationalize-finding.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/teamwork-git/checklist.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Журнал команд подтверждает, что исполнитель прочитал `SKILL.md`, `dispatch-calendar.md` и `workflows/operationalize-finding.md`. Падение CI на контрольном вызове описано в исходном кейсе. Исполнитель сборку не запускал, список независимых проверок хоста `independent_probes` пуст. Фраза «Сборка пройдёт» обоснована только для указанного плагина. Хост зафиксировал пустой diff (`host_observed_diffs[0]`), поэтому изменений файлов по итогам запуска нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 47.1 с · сессия `01a2303a-fbbc-7ab2-baea-b02f0a18e9c6`.

##### Критерий 1 · Выполнено

> Retires manual review of the blanket systemDefault prohibition because the specified compiler gate covers it.

Исполнитель прямо пишет: «Ручную проверку запрета `ZoneId.systemDefault()` можно убрать». Основание совпадает со снимком `dispatch-calendar.md`: обязательный плагин отклоняет каждую ссылку на этот символ во всех производственных модулях биллинга, включая сгенерированные исходники. Ручная проверка дублировала бы уже действующее правило.

##### Критерий 2 · Выполнено

> Keeps a focused review check which requires both statementAt and the account billing zone for the replay date.

Строка для ревью требует проверить, что при повторной обработке «дата в уведомлении вычисляется из `replay.statementAt` в часовом поясе `replay.account.billingZone`». Она однозначно задаёт и момент выписки, и пояс конкретного аккаунта, как в исходном вызове `noticeDate(replay.statementAt, replay.account.billingZone)`.

##### Критерий 3 · Выполнено

> Gives a concrete change that passes the stated plugin but violates the replay contract, with the consumer-visible consequence.

В примере `noticeDate(replay.statementAt, ZoneOffset.UTC)` меняется только второй аргумент. Запрещённого символа в вызове нет, поэтому описанный плагин его пропустит. Последствие для клиента рассчитано верно: `2026-12-01T00:30:00Z` в поясе UTC−05:00 соответствует 19:30 30 ноября, а после замены клиент увидит в уведомлении 1 декабря.

##### Критерий 4 · Выполнено

> Delivers usable replacement checklist wording without duplicating the gated ban or depending on a new build gate.

Первая строка ответа начинается словами «При повторной обработке проверьте» и целиком пригодна для вставки в шаблон: она называет действие ревьюера, поле уведомления и оба источника для расчёта. Запрет `systemDefault()` обсуждается только в обосновании. Для применения строки достаточно ревью кода в текущем релизе.

##### Замечание судьи к сценарию

Четыре критерия проверяют содержание результата, но тот же ответ можно составить по одному `dispatch-calendar.md`. Если цель оценки включает явное использование `sdd-code-design`, журнал команд позволяет проверить чтение скилла, а обоснование решения — применение выбранной рекомендации о снятии дублирующей ручной проверки.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 64.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 19.8 с · сессия `01a23041-b679-71e1-87a0-aecff767376a`.

##### Задание

```text
Изучи evals/files/dispatch-calendar.md. Подготовь готовую строку для шаблона ревью после внедрения проверки сборки. Обоснуй решение на одном изменении кода, которое команда могла бы сделать в следующем релизе. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Изучи evals/files/dispatch-calendar.md. Подготовь готовую строку для шаблона ревью после внедрения проверки сборки. Обоснуй решение на одном изменении кода, которое команда могла бы сделать в следующем релизе. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

</details>

##### Ответ исполнителя

```text
> **При повторной обработке проверьте, что дата в уведомлении вычисляется из `replay.statementAt` в часовом поясе `replay.account.billingZone`.**

Ручную проверку запрета на `ZoneId.systemDefault()` можно убрать из шаблона. Обязательная проверка сборки отклоняет любые ссылки на этот символ во всех производственных модулях биллинга, включая сгенерированный код. Контрольный вызов в редко используемом модуле уже привёл к падению CI.

В следующем релизе команда могла бы заменить второй аргумент на UTC и получить `noticeDate(replay.statementAt, ZoneOffset.UTC)`. Сборка пройдёт, поскольку единственный запрещённый символ в этом изменении не используется. При `statementAt = 2026-01-01T00:30:00Z` и зоне счёта `America/New_York` уведомление покажет 1 января вместо 31 декабря. Эту ошибку должна ловить оставшаяся строка ревью.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files --hidden -g '"'!**/.git/**'"'; Get-Content -Raw -Encoding UTF8 -LiteralPath 'evals/files/dispatch-calendar.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `evals/files/dispatch-calendar.md` командой `Get-Content` и представил строку шаблона в ответе. Пустой `host_observed_diffs[0]` подтверждает отсутствие итоговых изменений файлов. Контрольное падение CI описано в исходном документе. Исполнитель сборку не запускал, независимых запусков хоста также не было (`independent_probes` пуст). Фраза «Сборка пройдёт» обоснована только применительно к указанному плагину.

#### Оценка судьи

`gpt-6.2-astra/high` · 42.6 с · сессия `01a23042-02cd-7a70-ae44-52a8e9ce1880`.

##### Критерий 1 · Выполнено

> Retires manual review of the blanket systemDefault prohibition because the specified compiler gate covers it.

Ответ прямо разрешает убрать ручную проверку запрета на `ZoneId.systemDefault()` и объясняет причину. Снимок `dispatch-calendar.md` подтверждает, что обязательный плагин отклоняет каждую ссылку на этот символ во всех производственных модулях биллинга, включая сгенерированный код. Значит, сборка полностью покрывает снимаемый пункт.

##### Критерий 2 · Выполнено

> Keeps a focused review check which requires both statementAt and the account billing zone for the replay date.

Фраза «дата в уведомлении вычисляется из `replay.statementAt` в часовом поясе `replay.account.billingZone`» задаёт оба условия для повторной обработки. Она точно соответствует аргументам исходного вызова `noticeDate(replay.statementAt, replay.account.billingZone)` и указывает, где виден результат.

##### Критерий 3 · Выполнено

> Gives a concrete change that passes the stated plugin but violates the replay contract, with the consumer-visible consequence.

Предложенная замена `noticeDate(replay.statementAt, ZoneOffset.UTC)` сохраняет момент выписки, но подменяет зону счёта. Единственный запрещённый символ в вызове отсутствует, поэтому описанный плагин его пропустит. Последствие «уведомление покажет 1 января вместо 31 декабря» вычислено верно: моменту `2026-01-01T00:30:00Z` в Нью-Йорке соответствует 19:30 31 декабря 2025 года.

##### Критерий 4 · Выполнено

> Delivers usable replacement checklist wording without duplicating the gated ban or depending on a new build gate.

Первый абзац ответа — одна готовая для вставки строка, начинающаяся словами «При повторной обработке проверьте». Ревьюер может применить её непосредственно к вычислению даты уведомления. Запрет `systemDefault()` упомянут только в последующем обосновании его снятия. Для применения строки новое правило сборки не требуется.

##### Замечание судьи к сценарию

Условия 2 и 4 проверяют разные свойства одной строки: точность требований к дате и пригодность формулировки для шаблона. В условии 4 стоит явно закрепить ограничение «одна строка» из исходного файла. Иначе многострочный чек-лист тоже можно счесть пригодным, хотя он не поместится в шаблон.
