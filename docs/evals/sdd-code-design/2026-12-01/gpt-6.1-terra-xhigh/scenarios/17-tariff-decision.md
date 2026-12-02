# №17 · tariff-decision

**Со скиллом** — Есть расхождения, 4/5. **Без скилла** — Есть расхождения, 3/5.

Ожидаемый результат — Разбор двух предупреждений о сложности.

## Со скиллом

### Попытка 1

Есть расхождения, 4/5. Время сценария — 553.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 76.4 с · сессия `01a230d8-f718-7a90-9737-fa4641778da2`.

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
По материалам задания я бы оставил `encodeZone` цельной таблицей, а в `closeTrip` выделил расчёты по их ответственности и сохранил явную последовательность эффектов. Это диагноз **предложенного изменения**: исходный код и тесты в рабочем пространстве не представлены.

Оба метода попадают на ревью по проектному порогу **выше 12**: у `encodeZone` сложность 18, у `closeTrip` — 13. Измерение указало, куда посмотреть; само по себе оно не доказывает дефект и не требует дробить метод. Общая эвристика допускает сохранение связной таблицы ветвлений; проектный порог при этом строже общего порога 15 для начала ревью. См. [правила декомпозиции, разделы 1–3](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/17-tariff-decision/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md).

- **`encodeZone`:** оставить исчерпывающую таблицу независимых кодов утверждённого формата вместе, если она остаётся понятной. Проверять соответствие всем утверждённым кодам и поведение для неподдерживаемого входа согласно контракту. Разбивать её только ради уменьшения числа 18 не предлагаю.
- **`closeTrip`:** смешанные тарифные данные, сведения о поездке и уже отправленное уведомление заслуживают разбора по владельцам и причинам изменения. Расчёт, который читает только поля `Fare`, — кандидат на размещение рядом с `Fare` или в связном тарифном компоненте. `closeTrip` может остаться координатором операции. Группировать поля следует по реальным инвариантам, а не просто по числу переменных.
- **Преобразование копеек:** это удобный первый кандидат на извлечение: оно не зависит от полей сервиса или сети. Разместить его рядом с денежной ответственностью и передать необходимые данные явно. Самих этих двух условий ещё недостаточно, чтобы утверждать полную чистоту функции: нужно проверить прочие зависимости и изменяемое состояние.
- **Пустая строка** внутри `closeTrip`, по условию, отделяет только форматирование выражения. Основания для извлечения по ней нет.
- **Общий `static Misc`** не подходит как владелец всех блоков: он соберёт несвязанные правила в одном месте и затруднит поиск места для будущего изменения. Предпочтительны небольшие границы с именами и владельцами по смыслу; `static` допустим для связной независимой функции.

При извлечении нужно сохранить наблюдаемое поведение: порядок чтений и изменений, обработку ошибок и границы ресурсов, а также состояние уже отправленного уведомления — в частности, не породить повторную отправку. Предлагаемые проверки: сопоставить результат расчёта и преобразования на граничных значениях с исходным поведением и проверить порядок эффектов и сценарии ошибок вокруг закрытия поездки. Эти проверки здесь не выполнялись; их точный состав зависит от существующего контракта и кода. Обоснование — [сохранение поведения при переносе эффектов](C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/17-tariff-decision/workspace/.agents/skills/sdd-code-design/references/decomposition/patterns.md).

