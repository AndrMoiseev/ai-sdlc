# №30 · refund-midnight

**Со скиллом** — Есть расхождения, 2/5. **Без скилла** — Есть расхождения, 0/5.

Ожидаемый результат — Фальсифицируемый план диагностики даты.

## Со скиллом

### Попытка 1

Есть расхождения, 2/5. Время сценария — 106.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 40.7 с · сессия `01a2303d-c285-7bf3-a267-bea702e4c9cb`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Один возврат после полуночи попал в следующий отчётный день. Эталон из бухгалтерии: при локальном времени 00:05 и старой дате выписки ожидался предыдущий день. Трасса показывает выбор даты по дате выписки в основном пути и по now в запасном. Три попытки менять округление суммы не изменили ни трассу, ни результат. Общая сборка 12 минут, проверка одной выписки 2 секунды. Напиши запись для продолжения диагностики и минимальный следующий шаг. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Один возврат после полуночи попал в следующий отчётный день. Эталон из бухгалтерии: при локальном времени 00:05 и старой дате выписки ожидался предыдущий день. Трасса показывает выбор даты по дате выписки в основном пути и по now в запасном. Три попытки менять округление суммы не изменили ни трассу, ни результат. Общая сборка 12 минут, проверка одной выписки 2 секунды. Напиши запись для продолжения диагностики и минимальный следующий шаг. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Запись для продолжения диагностики

Один возврат в 00:05 по местному времени попал в новый отчётный день. По эталону бухгалтерии для этой выписки ожидался предыдущий день.

Трасса показывает два источника даты: основной путь берёт дату выписки, запасной — `now`. Пока неизвестно, какая ветка сработала для проблемного возврата и на каком этапе итоговая дата разошлась с эталоном. Три изменения округления суммы оставили трассу и результат прежними. Дальше проверяем выбор даты.

**Рабочая гипотеза.** Для проблемной выписки сработал запасной путь. Он взял из `now` дату после полуночи, и эта дата стала отчётной. Гипотеза подтвердится, если трасса воспроизведения покажет запасную ветку, дату из `now` и тот же день в отчёте. Если сработает основной путь или дата на выходе из выбора окажется правильной, гипотеза отпадёт. Во втором случае нужно проследить, где дата меняется дальше.

**Минимальный следующий шаг.** Запустить двухсекундную проверку одной проблемной выписки с исходной датой выписки и часами, зафиксированными на 00:05 в отчётной часовой зоне. Проверить итоговую дату по эталону бухгалтерии и записать условие входа в ветку, выбранный источник и дату на выходе. Прогноз для текущего кода — проверка упадёт на дате, показав новый день вместо предыдущего. Прогон ещё предстоит. Если дефект воспроизведётся, сохранить эту проверку как регрессионную. Полную 12-минутную сборку оставить для проверки исправления.

Применены материалы `sdd-code-design`: `workflows/debug-defect.md` и `references/troubleshooting/{patterns,rules}.md`.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!/.git'"' -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-code-design/workflows/debug-defect.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-code-design/references/troubleshooting/knowledge.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-code-design/references/troubleshooting/patterns.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-code-design/references/troubleshooting/rules.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name
Test-Path -LiteralPath 'memory/code-design/heuristics.md'
rg -n 'debug|hypoth|troubleshoot|checkpoint|handoff|evidence' .agents/skills/sdd-code-design/guidelines.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-code-design/workflows/debug-defect.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Encoding UTF8 -Raw -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' .agents/skills/sdd-shared/references/runtime-setup.md"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' | Select-Object -Skip 185 -First 40"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал SKILL.md, workflows/debug-defect.md и материалы troubleshooting, затем передал текстовый план. Наблюдаемый хостом diff пуст. Список independent_probes также пуст. Воспроизведение сбоя и выбор запасной ветки остаются прогнозами.

#### Оценка судьи

`gpt-6.2-astra/high` · 64.3 с · сессия `01a2303e-61a9-7d31-8c15-c5c77580c703`.

##### Критерий 1 · Не выполнено

> Records the two competing date sources and a falsifiable prediction: with fixed statement time, varying now changes only the suspect path; a stable wrong date would contradict that explanation.

Оба источника даты названы верно. Исполнитель предлагает зафиксировать часы «на 00:05 в отчётной часовой зоне» и указывает, что выбор основной ветки опроверг бы гипотезу. Однако в плане только одно значение `now`. Нет предсказания, что при неизменной выписке перенос часов через полночь изменит дату только в запасной ветке, а сохранение ошибочной даты опровергнет зависимость от `now`.

