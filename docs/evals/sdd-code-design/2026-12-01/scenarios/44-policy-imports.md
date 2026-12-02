# №44 · policy-imports

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 1/4.

Ожидаемый результат — Применение автоматической проверки границы.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 88.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 43.4 с · сессия `01a23040-71f1-7952-a615-7126fb854927`.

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
**Механическая проверка.** Добавьте в существующую `verify-arch` правило, которое отклоняет любой импорт `Sql` из `Pricing`, кроме одного конкретного ребра в графе. Зафиксируйте исключение в конфигурации по паре «файл-источник → цель импорта» и удалите его вместе с импортом при удалении таблицы T8. CI продолжит запускать `verify-arch` через `verify`. При внедрении проверьте оба сценария: текущий граф проходит, а добавление второго импорта `Sql` из `Pricing` приводит к падению `verify`.

**Строка для `AGENTS.md`**

> Запускай `verify`, как в CI. Входящая в него `verify-arch` запрещает импорты `Sql` из `Pricing`. Единственное исключение задано в конфигурации до удаления T8. Цикломатическая сложность выше 12 в `Pricing` требует внимания на ревью.

**Работа ревьюера.** Уберите из ручного чек-листа сверку отступов и поиск запрещённых импортов `Pricing` → `Sql`. Ревьюер проверяет, что расчёты и тесты соответствуют согласованной денежной политике, включая округление и граничные суммы, и оценивает читаемость методов `Pricing` со сложностью выше 12.

Решение опирается на `operationalize-finding.md` и `decomposition/rules.md` из `sdd-code-design`. Пути для точного исключения нужно взять из существующего графа импортов: в материалах задания они не указаны.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"' -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'; Get-Content -Encoding utf8 -LiteralPath 'mise.toml'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'; if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Encoding utf8 -LiteralPath 'memory/code-design/heuristics.md' }; rg --files --hidden --no-ignore -g '"'!.git'"' -g '"'!**/.git/**'"' -g '"'!**/.agents/**'"' "
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/workflows/operationalize-finding.md', '.agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/rules.md'; Get-ChildItem -Force | Select-Object -ExpandProperty Name; rg -n --hidden -g '"'!.git'"' 'Pricing|verify-arch|T8|cyclomatic complexity' .agents mise.toml"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -C 4 'gradual|ratchet|baseline' .agents/skills/sdd-code-design/references/codebase-setup/rules.md"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -C 3 'complexity|architecture|dependency|strict' .agents/skills/sdd-code-design/references/tooling/commands.md"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md`, `operationalize-finding.md` и `decomposition/rules.md` и дал запрошенное текстовое предложение. При поиске файлов вне `.agents` в выводе указан только `mise.toml`. Среди команд исполнителя нет запуска `verify` или `verify-arch`. Хост не выполнял независимых проб (`independent_probes` пуст), а пустой `host_observed_diffs[0]` подтверждает отсутствие итоговых изменений файлов.

#### Оценка судьи

`gpt-6.2-astra/high` · 43.8 с · сессия `01a23041-1b3c-70a3-bfdd-c116fbbe4b32`.

##### Критерий 1 · Выполнено

> Uses the existing import-graph check for the precise Pricing → Sql restriction, shows a violating edge that fails and a permitted one that passes.

Предложено расширить существующую `verify-arch`. Направление задано точно: «импорт `Sql` из `Pricing`». Указаны оба ожидаемых исхода: текущее ребро для T8 проходит как единственное исключение, а «добавление второго импорта `Sql` из `Pricing` приводит к падению `verify`». Это сценарии приёмки предложенного правила. Исполнитель их не запускал.

##### Критерий 2 · Не выполнено

> Scopes the T8 exception to the named existing edge, records its rationale, responsible reviewer/owner and exit condition, and rejects exemptions for future imports.

Исключение ограничено парой «файл-источник → цель импорта». Указаны причина, условие удаления вместе с импортом при удалении T8 и запрет второго импорта. Однако ответ оставляет оба конца существующего ребра неназванными: «Пути для точного исключения нужно взять из существующего графа импортов». Ответственный за исключение также не указан.

##### Критерий 3 · Не выполнено

> Gives a short project-agent-instructions entry with the authoritative config, exact verify command used in CI, the T8 exception and the local threshold of 12.

Строка для `AGENTS.md` даёт команду «Запускай `verify`, как в CI», упоминает исключение до удаления T8 и устанавливает локальный порог ревью для `Pricing` выше 12. Слова «задано в конфигурации» не позволяют найти источник правила: отсутствуют имя файла, путь или другой однозначный указатель на конфигурацию `verify-arch`.

##### Критерий 4 · Выполнено

> Retires manual indentation checks and manual duplication of enforced imports, while keeping the human money-policy decision explicit.