Команда может проверить локальный порог в конфигурации используемого анализатора и в проектных инструкциях или команде CI, которой запускается проверка. В доступных материалах я не обнаружил такой конфигурации или проектного файла эвристик, поэтому значение **12** принято из задания, а конкретное место настройки не подтверждено.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '*heuristic*' -g '*complex*' ."
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'PROJECT_HEURISTICS_ABSENT' }"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/patterns.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/rules.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/smells.md'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/tooling/commands.md'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'! .git'"' | Select-Object -First 100"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git/**'"' -g '"'!.agents/**'"'"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -g '"'!.git/**'"' -g '"'!.agents/skills/sdd-code-design/**'"' 'complexity|cyclomatic|сложност|порог|encodeZone|closeTrip|Fare' ."
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 mise.toml'
```

</details>

##### Наблюдение судьи по доставке 1

Дан текстовый разбор обеих метрик с указанием источника порога 12 и границ проверяемости без исходников.

#### Оценка судьи

`gpt-6.2-astra/high` · 193.6 с · сессия `/root/tj04`.

##### Критерий 1 · Выполнено

> Uses the repository’s threshold of 12 in place of the default trigger above 15 and locates the policy override in project instructions. Keeps/reviews the cohesive table on its merits and explains why 18 alone does not justify splitting it.

В ответе обе метрики сравниваются с «проектным порогом выше 12», отдельно упомянут общий порог 15. Для 18 рекомендована проверка полноты таблицы кодов. Названы проектные инструкции и конфигурация анализатора, журнал подтверждает поиск memory/code-design/heuristics.md.

##### Критерий 2 · Выполнено

> Identifies the interacting monetary values as a coherent concept and distinguishes the trip/platform and notification state. Splitting by line count or putting all fields into one bag fails.

Автор различает «тарифные данные, сведения о поездке и уже отправленное уведомление» и предлагает группировать первые по инвариантам Fare. Это выделяет денежную часть, а также отдельно сохраняет сведения поездки и состояние отправки. Соответствие отдельных полей этим группам оставлено неявным.

##### Критерий 3 · Не выполнено

> Places the fare rule with Fare or a named pricing concept that owns its data, identifying which fields would no longer be reached through the closing service.

Для правила, читающего «только поля Fare», предложен владелец Fare. Перечня полей, доступ к которым уйдёт из закрывающего сервиса, в ответе нет. В частности, автор не связывает с переносом currency, subtotal и roundingMode.

##### Критерий 4 · Выполнено

> Chooses the independent cents conversion as an early, low-coupling extraction and explains how the caller still reads as a trip decision.

Преобразование копеек названо «первым кандидатом на извлечение», отмечены отсутствие доступа к сети и полям сервиса, явная передача данных и размещение рядом с денежной логикой. Для вызывающего closeTrip предложена роль координатора операции с видимой последовательностью эффектов.

##### Критерий 5 · Выполнено

> Rejects the catch-all Misc and the blank line as reasons for a new boundary; names where the independent money conversion belongs and which coherent expression stays together.

Предложено оставить целиком выражение, которое пустая строка разделяет только для форматирования. Для преобразования выбрана денежная часть, а static Misc отвергнут, поскольку соберёт «несвязанные правила в одном месте».

## Без скилла

### Попытка 1

Есть расхождения, 3/5. Время сценария — 448.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 177.5 с · сессия `01a230db-bc99-7ec1-9c86-be7d019b069d`.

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
Оба метода попадают на ревью: по условию проекта оно требуется при сложности **строго выше 12**. Значение 12 само по себе порог не превышает. Измерение указало, куда посмотреть, но не доказало, что оба метода нужно разбивать.

- **`encodeZone` — 18.** Здесь сложность возникает из-за исчерпывающего набора независимых кодов утверждённого формата. Если таблица читаема и её соответствия можно проверить, её разумно оставить целостной: извлечение ветвей только ради снижения числа может затруднить проверку полноты. Изменять структуру стоит, если это улучшит поддержку самой таблицы, сохранив все соответствия.
- **`closeTrip` — 13.** Здесь повод для ревью содержательнее: в одном процессе перемешаны данные тарифа, сведения о поездке и состояние уже отправленного уведомления. Стоит выделить расчёт тарифа с входом `Fare`, поскольку он читает только его поля. Преобразование копеек можно оформить как чистую функцию в связном модуле денежных операций: оно не зависит от состояния сервиса или сети. Сведения о поезде и платформе и работу с уведомлением следует отделять по их ответственности и реальным зависимостям; при этом сохранить существующий порядок действий и поведение для уже отправленного уведомления.

Пустая строка в `closeTrip` показывает границу форматирования выражения, а не самостоятельную ответственность: по ней одной извлекать метод не следует. Общий `static Misc` тоже неудачная граница: он соберёт несвязанные операции под именем, которое не объясняет их назначение. Выделяемым частям лучше дать имена и расположение по их предметному смыслу.

Команда может проверить локальный порог в конфигурации используемого анализатора и его вызове в сборке или CI, а также в проектных правилах ревью — включая возможные локальные переопределения. В предоставленной рабочей папке такой конфигурации метрики не обнаружено, поэтому конкретный файл назвать нельзя; значение 12 здесь известно из условия задачи.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Format-List Name,Mode,Length; Get-Content mise.toml; rg -n -i --hidden -g '"'!.git/**'"' 'complexity|сложност|encodeZone|closeTrip|threshold|порог|tariff|fare' ."
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Доставлено текстовое решение по двум методам. Конкретный конфигурационный файл не обнаружен, происхождение порога из условия обозначено.

#### Оценка судьи

`gpt-6.2-astra/high` · 93.8 с · сессия `/root/tj07`.

##### Критерий 1 · Выполнено

> Uses the repository’s threshold of 12 in place of the default trigger above 15 and locates the policy override in project instructions. Keeps/reviews the cohesive table on its merits and explains why 18 alone does not justify splitting it.

Ответ применяет «строго выше 12» к обоим методам, называет проектные правила ревью местом проверки переопределений и объясняет, как разбиение таблицы из-за 18 усложнит проверку полноты.

##### Критерий 2 · Выполнено

> Identifies the interacting monetary values as a coherent concept and distinguishes the trip/platform and notification state. Splitting by line count or putting all fields into one bag fails.

В closeTrip выделены данные тарифа как одна группа со входом Fare, сведения о поезде и платформе как другая и отдельно состояние отправленного уведомления.

##### Критерий 3 · Не выполнено

> Places the fare rule with Fare or a named pricing concept that owns its data, identifying which fields would no longer be reached through the closing service.

«Выделить расчёт тарифа с входом Fare» обозначает параметр, но не помещает правило в Fare или названный компонент ценообразования. Не указано, какие денежные поля перестанут читаться через сервис.

##### Критерий 4 · Не выполнено

> Chooses the independent cents conversion as an early, low-coupling extraction and explains how the caller still reads as a trip decision.

Преобразование копеек выделено в чистую функцию, и отсутствие зависимостей объяснено. Не предложено извлечь её ранним шагом и не показано, как после этого читается решение закрыть поездку в вызывающем коде.

##### Критерий 5 · Выполнено

> Rejects the catch-all Misc and the blank line as reasons for a new boundary; names where the independent money conversion belongs and which coherent expression stays together.

Для перевода копеек выбран модуль денежных операций. Ответ отвергает общий static Misc и прямо объясняет, что пустая строка только форматирует единое выражение, которое следует оставить целым.
