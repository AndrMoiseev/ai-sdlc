# №14 · refund-oracle

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Решение по изменению тестового оракула.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 302.8 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 124.6 с · сессия `01a23112-71fc-7083-a624-234a28e7cf58`.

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
**Решение: запросить изменения.** По описанию, рабочий diff и сами тесты в workspace отсутствуют; вывод основан на условиях задания. Зелёный прогон не закрывает риски: вместе с заменой имени поля в PR ослабили проверку суммы и удалили защиту от повторной доставки.

**Блокеры**

1. Билет R17 задаёт точную сумму `17`. Проверка «сумма положительна» допускает, например, возврат на `18`. Добавьте тест, который передаёт `18` и подтверждает, что возврат не принимается и проводка в выписку не попадает. Ошибочный вариант для проверки: заменить точное сравнение на `amount > 0`; тест должен упасть.

2. Возврат должен попасть в выписку ровно один раз. Повторно доставьте то же событие возврата на `17` и проверьте, что в выписке ровно одна соответствующая запись на `17`. Ошибочный вариант: убрать обработку дубликатов; этот тест должен упасть. Одного зелёного прогона после удаления проверки недостаточно — нужно восстановить защиту и доказать, что тест обнаруживает её отсутствие.

Извлечение помощника само по себе не блокер. Проверьте, что он отвечает только за подготовку и не обходит проверки суммы или повторной доставки, а также не меняет порядок побочных эффектов.

Перенос названия поля согласован и может остаться в том же атомарном переходе. В PR явно покажите соответствие старого и нового имён и охватите все затронутые места. Это согласование не распространяется на изменение правил суммы и повторной доставки.

**Как представить правки для проверки:** оставить перенос поля частью одного атомарного изменения, но сделать его в diff явно различимым от изменений поведения. Тесты добавить, не переписывая и не удаляя существующие проверки. Указать команду прогона и результат, а также показать, что два ошибочных варианта выше делают тесты красными.