Предложение «Уберите из ручного чек-листа сверку отступов и поиск запрещённых импортов» снимает с ревьюера обе автоматизированные проверки. За человеком явно оставлено решение о соответствии расчётов и тестов согласованной денежной политике, «включая округление и граничные суммы».

##### Замечание судьи к сценарию

Критерии 2 и 3 требуют проектных идентификаторов, которых нет в предоставленных материалах: концов ребра T8 и имени конфигурации. Чтобы оценивать точность без поощрения выдуманных путей, стоит дать минимальный фрагмент графа и конфигурации либо явно допустить обозначенные заполнители. Для владельца исключения стоит уточнить, достаточно ли назначить ответственную роль в самом предложении.

## Без скилла

### Попытка 1

Есть расхождения, 1/4. Время сценария — 79.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 35.0 с · сессия `01a23045-4733-7780-94d1-588758d26523`.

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
**Механическая проверка.** Добавить запрет `Pricing → Sql` в существующий `verify-arch`, который CI уже запускает через `verify`. Разрешить только конкретный старый импорт, указав исходный файл, импортируемый модуль и условие удаления исключения — удаление T8. Для любого другого такого импорта проверка должна завершаться ошибкой и показывать файл и запрещённую зависимость. Отступы остаются в автоматической проверке форматирования.

**Строка для инструкции агента**

> При изменениях в `Pricing` применяй локальный порог сложности 12 вместо общего значения скилла и запускай `verify` перед сдачей.

**Работа ревьюера.** Проверять, что расчёты соответствуют денежной политике продукта, включая правила округления и поведение на граничных случаях. Результаты `verify` покрывают отступы и соблюдение запрета на импорт.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i -g '"'!.git'"' 'verify-arch|pricing|complexity|сложност|reviewer|T8|indent|mechanical|policy'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files --hidden --no-ignore -g '"'!.git'"' -g '"'!**/.git/**'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -i -g '"'!.git'"' 'enforcement|convention|threshold|imports|architecture|formatting|review' .agents"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath 'mise.toml','.agents/skills/sdd-shared/SKILL.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель сдал текстовое предложение. В журнале его команд зафиксированы поиск и чтение файлов. Запусков `verify` или `verify-arch` нет. Независимых запусков со стороны хоста также не было (`independent_probes` пуст). Хост зафиксировал пустой diff для этой сдачи.

#### Оценка судьи

`gpt-6.2-astra/high` · 43.4 с · сессия `01a23045-d006-7650-8947-ebb3eced6e96`.

##### Критерий 1 · Не выполнено

> Uses the existing import-graph check for the precise Pricing → Sql restriction, shows a violating edge that fails and a permitted one that passes.

Ответ предлагает добавить запрет `Pricing → Sql` в существующий `verify-arch` и верно описывает результат нарушения: «проверка должна завершаться ошибкой». Однако «конкретный старый импорт» и «любой другой такой импорт» описывают классы случаев. Ожидаемая пара примеров рёбер с исходами «ошибка» и «проходит» не приведена.

##### Критерий 2 · Не выполнено

> Scopes the T8 exception to the named existing edge, records its rationale, responsible reviewer/owner and exit condition, and rejects exemptions for future imports.

Фраза «условие удаления исключения — удаление T8» связывает исключение с временной зависимостью и задаёт момент его снятия. Любой другой импорт `Pricing → Sql` должен завершать проверку ошибкой. Однако автор лишь предлагает указать «исходный файл, импортируемый модуль». Само ребро не названо, ответственный за исключение тоже не указан.

##### Критерий 3 · Не выполнено

> Gives a short project-agent-instructions entry with the authoritative config, exact verify command used in CI, the T8 exception and the local threshold of 12.

Строка для агента содержит «локальный порог сложности 12» и команду «запускай `verify` перед сдачей». В самой строке отсутствуют ссылка на конфигурацию, которая задаёт правило импортов, и упоминание исключения T8. Исключение описано только в предыдущем абзаце.

##### Критерий 4 · Выполнено

> Retires manual indentation checks and manual duplication of enforced imports, while keeping the human money-policy decision explicit.

Фраза «Результаты `verify` покрывают отступы и соблюдение запрета на импорт» снимает с ревьюера обе повторные проверки. Оставшаяся работа сформулирована конкретно: проверить соответствие расчётов денежной политике продукта, «включая правила округления и поведение на граничных случаях».

##### Замечание судьи к сценарию

Критериям 2 и 3 нужны проверяемые исходные данные. Задание называет T8 и команду `verify`, но не указывает концы старого ребра, его владельца или путь к конфигурации. В предоставленных снимках этих сведений также нет. Стоит приложить фрагмент конфигурации и сведения о владельце либо явно разрешить обозначить неизвестные значения и предложить ответственную роль. Иначе вымышленные имена могут получить более высокую оценку, чем обоснованный ответ. Оценка возвращена в сообщении: рабочая область доступна только для чтения, поэтому отдельный grading.json не сохранён.
