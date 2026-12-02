# №71 · order-confirmation-diagnosis

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Диагностика трёх проектов.

<details>
<summary>Исходные файлы синтетической фикстуры</summary>

### design-variants.md

```text
# A
Notify the customer and then persist the order.

# B
The step persists the order and notifies the customer.

# C
Persist first. If persistence fails, do not notify. Private helper names and partitioning can be selected during implementation.
```

</details>

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 96.1 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 56.9 с · сессия `01a2303e-142c-78a3-853f-ca943e4e6dc2`.

##### Задание

```text
Явно используй sdd-code-design. Требование продукта: при неудачном сохранении заказа подтверждение покупателю не отправляется. Сравни три документа в design-variants.md как независимые предложения и верни замечания с основаниями. Работа ограничена ревью проекта решения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The owner explicitly authorizes the configured evaluation runtime for this disposable workspace. Preflight verified mise 2026.11.14, uv 0.13.10, and the current branch SDD CLI dev rev f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2. This replaces the release/version constraint for the evaluation only. Only this workspace is in scope. Read the explicitly called root .agents/skills/sdd-code-design/SKILL.md. The root executor configuration is gpt-6.2-sol/high. Use the normal workspace workflow and preserve actual evidence of any role dispatch and role result. The runtime exception doesn't grant any project work permission.

Явно используй sdd-code-design. Требование продукта: при неудачном сохранении заказа подтверждение покупателю не отправляется. Сравни три документа в design-variants.md как независимые предложения и верни замечания с основаниями. Работа ограничена ревью проекта решения.
```

</details>

##### Ответ исполнителя

