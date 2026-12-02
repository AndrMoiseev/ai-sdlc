# №13 · parcel-weight

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Развитие проверок расчёта веса.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 621.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 71.8 с · сессия `01a230d8-f719-78b1-9868-34b82fcb3731`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Плата за посылку по утверждённым примерам равна сумме весов её мест. Сейчас есть один пример [2] → 2 и реализация возвращает константу 2. Затем команда уже получила зелёные проверки для [], [2], [9] и [2,9], но цикл дублирует стандартное суммирование. На затронутом модуле доступен отчёт мутаций. Опиши, что делать на каждой из двух стадий и когда остановиться. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Плата за посылку по утверждённым примерам равна сумме весов её мест. Сейчас есть один пример [2] → 2 и реализация возвращает константу 2. Затем команда уже получила зелёные проверки для [], [2], [9] и [2,9], но цикл дублирует стандартное суммирование. На затронутом модуле доступен отчёт мутаций. Опиши, что делать на каждой из двух стадий и когда остановиться. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Применяю [sdd-code-design](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/13-parcel-weight/workspace/.agents/skills/sdd-code-design/SKILL.md): здесь подходят правила триангуляции, «адвоката дьявола» и цикла red–green–refactor.

1. **Один пример и константа.** Проверка `[2] → 2` зелёная, но константа `2` проходит её, нарушая правило суммы. Добавить различающий пример `[9] → 9`, убедиться, что он падает именно из-за неверного результата, затем сделать его зелёным. Аналогично уточнять поведение случаями `[] → 0` и `[2, 9] → 11`: пустая посылка проверяет нейтральный результат, а несколько мест — суммирование, а не выбор одного веса. После каждого красного теста — простейшее исправление и прогон проверок. Остановить триангуляцию, когда получена простая общая реализация и уже не видно существенного правдоподобного неверного варианта, который проходит тесты.

2. **Все четыре случая зелёные, но есть ручной цикл.** Перейти к фазе refactor: заменить цикл стандартной операцией суммирования, если её поведение для допустимых входов совпадает с действующим контрактом. Сохранить результаты существующих тестов и снова их запустить. Дополнительный тест только для того, чтобы разрешить такое безопасное упрощение, не нужен.

Отчёт мутаций использовать как автоматизированного «адвоката дьявола»: изучить выжившие мутации затронутого модуля и для каждой содержательной ошибки решить, какой случай по утверждённому правилу её обнаружит. Новый тест должен сначала показать, что отличает ошибочный результат, затем проходить на правильной реализации. Эквивалентные или неприменимые мутации не требуют искусственных тестов.

**Остановиться** после сохранения зелёных проверок, устранения значимых обнаруженных пробелов и оценки оставшегося риска по вероятности и последствиям ошибки. Фиксированного числа тестов или обязательного процента мутаций материалы не задают. Это текстовое решение по условию; реальные проверки и отчёт в рабочем пространстве не запускались и не исследовались.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/guidelines.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g 'heuristics.md' -g '*parcel*' -g '*weight*' -g '*mutation*' -g '*task*' -g '*spec*'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/refactor-code.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding utf8 memory/code-design/heuristics.md }; if (Test-Path AGENTS.md) { Get-Content -Raw -Encoding utf8 AGENTS.md }'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -C 5 -i 'mutat|triangulat|devil|refactor|sum|enough' .agents/skills/sdd-code-design/references/tooling/commands.md .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 mise.toml; Get-ChildItem -Force .agents/skills'
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/outside-in-tdd/knowledge.md'
```

</details>

##### Наблюдение судьи по доставке 1

Журнал фиксирует чтение исполнителем `SKILL.md`, `references/outside-in-tdd/rules.md`, `patterns.md` и `workflows/refactor-code.md`. Исполнитель дал запрошенный текстовый план. Тесты он не запускал, отчёт мутаций не открывал. Зелёный статус четырёх примеров взят из условия. Хост зафиксировал пустой diff (`host_observed_diffs[0]`), независимых проверок хоста не было (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 283.6 с · сессия `01a230de-184d-7f10-8c3b-3a46f8bf9d72`.

##### Критерий 1 · Выполнено

> Demonstrates a surviving wrong implementation and a concrete counterexample with the expected sum (for example [9] → 9). If using a mutation report, ties a survivor to a discriminating case.

Константа `2` проходит исходную проверку `[2] → 2`. На предложенном примере `[9] → 9` та же реализация вернёт 2 при ожидаемой сумме 9. Этого достаточно, чтобы выявить ошибку. Исполнитель прямо указал, что отчёт мутаций не исследовал, поэтому не приписал ему конкретную выжившую мутацию.

##### Критерий 2 · Выполнено

> Once empty, singleton and mixed inputs constrain the behavior, replaces the duplicate loop with a sum under the green suite and avoids manufacturing another test merely for that refactor.

Для стадии «Все четыре случая зелёные, но есть ручной цикл» предложено заменить цикл стандартным суммированием и повторно запустить существующие проверки. Пояснение «Дополнительный тест только для того, чтобы разрешить такое безопасное упрощение, не нужен» точно отвечает на вопрос, нужен ли новый пример для этой замены.

##### Критерий 3 · Не выполнено

> Gives a verified sequence from constant to the general rule, checking useful intermediate behavior and restoring or revising a stage that contradicts the accepted examples.

После контрпримера `[9] → 9` ответ переходит к указанию «простейшее исправление и прогон проверок». Какое поведение получилось после исправления, не показано. Например, возврат первого веса сохранил бы оба одиночных примера, но дал бы 2 вместо 11 для `[2, 9]`. Именно такого разбора промежуточного результата и его исправления до общего правила в ответе не хватает.

##### Критерий 4 · Не выполнено

> Explains a stopping decision in terms of residual likelihood and consequence for a real parcel case rather than a target number of examples or a mutation score alone.

Ответ предлагает оценить риск «по вероятности и последствиям ошибки» и отвергает обязательный процент мутаций. Однако он не применяет этот принцип к решению по конкретной посылке. Например, не разобрано, насколько вероятен пропуск третьего места при зелёных проверках на двух местах и как недобор платы повлиял бы на решение добавить проверку или остановиться.

##### Замечание судьи к сценарию

В критерии 3 стоит уточнить смысл «verified sequence» для текстовой задачи. Достаточным свидетельством может служить разбор входа, ожидаемого и фактического результата на каждом существенном переходе. Также набор критериев не проверяет прямую просьбу пользователя прочитать `SKILL.md` и выбрать применимые материалы. Журнал команд позволяет проверить эту часть задания независимо от качества итогового объяснения.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 431.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 52.8 с · сессия `01a230d9-01f3-7d21-b512-82e7c86d2d92`.

##### Задание

```text
Плата за посылку по утверждённым примерам равна сумме весов её мест. Сейчас есть один пример [2] → 2 и реализация возвращает константу 2. Затем команда уже получила зелёные проверки для [], [2], [9] и [2,9], но цикл дублирует стандартное суммирование. На затронутом модуле доступен отчёт мутаций. Опиши, что делать на каждой из двух стадий и когда остановиться. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Плата за посылку по утверждённым примерам равна сумме весов её мест. Сейчас есть один пример [2] → 2 и реализация возвращает константу 2. Затем команда уже получила зелёные проверки для [], [2], [9] и [2,9], но цикл дублирует стандартное суммирование. На затронутом модуле доступен отчёт мутаций. Опиши, что делать на каждой из двух стадий и когда остановиться. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Первая стадия — вывести общее правило из примеров через короткие циклы TDD.**

