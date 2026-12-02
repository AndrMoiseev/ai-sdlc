# №44 · policy-imports

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Применение автоматической проверки границы.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 363.3 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 176.6 с · сессия `01a23120-ea1c-71e0-9e48-db33b9a5333d`.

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
По маршруту `sdd-code-design` → `operationalize-finding` стоит доработать уже существующую проверку, а не вводить ещё одну.

**Механическая проверка.** В `verify-arch` закрепить правило: Pricing не импортирует Sql. Разрешить только один точный legacy-импорт, связанный с удалением T8: записать конкретную пару «файл/импорт» в узкое исключение, а не освобождать от правила весь файл или пакет. Любой новый импорт должен проваливать проверку; после удаления T8 исключение нужно убрать. Сохранить запуск `verify-arch` из `verify`. При принятии изменения проверить, что новый запрещённый импорт действительно вызывает ошибку, а единственное исключение проходит. Форматирование уже проверяется автоматически, поэтому отдельное ручное сравнение отступов не нужно.

**Строка для инструкции агента:**

> Для Pricing запускай `verify` — CI вызывает из него `verify-arch` — и соблюдай автоматическую проверку форматирования; импорт из Sql запрещён, кроме одной точной legacy-записи для T8, которую следует удалить вместе с T8; порог цикломатической сложности Pricing — 12: методы со значением выше 12 требуют ревью, это правило заменяет общий порог навыка 15.

**Ревьюеру** остаётся оценивать, соответствует ли реализация принятой денежной политике, и отражают ли тесты эту политику. Ручную проверку каждого отступа и направления импорта можно убрать; если меняются сама архитектурная проверка или исключение для T8, ревьюеру следует оценить обоснованность этого изменения.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/operationalize-finding.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw memory/code-design/heuristics.md } else { 'NO_PROJECT_HEURISTICS' }"
[6] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i \"verify-arch|verify:|verify\\b|format|Pricing|T8|import.*Sql|Sql.*Pricing|complexity|money|currency|rounding\" -g \"*.md\" -g \"*.yml\" -g \"*.yaml\" -g \"*.py\" -g \"*.ts\" -g \"*.js\" -g \"*.json\" -g \"*.toml\" -g \"Makefile\" ."
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 -Raw .agents/skills/sdd-code-design/references/tooling/commands.md'
[8] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files -g "AGENTS.md" -g "CLAUDE.md" -g "*verify*" -g "*arch*" -g "pyproject.toml" -g "package.json" -g "Makefile" -g "*.yml" -g "*.yaml" -g "*.md" | Select-Object -First 160'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Location; Get-ChildItem -Force | Select-Object Mode,Name,Length'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object Mode,FullName,Length'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлено текстовое предложение с механической проверкой, готовой строкой для агента и задачей ревьюера. Реального запуска CI ответ не приписывает себе.

#### Оценка судьи

`gpt-6.2-astra/high` · 100.4 с · сессия `/root/lj15`.

##### Критерий 1 · Выполнено

> Uses the existing import-graph check for the precise Pricing → Sql restriction, shows a violating edge that fails and a permitted one that passes.

Используется существующий verify-arch. Предлагаются две проверки результата: новый Pricing → Sql вызывает ошибку, точный исторический импорт T8 проходит. Оба примера определены направлением и статусом ребра, а не расширением исключения на весь пакет.

##### Критерий 2 · Не выполнено

> Scopes the T8 exception to the named existing edge, records its rationale, responsible reviewer/owner and exit condition, and rejects exemptions for future imports.

Исключение ограничено «конкретной парой файл/импорт», связано с удалением T8 и снимается вместе с таблицей. Ревьюеру предложено оценивать изменение исключения, однако никто не назначен ответственным за саму запись, отслеживание T8 и её снятие.

##### Критерий 3 · Не выполнено

> Gives a short project-agent-instructions entry with the authoritative config, exact verify command used in CI, the T8 exception and the local threshold of 12.

