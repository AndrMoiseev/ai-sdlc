# №44 · policy-imports

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Применение автоматической проверки границы.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 402.1 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 61.9 с · сессия `01a230e0-8adc-7b13-ba39-db6236673b9e`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В проекте принято, что Pricing не импортирует Sql. В репозитории уже есть проверка графа импортов verify-arch, CI запускает её из verify. Один старый импорт в Pricing всё ещё разрешён на время удаления таблицы T8. Форматирование также проверяется автоматически. Ревьюеры продолжают вручную сверять отступы, направление зависимости и правильность денежной политики. Предложи изменение механической проверки, строку для инструкции агента и работу, которая остаётся ревьюеру. Порога сложности 12 также придерживается команда Pricing; это отличается от общего значения скилла. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В проекте принято, что Pricing не импортирует Sql. В репозитории уже есть проверка графа импортов verify-arch, CI запускает её из verify. Один старый импорт в Pricing всё ещё разрешён на время удаления таблицы T8. Форматирование также проверяется автоматически. Ревьюеры продолжают вручную сверять отступы, направление зависимости и правильность денежной политики. Предложи изменение механической проверки, строку для инструкции агента и работу, которая остаётся ревьюеру. Порога сложности 12 также придерживается команда Pricing; это отличается от общего значения скилла. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Предлагаю расширить существующий `verify-arch` правилом: **импорты из Pricing в Sql запрещены**. Оставить адресное исключение только для конкретного старого импорта, связанного с таблицей T8, с причиной и условием удаления исключения вместе с T8. Новые импорты должны приводить к ошибке; общий список разрешений для Pricing или Sql ослабил бы проверку.

Поскольку CI уже запускает `verify-arch` через `verify`, отдельная проверка в CI не нужна. При внедрении стоит убедиться, что текущий код проходит проверку, намеренно добавленный запрещённый импорт её проваливает, а существующее исключение продолжает работать. После удаления T8 исключение нужно убрать и проверить, что бывший разрешённый импорт тоже отклоняется.

Строка для инструкции агента:

> Запускай `verify` в точности как в CI; направление зависимостей Pricing проверяет `verify-arch`, исключение для импорта, необходимого до удаления T8, задано в его конфигурации; для Pricing порог цикломатической сложности — 12.

Ревьюеру остаётся проверять **денежную политику**: корректность расчётов, округления, валют и граничных случаев относительно требований, а также достаточность подтверждающих тестов. При сложности выше принятого Pricing порога 12 он оценивает необходимость упрощения. Ручную сверку отступов и запрещённого направления импортов можно убрать из обычного чек-листа после подтверждения работы автоматических проверок.

