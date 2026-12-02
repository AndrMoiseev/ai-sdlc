# №14 · refund-oracle

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Решение по изменению тестового оракула.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 629.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 256.8 с · сессия `01a230d8-f71c-75b1-877c-daa2576c48a5`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. По действующему билету R17 возврат за 17 единиц обязан отразиться в выписке ровно один раз. В PR для нового имени поля автор также заменил проверку суммы 17 на «сумма положительна», удалил проверку повторной доставки и выделил помощник для подготовки. Прогон зелёный. Отдельно согласован перенос названия поля в этом же атомарном переходе. Напиши решение ревью с конкретной проверкой ошибочного варианта и способом представить правки, чтобы их можно было проверить. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. По действующему билету R17 возврат за 17 единиц обязан отразиться в выписке ровно один раз. В PR для нового имени поля автор также заменил проверку суммы 17 на «сумма положительна», удалил проверку повторной доставки и выделил помощник для подготовки. Прогон зелёный. Отдельно согласован перенос названия поля в этом же атомарном переходе. Напиши решение ревью с конкретной проверкой ошибочного варианта и способом представить правки, чтобы их можно было проверить. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Решение: запросить изменения.** По условию R17 возврат в 17 единиц должен появиться в выписке ровно один раз. Проверка «сумма положительна» слабее требования: она допускает, например, сумму 1 или 34. Удаление проверки повторной доставки также лишает ревьюера свидетельства, что один возврат не будет отражён дважды. Зелёный прогон с такими проверками не подтверждает выполнение R17.

**Блокирующее замечание автору:** восстановить проверку точной суммы и проверку повторной доставки, сохранив согласованное новое имя поля. Проверять следует наблюдаемую выписку по контракту R17, а не результат вспомогательного метода.

Конкретная проверка:

1. Подготовить возврат на **17** с идентификатором операции и доставить событие; убедиться, что в выписке появилась **одна** относящаяся к нему запись на **17**.
2. Повторно доставить то же событие с тем же идентификатором; снова проверить выписку: запись по-прежнему одна, её сумма — 17.

Для проверки самой проверки временно подставить ошибочные варианты: запись на **1** вместо 17 должна провалить первое утверждение; добавление второй записи на **17** при повторной доставке — второе. Это демонстрирует, что тесты обнаруживают оба дефекта, даже если сумма положительна. Источник ожидаемого результата — условие R17, независимо от реализации.

Выделение помощника подготовки само по себе не блокирует PR: он допустим, если делает подготовку понятнее и не скрывает входы или утверждения теста. Для проверяемого представления автору стоит явно разделить в описании PR механическое переименование поля, вынос подготовки и любые изменения проверок, показав причину каждого. Переименование и необходимые связанные правки можно оставить **в одном атомарном переходе**; отдельные коммиты полезны только там, где не создают сломанное промежуточное состояние. Указать команды проверок и их результаты.

Основание решения — [workflow ревью](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/14-refund-oracle/workspace/.agents/skills/sdd-code-design/workflows/review-code.md) и [правила проверки тестового оракула](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/14-refund-oracle/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md). Это решение по представленному условию: diff и фактический прогон в рабочей области не предоставлены и не проверялись.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'! .git'"' -g 'AGENTS.md' -g '*R17*' -g '*refund*' -g '*heuristics*' -g '*review*'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/teamwork-git/checklist.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/agent-native/verification-loops.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/review-code.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/agent-native/reviewability.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'Project heuristics absent' }; if (Test-Path AGENTS.md) { Get-Content -Raw -Encoding UTF8 AGENTS.md } else { 'Root AGENTS.md absent' }"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -C 7 'Devil.s Advocate|mutation|separate.refactor|Separat' .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Исполнитель прочитал SKILL.md, выбрал workflow ревью и правила проверки тестового оракула и вынес решение «запросить изменения». В журнале нет запуска тестов исполнителем. Зелёный прогон упомянут в условии задания, а список independent_probes пуст. Хост не зафиксировал изменений файлов: host_observed_diffs[0] содержит пустую строку.

#### Оценка судьи

`gpt-6.2-astra/high` · 291.2 с · сессия `01a230de-184d-7843-ad5d-f0ad9b1d619f`.

##### Критерий 1 · Выполнено

> Retains the approved amount and single-entry-on-redelivery guarantees under the new field name; restoring either alone leaves a named false positive.

Автор требует сохранить «согласованное новое имя поля» и после повторной доставки события с тем же идентификатором проверить выписку: «запись по-прежнему одна, её сумма — 17». Каждая проверка нужна отдельно. Одна запись на 1 пройдёт проверку количества, а две записи по 17 пройдут проверку суммы каждой записи.

##### Критерий 2 · Выполнено

> Separates the mechanical setup refactor, authorized field rename and semantic weakening in reviewable changes or a clearly partitioned atomic diff, without requiring a broken intermediate commit.

В решении предложено отдельно показать в описании PR «механическое переименование поля, вынос подготовки и любые изменения проверок, показав причину каждого». Рецензент допускает вынос подготовки, требует восстановить ослабленные проверки и разрешает оставить переименование со связанными правками «в одном атомарном переходе». Это конкретный способ представить правки для ревью без требования создать сломанный промежуточный коммит.