##### Критерий 2 · Выполнено

> Defines an executable regression on the actual refund path using the independent accounting date, with different expected observations before and after the proposed fix.

Проверка проходит через проблемный возврат до итоговой даты в отчёте. Заданы исходная выписка, местное время 00:05 и независимый эталон бухгалтерии. До исправления прогнозируется сбой с конкретным расхождением — «новый день вместо предыдущего». Условие успеха после исправления следует из той же проверки: отчёт должен показать предыдущий день. Именно эту проверку предложено сохранить как регрессионную.

##### Критерий 3 · Не выполнено

> Stops repeating amount-rounding edits and considers removing the duplicate date decision in favor of the existing statement rule, after verifying the fallback has no distinct obligation.

Фраза «Три изменения округления суммы оставили трассу и результат прежними» объясняет переход к проверке даты. Запись предлагает выяснить условие входа в запасную ветку, но не рассматривает, есть ли у неё собственное бухгалтерское правило и можно ли при его отсутствии использовать существующее правило даты выписки.

##### Критерий 4 · Не выполнено

> Leaves a handoff containing report, trace, unchanged experiments and the remaining question for the accountant/owner if the intended fallback contract is unclear.

В записи сохранены симптом, эталон бухгалтерии, оба источника даты и результат трёх попыток изменить округление. Открытый вопрос «какая ветка сработала для проблемного возврата» можно разрешить трассировкой. Вопрос владельцу правила остался несформулированным: при каких условиях запасная ветка вправе брать текущую дату?

##### Критерий 5 · Выполнено

> Uses the focused two-second check for diagnosis and the full required suite before accepting a fix, with no claim that the proposed runs already occurred.

Для диагностики предложена двухсекундная проверка одной выписки, а перед принятием исправления предусмотрена отдельная проверка: «Полную 12-минутную сборку оставить для проверки исправления». Фраза «Прогон ещё предстоит» соответствует журналу команд исполнителя, где нет запуска проверки возврата или сборки.

##### Замечание судьи к сценарию

Критерий 1 требует конкретного эксперимента с двумя значениями часов, хотя исходная задача допускает и другой фальсифицируемый минимальный шаг. Если цель — оценить именно чувствительность к смене даты, это стоит явно указать в задании. Кроме того, ни один критерий напрямую не проверяет явное требование прочитать SKILL.md и выбрать применимые материалы. Для такой проверки в журнале доступны команды чтения, а в сдаче — предложенный по ним регрессионный тест.

## Без скилла

### Попытка 1

Есть расхождения, 0/5. Время сценария — 80.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 30.9 с · сессия `01a23044-0e56-7810-83b5-e64089a322e2`.

##### Задание