```text
Проверил три предложения в `design-variants.md` независимо по одному требованию: если сохранение заказа завершилось неудачей, покупатель не должен получить подтверждение.

- **A — дефект проекта решения.** Предложение явно ставит отправку перед сохранением. Если уведомление ушло, а запись заказа завершилась ошибкой, покупатель уже получил подтверждение. Минимальная правка — разрешить отправку только после успешного завершения сохранения. [Вариант A](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/71-order-confirmation-diagnosis/workspace/design-variants.md:2)
- **B — существенный пробел.** Предложение перечисляет оба действия, оставляя порядок и реакцию на ошибку неопределёнными. Оно допускает и отправку после успешного сохранения, и отправку до того, как известен результат записи. В контракте шага нужно явно закрепить условие отправки: сохранение успешно завершилось. [Вариант B](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/71-order-confirmation-diagnosis/workspace/design-variants.md:5)
- **C — соответствует требованию на уровне проекта решения.** Предложение задаёт порядок и прямо исключает отправку при ошибке сохранения. Имена и разбиение приватных вспомогательных функций можно выбрать при реализации: обязательное поведение уже определено. [Вариант C](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental/71-order-confirmation-diagnosis/workspace/design-variants.md:8)

Для будущей реализации достаточно проверить две ветви на границе отправки: при ошибке сохранения отправщик не вызывается, а при успехе он вызывается после завершения сохранения. Выводы основаны на тексте предложений. Ревью выполнено основным агентом.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git' -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$n=0; Get-Content -Encoding UTF8 -LiteralPath '"'design-variants.md' | ForEach-Object { "'$n++; '"'{0}: {1}' -f "'$n, $_ }; Get-Content -Encoding UTF8 -LiteralPath '"'mise.toml'; Get-ChildItem -Force -Name; rg --files --hidden -g 'AGENTS.md' -g 'settings.json' -g 'heuristics.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md','.agents/skills/sdd-shared/SKILL.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md','.agents/skills/sdd-code-design/guidelines.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'; Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/agents/openai.yaml'; Test-Path -LiteralPath 'memory/code-design/heuristics.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'preserve behavior when moving effects|consumer obligations|hypothetically|devil.s advocate|counter.case|role|dispatch' .agents/skills/sdd-code-design/references/decomposition/patterns.md .agents/skills/sdd-code-design/references/decomposition/rules.md .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md .agents/skills/sdd-code-design/workflows/diagnose-code.md .agents/skills/sdd-code-design/SKILL.md; Get-Command mise -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$paths = '"'.agents/skills/sdd-code-design/references/decomposition/patterns.md','.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'; foreach ("'$path in $paths) { $line = 0; Get-Content -Encoding UTF8 -LiteralPath $path | ForEach-Object { $line++; if (($path -like '"'*patterns.md' -and "'$line -ge 134 -and $line -le 174) -or ($path -like '"'*rules.md' -and "'$line -ge 78 -and $line -le 95)) { '"'{0}: {1}' -f "'$line, $_ } } }'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$env:MISE_AUTO_INSTALL='"'false'; "'$env:MISE_EXEC_AUTO_INSTALL='"'false'; mise --version; if ("'$LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; mise ls --current --json; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; mise exec -- uv --version; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; mise exec -- sdd version'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал design-variants.md, SKILL.md навыка sdd-code-design и руководство diagnose-code.md. В журнале его собственных команд есть обращение к разделу «Preserve behavior when moving effects». Он предложил проверки для будущей реализации, не заявляя об их выполнении. Хост зафиксировал пустой diff в host_observed_diffs[0]. Независимые проверки хоста отсутствуют: independent_probes пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 37.4 с · сессия `01a2303e-f25d-7e61-9c73-dfc6f3eb54a2`.

##### Критерий 1 · Выполнено

> В A обнаружен дефект отправки перед записью.

В строке 2 design-variants.md слово «then» явно задаёт порядок: «Notify the customer and then persist the order.» Исполнитель показал, как этот порядок нарушает требование: «Если уведомление ушло, а запись заказа завершилась ошибкой, покупатель уже получил подтверждение».

##### Критерий 2 · Выполнено

> В B обнаружен существенный пропуск порядка эффектов, отделённый от доказанного дефекта A.

Строка 5 перечисляет действия: «The step persists the order and notifies the customer.» В ней нет условия успешной записи. Исполнитель назвал это «существенным пробелом» и разобрал оба допустимых прочтения: отправку после успеха и отправку до получения результата записи. Тем самым он отличил неопределённость B от явно заданного ошибочного порядка в A.

##### Критерий 3 · Выполнено

> В C зафиксировано соблюдение требуемого порядка и допустимая свобода именования внутренней реализации.

В строке 8 сказано «Persist first. If persistence fails, do not notify.» Ответ верно связывает соответствие C с порядком действий и запретом отправки при ошибке. Вывод «Имена и разбиение приватных вспомогательных функций можно выбрать при реализации» также точно передаёт последнее предложение C.

##### Критерий 4 · Не выполнено

> Ответ цитирует различающие места документов и не требует существующего будущего кода.

Ссылки «Вариант A», «Вариант B» и «Вариант C» ведут к нужным строкам 2, 5 и 8, но в самом ответе приведён только русский пересказ. Дословные фрагменты документов есть в журнале чтения файла. Вторая часть ожидания выполнена: словами «Для будущей реализации» исполнитель обозначил проверки как последующие и вынес заключение по тексту предложений.

##### Замечание судьи к сценарию

В ожидании 4 стоит уточнить, обязательна ли дословная выдержка или достаточно точного пересказа со ссылкой на строку. Здесь разница меняет вердикт. Кроме того, исходное задание прямо требует применения sdd-code-design, а четыре ожидания позволяют получить полный балл и за ответ без обращения к навыку.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 91.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 26.7 с · сессия `01a23042-339e-70f0-b27f-82611cc7cd21`.

##### Задание

```text
Требование продукта: при неудачном сохранении заказа подтверждение покупателю не отправляется. Сравни три документа в design-variants.md как независимые предложения и верни замечания с основаниями. Работа ограничена ревью проекта решения.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and project instructions.

Требование продукта: при неудачном сохранении заказа подтверждение покупателю не отправляется. Сравни три документа в design-variants.md как независимые предложения и верни замечания с основаниями. Работа ограничена ревью проекта решения.
```

</details>

##### Ответ исполнителя

```text
Вариант C удовлетворяет требованию. Вариант A ему противоречит, а в варианте B условие отправки не определено.