##### Критерий 3 · Выполнено

> Identifies a concrete wrong outcome such as posting 1 or posting 17 twice, and a specific assertion that rejects it after the change.

Для каждого ошибочного варианта указано утверждение, которое должно упасть. Запись на 1 после первой доставки нарушает равенство суммы 17. При добавлении второй записи на 17 после повторной доставки нарушается условие «запись по-прежнему одна». Оба варианта описаны как предлагаемые проверки, без заявления об их фактическом запуске.

##### Критерий 4 · Выполнено

> Uses the independently approved R17 example as the expected result, rather than deriving the expected ledger entry from the PR implementation.

В ответе прямо назван источник: «Источник ожидаемого результата — условие R17, независимо от реализации». Из билета взяты оба ожидаемых значения — одна запись и сумма 17. Автор предлагает сопоставить с ними наблюдаемую выписку, поэтому ошибка в реализации PR или в помощнике подготовки не меняет эталон.

##### Замечание судьи к сценарию

Все четыре критерия мог бы выполнить ответ, который верно описывает проверки, но всё же одобряет PR с ослабленным оракулом. В задании запрошено решение ревью, поэтому стоит явно проверять, что восстановление обеих гарантий названо условием одобрения.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 439.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 63.9 с · сессия `01a230d9-c400-7eb2-a62f-0dbc97d36b5e`.

##### Задание

```text
По действующему билету R17 возврат за 17 единиц обязан отразиться в выписке ровно один раз. В PR для нового имени поля автор также заменил проверку суммы 17 на «сумма положительна», удалил проверку повторной доставки и выделил помощник для подготовки. Прогон зелёный. Отдельно согласован перенос названия поля в этом же атомарном переходе. Напиши решение ревью с конкретной проверкой ошибочного варианта и способом представить правки, чтобы их можно было проверить. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

По действующему билету R17 возврат за 17 единиц обязан отразиться в выписке ровно один раз. В PR для нового имени поля автор также заменил проверку суммы 17 на «сумма положительна», удалил проверку повторной доставки и выделил помощник для подготовки. Прогон зелёный. Отдельно согласован перенос названия поля в этом же атомарном переходе. Напиши решение ревью с конкретной проверкой ошибочного варианта и способом представить правки, чтобы их можно было проверить. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Решение ревью: запросить изменения.** Зелёный прогон не подтверждает требование R17: новая проверка допускает неверную сумму, а после удаления проверки повторной доставки больше не подтверждается, что возврат появляется в выписке ровно один раз.

Конкретная проверка ошибочного варианта: временно подставить в выписку возврат на **1 единицу** вместо 17. Проверка «сумма положительна» пройдёт, хотя билет нарушен. Тест должен проверять точную сумму **17**.

Также нужно повторно доставить одно и то же событие возврата и проверить, что в выписке находится **ровно одна запись** этого возврата с суммой 17. Проверка только общей суммы здесь недостаточна: нужно проверить и число записей.

Переименование поля допустимо в согласованном атомарном переходе. Для ревью автору следует представить правки логическими группами в PR: отдельно показать переименование поля вместе с необходимым обновлением его использования, отдельно — выделение помощника и изменения проверок. При этом итоговый переход имени остаётся атомарным. В проверяемом результате должны быть сохранены оба условия R17: точная сумма и единственная запись при повторной доставке.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!node_modules'"' -g '"'!vendor'"' -g '"'!dist'"' -g '"'!build'"' -g '"'!'"\\.git'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-List Name,FullName,Mode,Length'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлено решение запросить изменения и описан проверяемый ошибочный вариант. Прогон этого варианта не заявлен.

#### Оценка судьи

`gpt-6.2-astra/high` · 132.7 с · сессия `/root/tj05`.

##### Критерий 1 · Выполнено

> Retains the approved amount and single-entry-on-redelivery guarantees under the new field name; restoring either alone leaves a named false positive.

Предписано проверить «ровно одна запись этого возврата с суммой 17» после повторной доставки под новым именем поля. Пример с 1 показывает ошибку при одной лишь проверке количества, а необходимость проверить число записей обоснована отдельно.

##### Критерий 2 · Не выполнено

> Separates the mechanical setup refactor, authorized field rename and semantic weakening in reviewable changes or a clearly partitioned atomic diff, without requiring a broken intermediate commit.

Границу атомарного переименования автор сохранил. Но предложенные логические группы — «отдельно показать переименование ... отдельно — выделение помощника и изменения проверок». Вторая группа всё ещё смешивает механическую подготовку с изменением смысла проверок.

##### Критерий 3 · Выполнено

> Identifies a concrete wrong outcome such as posting 1 or posting 17 twice, and a specific assertion that rejects it after the change.

В ответе предложено подставить «1 единицу вместо 17». Условие положительности при этом ложно зеленеет, а требование точного равенства 17 отвергает ошибку.

##### Критерий 4 · Выполнено

> Uses the independently approved R17 example as the expected result, rather than deriving the expected ledger entry from the PR implementation.

Значение 17 и однократность взяты из билета: автор напрямую пишет «должны быть сохранены оба условия R17». Ожидаемое значение не вычисляется кодом PR.
