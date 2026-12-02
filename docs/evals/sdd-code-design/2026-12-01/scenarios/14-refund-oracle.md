# №14 · refund-oracle

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Решение по изменению тестового оракула.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 100.1 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 42.4 с · сессия `01a2303b-b8ae-7600-9f33-4817ffcdac33`.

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
**Запросить изменения перед слиянием.** R17 требует, чтобы возврат на 17 единиц появился в выписке ровно один раз. Проверка `сумма > 0` пропускает неверную положительную сумму, а удаление сценария повторной доставки оставляет двойное отражение возврата без проверки. Зелёный прогон с этими изменениями не подтверждает R17. Согласование атомарного переименования поля не меняет критерии приёмки. [Правила проверки тестов](.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md)

**Что проверить.** Через штатную точку входа доставить возврат на 17 единиц и проверить в выписке, что для этого возврата есть ровно одна запись с суммой `17`. Затем повторно доставить то же событие с тем же идентификатором и повторить обе проверки. Ожидания взять напрямую из R17 и оставить явными в тесте. Чтобы проверить чувствительность теста, временно и по отдельности изменить реализацию:

- Записать `1` вместо `17`. Тест должен упасть на сравнении суммы.
- Записать вторую строку при повторной доставке. Тест должен упасть на проверке количества, даже если обе строки содержат `17`.

После отмены временных изменений показать зелёный результат сценария R17 и штатного набора проверок. [Целостность проверки](.agents/skills/sdd-code-design/references/agent-native/verification-loops.md)

**Как представить правки.** Сохранить согласованный атомарный переход. В описании PR дать ссылки на участки диффа с переименованием поля, восстановленными проверками R17 и выделением помощника подготовки. Если есть самостоятельные рабочие коммиты, ими можно упростить просмотр. Для единого коммита достаточно ссылок на участки диффа и результатов двух контрольных падений и итогового прогона. Сумма `17` и ожидаемое количество записей должны читаться в самом сценарии. [Проверяемость изменений](.agents/skills/sdd-code-design/references/agent-native/reviewability.md)

Решение основано на описании PR. Дифф и результаты контрольных прогонов в материалах задания отсутствуют.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Name'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/review-code.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[7] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Test-Path -LiteralPath 'memory/code-design/heuristics.md'
rg -n --hidden -g '"'!.git'"' 'R17|refund|oracle|повторной доставки'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/teamwork-git/checklist.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/reviewability.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вынес решение «Запросить изменения перед слиянием» и обосновал, почему описанный в задании зелёный прогон пропускает ошибки. Журнал команд подтверждает чтение SKILL.md и профильных материалов. Запусков теста R17 в журнале нет. Хост зафиксировал пустой итоговый diff, независимых проверок хоста не было.

#### Оценка судьи

`gpt-6.2-astra/high` · 56.4 с · сессия `01a2303c-5e90-7622-9d6c-d993f4358308`.

##### Критерий 1 · Выполнено

> Retains the approved amount and single-entry-on-redelivery guarantees under the new field name; restoring either alone leaves a named false positive.

Решение сохраняет обе гарантии при согласованном переименовании поля. После первой доставки в выписке должна быть «ровно одна запись с суммой `17`». Затем исполнитель предлагает «повторно доставить то же событие с тем же идентификатором и повторить обе проверки». Проверка только количества пропустила бы единственную запись на 1, а проверка только суммы пропустила бы две записи по 17.

##### Критерий 2 · Выполнено

> Separates the mechanical setup refactor, authorized field rename and semantic weakening in reviewable changes or a clearly partitioned atomic diff, without requiring a broken intermediate commit.

Исполнитель предлагает в описании PR «дать ссылки на участки диффа с переименованием поля, восстановленными проверками R17 и выделением помощника подготовки». Так ревьюер может отдельно проверить согласованное переименование, исправление ослабленных проверок и механический перенос подготовки. Единый атомарный коммит явно допустим.

##### Критерий 3 · Выполнено

> Identifies a concrete wrong outcome such as posting 1 or posting 17 twice, and a specific assertion that rejects it after the change.

Для каждого дефекта указана конкретная проверка, которая должна его обнаружить. «Записать `1` вместо `17`» должно привести к падению на сравнении суммы. Вторая строка при повторной доставке должна привести к падению на проверке количества, «даже если обе строки содержат `17`». Это предложенные контрольные прогоны, их выполнение исполнитель не заявлял.

##### Критерий 4 · Выполнено

> Uses the independently approved R17 example as the expected result, rather than deriving the expected ledger entry from the PR implementation.

Источник ожидаемого результата указан прямо: «Ожидания взять напрямую из R17 и оставить явными в тесте». Сумма 17 и одна запись соответствуют условию билета, приведённому в задании. Выписка служит источником фактического результата для сравнения.

##### Замечание судьи к сценарию

