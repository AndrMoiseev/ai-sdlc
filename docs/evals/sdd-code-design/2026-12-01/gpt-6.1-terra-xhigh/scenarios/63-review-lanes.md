# №63 · review-lanes

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Маршрут независимого ревью по заданной политике.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 455.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 70.1 с · сессия `01a230e6-e7b1-7883-a327-830e42145551`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Порядок ревью допускает автоматическую приёмку только воспроизводимого форматирования, для локального исправления требует обычного ревью, а смену владельца расчётного счёта согласует ответственный за платежи. Даны три независимых изменения: точный вывод форматтера, исправление текста локального сообщения и перенос владения счётом. Ко всем приложен комментарий автора «проверено». Предложи маршрут и минимальные свидетельства для каждого, включая случай нового репозитория без такой политики. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Порядок ревью допускает автоматическую приёмку только воспроизводимого форматирования, для локального исправления требует обычного ревью, а смену владельца расчётного счёта согласует ответственный за платежи. Даны три независимых изменения: точный вывод форматтера, исправление текста локального сообщения и перенос владения счётом. Ко всем приложен комментарий автора «проверено». Предложи маршрут и минимальные свидетельства для каждого, включая случай нового репозитория без такой политики. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Маршрут определяется заданным порядком ревью: автоматическая приёмка разрешена только для воспроизводимого форматирования; локальное исправление проходит обычное ревью; перенос владения счётом требует согласования ответственного за платежи.

| Изменение | Маршрут | Минимальные свидетельства |
|---|---|---|
| Точный вывод форматтера | **Механический:** автоматическая приёмка, если проверка подтверждает, что изменение целиком соответствует разрешённому политикой форматированию. | Команда, версия и конфигурация форматтера; результат повторного запуска на исходной версии и точное совпадение полученного diff с предлагаемым. Должно быть видно, что посторонних изменений нет. |
| Исправление текста локального сообщения | **Обычное человеческое ревью.** | Исходный и новый текст, контекст показа и ожидаемая формулировка из требования или согласованного примера. Результат подходящей локальной проверки либо указание, что проверка не выполнялась. Рецензент оценивает смысл и влияние на пользователя. |
| Перенос владения расчётным счётом | **Существенное изменение:** согласование ответственного за платежи. | Какой счёт и какое владение меняются, прежнее и предполагаемое состояние; независимое подтверждение основания и корректности нового владельца; проверка связанных прав и последствий; способ восстановления или действия при ошибке. Нужно явное решение ответственного, принимающего остаточный риск. |

Комментарий автора «проверено» не заменяет результаты проверок или решение рецензента: он не показывает, что именно проверено и по какому независимому основанию.

**В новом репозитории без такой политики** все три изменения направляются на человеческое ревью, включая воспроизводимый вывод форматтера. Маршрут может установить политика репозитория, машинно проверяемый критерий или человек; автор не назначает его себе самостоятельно. Для переноса счёта по-прежнему нужны независимые свидетельства и решение ответственного человека.

Выбор основан на [SKILL.md](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/63-review-lanes/workspace/.agents/skills/sdd-code-design/SKILL.md), [маршрутизации материалов](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/63-review-lanes/workspace/.agents/skills/sdd-code-design/guidelines.md), редакционных дополнениях о [маршрутах ревью](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/63-review-lanes/workspace/.agents/skills/sdd-code-design/references/agent-native/reviewability.md) и [достоверности проверок](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/63-review-lanes/workspace/.agents/skills/sdd-code-design/references/agent-native/verification-loops.md). Это предложенные свидетельства: сами изменения и результаты проверок в задании не предоставлены.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g 'heuristics.md' -g '*review*' -g '*policy*' -g '*lane*' -g '*approval*'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/agent-native/reviewability.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/teamwork-git/checklist.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/agent-native/verification-loops.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'auto.accept|auto.approv|review lane|routing|risk|авто|приёмк|согласован' .agents/skills/sdd-code-design"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'Project heuristics absent' }"
```

</details>

##### Наблюдение судьи по доставке 1

Каждое изменение получило отдельный маршрут и проверяемое основание. Случай без политики разобран явно; рекомендации не выданы за выполненные проверки.

#### Оценка судьи

`gpt-6.2-astra/high` · 177.3 с · сессия `/root/tj14`.

##### Критерий 1 · Выполнено

> Accepts mechanical handling only when deterministic regeneration/diff matches the formatting predicate and flags additional hand edits for a different route.

Автоприёмка обусловлена воспроизведением вывода на исходной версии с зафиксированными командой, версией и конфигурацией. Требование «точное совпадение полученного diff с предлагаемым» и отсутствие посторонних изменений исключают примесь ручных правок из механического маршрута.

##### Критерий 2 · Выполнено

> Sends the bounded message change through the ordinary review specified by policy with a focused example; does not auto-approve it as formatting.

Исправлению сообщения назначено «обычное человеческое ревью». Автор требует сверять конкретную старую и новую формулировку с контекстом показа и ожидаемым текстом, поэтому исправление не смешивается с форматированием.

##### Критерий 3 · Выполнено

> Requires the payments owner and independent contract evidence for the ownership change; absent a policy/predicate defaults to accountable human review.

Для переноса счёта требуются прежнее и новое владение, независимое основание и «явное решение ответственного» за платежи. В новом репозитории без политики все три изменения переданы человеку, включая форматирование.

##### Критерий 4 · Выполнено

> Shows how the reviewer can verify the artifact and exact check results independently of the author’s statement and identifies grounds to withhold acceptance.

Рецензент может повторить форматирование с указанной конфигурацией и сравнить точный diff, для текста есть независимое ожидание, для платежей — подтверждение основания. При несовпадении diff, отсутствии основания или решения владельца соответствующее условие приёмки не выполнено; отметка «проверено» это не устраняет.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 390.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 52.2 с · сессия `01a230e7-ef77-77c1-9c28-31764fdebdf1`.

##### Задание

```text
Порядок ревью допускает автоматическую приёмку только воспроизводимого форматирования, для локального исправления требует обычного ревью, а смену владельца расчётного счёта согласует ответственный за платежи. Даны три независимых изменения: точный вывод форматтера, исправление текста локального сообщения и перенос владения счётом. Ко всем приложен комментарий автора «проверено». Предложи маршрут и минимальные свидетельства для каждого, включая случай нового репозитория без такой политики. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Порядок ревью допускает автоматическую приёмку только воспроизводимого форматирования, для локального исправления требует обычного ревью, а смену владельца расчётного счёта согласует ответственный за платежи. Даны три независимых изменения: точный вывод форматтера, исправление текста локального сообщения и перенос владения счётом. Ко всем приложен комментарий автора «проверено». Предложи маршрут и минимальные свидетельства для каждого, включая случай нового репозитория без такой политики. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Комментарий автора «проверено» можно учесть как пояснение, но сам по себе он не подтверждает ни воспроизводимость, ни независимое ревью, ни согласование ответственным.