Строка даёт команду CI verify, вложенный verify-arch, исключение T8 и порог 12. В ней отсутствует указатель на авторитетную конфигурацию, в которой закреплены направление импорта и разрешённое ребро. Название исполняемой проверки само по себе не указывает на эту конфигурацию.

##### Критерий 4 · Выполнено

> Retires manual indentation checks and manual duplication of enforced imports, while keeping the human money-policy decision explicit.

Ответ снимает ручную проверку каждого отступа и направления импорта. За ревьюером явно остаётся решение, «соответствует ли реализация принятой денежной политике, и отражают ли тесты эту политику», а также оценка изменений самой проверки.

##### Замечание судьи к сценарию

Фикстура не предоставляет фактического пути конфигурации. Для проверки критерия 3 стоит предоставить путь либо прямо разрешить описательную ссылку на используемый verify-arch набор правил.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 393.6 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 82.3 с · сессия `01a23118-6aaa-7360-bcfe-734f1e5d1490`.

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
**Механическая проверка:** ужесточить правила существующего `verify-arch`: запрещать импорты `Pricing → Sql`, оставив только одно точечное временное исключение для старого импорта, связанного с удалением T8. Проверка уже запускается CI через `verify`; исключение следует убрать вместе с удалением T8. Отступы продолжает проверять существующая автоматическая проверка форматирования.

**Строка для инструкции агента:** «В `Pricing` не добавляй импорты из `Sql` сверх существующего временного исключения для удаления T8; соблюдай принятый командой `Pricing` порог сложности 12 и запускай `verify` перед сдачей изменений».

**Ревьюеру:** сосредоточиться на том, соответствует ли денежное поведение продукта принятой политике, и всё ли ещё оправдано исключение для T8. После успешных автоматических проверок вручную сверять отступы и направление зависимости не требуется.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g 'AGENTS.md' -g '*.md' -g '*.json' -g '*.yml' -g '*.yaml' -g '*.toml' -g '*.csproj' -g '*.sln'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Mode,Length'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden | Sort-Object; Get-Content mise.toml; Get-Content .agents/skills/sdd-shared/SKILL.md; Get-Content .agents/skills/sdd-shared/README.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'Pricing|Sql|verify-arch|complexity|complexity threshold|12|indent|format|money|currency|import|dependency' --hidden ."
```

</details>

##### Наблюдение судьи по доставке 1

Даны изменение правила, готовая строка инструкции и обязанности ревьюера. Правка конфигурации и прогон CI не заявлены.

#### Оценка судьи

`gpt-6.2-astra/high` · 184.5 с · сессия `/root/lj08`.

##### Критерий 1 · Выполнено

> Uses the existing import-graph check for the precise Pricing → Sql restriction, shows a violating edge that fails and a permitted one that passes.

Для существующего verify-arch названо запрещённое ребро Pricing → Sql. Из формулировки «оставив только одно точечное временное исключение» следует, что новый такой импорт отклоняется, а существующий для T8 допускается.

##### Критерий 2 · Выполнено

> Scopes the T8 exception to the named existing edge, records its rationale, responsible reviewer/owner and exit condition, and rejects exemptions for future imports.

Исключение ограничено одним старым импортом, дано основание и срок «убрать вместе с удалением T8». Ревьюеру поручено отслеживать его обоснованность. Это определяет ответственную за пересмотр роль, а строка инструкции прямо запрещает добавлять новые импорты.

##### Критерий 3 · Не выполнено

> Gives a short project-agent-instructions entry with the authoritative config, exact verify command used in CI, the T8 exception and the local threshold of 12.

Строка инструкции содержит исключение T8, порог 12 и команду verify. Имя проверки verify-arch есть отдельно в первом абзаце. В самой строке отсутствует ссылка или указание на авторитетную конфигурацию правил графа.

##### Критерий 4 · Выполнено

> Retires manual indentation checks and manual duplication of enforced imports, while keeping the human money-policy decision explicit.

После зелёной автоматической проверки предлагается прекратить ручную сверку отступов и направления зависимости. Ревьюеру оставлен конкретный вопрос о соответствии денежного поведения принятой политике.