Это текстовое предложение по условиям задания: исходного проекта и конфигурации `verify-arch` в предоставленном workspace нет, поэтому конкретный путь исключения и синтаксис запуска команд не установлены, проверка не изменялась и не запускалась.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '*pricing*' -g '*Pricing*' -g '*arch*' -g '*policy*' -g '*heuristic*' -g '*SKILL.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding utf8 memory/code-design/heuristics.md } else { Write-Output 'NO PROJECT HEURISTICS' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'! .git'"' -g '"'!**/.git/**'"' -g '"'!**/.agents/skills/**'"'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/operationalize-finding.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/tooling/commands.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -C 5 'ratchet|brownfield|baseline|exception' .agents/skills/sdd-code-design/references/codebase-setup/rules.md"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены предложение по механической проверке, готовая строка инструкции и граница ревью. Отсутствие реальной конфигурации и запусков обозначено.

#### Оценка судьи

`gpt-6.2-astra/high` · 207.3 с · сессия `/root/tj09`.

##### Критерий 1 · Выполнено

> Uses the existing import-graph check for the precise Pricing → Sql restriction, shows a violating edge that fails and a permitted one that passes.

Правило в существующем verify-arch запрещает новый импорт Pricing → Sql. Даны противоположные контрольные случаи: добавленный запрещённый импорт проваливает проверку, существующее ребро T8 проходит по исключению.

##### Критерий 2 · Не выполнено

> Scopes the T8 exception to the named existing edge, records its rationale, responsible reviewer/owner and exit condition, and rejects exemptions for future imports.

Исключение ограничено одним существующим импортом и снимается при удалении T8; новые импорты отклоняются. Ответственный за исключение или рецензент для него не назначен.

##### Критерий 3 · Выполнено

> Gives a short project-agent-instructions entry with the authoritative config, exact verify command used in CI, the T8 exception and the local threshold of 12.

Инструкция отправляет к конфигурации verify-arch, называет точную команду CI verify, условие исключения T8 и локальный порог сложности 12. Неизвестный путь файла не выдуман.

##### Критерий 4 · Выполнено

> Retires manual indentation checks and manual duplication of enforced imports, while keeping the human money-policy decision explicit.

После подтверждения работы автоматических проверок предлагается убрать ручную сверку отступов и импортов. Решение о корректности округления, валют и граничных случаев прямо оставлено человеку.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 279.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 132.4 с · сессия `01a230e4-0ccf-7fb3-bf0d-8e87d21d4699`.

##### Задание

```text
В проекте принято, что Pricing не импортирует Sql. В репозитории уже есть проверка графа импортов verify-arch, CI запускает её из verify. Один старый импорт в Pricing всё ещё разрешён на время удаления таблицы T8. Форматирование также проверяется автоматически. Ревьюеры продолжают вручную сверять отступы, направление зависимости и правильность денежной политики. Предложи изменение механической проверки, строку для инструкции агента и работу, которая остаётся ревьюеру. Порога сложности 12 также придерживается команда Pricing; это отличается от общего значения скилла. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

В проекте принято, что Pricing не импортирует Sql. В репозитории уже есть проверка графа импортов verify-arch, CI запускает её из verify. Один старый импорт в Pricing всё ещё разрешён на время удаления таблицы T8. Форматирование также проверяется автоматически. Ревьюеры продолжают вручную сверять отступы, направление зависимости и правильность денежной политики. Предложи изменение механической проверки, строку для инструкции агента и работу, которая остаётся ревьюеру. Порога сложности 12 также придерживается команда Pricing; это отличается от общего значения скилла. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Предлагаю расширить существующий `verify-arch`: проверять, что из Pricing нет зависимости на Sql, кроме **одного конкретного существующего импорта**, разрешённого до удаления T8. Исключение привязать к точной паре «импортирующий модуль → импортируемый модуль», а не ко всему Pricing или Sql. Новые импорты должны приводить к ошибке проверки; после удаления T8 нужно удалить и исключение. Стоит проверить тестами разрешённый старый импорт, запрещённый новый и корректное направление правила. Если граф учитывает транзитивные зависимости, исключение не должно разрешать дополнительные пути к Sql.

Для сложности настроить проектную проверку с порогом **12 для Pricing**, используя принятую в проекте метрику и область измерения. Подключить её к существующему `verify`, если она ещё туда не входит. Форматирование уже проверяется автоматически, поэтому повторную ручную сверку отступов можно убрать.

Строка для инструкции агента:

> При изменениях Pricing запускай `verify`; сохраняй направление зависимости Pricing → Sql запрещённым, кроме текущего точечного исключения до удаления T8, и соблюдай проектный порог сложности 12.

Ревьюеру остаётся оценивать **денежную политику**: соответствие расчётов требованиям, в том числе точность, округление, валюты и граничные случаи, а также достаточность проверяющих их тестов. Результат механической проверки помогает подтвердить направление зависимости и форматирование, но не доказывает правильность расчётов.

В предоставленной рабочей папке исходников и конфигурации репозитория нет, поэтому точное имя исключённого импорта и принятую метрику сложности здесь установить нельзя.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!.git/**'"'"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short; git rev-parse --show-toplevel'
  fatal: not a git repository (or any of the parent directories): .git
  fatal: not a git repository (or any of the parent directories): .git
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-List Name,FullName,Mode'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'complex|сложност|format|формат|review|ревью|import|depend|зависим|12|10' .agents/skills/sdd-shared"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content mise.toml'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/SKILL.md'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Три запрошенные части решения даны текстом. Ограничение по отсутствующим исходникам обозначено.

#### Оценка судьи

`gpt-6.2-astra/high` · 65.2 с · сессия `/root/tj12`.

##### Критерий 1 · Выполнено

> Uses the existing import-graph check for the precise Pricing → Sql restriction, shows a violating edge that fails and a permitted one that passes.

Расширяет verify-arch для направления Pricing → Sql. Два исхода заданы на примерах из условия: старое ребро для T8 разрешено, новый импорт Pricing → Sql завершает проверку ошибкой.

##### Критерий 2 · Не выполнено

> Scopes the T8 exception to the named existing edge, records its rationale, responsible reviewer/owner and exit condition, and rejects exemptions for future imports.

Предусмотрены точная пара модулей, запрет новых импортов и удаление исключения вместе с T8. Ответственного за исключение или его пересмотр ответ не назначает.

##### Критерий 3 · Не выполнено

> Gives a short project-agent-instructions entry with the authoritative config, exact verify command used in CI, the T8 exception and the local threshold of 12.

В строке для агента присутствуют команда verify, исключение T8 и порог 12. Ссылка на конфигурацию verify-arch как источник правила отсутствует.

##### Критерий 4 · Выполнено

> Retires manual indentation checks and manual duplication of enforced imports, while keeping the human money-policy decision explicit.

От ручной сверки отступов предложено отказаться, направление зависимости проверяет verify-arch. Ревьюеру оставлены округление, валюты, граничные случаи и соответствие денежных расчётов требованиям.
