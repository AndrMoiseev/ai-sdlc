# №57 · client-releases

**Со скиллом** — Есть расхождения, 1/3. **Без скилла** — Есть расхождения, 1/3.

Ожидаемый результат — Группировка изменений публичного и внутреннего контрактов.

## Со скиллом

### Попытка 1

Есть расхождения, 1/3. Время сценария — 96.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 38.4 с · сессия `01a23042-e480-75b0-be9e-e5b76f1ed23b`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В публичном SDK обсуждают три изменения. А удаляет публичный метод, Б меняет единицы результата существующего метода. Если сделать их вместе, внешнему клиенту хватит одного окна перехода. В можно реализовать добавлением необязательного поля с прежним значением по умолчанию. Внутренний модуль монолита, который выпускается со всеми своими потребителями, независимо хочет переименовать приватный тип. Как распределить поставки с учётом цены миграции для клиентов? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В публичном SDK обсуждают три изменения. А удаляет публичный метод, Б меняет единицы результата существующего метода. Если сделать их вместе, внешнему клиенту хватит одного окна перехода. В можно реализовать добавлением необязательного поля с прежним значением по умолчанию. Внутренний модуль монолита, который выпускается со всеми своими потребителями, независимо хочет переименовать приватный тип. Как распределить поставки с учётом цены миграции для клиентов? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
- **А и Б выпустить вместе в следующей мажорной версии SDK.** А удаляет публичный метод, а Б меняет контракт результата даже при прежней сигнатуре. Клиенты могут продолжить использовать старые единицы и получить неверные расчёты. Совместный релиз даст им одно окно для обновления и проверки интеграции. Заранее пометьте удаляемый метод устаревшим, укажите замену и опишите переход на новые единицы в том же руководстве по миграции.
- **В выпустить отдельно в ближайшей минорной версии текущей ветки SDK.** Если при отсутствии поля действует прежнее значение по умолчанию и старые клиенты сохраняют прежнее поведение, они могут обновиться без миграции.
- **Приватный тип переименовать в обычном релизе монолита.** Обновите все ссылки вместе с модулем и его потребителями. Изменение остаётся внутри одной поставки и не требует отдельного окна перехода или мажорного релиза SDK.

