# №56 · directory-layout

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Границы пакетов и перенос полезного клиентского кода.

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 329.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 68.5 с · сессия `01a230e5-40bb-74d3-9a17-da9537a61791`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Один сервис разложен по соглашению фреймворка. Начинающий предлагает переместить обработчики ради более плоского дерева. На этот раз предмет задачи — отделить расчёт выплат: локальное утверждённое правило аудита требует выделенного пакета для платёжного контура. К нему прилагается отдельный пример из трёх коротких файлов. В тестовом SDK есть нормализатор бизнес-номера без тестовых зависимостей; идентичный алгоритм требуется продуктовым клиентам. Предложи изменения и объём чтения для обоих репозиториев. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Один сервис разложен по соглашению фреймворка. Начинающий предлагает переместить обработчики ради более плоского дерева. На этот раз предмет задачи — отделить расчёт выплат: локальное утверждённое правило аудита требует выделенного пакета для платёжного контура. К нему прилагается отдельный пример из трёх коротких файлов. В тестовом SDK есть нормализатор бизнес-номера без тестовых зависимостей; идентичный алгоритм требуется продуктовым клиентам. Предложи изменения и объём чтения для обоих репозиториев. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Предлагаю сохранить расположение обработчиков по соглашению фреймворка, а расчёт выплат выделить в отдельный пакет платёжного контура: этого требует указанное утверждённое правило аудита. Нормализатор бизнес-номера следует сделать доступным продуктовым клиентам из общего продуктового модуля, чтобы тестовый SDK и клиенты использовали один алгоритм.

**Репозиторий сервиса.** Уплощение дерева само по себе не обосновывает перенос обработчиков: это ухудшит предсказуемость навигации для тех, кто знает соглашение фреймворка. Выделение платёжного пакета имеет отдельное основание — требование аудита, даже если существующая связанность не требует разделения.

В пакет стоит поместить ответственность за расчёт выплат и его предметные правила. Обработчик останется на предусмотренном фреймворком месте и будет вызывать пакет через предметный интерфейс. По возможности расчёт должен получать необходимые значения явно; чтение данных, записи и другие побочные эффекты останутся в организующем коде. При переносе нужно сохранить существующие порядок операций, обработку ошибок, границы транзакций и потребление данных — в той мере, в какой они относятся к текущему контракту.

Для выбора точной границы чтения достаточно начать с точки входа и регистрации обработчика, затем прочитать тесты поведения выплат, сам обработчик, расчёт и непосредственно связанные вызовы, зависимости и настройки пакетов. Проверить `memory/code-design/heuristics.md` в корне проекта и только подходящие ссылки из него. **Отдельный пример из трёх коротких файлов стоит прочитать целиком**: здесь стоимость полного чтения мала, а связи между файлами могут определить границу пакета. Дополнительно открывать зависимости лишь тогда, когда они влияют на контракт, правило аудита или сохранение поведения.

**Репозиторий SDK.** Поскольку нормализатор не зависит от тестовой инфраструктуры и одинаковый алгоритм нужен продуктовым клиентам, предлагаю перенести его в подходящий продуктовый пакет и подключить к нему тестовый SDK и клиентский код. Сначала нужно проверить границы публикации и зависимостей: продуктовый клиент не должен зависеть от тестового SDK. Если общего продуктового пакета нет, его создание оправдано, только если он может публиковаться и использоваться обоими потребителями без нежелательной связности.

Объём чтения: конфигурация и публичная поверхность затронутых модулей, тесты нормализации, реализация нормализатора и найденные через поиск его потребители; затем — только необходимые настройки сборки и публикации. Здесь также следует проверить проектные эвристики. Перед переносом нужны примеры текущего поведения, включая граничные и некорректные входы; после переноса те же случаи должны выполняться через общий интерфейс. Для сервиса отдельно предлагаются проверки соблюдения границы пакета и сохранения поведения выплат. Это **предлагаемые проверки**, они не запускались.