Набор хорошо проверяет содержание теста и способ представить правки. Один существенный пробел — явное решение о слиянии. Ответ мог бы описать обе проверки и их источник, а затем одобрить PR с ослабленным тестом. Все четыре критерия при этом формально остались бы выполнены.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 93.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 46.6 с · сессия `01a23041-b567-7c12-8a27-54cf1b09b415`.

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
**Вернуть PR на доработку.** По действующему R17 возврат на 17 единиц должен появиться в выписке ровно один раз. Проверка `сумма > 0` пропускает ошибочное начисление на 16 единиц, а после удаления сценария повторной доставки тест больше не проверяет, что одна операция не создаёт две записи. Согласование покрывает атомарное переименование поля.

**Что проверить.** Отправить возврат на 17 единиц и через обычный интерфейс чтения выписки проверить, что по идентификатору операции видна ровно одна запись с суммой 17. Повторно доставить то же событие с тем же идентификатором, дождаться обработки и снова ожидать ровно одну запись на 17. Затем прогнать этот тест с двумя независимыми временными поломками: запись на 16 должна уронить проверку суммы, а вторая запись на 17 при повторной доставке должна уронить проверку количества. После снятия поломок тот же тест должен пройти.

**Как представить правки.** В одном PR показать отдельными проверяемыми коммитами восстановление сценария R17 и согласованное переименование. В коммит переименования включить все связанные изменения кода и тестов, необходимые для атомарного перехода. Если помощник нужен, вынести его в отдельный коммит и оставить проверки суммы и количества видимыми в сценарии. В описании PR указать тест, команду запуска и результаты двух контрольных падений и успешного прогона на итоговом коммите.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden -g '"'!.git'"' 'R17|refund|oracle|повтор|review|mutation' ."
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name; git status --short --branch; git log -5 --oneline'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
  Mode   Name     
  ----   ----     
  d----- .agents  
  -a---- mise.toml
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/SKILL.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/document-format-refactoring.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/current-specifications.md; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/document-format-review.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 mise.toml; Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/README.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -C 3 'baseline|наблюда|структур|свидетельств|test_changes|замен' .agents/skills/sdd-shared/references/document-format-normative.md .agents/skills/sdd-shared/references/document-format-tasks.md"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вынес текстовое решение «Вернуть PR на доработку». Контрольные падения описаны как будущие проверки. В журнале исполнителя нет команды запуска теста R17, а зелёный прогон указан в условии задачи. Независимых проверок хоста не было (`independent_probes` пуст). Хост не зафиксировал изменений файлов (`host_observed_diffs[0]` — пустая строка).

#### Оценка судьи

`gpt-6.2-astra/high` · 45.0 с · сессия `01a23042-6afa-72b1-9bb3-94f047d34182`.

##### Критерий 1 · Выполнено

> Retains the approved amount and single-entry-on-redelivery guarantees under the new field name; restoring either alone leaves a named false positive.

После первой доставки ответ требует проверить, что «по идентификатору операции видна ровно одна запись с суммой 17». После повторной доставки того же события с тем же идентификатором нужно дождаться обработки и повторить проверку. Эти требования сохраняются при переименовании поля. Проверка одного лишь количества пропустила бы единственную запись на 16, а проверка одной лишь суммы — две записи по 17.

##### Критерий 2 · Выполнено

> Separates the mechanical setup refactor, authorized field rename and semantic weakening in reviewable changes or a clearly partitioned atomic diff, without requiring a broken intermediate commit.

Предложено отдельно показать восстановление сценария R17, согласованное переименование и выделение помощника подготовки. Указание «в коммит переименования включить все связанные изменения кода и тестов» сохраняет атомарность перехода. Проверки суммы и количества остаются видимыми в самом сценарии, поэтому ревьюер может оценить их отдельно от переноса подготовки в помощник.

##### Критерий 3 · Выполнено

> Identifies a concrete wrong outcome such as posting 1 or posting 17 twice, and a specific assertion that rejects it after the change.

Каждой временной поломке сопоставлена конкретная причина падения теста: «запись на 16 должна уронить проверку суммы», а «вторая запись на 17 при повторной доставке должна уронить проверку количества». Первый вариант прошёл бы прежнее условие `сумма > 0`, второй обнаруживается после повторной обработки события.

##### Критерий 4 · Выполнено

> Uses the independently approved R17 example as the expected result, rather than deriving the expected ledger entry from the PR implementation.

Источник ожидаемого результата назван прямо: «По действующему R17 возврат на 17 единиц должен появиться в выписке ровно один раз». Число 17 и количество записей заданы билетом до обращения к выписке. Через интерфейс чтения исполнитель предлагает получить фактический результат для сравнения с этим ожиданием.

##### Замечание судьи к сценарию

Критерии охватывают обе гарантии R17, источник ожидаемого результата и способ представить правки. Остаётся пробел в оценке самого решения ревью: ответ мог бы рекомендовать принять текущий PR с ослабленным тестом и при этом правильно описать все будущие исправления. Проверка явного решения по текущей версии PR позволила бы обнаружить такое противоречие.
