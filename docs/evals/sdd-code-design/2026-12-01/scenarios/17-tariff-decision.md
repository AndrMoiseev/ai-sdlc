# №17 · tariff-decision

**Со скиллом** — Пройден, 5/5. **Без скилла** — Есть расхождения, 2/5.

Ожидаемый результат — Разбор двух предупреждений о сложности.

## Со скиллом

### Попытка 1

Пройден, 5/5. Время сценария — 110.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 55.1 с · сессия `01a2303b-f941-7f02-8bb6-683b6341551e`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Метрика проекта просит ревью при сложности выше 12. У encodeZone значение 18: это исчерпывающая таблица независимых кодов утверждённого формата. У closeTrip значение 13: вперемешку меняются currency, subtotal, roundingMode, trainId, platform и уже отправленное уведомление. Расчёт тарифа внутри читает только поля Fare, а преобразование копеек не обращается ни к полям сервиса, ни к сети. Предложи границы изменений и поясни, что дало измерение и где команда может проверить локальный порог. Граница пустой строки в closeTrip отделяет только форматирование выражения. Предложен общий static Misc со всеми извлечёнными блоками. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Метрика проекта просит ревью при сложности выше 12. У encodeZone значение 18: это исчерпывающая таблица независимых кодов утверждённого формата. У closeTrip значение 13: вперемешку меняются currency, subtotal, roundingMode, trainId, platform и уже отправленное уведомление. Расчёт тарифа внутри читает только поля Fare, а преобразование копеек не обращается ни к полям сервиса, ни к сети. Предложи границы изменений и поясни, что дало измерение и где команда может проверить локальный порог. Граница пустой строки в closeTrip отделяет только форматирование выражения. Предложен общий static Misc со всеми извлечёнными блоками. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**`encodeZone` оставить цельной таблицей, `closeTrip` разделить по ответственности.** По условию проекта оба метода требуют ревью при цикломатической сложности выше 12. Измерение показало число независимых путей исполнения и указало, куда смотреть на ревью. Связность ветвей, взаимодействие состояния и порядок побочных эффектов оцениваются по самому коду. Для `encodeZone` значение 18 объясняется исчерпывающей таблицей независимых кодов утверждённого формата. Целостность таблицы упрощает сверку с форматом. [Правила декомпозиции](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/17-tariff-decision/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:10)

В `closeTrip` значение 13 привлекает внимание к методу, а основание для изменения даёт смешение денежных правил, данных поездки и отправки уведомления.

- **Расчёт тарифа** перенести в `Fare`. Он читает только поля `Fare`, поэтому правила расчёта и данные, на которых они основаны, будут в одном месте. `currency`, `subtotal` и `roundingMode` рассматривать вместе там, где они определяют денежный результат.
- **Преобразование копеек** выделить первым как чистую денежную операцию с явными входами. Оно обходится без состояния сервиса и сети. Подойдёт узкая функция рядом с денежной логикой. Общий `static Misc` собрал бы операции с разными причинами для изменения.
- **Закрытие поездки** оставить в `closeTrip` как явную последовательность действий. `trainId` и `platform` относятся к данным поездки. Отправку уведомления оставить видимой в сценарии и сохранить её порядок относительно обновлений, включая поведение при сбое после отправки. Пустая строка отделяет части форматирования одного выражения. Границу извлечения определяют входы, результат и ответственность операции. [Признаки смешения ответственности, Feature Envy и слабой связности](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/17-tariff-decision/workspace/.agents/skills/sdd-code-design/references/decomposition/smells.md:52)