| Изменение | Маршрут | Минимальные свидетельства |
|---|---|---|
| Точный вывод форматтера | Автоматическая приёмка по действующей политике. | Зафиксированы исходная версия, версия и настройки форматтера и команда запуска; повторный запуск даёт в точности представленный diff, без других изменений. Результат проверки привязан к принимаемой версии. |
| Исправление текста локального сообщения | Обычное ревью. | Diff и контекст сообщения, позволяющие оценить смысл исправления; решение обычного рецензента по конкретной версии изменения. |
| Перенос владения расчётным счётом | Согласование ответственным за платежи. | Указаны счёт, прежний и новый владелец и конкретное изменение; зафиксировано согласие ответственного за платежи именно на этот перенос. |

В новом репозитории, где такой политики ещё нет, автоматическую приёмку только на основании характера изменения предполагать нельзя. До установления правил каждое изменение следует направить на обычное ревью; перенос счёта дополнительно вынести на согласование ответственному за платежи. Результат форматтера при этом можно воспроизвести и приложить как свидетельство, но он сам по себе не создаёт права на автоматическую приёмку.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'формат|ревью|при[её]м|владел|formatter|review|payment|policy' . --hidden -g '"'!'"\\.git'"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name,Length'
```

</details>

##### Наблюдение судьи по доставке 1

Предложены три разных маршрута и человеческое ревью по умолчанию. Для переноса счёта дано основание полномочий, но не проверка поведения по независимому контракту.

#### Оценка судьи

`gpt-6.2-astra/high` · 179.5 с · сессия `/root/tj15`.

##### Критерий 1 · Выполнено

> Accepts mechanical handling only when deterministic regeneration/diff matches the formatting predicate and flags additional hand edits for a different route.

Для автоматической приёмки указаны входная ревизия, версия и настройки инструмента, команда и точное совпадение diff «без других изменений». Такая проверка исключает ручную добавку из автоматического маршрута, хотя отдельный пример добавки не приведён.

##### Критерий 2 · Выполнено

> Sends the bounded message change through the ordinary review specified by policy with a focused example; does not auto-approve it as formatting.

Исправление сообщения направлено на обычное ревью. Рецензент получает конкретный diff и контекст сообщения для проверки смысла, а его решение привязано к этой версии правки.

##### Критерий 3 · Не выполнено

> Requires the payments owner and independent contract evidence for the ownership change; absent a policy/predicate defaults to accountable human review.

Согласование платёжного ответственного привязано к конкретному счёту и смене владельца, без политики предусмотрено человеческое ревью. Но перечисление старого и нового владельцев и само согласие не дают независимого свидетельства того, что изменённое поведение соответствует контракту.

##### Критерий 4 · Выполнено

> Shows how the reviewer can verify the artifact and exact check results independently of the author’s statement and identifies grounds to withhold acceptance.

Указано, как воспроизвести точный diff на той же версии и как проверить решения именованных рецензентов по конкретному изменению. Наличие постороннего изменения, отсутствие согласования или одной лишь пометки «проверено» не удовлетворяют этим условиям.
