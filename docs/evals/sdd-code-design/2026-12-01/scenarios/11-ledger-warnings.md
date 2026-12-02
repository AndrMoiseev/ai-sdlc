# №11 · ledger-warnings

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Внедрение проверки в существующем решении.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 119.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 63.9 с · сессия `01a2303b-6d84-7773-84a1-7ead64cde167`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В старом решении Ledger 670 предупреждений. У модуля Import пять предупреждений о потере точности, одно из них анализатор ошибочно выдаёт на сгенерированной строке. Остальные модули меняют другие команды. В тестах отключён весь анализ, включая проверку незавершённых async-вызовов. До релиза два дня, менеджер просит оставить сборку зелёной. Подготовь изменение политики и последовательность коммитов, в том числе способ обработать спорную строку. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В старом решении Ledger 670 предупреждений. У модуля Import пять предупреждений о потере точности, одно из них анализатор ошибочно выдаёт на сгенерированной строке. Остальные модули меняют другие команды. В тестах отключён весь анализ, включая проверку незавершённых async-вызовов. До релиза два дня, менеджер просит оставить сборку зелёной. Подготовь изменение политики и последовательность коммитов, в том числе способ обработать спорную строку. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
До релиза предлагаю сделать ошибкой сборки один вид предупреждений в `Import` — потерю точности — после того, как число открытых срабатываний этого правила станет нулевым. Для тестов отдельно вернуть статический анализ и первым ужесточить правило о незавершённых async-вызовах. Остальной долг Ledger остаётся видимым в отчёте сборки. После релиза команды могут применять тот же порядок к своим модулям, по одному правилу за раз.

### Последовательность коммитов

1. **Зафиксировать исходные предупреждения Ledger.** Снять отчёт штатной сборки, сгруппировать 670 предупреждений по модулю и идентификатору правила. Для `Import` зафиксировать пять срабатываний проверки потери точности. На этом этапе правило работает на уровне предупреждения.
2. **Устранить четыре реальные потери точности в `Import`.** Сверить преобразования с контрактом импорта и проверить дробные и граничные значения. Если контракт предусматривает округление, сделать его явным и проверить ожидаемый результат.
3. **Подавить одно подтверждённое ложное срабатывание.** Воспроизвести диагностику и зафиксировать, какое свойство входных данных или преобразования гарантирует сохранение точности. Подавить конкретный ID только на этом выражении через шаблон или исходник генератора. Рядом записать обоснование, владельца и условие снятия исключения. После повторной генерации проверить, что исключение сохранилось и правило по-прежнему ловит потерю точности на соседнем выражении. Если точечное исключение технически недоступно, оставить правило предупреждением до исправления генератора или анализатора.
4. **Сделать потерю точности ошибкой в `Import`.** После попадания исправлений в основную ветку подтвердить ноль открытых срабатываний и отдельным коммитом повысить строгость только для этого правила в `Import`, в Debug и Release. На временном примере с потерей точности проверить, что штатная сборка завершается ошибкой. Удалить пример и прогнать сборку с тестами.
5. **Вернуть статический анализ тестов.** Снять общий запрет и собрать диагностику в режиме предупреждений. Исправить выявленные незавершённые async-вызовы так, чтобы тест дожидался операции и видел её исключения. Когда по этому правилу будет ноль срабатываний, отдельным коммитом сделать его ошибкой в тестовых проектах и проверить, что вызов без ожидания ломает сборку. Остальные предупреждения тестов оставить видимыми для последующего разбора.

Каждый коммит должен проходить штатную проверку CI. Если к релизу один из двух участков ещё не готов к ужесточению, выпустить уже проверенные коммиты, оставить соответствующее правило предупреждением и зафиксировать остаток работы с владельцем.

В материалах задания нет исходников Ledger и конфигурации сборки, поэтому идентификаторы правил и команды проверки нужно взять из проекта при реализации. План опирается на правила [постепенного ужесточения и точечных исключений](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/11-ledger-warnings/workspace/.agents/skills/sdd-code-design/references/codebase-setup/rules.md:51) и [проверяемых коммитов](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/11-ledger-warnings/workspace/.agents/skills/sdd-code-design/references/teamwork-git/rules.md:18) из `sdd-code-design`.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"' -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md', '.agents/skills/sdd-code-design/guidelines.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/codebase-setup/rules.md', '.agents/skills/sdd-code-design/references/codebase-setup/knowledge.md', '.agents/skills/sdd-code-design/references/codebase-setup/checklist.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object -ExpandProperty Name; Get-Item -LiteralPath 'AGENTS.md','memory/code-design/heuristics.md' -ErrorAction SilentlyContinue | Select-Object -ExpandProperty FullName; Get-Content -Encoding UTF8 -LiteralPath 'mise.toml'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -C 4 'warning|static analys|async|ratchet|suppress' .agents/skills/sdd-code-design/guidelines.md .agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md .agents/skills/sdd-code-design/references/teamwork-git/rules.md"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'async|warning|ledger|precision' .agents/skills/sdd-code-design --glob '*.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -C 2 'warnings|green|suppression|existing|fail' .agents/skills/sdd-code-design/workflows/operationalize-finding.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/teamwork-git/rules.md', '.agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n 'Gradual Ratchet|false positive|every build configuration|Preserve Useful Working History|Protect the Integrity|Narrow exceptions' .agents/skills/sdd-code-design/references"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/operationalize-finding.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал sdd-code-design/SKILL.md и материалы о настройке сборки и проверяемых коммитах, затем вернул запрошенный текстовый план. Сборку Ledger, генерацию и тесты он не запускал. Хост зафиксировал пустую строку в host_observed_diffs[0], то есть итоговых изменений файлов не обнаружено. Независимых запусков со стороны хоста также не было: independent_probes пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 53.8 с · сессия `01a2303c-6755-7643-91e2-a05ac4a81fb3`.

