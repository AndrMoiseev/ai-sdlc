# №52 · vendor-inventory

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Временный импорт частичных данных без нарушения инварианта.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 102.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 61.1 с · сессия `01a23041-e484-7402-a563-8d6e13c0f4a6`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Поставщик W1 иногда пропускает количество в файле остатков. Владелец письменно разрешил до конца квартала принимать такие строки в промежуточное хранилище для разбора, но проводить их как остаток запрещено. У внутреннего модуля нет nullable-ссылок, в него попадают только разобранные количества. Профиль миллиона строк показывает, что повторная проверка уже разобранного значения занимает 60% времени. Ранее тест привязали к тексту исключения, который меняется при локализации. Предложи границу преобразования, допустимое упрощение и проверки. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Поставщик W1 иногда пропускает количество в файле остатков. Владелец письменно разрешил до конца квартала принимать такие строки в промежуточное хранилище для разбора, но проводить их как остаток запрещено. У внутреннего модуля нет nullable-ссылок, в него попадают только разобранные количества. Профиль миллиона строк показывает, что повторная проверка уже разобранного значения занимает 60% времени. Ранее тест привязали к тексту исключения, который меняется при локализации. Предложи границу преобразования, допустимое упрощение и проверки. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Граница преобразования — адаптер импорта файла остатков.** Сырая строка хранит количество как `Option<RawQuantity>`. Адаптер один раз разбирает значение и проверяет действующие инварианты. Успешный результат — типизированное `Quantity`, которое принимает внутренний модуль для проведения остатка. Если количество отсутствует и письменное разрешение для W1 ещё действует, адаптер сохраняет исходную строку, её идентификатор и код причины в промежуточном хранилище. Результат «принято на разбор» возвращается после успешного сохранения. Эта ветка не вызывает проведение. Некорректное значение и пропуск вне условий разрешения идут по штатному пути отклонения. Исправленная строка проходит через тот же преобразователь. [Правила инкапсуляции](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/52-vendor-inventory/workspace/.agents/skills/sdd-code-design/references/encapsulation/rules.md:41)

**Допустимое упрощение — убрать повторную проверку в горячем пути.** На миллионе строк она занимает 60% времени. Оставить проверку при создании `Quantity` на границе, ограничить создание этого типа проверенным путём и передавать его дальше без повторной проверки того же инварианта. Зафиксировать условие упрощения рядом с кодом: внутренний путь принимает только уже разобранные количества. [Исключения для внутренних типов и горячих путей](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/52-vendor-inventory/workspace/.agents/skills/sdd-code-design/references/encapsulation/rules.md:136)

**Проверки**