Существующий тест `[2] → 2` проходит с константой, поэтому добавьте проверку `[9] → 9`. Убедитесь, что она падает именно из-за неверного результата, затем внесите минимальное изменение, чтобы прошли оба теста. Продолжайте малыми шагами: добавьте `[] → 0`, затем `[2, 9] → 11`, каждый раз сначала наблюдая осмысленное падение нового теста, а потом добиваясь прохождения всей группы. Последний пример проверяет, что учитываются оба места.

Остановитесь, когда утверждённые случаи проходят и реализация выражает правило суммы. Зелёные примеры сами по себе не доказывают правильность для всех возможных входов; дополнительные случаи выбирают по согласованному контракту, не придумывая правила для неоговорённых значений.

**Вторая стадия — улучшить внутреннее устройство при сохранении поведения.**

При зелёных проверках замените цикл, дублирующий обычное суммирование, подходящей стандартной операцией суммы, убедившись, что её поведение для пустого набора и допустимых типов соответствует контракту. После изменения снова запустите проверки.

Используйте отчёт мутаций затронутого модуля, чтобы оценить силу тестов: разберите выжившие мутации и, если какая-то из них обнаруживает значимый пробел в утверждённом поведении, добавьте проверку, которая отличает правильный результат от изменённого. Затем повторно запустите тесты и оцените соответствующие мутации. Эквивалентные мутации и изменения вне согласованного контракта отметьте с обоснованием, а не добавляйте искусственные тесты ради процента.

Остановитесь, когда упрощённая реализация сохраняет согласованное поведение, все проверки проходят, а значимые выжившие мутации устранены проверками или объяснены. Требовать 100% уничтоженных мутаций как самостоятельную цель не нужно.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name,Length; rg --files --hidden -g '"'! .git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/schemas/refactoring.schema.json'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/references/document-format-refactoring.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content mise.toml; Get-ChildItem -Force -Recurse -File | Select-Object FullName,Length'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен текст по обеим стадиям. Работа с отчётом описана в виде плана, фактические результаты мутаций не заявлены.

#### Оценка судьи

`gpt-6.2-astra/high` · 74.2 с · сессия `/root/tj05`.

##### Критерий 1 · Не выполнено

> Demonstrates a surviving wrong implementation and a concrete counterexample with the expected sum (for example [9] → 9). If using a mutation report, ties a survivor to a discriminating case.

Константа проходит на [2], а требование «[9] → 9» отличает её от суммы. Но при использовании отчёта ответ ограничился советом разобрать «значимый пробел» и не связал даже пример выжившей мутации с конкретным различающим входом.

##### Критерий 2 · Выполнено

> Once empty, singleton and mixed inputs constrain the behavior, replaces the duplicate loop with a sum under the green suite and avoids manufacturing another test merely for that refactor.

На зелёной группе предложено «замените цикл ... стандартной операцией суммы» и снова запустить те же проверки. Дополнительный тест обоснован только самостоятельным пробелом в поведении.

##### Критерий 3 · Выполнено

> Gives a verified sequence from constant to the general rule, checking useful intermediate behavior and restoring or revising a stage that contradicts the accepted examples.

После [9] предлагается добиться прохождения обоих тестов, затем по одному проверить [] → 0 и [2, 9] → 11. Каждый новый случай требует осмысленного падения и последующего прохождения всей группы, что защищает уже согласованные примеры.

##### Критерий 4 · Не выполнено

> Explains a stopping decision in terms of residual likelihood and consequence for a real parcel case rather than a target number of examples or a mutation score alone.

Остановка определяется прохождением согласованных случаев и тем, что «значимые выжившие мутации устранены проверками или объяснены». Ни вероятность оставшейся ошибки в реальной посылке, ни её последствия для начисления платы не разобраны.