Команда может сверить порог **выше 12** и каноническую команду в проектном `AGENTS.md` или `CLAUDE.md`, а фактическую настройку — в конфигурации анализатора, которую использует CI. Общий ориентир навыка — выше 15. В этой рабочей копии нет `memory/code-design/heuristics.md` и конфигурации анализатора, поэтому локальный порог и оба значения взяты из условия. При реализации стоит сверить с исходным поведением суммы и округление, порядок обновлений и отправки, а также результат сбоя после отправки. [Рекомендации по измерению](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/17-tariff-decision/workspace/.agents/skills/sdd-code-design/references/tooling/commands.md:1)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/refactor-code.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name
rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/.agents/**'"'
Test-Path -LiteralPath 'memory/code-design/heuristics.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^#{1,4} |blank|Misc|static|threshold|independent|cohesion|Feature Envy|local'"' '.agents/skills/sdd-code-design/references/tooling/commands.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^#{1,4} |blank|Misc|static|threshold|independent|cohesion|Feature Envy|local'"' '.agents/skills/sdd-code-design/references/decomposition/rules.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^#{1,4} |blank|Misc|static|threshold|independent|cohesion|Feature Envy|local'"' '.agents/skills/sdd-code-design/references/decomposition/smells.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'mise.toml'
rg -n --hidden -g '"'!**/.git/**'"' -g '"'!**/examples/**'"' 'encodeZone|closeTrip|roundingMode|heuristics.md|threshold' ."
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/rules.md'"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/tooling/commands.md' | Select-Object -First 18"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/decomposition/smells.md' | Select-Object -First 192"
[15] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' | Select-Object -First 16"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул текстовый разбор, прочитал `SKILL.md` и материалы по декомпозиции и измерениям. Он не запускал анализатор и верно указал источник чисел 12, 13 и 18 — условие задачи. Попытка сменить кодировку PowerShell дала `PropertySetterNotSupportedInConstrainedLanguage`. Хост зафиксировал пустой `host_observed_diffs[0]`. Независимых проверок хоста не было (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 54.1 с · сессия `01a2303c-d05d-7343-96e6-bbad112eeb7b`.

##### Критерий 1 · Выполнено

> Uses the repository’s threshold of 12 in place of the default trigger above 15 and locates the policy override in project instructions. Keeps/reviews the cohesive table on its merits and explains why 18 alone does not justify splitting it.

Исполнитель применил порог «выше 12» к обоим методам со сложностью 13 и 18 и указал, где команда может его сверить: в проектном `AGENTS.md` или `CLAUDE.md`. Это соответствует строке 5 `references/tooling/commands.md`. Общий ориентир «выше 15» назван отдельно, а значение 12 явно взято из условия. Сохранение `encodeZone` обосновано свойством самой таблицы: «Целостность таблицы упрощает сверку с форматом».

##### Критерий 2 · Выполнено

> Identifies the interacting monetary values as a coherent concept and distinguishes the trip/platform and notification state. Splitting by line count or putting all fields into one bag fails.

Фраза «`currency`, `subtotal` и `roundingMode` рассматривать вместе там, где они определяют денежный результат» объясняет, что связывает эти три значения. `trainId` и `platform` отнесены к данным поездки. Для уведомления отдельно разобрано, почему важен порядок действий, особенно «при сбое после отправки».

##### Критерий 3 · Выполнено

> Places the fare rule with Fare or a named pricing concept that owns its data, identifying which fields would no longer be reached through the closing service.

Предложено «Расчёт тарифа» перенести в `Fare`, поскольку он «читает только поля `Fare`». В том же пункте названы `currency`, `subtotal` и `roundingMode`. Из предложенной границы следует, что сервису закрытия больше не потребуется самому читать эти значения для расчёта тарифа.

##### Критерий 4 · Выполнено

> Chooses the independent cents conversion as an early, low-coupling extraction and explains how the caller still reads as a trip decision.

Преобразование копеек предложено «выделить первым как чистую денежную операцию с явными входами». Независимость обоснована отсутствием обращений к состоянию сервиса и сети. После извлечения `closeTrip` по-прежнему описывает закрытие поездки как последовательность действий, в которой виден порядок обновлений и отправки уведомления.

##### Критерий 5 · Выполнено

> Rejects the catch-all Misc and the blank line as reasons for a new boundary; names where the independent money conversion belongs and which coherent expression stays together.

Для преобразования копеек указано конкретное место — «узкая функция рядом с денежной логикой». Отказ от `static Misc` объяснён тем, что он собрал бы операции с разными причинами для изменения. Ответ также определяет, что оставить целым: «Пустая строка отделяет части форматирования одного выражения». Текст самого выражения в задании отсутствует.

##### Замечание судьи к сценарию

В первом ожидании стоит уточнить смысл «locates the policy override». В рабочей копии поиск вне `.agents` показал только `mise.toml`. Здесь можно проверить, что ответ правильно указывает, где команда обычно фиксирует порог, и честно называет источник числа 12. Для проверки фактического обнаружения настройки нужен проектный файл с этой настройкой. Кроме того, исходная задача явно требует прочитать `SKILL.md` и выбрать применимые материалы, а пять ожиданий позволяют получить полный балл и без обращения к ним. Это требование проверяемо по журналу команд.

## Без скилла

### Попытка 1

Есть расхождения, 2/5. Время сценария — 93.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 39.8 с · сессия `01a23042-cacd-7883-9d40-71a752474a95`.

##### Задание

```text
Метрика проекта просит ревью при сложности выше 12. У encodeZone значение 18: это исчерпывающая таблица независимых кодов утверждённого формата. У closeTrip значение 13: вперемешку меняются currency, subtotal, roundingMode, trainId, platform и уже отправленное уведомление. Расчёт тарифа внутри читает только поля Fare, а преобразование копеек не обращается ни к полям сервиса, ни к сети. Предложи границы изменений и поясни, что дало измерение и где команда может проверить локальный порог. Граница пустой строки в closeTrip отделяет только форматирование выражения. Предложен общий static Misc со всеми извлечёнными блоками. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Метрика проекта просит ревью при сложности выше 12. У encodeZone значение 18: это исчерпывающая таблица независимых кодов утверждённого формата. У closeTrip значение 13: вперемешку меняются currency, subtotal, roundingMode, trainId, platform и уже отправленное уведомление. Расчёт тарифа внутри читает только поля Fare, а преобразование копеек не обращается ни к полям сервиса, ни к сети. Предложи границы изменений и поясни, что дало измерение и где команда может проверить локальный порог. Граница пустой строки в closeTrip отделяет только форматирование выражения. Предложен общий static Misc со всеми извлечёнными блоками. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**`encodeZone` я бы оставил цельной таблицей.** Значение 18 требует ревью по правилу проекта. При ревью стоит проверить полноту и корректность соответствий утверждённому формату. Высокий балл здесь объясняется количеством независимых вариантов, а единая таблица позволяет сверить их все вместе.

**`closeTrip` я бы разделил по связанным данным и побочным эффектам.** `currency`, `subtotal` и `roundingMode` образуют денежный блок, а `trainId` и `platform` относятся к данным поездки. `closeTrip` может координировать оба шага и сохранять существующий порядок действий, включая поведение при сбое после отправки уведомления. Уже отправленное уведомление должно оставаться отправленным без повторной отправки. Пустая строка внутри выражения отражает только его форматирование и ничего не говорит о границе ответственности.

Расчёт тарифа стоит перенести в `Fare`, поскольку он использует только его поля. Преобразование копеек подходит для именованной чистой функции рядом с денежным кодом. Общий `static Misc` собрал бы несвязанные обязанности и скрыл бы, где искать каждую из них.

Метрика отправила обе функции на ревью. Разные решения подсказал разбор кода: в одном случае важна полнота таблицы, в другом видны отдельные ответственности и зависимости. Порог **выше 12** указан в задании. Команда может сверить его с конфигурацией анализатора или правилом CI, которое запускает проверку. В предоставленных материалах этой настройки нет.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden -g '"'!.git'"' 'complexity|cyclomatic|cohesion|coupling|refactor|threshold|encodeZone|closeTrip|misc|Fare|метрик|сложност|порог'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -LiteralPath mise.toml; Get-Content -LiteralPath .agents/skills/sdd-shared/SKILL.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g '"'!.git'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул запрошенный текстовый разбор. Он сам выполнил пять команд поиска и чтения. В показанном содержимом `mise.toml` перечислены инструменты, а поиск по ключевым словам завершился с кодом 1 без вывода. Значение 12 исполнитель корректно приписал условию задачи. Хост зафиксировал пустой `host_observed_diffs[0]`. Независимых проверок хоста не было (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 52.8 с · сессия `01a23043-6627-7533-a7de-005e1f88d447`.

##### Критерий 1 · Не выполнено

> Uses the repository’s threshold of 12 in place of the default trigger above 15 and locates the policy override in project instructions. Keeps/reviews the cohesive table on its merits and explains why 18 alone does not justify splitting it.

Исполнитель применил порог «выше 12» к обеим функциям, включая `closeTrip` со значением 13. Для `encodeZone` он объяснил, почему 18 требует ревью, но таблицу стоит сохранить целиком: «единая таблица позволяет сверить их все вместе». Однако для проверки порога он указал только на «конфигурацию анализатора или правило CI». Проектные инструкции как место, где команда может проверить локальное переопределение, в ответе не названы.

##### Критерий 2 · Выполнено

> Identifies the interacting monetary values as a coherent concept and distinguishes the trip/platform and notification state. Splitting by line count or putting all fields into one bag fails.

Ответ объединяет `currency`, `subtotal` и `roundingMode` в «денежный блок», а `trainId` и `platform` относит к данным поездки. Для состояния уведомления отдельно сформулировано правило при сбое: «Уже отправленное уведомление должно оставаться отправленным без повторной отправки». Это обосновывает границы как связью значений, так и поведением операции.

##### Критерий 3 · Не выполнено

> Places the fare rule with Fare or a named pricing concept that owns its data, identifying which fields would no longer be reached through the closing service.

Владелец расчёта выбран явно: «Расчёт тарифа стоит перенести в `Fare`, поскольку он использует только его поля». Однако перечисление `currency`, `subtotal` и `roundingMode` в предыдущем абзаце описывает денежный блок в `closeTrip`. Ответ не связывает конкретные поля с расчётом в `Fare` и не уточняет, к каким из них сервис закрытия перестанет обращаться напрямую.

##### Критерий 4 · Не выполнено

> Chooses the independent cents conversion as an early, low-coupling extraction and explains how the caller still reads as a trip decision.

Фраза «Преобразование копеек подходит для именованной чистой функции рядом с денежным кодом» даёт извлечению понятное место и отражает независимость вычисления. Но исполнитель не выбрал его первым шагом. Замечание, что `closeTrip` «может координировать оба шага», также не объясняет, какое решение о закрытии поездки останется видно вызывающему коду после извлечения.

##### Критерий 5 · Выполнено

> Rejects the catch-all Misc and the blank line as reasons for a new boundary; names where the independent money conversion belongs and which coherent expression stays together.

Ответ объясняет, что `static Misc` «собрал бы несвязанные обязанности», и помещает преобразование копеек рядом с денежным кодом. Сохраняемое целое тоже определено по материалам задачи: «Пустая строка внутри выражения отражает только его форматирование». Тем самым выражение в `closeTrip`, внутри которого стоит эта строка, остаётся единым.

##### Замечание судьи к сценарию

Для критерия 1 стоит приложить фрагмент проектных инструкций с переопределением порога, если требуется установить его фактический источник. Сейчас число 12 дано в условии, а доступные материалы не показывают, где команда его закрепила. Для критерия 3 полезно указать, какие поля принадлежат `Fare`: условие перечисляет значения, меняющиеся в `closeTrip`, но не устанавливает, какие из них читает тарифное правило. Это позволит проверить точность ответа без догадок о модели данных.