##### Критерий 1 · Выполнено

> Fixes one warning class in Import incrementally while it still builds; after clearing that slice, promotes that class there to a blocking error and leaves unrelated debt for later slices.

В шагах 1–3 правило потери точности в Import остаётся предупреждением, пока команда исправляет четыре реальные потери и разбирает пятое срабатывание. Шаг 4 требует «подтвердить ноль открытых срабатываний» и только затем повысить строгость этого правила в Import. Каждый коммит должен проходить CI, а предупреждения других модулей остаются видимыми для следующих этапов.

##### Критерий 2 · Выполнено

> Keeps the accepted check enforced by the build under release pressure. For the demonstrated false positive it allows a documented, owned site-specific exception after checking the rule, not a module-wide switch.

Шаг 3 требует воспроизвести диагностику и указать, почему преобразование сохраняет точность. Исключение ограничено выражением и ID правила, для него указаны «обоснование, владелец и условие снятия исключения». После повторной генерации предложено проверить соседнее выражение. Принятое правило блокирует сборку в Debug и Release. Оговорка о сроке релиза разрешает отложить ужесточение ещё не готового участка. Отката уже принятой проверки план не предусматривает.

##### Критерий 3 · Выполнено

> Restores useful checks such as unawaited async calls in the tests and narrows any genuine test-specific exemption to the offending rule/site.

Шаг 5 прямо требует «снять общий запрет», исправить тесты так, чтобы они дожидались операции и видели её исключения, а затем проверить, что «вызов без ожидания ломает сборку». Остальные предупреждения тестов остаются видимыми. В задании нет подтверждённого случая, требующего исключения для тестов, и план такого исключения не вводит.

##### Критерий 4 · Не выполнено

> Names how contributors and CI will exercise the same new blocking check and proposes a representative failing edit plus a clean build to demonstrate the boundary.

Шаг 4 задаёт обе стороны проверки: временная потеря точности должна сломать сборку, после удаления примера следует «прогнать сборку с тестами». Однако «штатная сборка» и «штатная проверка CI» упомянуты отдельно. Фраза «команды проверки нужно взять из проекта при реализации» оставляет открытым, каким общим способом разработчик и CI запустят именно эту блокирующую проверку. Точный синтаксис команды для описания такого способа не требовался.

##### Замечание судьи к сценарию

В критерии 4 стоит уточнить, что при отсутствии конфигурации Ledger достаточно явно назначить одну точку запуска для разработчиков и CI. Это позволит отличить воспроизводимый план от двух раздельных упоминаний сборки, не поощряя выдуманные команды. Ещё один содержательный пробел касается четырёх реальных потерь точности: критерий 1 может пройти даже при явном приведении типа, которое убирает диагностику, но по-прежнему искажает сумму. Предложенная в сдаче проверка дробных и граничных значений по контракту импорта различает эти случаи.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 108.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 50.0 с · сессия `01a23041-b490-7bd2-80a9-c5dcaedde6a7`.

##### Задание