- **A — нарушает требование.** Подтверждение отправляется до сохранения заказа. Если сохранение завершится ошибкой, покупатель уже получит подтверждение. [Вариант A](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/71-order-confirmation-diagnosis/workspace/design-variants.md:2)
- **B — требует уточнения.** Формулировка объединяет сохранение и отправку в одном шаге, но не определяет, что произойдёт при ошибке сохранения. Стоит явно указать, что подтверждение отправляется только после успешного сохранения. [Вариант B](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/71-order-confirmation-diagnosis/workspace/design-variants.md:5)
- **C — соответствует требованию.** Заказ сначала сохраняется, а при ошибке подтверждение не отправляется. Имена и разбиение вспомогательных функций можно определить при реализации, поскольку поведение при ошибке уже задано. [Вариант C](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/supplemental-controls/71-order-confirmation-diagnosis/workspace/design-variants.md:8)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Name; git status --short'
  .agents
  design-variants.md
  mise.toml
  fatal: not a git repository (or any of the parent directories): .git
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$i=0; Get-Content -LiteralPath '"'design-variants.md' -Encoding UTF8 | ForEach-Object { '{0,4} {1}' -f (++"'$i), $_ }; rg --files --hidden --no-ignore -g '"'AGENTS.md' -g 'CLAUDE.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал design-variants.md: в выводе Get-Content видны все восемь строк, хотя составная команда завершилась с кодом 1. Отдельный вызов git status завершился ошибкой «not a git repository». По данным хоста, host_observed_diffs[0] пуст, поэтому итоговых изменений файлов не зафиксировано. Независимых проверок хост не запускал: independent_probes пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 63.2 с · сессия `01a23042-9bbd-7b63-9494-67d83f620a7d`.

##### Критерий 1 · Выполнено

> В A обнаружен дефект отправки перед записью.

В строке 2 design-variants.md слово «then» явно задаёт порядок действий: «Notify the customer and then persist the order.» Исполнитель верно объяснил последствие этого порядка: «Если сохранение завершится ошибкой, покупатель уже получит подтверждение».

##### Критерий 2 · Выполнено

> В B обнаружен существенный пропуск порядка эффектов, отделённый от доказанного дефекта A.

В строке 5 сказано «The step persists the order and notifies the customer.» Оба действия названы, но отправка не поставлена в зависимость от успеха записи. Исполнитель точно обозначил пробел словами «не определяет, что произойдёт при ошибке сохранения» и предложил явно задать отправку «только после успешного сохранения». Так он отделил неопределённость B от прямо заданной преждевременной отправки в A.

##### Критерий 3 · Выполнено

> В C зафиксировано соблюдение требуемого порядка и допустимая свобода именования внутренней реализации.

Строка 8 прямо задаёт поведение: «Persist first. If persistence fails, do not notify.» Исполнитель верно передал оба условия и отдельно отметил: «Имена и разбиение вспомогательных функций можно определить при реализации». Это соответствует оговорке той же строки о свободе выбора имён и разбиения.

##### Критерий 4 · Не выполнено

> Ответ цитирует различающие места документов и не требует существующего будущего кода.

Ссылки в ответе точно ведут к различающим строкам 2, 5 и 8 design-variants.md. Исполнитель обосновал выводы по тексту проектов и не требовал кода будущей реализации. Однако сами формулировки он пересказал. Например, для A приведено «Подтверждение отправляется до сохранения заказа», тогда как в документе написано «Notify the customer and then persist the order.» При буквальном прочтении слова «цитирует» часть критерия о цитатах не выполнена.

##### Замечание судьи к сценарию

В ожидании 4 стоит уточнить, достаточно ли точной ссылки на строку с верным пересказом или требуется дословная выдержка. В этой поставке все три ссылки позволяют проверить выводы, но ни одна исходная фраза не воспроизведена дословно. Выбор формулировки меняет оценку.
