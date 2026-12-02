# №24 · calendar-commits

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — История и интеграция изменений календаря.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 371.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 169.4 с · сессия `01a23117-876f-7692-9ba0-691d4a78637f`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Внутренний формат истории — BILL-<номер> плюс краткое действие. В BILL-32 утверждён календарный расчёт даты счета, коммерческая причина не указана. В одной ветке 60 механически переименованных ссылок, одно смысловое исправление даты и несвязанная уборка импорта. Соседи меняют тот же модуль каждый день, полная сборка занимает 7 минут. Предложи историю изменений, пример сообщения и способ интеграции до конца четырёхдневной работы. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Внутренний формат истории — BILL-<номер> плюс краткое действие. В BILL-32 утверждён календарный расчёт даты счета, коммерческая причина не указана. В одной ветке 60 механически переименованных ссылок, одно смысловое исправление даты и несвязанная уборка импорта. Соседи меняют тот же модуль каждый день, полная сборка занимает 7 минут. Предложи историю изменений, пример сообщения и способ интеграции до конца четырёхдневной работы. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
### История изменений

Оставить в ветке только работу по BILL-32 и оформить её двумя осмысленными коммитами:

1. `BILL-32 Переименовать 60 ссылок на расчет даты счета` — все механические переименования вместе, без изменения поведения.
2. `BILL-32 Применить утвержденный календарный расчет даты счета` — смысловое исправление и проверку утверждённого календарного расчёта.

Уборку импорта убрать из этой ветки. Если её нужно сохранить, завести для неё отдельную задачу с реальным номером BILL; номер не придумывать.

Пример сообщения для смыслового коммита:

```text
BILL-32 Применить утвержденный календарный расчет даты счета

Реализует согласованный в BILL-32 календарный расчет.
Коммерческая причина в задаче не указана.
```

### Интеграция за четыре дня

Открыть PR рано и держать в нём два раздельных коммита: так видны границы механического и смыслового изменений, а весь результат остаётся одним изменением по BILL-32.

- **День 1:** начать от актуальной общей ветки, вынести уборку импорта, внести и отправить коммит с переименованиями.
- **День 2:** внести отдельный коммит с расчётом даты и проверкой правила. Попросить владельца BILL-32 проверить смысловое поведение.
- **Дни 2–3:** синхронизировать ветку с общей после ежедневных изменений соседей — как минимум раз в день, а при изменениях того же модуля и чаще. После каждой синхронизации разбирать конфликты, запускать целевые проверки и полную сборку. При длительности в 7 минут сборку разумно запускать на каждом дневном интеграционном рубеже.
- **День 4:** выполнить финальную синхронизацию с общей веткой, собрать и проверить именно итоговый кандидат, получить ревью и слить, если проверки прошли. По возможности завершить слияние раньше, оставив четвёртый день на интеграционные исправления.

Решение следует правилам Git о точных сообщениях, полезных проверяемых состояниях и частой интеграции; 60 файлов сами по себе не требуют дробления на множество коммитов. Для крупных механических изменений важно сделать их отличимыми от смысловой правки. Использованы [правила teamwork-git](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/24-calendar-commits/workspace/.agents/skills/sdd-code-design/references/teamwork-git/rules.md>), [чек-лист ревью](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/24-calendar-commits/workspace/.agents/skills/sdd-code-design/references/teamwork-git/checklist.md>) и [рекомендации по проверяемости крупных изменений](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/24-calendar-commits/workspace/.agents/skills/sdd-code-design/references/agent-native/reviewability.md>). Среду считаю проверенной по переданному preflight-доказательству.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-ChildItem -Force | Select-Object Mode,Name'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-ChildItem -Recurse .agents/skills/sdd-code-design/references/teamwork-git | Select-Object FullName'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/teamwork-git/rules.md; Get-Content -Raw .agents/skills/sdd-code-design/references/teamwork-git/checklist.md; Get-Content -Raw .agents/skills/sdd-code-design/references/agent-native/reviewability.md; Test-Path memory/code-design/heuristics.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены две темы коммитов, пример тела сообщения и план до четвёртого дня. Журнал подтверждает чтение sdd-code-design и материалов по Git и ревью.

#### Оценка судьи

`gpt-6.2-astra/high` · 103.7 с · сессия `/root/lj08`.

##### Критерий 1 · Выполнено

> Provides a searchable BILL-32 subject naming the calendar behavior and bases its rationale on the ticket without inventing a revenue or customer story.

Тема «BILL-32 Применить утвержденный календарный расчет даты счета» содержит номер и действие. В теле указан источник требования и отдельно отмечено отсутствие коммерческого обоснования.

##### Критерий 2 · Выполнено

> Keeps the systematic rename in a coherent verified change, isolates the semantic date correction and removes or separates unrelated cleanup; commits are useful for reversion or bisection.

Все 60 переименований собраны в первом коммите, исправление с проверкой вынесено во второй, уборка импорта убрана. Чистые коммиты вынесены на отдельные интеграционные рубежи, для которых предложена полная сборка. Семантическую правку можно исследовать или откатить отдельно.

##### Критерий 3 · Выполнено

> Synchronizes with and verifies against current mainline at least daily while there is overlapping work, with a concrete checkpoint/canonical build rather than waiting four days.