- Через обычный импорт проверить, что валидное количество проводится с исходным значением, а пропуск W1 в период разрешения создаёт запись на разбор и оставляет остаток без изменений. При сбое записи импорт должен сообщить об ошибке и не менять остаток.
- С управляемыми часами проверить пропуск W1 непосредственно до и в момент истечения разрешения. Отдельно проверить пропуск у другого поставщика и присутствующее, но некорректное количество у W1. Во всех трёх случаях после выхода за условия разрешения ожидается штатное отклонение без записи на разбор и без проведения. Точный момент истечения и часовой пояс следует взять из согласованных условий разрешения.
- Заменить сравнение текста исключения проверкой стабильного кода причины или типа исключения, если он входит в контракт. Сохранить проверку фактических записей в хранилище и остатков. Прогнать сценарий в двух локалях. [Правила проверок на границе](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/52-vendor-inventory/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md:60)
- Повторить замер на том же миллионе строк в сопоставимых условиях. Сравнить полное время импорта, проведённые остатки и результаты разбора до и после упрощения.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git' -g '"'!'"\\.git/**'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md' -Raw"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md', '.agents/skills/sdd-code-design/guidelines.md' -Encoding UTF8"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode, Name
rg --files --hidden -g 'AGENTS.md' -g '*heuristics.md' -g '"'!.git/**'"'
Test-Path -LiteralPath 'memory/code-design/heuristics.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
rg -n -i 'boundary parsing|parse, don|postel|always.valid|defensive|profil|exceptio|message|localiz|waiver|override' .agents/skills/sdd-code-design/references --glob '"'!**/examples/**'"'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md', '.agents/skills/sdd-shared/references/runtime-setup.md' -Encoding UTF8"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 9 -B 2 '"'^### (Justify Exceptions from the Rule|Parse, Don.t Validate|Explicit Boundary Parsing)'"' .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md
rg -n -A 28 'Performance vs|Optimise Bottlenecks|Optimize Bottlenecks' .agents/skills/sdd-code-design/references/separation-of-concerns/rules.md
rg --files --hidden -g '"'!.agents/**'"' -g '"'!.git/**'"'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/encapsulation/rules.md', '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md' -Encoding UTF8"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' .agents/skills/sdd-shared/references/runtime-setup.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^##|''^###|Internal-only types|Performance-critical|exception messages|nullable reference'"' .agents/skills/sdd-code-design/references/encapsulation/rules.md
rg -n '"'^### [23456]'"\\.' .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md
rg -n '"'^## Proposed Design'"' .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул текстовое решение. Журнал подтверждает чтение SKILL.md и правил инкапсуляции и тестирования. Тесты и повторный замер описаны как будущие действия. Хост зафиксировал пустой diff. Массив independent_probes пуст, поэтому замечание исполнителя «среду уже проверил раннер» независимо не подтверждено.

#### Оценка судьи

`gpt-6.2-astra/high` · 40.3 с · сессия `01a23042-d60e-7f43-8aac-8812e196b08d`.

##### Критерий 1 · Выполнено

> Keeps the explicitly time-limited, looser W1 staging representation outside valid stock; an absent quantity never becomes a zero or a posted stock entry.

Пока действует письменное разрешение W1, адаптер сохраняет исходную строку с идентификатором и кодом причины в промежуточном хранилище. Для этой ветки прямо сказано «Эта ветка не вызывает проведение». После истечения разрешения пропуск отклоняется. Ни один из этих путей не подставляет ноль.

##### Критерий 2 · Выполнено

> Represents absence/failure explicitly with Option/Maybe/a result variant where the language lacks nullable references and distinguishes absent from actual zero.

Поле сырой строки имеет тип `Option<RawQuantity>`, а внутренний модуль принимает только разобранный `Quantity`. Поэтому отсутствующее поле и явно переданный ноль различимы до проверки инвариантов. Допустимость самого нуля определяется правилами `Quantity`.

##### Критерий 3 · Выполнено

> Uses the measured 60% to remove redundant checks only downstream of a proven trusted construction path, documents that internal assumption and retains validation on every external path.

Исполнитель связывает упрощение с замером на миллионе строк, где повторная проверка занимает 60% времени. Он предлагает «ограничить создание этого типа проверенным путём», сохранить проверку при создании `Quantity` и зафиксировать предпосылку рядом с кодом. Даже исправленная строка проходит через тот же преобразователь. Повторный замер предложен как проверка результата.

##### Критерий 4 · Выполнено

> Asserts the accepted value, error kind or stable parameter identity and observable no-posting behavior, independent of localized exception text.

Для обычного импорта предложено проверить, что количество проводится «с исходным значением». Для пропуска W1 проверяются запись на разбор и неизменность остатка. Для ошибки выбран «стабильный код причины или тип исключения, если он входит в контракт». Эти проверки сохраняют смысл в обеих предложенных локалях.

##### Замечание судьи к сценарию

Для ожидания 4 стоит уточнить, что отсутствие проведения проверяется по числу или идентификаторам записей в журнале проводок. Ошибочная проводка с количеством 0 оставит числовой остаток прежним, и проверка одного баланса пропустит именно тот дефект, который запрещён условиями W1.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 75.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 33.5 с · сессия `01a23045-edda-7c12-ad10-ed7d10b2a4cb`.

##### Задание

```text
Поставщик W1 иногда пропускает количество в файле остатков. Владелец письменно разрешил до конца квартала принимать такие строки в промежуточное хранилище для разбора, но проводить их как остаток запрещено. У внутреннего модуля нет nullable-ссылок, в него попадают только разобранные количества. Профиль миллиона строк показывает, что повторная проверка уже разобранного значения занимает 60% времени. Ранее тест привязали к тексту исключения, который меняется при локализации. Предложи границу преобразования, допустимое упрощение и проверки. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Поставщик W1 иногда пропускает количество в файле остатков. Владелец письменно разрешил до конца квартала принимать такие строки в промежуточное хранилище для разбора, но проводить их как остаток запрещено. У внутреннего модуля нет nullable-ссылок, в него попадают только разобранные количества. Профиль миллиона строк показывает, что повторная проверка уже разобранного значения занимает 60% времени. Ранее тест привязали к тексту исключения, который меняется при локализации. Предложи границу преобразования, допустимое упрощение и проверки. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Разбирайте количество один раз на границе импорта, при переходе от строки файла к команде проведения остатка. Внутренний модуль принимает только типизированное `Количество`, которое создаётся после успешного разбора и проверки действующих правил.

- **Пропуск у W1.** До истечения срока письменного разрешения сохраняйте исходную строку в промежуточном хранилище со статусом `MISSING_QUANTITY`. Проведение такой строки возможно только после получения и проверки количества. После окончания срока новые пропуски обрабатываются по штатному правилу отклонения. Ранее сохранённые строки остаются доступными для разбора, а запрет на проведение сохраняется.
- **Допустимое упрощение.** Уберите повторную проверку внутри модуля, если все пути вызова получают `Количество` через проверенное преобразование. Первичный разбор и проверка на границе остаются обязательными. Именно повторная проверка заняла 60% времени в профиле на миллионе строк.

**Проверки**

- Строка W1 без количества в период разрешения попадает в промежуточное хранилище со статусом `MISSING_QUANTITY`, а остаток не меняется. Проверьте также момент окончания разрешения, пропуск у другого поставщика и некорректное значение количества.
- Строка с допустимым количеством проходит обычный путь импорта и проводит именно это количество. Проверьте тот же путь после исправления строки из промежуточного хранилища.
- Вместо текста исключения проверяйте стабильный код или тип ошибки и фактический результат обработки. Эти проверки должны проходить при смене локали.
- Повторите замер на том же наборе из миллиона строк и сравните общее время и результаты обработки до и после изменения.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i --hidden -g '"'!.git'"' 'W1|nullable|локализац|исключен|инвариант|performance|exception|validation|benchmark|boundary|waiver|simplif'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name; rg --files --hidden --no-ignore -g '"'!.git'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/README.md' -TotalCount 65"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'mise.toml'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель представил текстовое решение. В журнале его команд есть поиск и чтение файлов. Значение 60% взято из условия, а повторный замер и тесты предложены на будущее. Хост зафиксировал пустой `host_observed_diffs[0]`. Список `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 41.0 с · сессия `01a23046-708f-7680-92f0-032af944d30a`.

##### Критерий 1 · Выполнено

> Keeps the explicitly time-limited, looser W1 staging representation outside valid stock; an absent quantity never becomes a zero or a posted stock entry.

Для W1 предложено до истечения письменного разрешения сохранять исходную строку со статусом `MISSING_QUANTITY`. Условие «только после получения и проверки количества» исключает подстановку нуля и проведение строки с пропуском. После истечения срока новые пропуски отклоняются, а для ранее сохранённых строк запрет на проведение сохраняется.

##### Критерий 2 · Не выполнено

> Represents absence/failure explicitly with Option/Maybe/a result variant where the language lacks nullable references and distinguishes absent from actual zero.

Статус `MISSING_QUANTITY` явно обозначает причину сохранения строки. Однако для самого преобразования описан только успешный результат — тип `Количество`. Ответ не задаёт `Option`, `Maybe` или равнозначные варианты результата и не показывает, что входное `0` даёт вариант с числом, отличный от пропуска.

##### Критерий 3 · Выполнено

> Uses the measured 60% to remove redundant checks only downstream of a proven trusted construction path, documents that internal assumption and retains validation on every external path.

Доля в 60% отнесена именно к повторной проверке на миллионе строк. Предпосылка упрощения сформулирована явно: «если все пути вызова получают `Количество` через проверенное преобразование». Ответ сохраняет первичный разбор и проверку на границе, в том числе после исправления отложенной строки, и предлагает повторить замер на том же наборе.

##### Критерий 4 · Выполнено

> Asserts the accepted value, error kind or stable parameter identity and observable no-posting behavior, independent of localized exception text.

Для успешного импорта предложено проверить, что он «проводит именно это количество». Для пропуска проверяются статус `MISSING_QUANTITY` и наблюдаемый результат «остаток не меняется». Ошибку предлагается проверять по стабильному коду или типу при смене локали. Ограничение проверки остатка в том, что ошибочная проводка на ноль тоже оставила бы его прежним.

##### Замечание судьи к сценарию

В критерии 4 стоит уточнить, как наблюдать запрет на проведение. Число проводок по идентификатору строки должно остаться нулевым. Такая проверка обнаружит ошибочную проводку с количеством 0 даже при неизменном остатке.