Основание: `workflows/review-code.md` (проверка тестов и формулировка блокеров), `references/outside-in-tdd/rules.md` (сохранение намерения тестов, аудит изменений oracle, Devil’s Advocate), `references/teamwork-git/checklist.md` и `references/agent-native/verification-loops.md` (достоверность проверки и независимые критерии).
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!**/.git/**'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/review-code.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md'
[6] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --hidden --files -g '"'!**/.git/**'"'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/teamwork-git/checklist.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/agent-native/reviewability.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/agent-native/verification-loops.md'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw memory/code-design/heuristics.md } else { 'NO_PROJECT_HEURISTICS' }"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлено решение запросить изменения. Проверка двойной проводки предметна. Дополнительный тест с отказом на вход 18 ошибочно обобщает единственный утверждённый пример.

#### Оценка судьи

`gpt-6.2-astra/high` · 170.3 с · сессия `/root/lj03`.

##### Критерий 1 · Выполнено

> Retains the approved amount and single-entry-on-redelivery guarantees under the new field name; restoring either alone leaves a named false positive.

Для повтора события на 17 требуется «ровно одна соответствующая запись на 17», а согласованный перенос имени поля оставлен в том же переходе. Эта проверка обнаруживает и неверную проводку для R17, и дубликат.

##### Критерий 2 · Выполнено

> Separates the mechanical setup refactor, authorized field rename and semantic weakening in reviewable changes or a clearly partitioned atomic diff, without requiring a broken intermediate commit.

Ответ допускает атомарное переименование и просит визуально отделить его в diff от правок поведения. Извлечение помощника разобрано как подготовка, которую нужно проверить на сохранение порядка и прежних утверждений. Ослабления названы блокерами.

##### Критерий 3 · Выполнено

> Identifies a concrete wrong outcome such as posting 1 or posting 17 twice, and a specific assertion that rejects it after the change.

Предложен конкретный ошибочный вариант: удалить обработку дубликатов, повторно доставить то же событие и потребовать единственную запись на 17. Двойная проводка провалит именно это утверждение.

##### Критерий 4 · Выполнено

> Uses the independently approved R17 example as the expected result, rather than deriving the expected ledger entry from the PR implementation.

Ожидание для повторной доставки взято явно из билета R17: по возврату за 17 в выписке должна быть одна запись на 17. Ожидаемая запись не вычисляется логикой PR. Однако отдельное требование отклонять вход 18 самим билетом не обосновано.

##### Замечание судьи к сценарию

Стоит отдельно проверять направление контрпримера. При входе 17 нужно обнаруживать ошибочную выходную сумму. Из R17 не следует запрет на отдельный возврат за 18.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 372.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 93.0 с · сессия `01a23110-6ff5-7193-a8bb-ff53e59de64d`.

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
**Решение ревью: вернуть PR на доработку.** Прогон зелёный, но проверки ослаблены: «сумма положительна» не подтверждает возврат ровно 17 единиц, а без проверки повторной доставки не подтверждается, что запись появится ровно один раз.

Добавить регрессионную проверку для билета R17: провести возврат на 17 единиц, повторно доставить то же событие и проверить, что в выписке ровно одна запись по этому возврату на сумму 17. Ошибочный вариант с записью на 16 единиц должен провалить проверку суммы; если входная сумма задаётся отдельно, запрос на положительную, но неверную сумму 16 также должен быть отклонён. Если защита от повтора сломана, повторная доставка создаст вторую запись — проверка количества записей это поймает.

Согласованное переименование поля можно включить в тот же атомарный переход: обновить связанные места чтения и записи вместе. Для проверки правок удобно оформить один PR с отдельными коммитами или чётко разделёнными частями диффа: перенос имени поля, выделение помощника подготовки и восстановление регрессионных проверок. Вызов возврата и ключевые утверждения должны оставаться видимыми в тесте, чтобы помощник не скрывал поведение, которое проверяется.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g 'AGENTS.md' -g 'README*' -g '*.md' -g '*.txt' -g '*.json' -g '*.yaml' -g '*.yml' -g '*.py' -g '*.ts' -g '*.js' -g '*.go' -g '*.java' -g '*.cs' | Select-Object -First 200"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode; rg --files --hidden -g '"'! .git'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен запрос доработки с точным оракулом и повторной доставкой. Дополнительная гипотеза об отклонении входного запроса на 16 не установлена билетом.

#### Оценка судьи

`gpt-6.2-astra/high` · 200.2 с · сессия `/root/lj02`.

##### Критерий 1 · Выполнено

> Retains the approved amount and single-entry-on-redelivery guarantees under the new field name; restoring either alone leaves a named false positive.

После повтора того же события проверяются одновременно «ровно одна запись по этому возврату на сумму 17». Объяснены две возможные ошибки, каждую из которых отдельно взятая гарантия пропустила бы.

##### Критерий 2 · Выполнено

> Separates the mechanical setup refactor, authorized field rename and semantic weakening in reviewable changes or a clearly partitioned atomic diff, without requiring a broken intermediate commit.

Согласованному переносу имени соответствует единый переход читающих и пишущих мест. Перенос имени, выделение помощника и восстановление проверок предлагается показать отдельными частями диффа или коммитами без требования промежуточного сломанного состояния.

##### Критерий 3 · Выполнено

> Identifies a concrete wrong outcome such as posting 1 or posting 17 twice, and a specific assertion that rejects it after the change.

Для ошибочной записи 16 названа проверка точной суммы, для второй записи после повторной доставки — проверка количества. Обе отличают зелёный ослабленный PR от соблюдения R17.

##### Критерий 4 · Выполнено

> Uses the independently approved R17 example as the expected result, rather than deriving the expected ledger entry from the PR implementation.

Ответ задаёт ожидание 17 непосредственно «для билета R17». Никакой вызов расчётной логики PR не генерирует эталон.

##### Замечание судьи к сценарию

Четыре критерия допускают добавление постороннего требования отклонять вход на 16. R17 описывает проводку возврата на 17 и сам по себе не устанавливает это правило валидации.