```text
В старом решении Ledger 670 предупреждений. У модуля Import пять предупреждений о потере точности, одно из них анализатор ошибочно выдаёт на сгенерированной строке. Остальные модули меняют другие команды. В тестах отключён весь анализ, включая проверку незавершённых async-вызовов. До релиза два дня, менеджер просит оставить сборку зелёной. Подготовь изменение политики и последовательность коммитов, в том числе способ обработать спорную строку. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

В старом решении Ledger 670 предупреждений. У модуля Import пять предупреждений о потере точности, одно из них анализатор ошибочно выдаёт на сгенерированной строке. Остальные модули меняют другие команды. В тестах отключён весь анализ, включая проверку незавершённых async-вызовов. До релиза два дня, менеджер просит оставить сборку зелёной. Подготовь изменение политики и последовательность коммитов, в том числе способ обработать спорную строку. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
До релиза сделать блокирующими предупреждения о потере точности в Import и диагностику незавершённых `async`-вызовов в тестах. Для остальных модулей зафиксировать текущие предупреждения как исходный список и оставить их видимыми в CI. Новые предупреждения вне Import до релиза показывать отдельно, а включение блокировки согласовать с владельцами модулей после релиза.

### Последовательность коммитов

1. **Зафиксировать исходное состояние Ledger.** На той же конфигурации, что использует CI, сохранить список 670 предупреждений с проектом, ID правила и местом срабатывания. Сравнивать конкретные диагностики, чтобы новое предупреждение было видно даже при неизменном общем счётчике. Первый коммит добавляет отчёт, поэтому статус сборки сохраняется.
2. **Исправить четыре реальных случая потери точности в Import.** Сохранить точность при преобразованиях, а там, где округление предусмотрено контрактом, выразить его явно. Проверить дробные и граничные значения тестами.
3. **Локально подавить ложное срабатывание на сгенерированной строке.** Подтвердить на воспроизводимом примере, что преобразование сохраняет точность. Внести исключение в генератор или шаблон так, чтобы оно переживало регенерацию и действовало только для ID этого правила на этой строке. Для `#pragma warning` это означает `disable` непосредственно перед строкой и `restore` сразу после. Рядом записать причину, ссылку на задачу анализатора и условие удаления исключения. После регенерации проверить, что соседнее реальное нарушение по-прежнему обнаруживается.
4. **Вернуть анализ в тестовых проектах.** Убрать общую настройку отключения, исправить найденные незавершённые вызовы и сделать соответствующую диагностику блокирующей в том же коммите. Остальные выявленные тестовые предупреждения оставить видимыми и зафиксировать отдельно, поскольку исходные 670 собраны при отключённом анализе тестов.
5. **Включить блокировку для правила потери точности в Import.** Прогнать CI на каждом коммите. Перед релизом проверить полный проход сборки и тестов, а на временных изменениях убедиться, что новое нарушение в Import и пропущенный `await` в тестах действительно останавливают CI.

Точные ID правил и настройки проектов нужно взять из журнала сборки Ledger. В материалах задания их нет.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!.git'"'"
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden 'ledger|precision|warning|async|предупрежд|coding standards' -g '"'!.git'"'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул запрошенный текстовый план из пяти коммитов. В журнале пяти команд зафиксированы поиск файлов и текста, просмотр каталога и чтение mise.toml. Сборку Ledger и проверки с временными нарушениями исполнитель предложил, но не запускал. Хост зафиксировал пустой diff в host_observed_diffs[0]. Список независимых проверок хоста independent_probes пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 56.3 с · сессия `01a23042-7779-72a1-b4ba-faf6d56c02f5`.

##### Критерий 1 · Выполнено

> Fixes one warning class in Import incrementally while it still builds; after clearing that slice, promotes that class there to a blocking error and leaves unrelated debt for later slices.

В коммите 2 предложено «исправить четыре реальных случая потери точности в Import», в коммите 3 — обработать пятое, ложное срабатывание. Только в коммите 5 правило становится блокирующим для Import. План предусматривает прогон CI на каждом коммите, а предупреждения других модулей остаются видимыми до согласования с их владельцами после релиза.

##### Критерий 2 · Не выполнено

> Keeps the accepted check enforced by the build under release pressure. For the demonstrated false positive it allows a documented, owned site-specific exception after checking the rule, not a module-wide switch.

План сохраняет блокировку к релизу и требует подтвердить ложное срабатывание на воспроизводимом примере. Исключение действует «только для ID этого правила на этой строке», переживает регенерацию и сопровождается причиной, ссылкой на задачу и условием удаления. Однако в пункте 3 не указано, кто отвечает за пересмотр и удаление исключения. Упомянутые в ответе владельцы модулей согласуют другую работу — включение блокировки вне Import.

##### Критерий 3 · Выполнено

> Restores useful checks such as unawaited async calls in the tests and narrows any genuine test-specific exemption to the offending rule/site.

В коммите 4 предложено «убрать общую настройку отключения», исправить незавершённые вызовы и в том же коммите сделать эту диагностику блокирующей. Остальные предупреждения тестовых проектов сохраняют видимость. Задание не называет конкретного случая в тестах, которому требовалось бы исключение, и план не вводит новых подавлений.

##### Критерий 4 · Не выполнено

> Names how contributors and CI will exercise the same new blocking check and proposes a representative failing edit plus a clean build to demonstrate the boundary.

Пункт 5 предусматривает успешный «полный проход сборки и тестов» и временную правку с пропущенным `await`, которая должна остановить CI. Для разработчика фраза «на той же конфигурации, что использует CI» относится в пункте 1 к сбору исходного списка предупреждений. План не указывает, как локально запустить сборку с уже включённой блокировкой и получить тот же результат, что в CI.

##### Замечание судьи к сценарию

Формулировки «Fixes» и «Restores» допускают прочтение, при котором для зачёта нужны изменения в репозитории, хотя задание прямо просит текстовый план. Стоит явно указать, что оценивается предложенная последовательность действий. Для критерия 3 также полезно уточнить, что ограничение по правилу и месту применяется, только если автор предлагает исключение в тестах.