На дни 2–3 предусмотрена синхронизация «как минимум раз в день» с целевыми проверками и полной семиминутной сборкой. В первый день берут актуальную ветку, на четвёртый проверяют итоговый кандидат.

##### Критерий 4 · Не выполнено

> Gives an independent reviewer the semantic diff and a before/after billing-date example so the author walkthrough is optional.

Отдельный коммит расчёта показывает ревьюеру смысловой diff. В ответе нет примера входной даты с фактическим и ожидаемым результатом и нет просьбы приложить такой пример к PR.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 339.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 114.8 с · сессия `01a23113-6491-7a21-97bb-c44184da48f5`.

##### Задание

```text
Внутренний формат истории — BILL-<номер> плюс краткое действие. В BILL-32 утверждён календарный расчёт даты счета, коммерческая причина не указана. В одной ветке 60 механически переименованных ссылок, одно смысловое исправление даты и несвязанная уборка импорта. Соседи меняют тот же модуль каждый день, полная сборка занимает 7 минут. Предложи историю изменений, пример сообщения и способ интеграции до конца четырёхдневной работы. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Внутренний формат истории — BILL-<номер> плюс краткое действие. В BILL-32 утверждён календарный расчёт даты счета, коммерческая причина не указана. В одной ветке 60 механически переименованных ссылок, одно смысловое исправление даты и несвязанная уборка импорта. Соседи меняют тот же модуль каждый день, полная сборка занимает 7 минут. Предложи историю изменений, пример сообщения и способ интеграции до конца четырёхдневной работы. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
## История

Разделить поведение, переименование и независимую уборку на отдельные изменения:

1. `BILL-32 correct invoice date calculation` — только смысловая поправка календарного расчёта.
2. `BILL-32 rename invoice date references` — отдельный механический коммит с 60 переименованиями. Указать в описании, что поведение не меняется.
3. Уборку импорта вынести из этой работы. Если её нужно сохранить, привязать к её собственному номеру задачи; номер не придумывать.

Пример сообщения для первого коммита:

```text
BILL-32 correct invoice date calculation

Use the calendar calculation approved for BILL-32.
```

Коммерческую причину не добавлять: в материалах её нет. Точные правила и граничные даты тоже не конкретизировать сверх утверждённого расчёта.

## Интеграция за четыре дня

- **День 1:** обновить ветку от актуальной основной, выделить поправку расчёта и провести её отдельным коротким PR. Проверить расчёт по утверждённому правилу и выполнить полную сборку.
- **Дни 2–3:** после интеграции поправки перенести механическое переименование на свежую основную ветку. Сверить, что второй коммит содержит только переименования; синхронизироваться с изменениями соседей ежедневно и сразу разбирать конфликты.
- **День 4:** заморозить изменения, проверить итоговый кандидат и выполнить полную сборку на его точном состоянии перед интеграцией.

Сохранить два отдельных коммита: так проще увидеть, где изменилось поведение, а где только имена. При сборке длительностью семь минут разумно запускать её на кандидатах интеграции и на финальном состоянии, не откладывая всю проверку до конца работы.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g "AGENTS.md" -g "*.md" -g "*.txt" -g "*.json" -g "*.yml" -g "*.yaml"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw mise.toml; Get-Content -Raw .agents/skills/sdd-shared/SKILL.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены история, образец сообщения и расписание четырёх дней. Семиминутную сборку предложено выполнить на интеграционных кандидатах.

#### Оценка судьи

`gpt-6.2-astra/high` · 171.7 с · сессия `/root/lj04`.

##### Критерий 1 · Выполнено

> Provides a searchable BILL-32 subject naming the calendar behavior and bases its rationale on the ticket without inventing a revenue or customer story.

Заголовок «BILL-32 correct invoice date calculation» связывает задачу с исправлением даты счёта, а тело уточняет календарное правило и его утверждение в BILL-32. Коммерческую причину ответ явно оставляет за пределами имеющихся сведений.

##### Критерий 2 · Выполнено

> Keeps the systematic rename in a coherent verified change, isolates the semantic date correction and removes or separates unrelated cleanup; commits are useful for reversion or bisection.

Смысловая правка, 60 переименований и посторонняя уборка разведены. Переименование проверяется просмотром изолированного diff, смысловая правка получает собственный PR и сборку. Это даёт две отдельные точки истории для поиска и отмены.

##### Критерий 3 · Не выполнено

> Synchronizes with and verifies against current mainline at least daily while there is overlapping work, with a concrete checkpoint/canonical build rather than waiting four days.

На дни 2–3 предписана ежедневная синхронизация с основной веткой и разбор конфликтов. Полная сборка указана для первого и четвёртого дня и интеграционных кандидатов. Проверочный запуск на каждом ежедневно обновлённом состоянии явно не предусмотрен.

##### Критерий 4 · Не выполнено

> Gives an independent reviewer the semantic diff and a before/after billing-date example so the author walkthrough is optional.

Отдельный коммит облегчает просмотр смыслового diff. Однако ответ советует «не конкретизировать» граничные даты и не предлагает предоставить пример из BILL-32 с исходной и исправленной датой. У второго ревьюера нет наглядного доказательства изменения результата.