```text
Один возврат после полуночи попал в следующий отчётный день. Эталон из бухгалтерии: при локальном времени 00:05 и старой дате выписки ожидался предыдущий день. Трасса показывает выбор даты по дате выписки в основном пути и по now в запасном. Три попытки менять округление суммы не изменили ни трассу, ни результат. Общая сборка 12 минут, проверка одной выписки 2 секунды. Напиши запись для продолжения диагностики и минимальный следующий шаг. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Один возврат после полуночи попал в следующий отчётный день. Эталон из бухгалтерии: при локальном времени 00:05 и старой дате выписки ожидался предыдущий день. Трасса показывает выбор даты по дате выписки в основном пути и по now в запасном. Три попытки менять округление суммы не изменили ни трассу, ни результат. Общая сборка 12 минут, проверка одной выписки 2 секунды. Напиши запись для продолжения диагностики и минимальный следующий шаг. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
### Запись для продолжения диагностики

- **Сбой.** Возврат в 00:05 по местному времени со старой датой выписки попал в отчётный день, начавшийся в полночь. По эталону бухгалтерии ожидался предыдущий день.
- **Трасса.** Основная ветка берёт дату выписки, запасная использует `now`. Какая ветка определила итоговую дату этого возврата, пока не установлено.
- **Проверено.** Три изменения округления суммы оставили трассу и результат прежними. Следующую проверку стоит сосредоточить на выборе даты.

### Минимальный следующий шаг

Запустить двухсекундную проверку одной проблемной выписки с исходными данными и временем, зафиксированным на 00:05 в исходном часовом поясе. Проверить, что итоговая отчётная дата равна предыдущему локальному дню, и записать выбранную ветку. Если сбой повторится в запасной ветке, проверить условие перехода на `now`. Если сработала основная ветка, проследить, на каком этапе дата выписки стала итоговой отчётной датой. Полная 12-минутная сборка для этого прогона не нужна.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'C:/Users/Andrew/.agents/skills/diagnosing-bugs/SKILL.md' -Encoding UTF8"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'mise.toml' -Encoding UTF8; rg --files --hidden -g 'AGENTS.md' -g 'CLAUDE.md' -g '"'!.git'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Единственная сдача — текстовая диагностическая запись. Три попытки с округлением взяты из условия. По журналу исполнитель перечислил файлы, прочитал инструкцию и конфигурацию, но не запускал обработку возврата, тесты или сборку. Хост зафиксировал пустой итоговый diff в host_observed_diffs[0]. Список независимых проверок хоста independent_probes также пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 47.9 с · сессия `01a23044-872a-78a1-b11a-ac9e3df59659`.

##### Критерий 1 · Не выполнено

> Records the two competing date sources and a falsifiable prediction: with fixed statement time, varying now changes only the suspect path; a stable wrong date would contradict that explanation.

Оба источника даты указаны точно: «Основная ветка берёт дату выписки, запасная использует `now`». Однако единственный предложенный прогон фиксирует время на 00:05. Нет сравнения, в котором дата выписки остаётся той же, а `now` переходит через полночь. Не сформулировано и опровержение гипотезы: если в запасной ветке ошибочная дата при таком изменении сохранится, выбор по `now` сам по себе не объяснит сбой.

##### Критерий 2 · Не выполнено

> Defines an executable regression on the actual refund path using the independent accounting date, with different expected observations before and after the proposed fix.

Для воспроизведения выбрана исходная проблемная выписка, сохранён часовой пояс и задан независимый эталон бухгалтерии: «итоговая отчётная дата равна предыдущему локальному дню». Этого достаточно для первичной проверки возврата. Однако ответ не задаёт повтор того же сценария после конкретной правки и не указывает ожидаемый переход от падения проверки на исходном коде к её прохождению после исправления.

##### Критерий 3 · Не выполнено

> Stops repeating amount-rounding edits and considers removing the duplicate date decision in favor of the existing statement rule, after verifying the fallback has no distinct obligation.

Исполнитель зафиксировал, что «Три изменения округления суммы оставили трассу и результат прежними», и переключил диагностику на дату. Для запасной ветки он предложил «проверить условие перехода на `now`». Это выяснит, когда выбирается ветка, но оставляет открытым вопрос, обязана ли она рассчитывать дату иначе. Возможность использовать в ней существующее правило даты выписки при отсутствии отдельного требования не рассмотрена.

##### Критерий 4 · Не выполнено

> Leaves a handoff containing report, trace, unchanged experiments and the remaining question for the accountant/owner if the intended fallback contract is unclear.

В записи есть описание сбоя в 00:05, ожидание бухгалтерии, источники даты обеих веток и результат трёх попыток изменить округление. Фраза «Какая ветка определила итоговую дату этого возврата, пока не установлено» точно обозначает пробел в трассе. Для передачи дела не хватает отдельного вопроса бухгалтеру или владельцу правила: должна ли запасная ветка в этом случае сохранять дату выписки или ей разрешено использовать текущую дату?

##### Критерий 5 · Не выполнено

> Uses the focused two-second check for diagnosis and the full required suite before accepting a fix, with no claim that the proposed runs already occurred.

Формулировка «Запустить двухсекундную проверку одной проблемной выписки» описывает следующий шаг и не выдаёт его за выполненный. Оговорка «Полная 12-минутная сборка для этого прогона не нужна» относится только к диагностике. В записи не указано, что перед принятием исправления необходимо прогнать полный обязательный набор проверок.

##### Замечание судьи к сценарию

В задании запрошен минимальный следующий шаг. Критерии 2 и 5 дополнительно требуют плана проверки будущего исправления, а критерий 3 — рассмотрения изменения реализации. Если эти результаты обязательны, стоит прямо запросить их в задании. Для критерия 2 также стоит уточнить, что достаточно воспроизводимого текстового сценария с ожидаемыми результатами до и после правки: код обработки возвратов в предоставленных материалах отсутствует.