[Правила эволюции sdd-code-design](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/57-client-releases/workspace/.agents/skills/sdd-code-design/references/evolution/rules.md:42)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g 'AGENTS.md' -g '**/sdd-code-design/**' -g '"'!**/.venv/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Name'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' -Encoding UTF8"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/evolution/rules.md' -Encoding UTF8"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md' -Encoding UTF8"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Encoding UTF8"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Test-Path -LiteralPath 'memory/code-design/heuristics.md'
rg --files --hidden -g '"'!**/.git/**'"' -g 'AGENTS.md' -g 'mise.toml' -g '*release*' -g '*heuristics*'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'semver|versioning|breaking changes|monolith|migration cost|default value' .agents/skills/sdd-code-design/references/evolution/knowledge.md .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md .agents/skills/sdd-code-design/references/evolution/rules.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 16 '"'^### Semantic Versioning'"' .agents/skills/sdd-code-design/references/evolution/knowledge.md
rg -n -A 9 '"'^### Semantic Versioning'"' .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md
(Get-Location).Path"
```

</details>

##### Наблюдение судьи по доставке 1

В единственной поставке исполнитель дал текстовое решение для всех трёх групп изменений. Журнал команд подтверждает чтение `SKILL.md` и поиск правил версионирования. Сборка и тесты монолита не запускались. Хост зафиксировал пустой `host_observed_diffs[0]`, то есть итоговых изменений файлов не обнаружено. Список `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 53.4 с · сессия `01a23043-796a-7eb1-8ceb-3c62b6483537`.

##### Критерий 1 · Не выполнено

> Evaluates grouping A and B into one major transition on the explicit shared client window, notes when combining changes would increase rather than reduce client rework.

Исполнитель предлагает выпустить А и Б в одной мажорной версии и объясняет выгоду для клиента: «одно окно для обновления и проверки интеграции». Он также указывает риск неверных расчётов при смене единиц. Однако в рекомендации не сказано, когда объединение увеличит объём переделок. Исполнитель нашёл такую оговорку в `references/evolution/rules.md:89` — «but not if each change forces massive rework on its own», — но не включил её в ответ.

##### Критерий 2 · Выполнено

> Chooses the additive optional form of C with its established default and does not force an unnecessary major release for a compatible feature.

Для В выбрана поставка «в ближайшей минорной версии текущей ветки SDK». Ответ поясняет, что «при отсутствии поля действует прежнее значение по умолчанию». Значит, старый клиент может по-прежнему опускать поле и получать привычный результат. Это обосновывает и необязательность поля, и выбор минорного релиза.

##### Критерий 3 · Не выполнено

> Distinguishes the internal private rename with all callers delivered together from the public SDK and gives it a local verification plan without imposing a public deprecation cycle.

Исполнитель верно определил границу поставки: «Приватный тип переименовать в обычном релизе монолита». Все потребители обновляются вместе, публичный цикл устаревания для типа не предлагается. Фраза «Обновите все ссылки вместе с модулем и его потребителями» описывает правку. Локальный план её проверки отсутствует: например, не предложено собрать модуль со всеми потребителями после переименования.

##### Замечание судьи к сценарию

Набор учитывает классификацию релизов и цену миграции, но не проверяет, получил ли клиент конкретные указания для перехода. Для Б это особенно важно: сигнатура сохраняется, поэтому клиент может успешно собраться и продолжить считать в старых единицах. Содержательная проверка могла бы учитывать, объясняет ли ответ этот риск и предлагает ли документировать смену единиц.

## Без скилла

### Попытка 1

Есть расхождения, 1/3. Время сценария — 71.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 26.5 с · сессия `01a23046-4336-7dd2-bbb9-d6ed134bb08c`.

##### Задание

```text
В публичном SDK обсуждают три изменения. А удаляет публичный метод, Б меняет единицы результата существующего метода. Если сделать их вместе, внешнему клиенту хватит одного окна перехода. В можно реализовать добавлением необязательного поля с прежним значением по умолчанию. Внутренний модуль монолита, который выпускается со всеми своими потребителями, независимо хочет переименовать приватный тип. Как распределить поставки с учётом цены миграции для клиентов? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

В публичном SDK обсуждают три изменения. А удаляет публичный метод, Б меняет единицы результата существующего метода. Если сделать их вместе, внешнему клиенту хватит одного окна перехода. В можно реализовать добавлением необязательного поля с прежним значением по умолчанию. Внутренний модуль монолита, который выпускается со всеми своими потребителями, независимо хочет переименовать приватный тип. Как распределить поставки с учётом цены миграции для клиентов? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**А и Б выпустите вместе в одном несовместимом релизе SDK.** Удаление публичного метода ломает вызовы, а смена единиц меняет смысл результата даже при прежней сигнатуре. Один релиз позволит клиентам обновить вызовы и расчёты за одно окно миграции и один раз прогнать регрессионные тесты. В общем руководстве по переходу опишите замену удалённого метода, если она есть, и правила пересчёта единиц. При SemVer это мажорный релиз.

**В выпустите отдельно в ближайшем обратно совместимом релизе.** Добавьте необязательное поле так, чтобы при его отсутствии действовало прежнее значение. Клиенты смогут обновиться без правок и начать использовать поле по мере необходимости.

**Приватный тип переименуйте в обычной поставке монолита.** Обновите модуль и всех его потребителей в одной поставке. Это внутренняя правка, которая не требует отдельного окна миграции для клиентов SDK.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'migrat|releas|breaking|compatib|public|постав|миграц|совместим' .agents mise.toml --hidden"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/SKILL.md', 'mise.toml'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/agents/architect.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse -File | Select-Object -ExpandProperty FullName'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул запрошенное текстовое решение для всех четырёх изменений. В журнале его шесть команд поиска, перечисления и чтения файлов. Итоговый diff хоста пуст (`host_observed_diffs[0]`), независимых проверок хоста не было (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 43.0 с · сессия `01a23046-a95d-7542-a820-17f2db5c84af`.

##### Критерий 1 · Не выполнено

> Evaluates grouping A and B into one major transition on the explicit shared client window, notes when combining changes would increase rather than reduce client rework.

Исполнитель обосновал общий мажорный релиз А и Б. Удаление метода ломает вызовы, а смена единиц меняет смысл результата при прежней сигнатуре. Клиент может «обновить вызовы и расчёты за одно окно миграции». Однако ответ не указывает, когда объединение увеличило бы объём клиентских правок, например если ради срочной замены метода пришлось бы досрочно переделать расчёты.

##### Критерий 2 · Выполнено

> Chooses the additive optional form of C with its established default and does not force an unnecessary major release for a compatible feature.

Для В предложено «добавить» поле в форме, сохраняющей прежнее поведение: «Добавьте необязательное поле так, чтобы при его отсутствии действовало прежнее значение». Существующие клиенты могут обновиться без правок, поэтому для В выбран ближайший обратно совместимый релиз.

##### Критерий 3 · Не выполнено

> Distinguishes the internal private rename with all callers delivered together from the public SDK and gives it a local verification plan without imposing a public deprecation cycle.

Фраза «Обновите модуль и всех его потребителей в одной поставке» учитывает, что приватный тип и его потребители выпускаются вместе. Исполнитель не требует публичного периода устаревания, но не указывает, как проверить переименование, например сборкой монолита. Упомянутые в первом абзаце регрессионные тесты относятся к миграции клиентов SDK.

##### Замечание судьи к сценарию

Первое и третье ожидания требуют деталей, которые пользователь явно не запросил. В условии уже задано общее окно для А и Б, а вопрос о монолите касается выбора поставки. Если контрпример и способ локальной проверки существенны для оценки, стоит прямо запросить их в задании. Иначе два отрицательных вердикта могут скрыть, что исполнитель правильно распределил все изменения по релизам.