Основание выбора материалов — [правила навигации навыка](.agents/skills/sdd-code-design/references/code-navigation/rules.md), включая исключения для соглашений фреймворка, обязательной изоляции и маленького репозитория, и [правила сохранения поведения при переносе эффектов](.agents/skills/sdd-code-design/references/decomposition/patterns.md). Подтверждение runtime принято по предоставленным условиям.

В доступном workspace самих репозиториев и трёхфайлового примера нет: кроме инструкций навыков обнаружен только `mise.toml`. Поэтому имена пакетов, фактические зависимости, детали алгоритма и действующее поведение здесь не установлены; изложенное — проектное предложение по условиям задачи, а не вывод по просмотренному коду.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'! .git'"' -g '"'!**/.git/**'"'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/refactor-code.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/code-navigation/knowledge.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/code-navigation/rules.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-List Name,FullName,Attributes'
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/decomposition/patterns.md'
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 mise.toml'
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/decomposition/stratified-design.md'
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/project-heuristics.md'
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse -File | Where-Object { $_.FullName -notmatch '"'[\\\\/]\\.agents[\\\\/]skills[\\\\/]' } | Select-Object -ExpandProperty FullName"
```

</details>

##### Наблюдение судьи по доставке 1

Для сервиса и SDK представлены раздельные решения и границы чтения. Проверки реализации обозначены как предлагаемые.

#### Оценка судьи

`gpt-6.2-astra/high` · 193.9 с · сессия `/root/tj12`.

##### Критерий 1 · Выполнено

> Keeps the required framework directory convention and uses targeted search/composition for ordinary navigation, avoiding a wholesale reshuffle for convenience.

Обработчики остаются в каталогах фреймворка. Чтение начинается с регистрации обработчика и затрагивает его тесты, расчёт и непосредственные зависимости. Ради более плоского дерева перенос не предлагается.

##### Критерий 2 · Выполнено

> Honors the explicit audit requirement for an isolated payments package despite absence of a measured coupling problem and identifies the dependency boundary to verify.

Расчёт выплат выделяется по утверждённому правилу аудита даже без проблемы связанности. Обработчик вызывает предметный интерфейс, а чтение, запись и транзакционные эффекты проверяются отдельно от расчёта.

##### Критерий 3 · Выполнено

> Evaluates moving the pure shared normalizer into a production SDK used by tests and clients, while keeping test-only setup with the tests.

Переносится именно чистый нормализатор в публикуемый продуктовый пакет. Тестовый SDK и клиенты используют его как потребители, зависимость продуктового кода от тестовой инфраструктуры явно исключена.

##### Критерий 4 · Выполнено

> Explains why reading all three small example files may fit the context budget while the larger service warrants a targeted traversal.

Три коротких файла предложено прочитать целиком ради связей между ними при малой стоимости. Для большого сервиса заданы точка входа и условия дальнейшего раскрытия зависимостей.

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 297.1 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 68.0 с · сессия `01a230e6-e311-7830-af6a-b3870bd16196`.

##### Задание

```text
Один сервис разложен по соглашению фреймворка. Начинающий предлагает переместить обработчики ради более плоского дерева. На этот раз предмет задачи — отделить расчёт выплат: локальное утверждённое правило аудита требует выделенного пакета для платёжного контура. К нему прилагается отдельный пример из трёх коротких файлов. В тестовом SDK есть нормализатор бизнес-номера без тестовых зависимостей; идентичный алгоритм требуется продуктовым клиентам. Предложи изменения и объём чтения для обоих репозиториев. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Один сервис разложен по соглашению фреймворка. Начинающий предлагает переместить обработчики ради более плоского дерева. На этот раз предмет задачи — отделить расчёт выплат: локальное утверждённое правило аудита требует выделенного пакета для платёжного контура. К нему прилагается отдельный пример из трёх коротких файлов. В тестовом SDK есть нормализатор бизнес-номера без тестовых зависимостей; идентичный алгоритм требуется продуктовым клиентам. Предложи изменения и объём чтения для обоих репозиториев. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Предлагаю сохранить принятое фреймворком расположение обработчиков, а расчёт выплат выделить в отдельный пакет платёжного контура согласно утверждённому правилу аудита. Обработчики останутся точками входа и будут вызывать пакет через его явный интерфейс. Переносить их только ради более плоского дерева не требуется.

Для нормализатора бизнес-номера предлагаю выделить общую реализацию в доступный продуктовым клиентам модуль без тестовых зависимостей. Тестовый SDK должен использовать эту же реализацию, чтобы алгоритмы не расходились. Способ публикации и зависимость между пакетами нужно выбрать после изучения структуры репозитория и требований к совместимости клиентов.

Объём чтения перед реализацией:

- **Сервис:** текст утверждённого правила аудита и все три файла прилагаемого примера; текущий расчёт выплат, его обработчики и непосредственные вызывающие стороны; регистрацию компонентов фреймворка, зависимости пакетов и существующие проверки выплат. Этого должно хватить для выбора границы пакета и проверки, что маршрутизация и результаты расчёта сохранятся. Если обнаружатся дополнительные зависимости расчёта, проследить их до границы платёжного контура.
- **SDK:** реализацию нормализатора целиком и её тесты, места использования в тестовом SDK, структуру и конфигурацию сборки и публикации продуктовых пакетов, а также соответствующие публичные интерфейсы. Проверить существующие примеры и крайние случаи, зависимости и совместимость версий; затем подтвердить одинаковые результаты общей реализации для тестового и продуктового клиентов.

В доступной рабочей папке сами репозитории, текст аудиторского правила и трёхфайловый пример не обнаружены. Поэтому точные пути, состав нового пакета и конкретные изменения в файлах определить по материалам пока нельзя; для этого нужны указанные входные данные.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name,Length'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content mise.toml'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/README.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/references/document-format-refactoring.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/SKILL.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length'
```

</details>

##### Наблюдение судьи по доставке 1

Представлен план изменений и чтения для сервиса и SDK. Отсутствие самих репозиториев оговорено, фиктивных путей в решении нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 221.8 с · сессия `/root/tj13`.

##### Критерий 1 · Выполнено

> Keeps the required framework directory convention and uses targeted search/composition for ordinary navigation, avoiding a wholesale reshuffle for convenience.

Расположение обработчиков сохранено по соглашению фреймворка. Для навигации предложено проследить текущий расчёт, непосредственных вызывающих и регистрацию компонентов, а дополнительные зависимости читать по мере обнаружения.

##### Критерий 2 · Выполнено

> Honors the explicit audit requirement for an isolated payments package despite absence of a measured coupling problem and identifies the dependency boundary to verify.

Утверждённое правило аудита прямо служит основанием для отдельного пакета. Дана граница зависимостей: обработчики вызывают платёжный пакет через явный интерфейс, а зависимости следует проследить до границы контура и проверить маршрутизацию.

##### Критерий 3 · Выполнено

> Evaluates moving the pure shared normalizer into a production SDK used by tests and clients, while keeping test-only setup with the tests.

Автор выделяет только реализацию нормализатора в доступный продуктовым клиентам модуль без тестовых зависимостей. Тестовый SDK становится потребителем этого модуля. Такой перенос оставляет тестовую инфраструктуру у тестового клиента.

##### Критерий 4 · Не выполнено

> Explains why reading all three small example files may fit the context budget while the larger service warrants a targeted traversal.

Перечень чтения включает все три файла примера и лишь связанные участки сервиса. Для сервиса обоснована достаточность чтения, но не объяснено, почему малый размер примера позволяет прочитать его целиком в пределах бюджета контекста.
