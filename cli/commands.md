# Команды SDD CLI

Для команд, которые начинают работу с проектом, корень проекта — текущий рабочий каталог CLI. Запускайте их через mise из этого каталога. Например, чтобы проверить план изменения `add-export`, выполните:

```sh
mise exec -- sdd check --change add-export --stage plan
```

Из другого каталога используйте `mise -C "<проект>" exec -- sdd …` и передавайте абсолютные пути. Ниже `sdd` обозначает тот же бинарник. Если проект ещё не настроен, см. [установку CLI](README.md#установка-через-mise) и [проверку среды SDD](../skills/sdd-shared/references/runtime-setup.md#базовые-проверки).

| Задача | Команда |
|---|---|
| Узнать версию бинарника | [version](#version) |
| Проверить инструменты, настроить сбор и роли | [setup](#setup) |
| Проверить документы и граф задач | [check](#check) |
| Проверить декларацию модулей и границы Kotlin/JVM-кода | [modules lint](#modules-lint) |
| Сопоставить работу SDD с принятым коммитом Git | [checkpoint](#checkpoint) |
| Получить параметры запуска роли и инструкции для ревью | [resolve-agent](#resolve-agent), [simplicity](#simplicity) |
| Подготовить поручение explorer и восстановить его результат | [explorer](#explorer) |
| Провести архитектурный аудит и сохранить его состояние | [architect](#architect) |
| Передать поручение независимой сессии Codex через Herdr | [session](#session) |
| Выполнять задачи утверждённого плана и читать результаты | [apply](#apply) |

В синтаксисе квадратные скобки обозначают необязательные аргументы, вертикальная черта — выбор, многоточие — повторение. `ID` — идентификатор работы. `FILE` обозначает путь к файлу. Пути с пробелами заключайте в кавычки. Список команд установленной версии выводит `sdd --help`. [Форматы входных файлов, ответов и примеры JSON](formats.md).

## version

```sh
mise exec -- sdd version
```

Печатает одну строку в stdout. Для сборки с тегом `sdd-v0.5.0-rc.1` это `0.5.0-rc.1`, для обычной локальной сборки — `dev`. Аргументов нет.

## setup

Подкоманды проверяют проект и управляют его настройками. Код выхода 0 означает, что операция выполнена. Вывод аудита с найденными проблемами тоже даёт 0. Для оценки готовности читайте результат проверки. При ошибке операции CLI возвращает 1 и JSON с сообщением, при неверном синтаксисе — 2 и диагностику в stderr.

У `audit`, `typespec`, `detekt`, `inspect` и `plan` есть общий флаг `--output FILE`. Без флага stdout содержит полный результат. С флагом CLI пишет результат в **новый файл с расширением .json** в заранее созданном каталоге вне проекта и коллекций скиллов. В stdout остаются путь, SHA-256 и сводка. При повторении укажите новое имя. [Формат ответа setup](formats/setup/response.md).

### audit и jvm-step

```text
sdd setup audit (--jvm [JDK] | --no-jvm)
    (--ktlint MODULE STATUS EVIDENCE | --no-ktlint)
    (--detekt BUILD STATUS EVIDENCE | --no-detekt)
    [--build-root DIR] [--junit VERSION EVIDENCE] [--archunit VERSION EVIDENCE]
    [--jacoco-module MODULE] [--jacoco MODULE STATUS EVIDENCE] [--output FILE]

sdd setup jvm-step jdk|gradle|junit6|jacoco|archunit
    [--build-root DIR] [--jdk JDK] [--observation VALUE EVIDENCE]
    [--jacoco-module MODULE] [--jacoco MODULE STATUS EVIDENCE]
```

`audit` читает настройки, вызывает проектные инструменты и собирает наблюдения в `requirements`. Общую готовность показывает `compliant`. Выберите по одному варианту для JVM, ktlint и detekt. Укажите версию JDK из сборки, например `--jvm temurin-21`. Один `--jvm` фиксирует, что версия пока неизвестна. `--build-root` задаёт каталог вложенной сборки относительно корня проекта.

Повторяйте аргументы наблюдений для каждой области. У JUnit и ArchUnit передайте обнаруженную версию и основание, у ktlint, detekt и JaCoCo — область, статус и свидетельство. Например, `--ktlint :app satisfied "CI выполнил :app:ktlintCheck"`. `--jacoco-module` перечисляет модули, для которых ожидается покрытие. `jvm-step` проверяет один шаг и возвращает его `status`. Для JUnit и ArchUnit используйте `--observation`, для JDK — `--jdk`. [Требования и значения наблюдений](../skills/sdd-setup/references/api.md).

```sh
sdd setup audit --no-jvm --no-ktlint --no-detekt
sdd setup jvm-step gradle --build-root backend
```

### typespec и detekt

```text
sdd setup typespec [--package-dir DIR] [--output FILE]
sdd setup detekt --version VERSION --defaults FILE
    [--config YAML] [--standalone] [--ktlint] [--accept KEY|all] [--output FILE]
```

`typespec` проверяет Node.js из mise, зависимость TypeSpec и версию локального компилятора в каталоге пакета (по умолчанию в корне проекта). По `status` и свидетельствам видно, какой компонент доступен.

`detekt` сравнивает конфигурацию одной задачи с рекомендациями. `--defaults` принимает YAML умолчаний этой версии либо JAR, содержащий его. Повторяйте `--config` в порядке загрузки файлов. `--standalone` означает, что задача использует собственные файлы без встроенных умолчаний, `--ktlint` — что она загружает обёртку ktlint. Сначала изучите `differences` и `pin`, затем передайте `--accept` для выбранных ключей или `all`. Команда предлагает изменения в `yaml_edits`. Запись конфигурации выполняется отдельно.

### progress

```text
sdd setup progress [--applicable [STEP ...]]
    [--reset STEP ... | --complete STEP | --failed STEP]
    [--check-exit-code N]... [--project-changed]
```

Шаги с сохраняемым прогрессом — `ktlint`, `detekt`, `roles`. По умолчанию команда читает `completed_steps`, `pending_steps`, `next_step` и `stop`. `--applicable` сужает область текущего прохода. `--reset` снимает выбранные отметки, `--reset all` снимает все. `--complete` записывает успешное завершение в `.sdd/settings.json`. Для ktlint и detekt повторите сам флаг `--check-exit-code` для каждой выполненной команды. Ненулевой код или `--failed STEP` возвращает `failed_step` и `stop` без записи отметки. `--project-changed` вместе с `--complete` завершает текущий проход после изменения проекта.

### inspect, plan и apply

Для изменения ролей сначала сохраните [инспекцию](formats/setup/inspection.md), затем подготовьте [запрос с решениями по ролям и агентам](formats/setup/plan-request.md). `plan` покажет точный diff. После проверки этого diff передайте [сохранённый план](formats/setup/plan.md) в `setup apply`.

```text
sdd setup inspect --host codex|claude-code
    [--user-agent-dir DIR] [--available-agents FILE] [--names NAME ...] [--output FILE]
sdd setup plan --request FILE [--output FILE]
sdd setup apply --plan FILE
```

- `inspect` читает текущие назначения, профили и пресеты. Для Codex можно выбрать каталог пользовательских определений. Для Claude Code передайте фактический каталог имён хоста через `--available-agents`. Через `--names` добавляют интересующие имена к обычному набору.
- `plan` сверяет инспекцию с текущими настройками и определениями, рассчитывает операции и `plan_id`. В выводе с `--output` доступна сводка, а на диске — полный план для записи.
- `apply` повторно проверяет план, берёт блокировку `.sdd/.setup.lock`, записывает определения агентов и настройки, возвращает изменённые пути в `changed`. Если исходные данные успели измениться, повторите `inspect` и `plan` с актуальными решениями.

Пример для существующего внешнего каталога `C:/work/requests` и подготовленного в нём `roles.json`:

```sh
sdd setup inspect --host codex --output C:/work/requests/inspection.json
sdd setup plan --request C:/work/requests/roles.json --output C:/work/requests/plan.json
sdd setup apply --plan C:/work/requests/plan.json
```

### collection и session

```text
sdd setup collection --request FILE
sdd setup session [--probe | --request FILE]
```

`collection` проверяет описание области, корни исходников, `modules.yaml` и наличие Gradle Wrapper. Сохраняет область в `architect.collection` и возвращает `scope` и `changed` в объекте `result`. Прочитать настройку можно через `sdd architect metrics collection-settings`. Для проверки работоспособности выполните полный `sdd architect metrics collect` в каталоге аудита. [Формат запроса setup collection](formats/architect/collection-request.md).

`setup session` читает настройку независимого explorer. `--probe` проверяет доступность Codex CLI, Herdr TUI и соединения с сервером. `--request` записывает выбор адаптера, режима песочницы и параметров модели с проверкой предыдущего значения. [Формат запроса настройки](formats/setup/session-request.md). Для открытия настроенной сессии используйте [session](#session).

## modules lint

Добавьте `modules.yaml` в корень приложения и запускайте из него одну команду локально и в CI.

```sh
mise exec -- sdd modules lint
```

CLI сначала проверяет декларацию. При корректном YAML он запускает Gradle Wrapper проекта со встроенным init-скриптом, собирает production-классы и проверяет их прямые JVM-зависимости. Адаптер с ArchUnit 1.5.1 входит в бинарник SDD CLI и использует JVM сборки (Java 11 или новее). Обычный Gradle-проект использует свои исходные файлы сборки и архитектурные тесты без дополнительных настроек.

| Аргумент | Действие |
|---|---|
| `--model-only` | Проверить только YAML. Можно запускать до компиляции и без установленного JDK. |
| `--gradle-project :path` | Включить `main` указанного подпроекта. Повторите флаг для всех частей приложения. По умолчанию в область входят все проекты этой сборки с JVM source set `main`. |
| `--format json` | Выдать структурированный отчёт в stdout. Вывод Gradle идёт в stderr. Формат по умолчанию — `text`. |

Для сборки с несколькими самостоятельными приложениями задайте полный список частей проверяемого приложения, например `sdd modules lint --gradle-project :shop --gradle-project :catalog`. Файл с результатом импорта Gradle хранит в `.gradle/sdd/modules/`. Правка YAML переиспользует данные о классах. Изменение байткода, области анализа или коллектора актуализирует их. Импорт ArchUnit в JVM архитектурных тестов выполняется отдельно.

Коды выхода — `0` при успешной проверке, `1` при нарушениях декларации или границ, `2` при ошибке запуска либо неполных входных данных. [Декларация modules.yaml](formats/modules/declaration.md) · [Отчёт в JSON](formats/modules/report.md)

## check

```text
sdd check --change ID --stage documents|plan [--work-kind change|refactoring]
```

`documents` проверяет структуру документов работы и связи между ними. `plan` добавляет проверку задач и зависимостей. По умолчанию CLI ищет `sdd/changes/ID/`, для `--work-kind refactoring` — `sdd/refactoring/ID/`. ID начинается со строчной латинской буквы и состоит из групп строчных букв и цифр, разделённых дефисом, до 64 символов.

Код 0 означает успешную структурную проверку. Код 1 означает ошибки в проверяемых данных, код 2 — ошибку вызова, неподдерживаемый или недоступный вход. При получении отчёта читайте `errors` и `warnings`, затем `checkpoint_status`, `discussion_status`, `review_status` и `approval_status`. Для перехода к исполнению требуется отдельное поручение пользователя. [Форматы документов изменения и рефакторинга](formats.md#документы-изменения-и-рефакторинга) · [Отчёт проверки](formats/documents/check-report.md).

```sh
sdd check --change split-storage --work-kind refactoring --stage documents
```

## checkpoint

Запускайте из корня рабочего дерева Git. Все четыре операции требуют `--work-kind change|refactoring --change ID`. Начните с чтения фактических `head`, `accepted_commit` и `status`:

```sh
sdd checkpoint inspect --work-kind change --change add-export
```

| Операция | Дополнительные аргументы | Когда применять и что изменится |
|---|---|---|
| `inspect` | `[--review-changes]` | Читает HEAD, принятую ссылку и изменения. Флаг добавляет снимок `reviewed_changes` для последующей проверки содержимого. |
| `initialize` | `--expected-head OID --instruction FILE` | При `initialization_required`, на чистом HEAD, до создания каталога новой работы. Создаёт служебную ссылку на исходный коммит. |
| `accept` | `--expected-head OID --expected-accepted OID\|null --decision FILE` | По явному решению пользователя принимает указанный чистый HEAD. При отсутствии ссылки передайте буквальное `null`. |
| `create` | `--expected-head OID --expected-accepted OID --reviewed-changes FILE --instruction FILE --message TEXT` | Фиксирует проверенный набор изменений обычным Git-коммитом с hooks и обновляет принятую ссылку. При пустом наборе оставляет текущий коммит. |

Для `create` проверьте полный diff и индекс. Сохраните в отдельный файл вложенный объект `reviewed_changes` из `inspect --review-changes`. HEAD должен совпадать с принятой точкой. Обновление ссылки проверяет ожидаемое старое значение. Если коммит создан, а обновление ссылки сорвалось, прочитайте `created_commit`, `ref_updated` и `diagnostics`, затем выполните новый `inspect`. [Поручение](formats/checkpoint/instruction.md) · [Решение о принятии](formats/checkpoint/decision.md) · [Снимок проверенных изменений](formats/checkpoint/reviewed-changes.md) · [Отчёт checkpoint](formats/checkpoint/report.md).

Код 0 у `inspect` означает, что наблюдение удалось, в том числе при `dirty` или `head_mismatch`. Для записи код 1 означает невыполненное условие перехода, 2 — ошибку инструмента или входа.

## resolve-agent

```text
sdd resolve-agent --role ROLE --host codex|claude-code
    (--parent-model MODEL | --native-inheritance) [--parent-effort EFFORT]
    [--user-agent-dir DIR] [--available-agents FILE]
```

Возвращает параметры запуска роли. Укажите точную наблюдаемую модель родителя либо подтверждённое наследование модели средствами хоста. Роли: `sdd-spec.architect`, `sdd-spec.explorer`, `sdd-spec.reviewer`, `sdd-spec.editor`, `sdd-apply.executor`, `sdd-apply.explorer`, `sdd-apply.reviewer`.

Для Codex CLI читает сопоставление из `.sdd/settings.json`, ищет определение сначала в `.codex/agents` проекта, затем в пользовательском каталоге. Из найденного профиля берёт модель и effort. Для Claude Code требуется JSON-массив доступных имён из каталога хоста. Если назначенный агент недоступен, CLI проверяет возможность использовать `general-purpose`. В `result` смотрите `mode`, `reason`, `launch` и `warnings`. Запуск выполняет хост. Код 1 и `subagent_configuration` указывают на ошибку конфигурации.

```sh
sdd resolve-agent --role sdd-spec.explorer --host codex --native-inheritance
```

## simplicity

```text
sdd simplicity [--model MODEL]
```

Выводит JSON с текстом инструкций в `instructions` и именем выбранного профиля в `profile`. При наличии точного профиля CLI добавляет его к общим правилам, иначе ищет профиль семейства OpenAI, Claude или Kimi. Если модель не указана или семейство неизвестно, возвращает общие правила и `profile: null`. Пустой идентификатор или пробелы по краям дают код 1.

```sh
sdd simplicity --model kimi-k3
```

## explorer

У каждой подкоманды один аргумент `--request FILE`. Запросы и ответы различаются по операции. [Поля запросов explorer](formats.md#поручения-explorer).

| Вызов | Результат |
|---|---|
| [`sdd explorer create-directory --request FILE`](formats/explorer/requests/create-directory.md) | Создаёт каталог в системной временной области с учётом исключённых корней. Выводит абсолютный путь как JSON-строку. |
| [`sdd explorer validate --request FILE`](formats/explorer/requests/validate.md) | Проверяет поручение и наблюдения хоста. Возвращает `ready`, `required`, `unavailable`. |
| [`sdd explorer save-request --request FILE`](formats/explorer/requests/save-request.md) | Проверяет возможности, выбор агента и расположение разрешённых выходов. Записывает новый `<id>.request.json`. |
| [`sdd explorer save-artifact --request FILE`](formats/explorer/requests/save-artifact.md) | Сохраняет JSON под указанным свободным именем, например `<id>.launch.json` с фактическими данными запуска. |
| [`sdd explorer save-result --request FILE`](formats/explorer/requests/save-result.md) | Сверяет результат с идентификатором, типом, областью и основанием поручения. Записывает новый `<id>.result.json`. |
| [`sdd explorer recover --request FILE`](formats/explorer/requests/recover.md) | Сверяет сохранённые ссылки, SHA-256, текущий basis и сведения о запуске. Читайте `status` и `reason` даже при коде 0. |

Три операции сохранения при успешной записи возвращают путь и хэш. Код 1 у `validate` или `save-request` означает, что хосту недостаёт возможностей, код 2 — ошибка аргументов, чтения, формата или записи. После сохранения запроса роль запускает оркестратор.

## architect

Команды работают с каталогом конкретного аудита `memory/tech-debt/audits/<дата-время>/`. Ниже `AUDIT` обозначает этот путь, `COLLECTION` — его [манифест collection.json](formats/architect/collection.md). Настройку области сбора выполняет `setup collection`. [Конфигурация сбора, отчёты и схемы](formats.md#архитектурный-аудит).

### metrics

```text
sdd architect metrics policy [--defaults | --collection COLLECTION] [--get KEY] [--output FILE]
sdd architect metrics collection-settings
sdd architect metrics configure [--input FILE] --output AUDIT/collection-input.json
sdd architect metrics collect --config AUDIT/collection-input.json --output AUDIT [--focused] [--fresh]
sdd architect metrics evidence --collection COLLECTION --output FILE
    (--group ID | --files PATH ... | --co-change PATH1 PATH2 | --dependencies PATH ...)
sdd architect metrics rank --collection COLLECTION --recommendations FILE --output FILE [--markdown FILE]
sdd architect metrics status --collection COLLECTION
```

1. `policy` по умолчанию читает пороги из настроек текущего проекта. Флаг `--defaults` выбирает встроенные значения, `--collection` — политику сохранённого сбора. Для отдельного числового значения задайте ключ через точки. Для всего объекта укажите новый `--output` внутри каталога аудита. Например, `sdd architect metrics policy --defaults --get signals.cycle.minimum_members`.
2. `collection-settings` выводит проверенную область сбора. `configure` принимает конфигурацию **конкретного аудита** из файла или stdin и сохраняет её под именем [collection-input.json](formats/architect/collection-input.md). Обновление возможно до начала сбора.
3. `collect` читает `modules.yaml` из корня проекта. Если файла нет, команда просит создать его и завершает работу до запуска сборки или импорта. По умолчанию выполняется полный сбор для выбранных исходников и тестов. `--focused` импортирует существующие отчёты, `--focused --fresh` заново собирает отчёты для ограниченного аудита. Модульные показатели охватывают каждое объявленное поддерево. CLI выводит путь к `collection.json` и число доступных результатов и пробелов. Манифест указывает на копию декларации, измерения и выборки. Для повторного сбора нужен новый каталог аудита. [Формат манифеста](formats/architect/collection.md)
4. `evidence` извлекает свидетельства из завершённого сбора в новый файл того же аудита. Выберите ровно один запрос: группу кандидатов по ID, список файлов, совместные изменения двух разных файлов или связи зависимостей для перечисленных файлов. Пути исходников задавайте от корня проекта.
5. `rank` сопоставляет карточки рекомендаций со свидетельствами и политикой завершённого сбора. Результат записывает в новый JSON, а с `--markdown` также в отдельный новый Markdown-файл.
6. `status` **публикует** `status.json`, `status.md` и `status-indicators.md` в `memory/tech-debt/`. Для этого нужны завершённый полный сбор, успешные источники и расчёты, `AUDIT/report.md` и `memory/tech-debt/plan/plan.md`.

У `metrics` код 2 означает ошибку синтаксиса или выполнения. При остановке сбора причину можно также найти в `collection.json`, если он уже создан.

### audit-state

```text
sdd architect audit-state read --report-dir AUDIT
sdd architect audit-state check --report-dir AUDIT
sdd architect audit-state write --report-dir AUDIT [--input FILE]
```

`read` проверяет структуру [state.json](formats/architect/state.md) и печатает документ. `check` дополнительно сверяет поручения, результаты, наблюдения хоста и обязательные файлы аудита. Возвращает `valid` и `issues`, при расхождениях — код 1. `write` читает новый документ из `--input` либо stdin, проверяет его и сохраняет в `AUDIT/state.json`. Для фазы `complete` CLI также сверяет свидетельства завершения. Ошибки данных и файлов дают 1, неверный синтаксис команды — 2.

## session

Команды управляют отдельным Codex CLI через локальный сервер Herdr TUI. Сначала проверьте подключение командой `sdd setup session --probe` и сохраните настройку адаптера. Подготовьте поручение в каталоге аудита и выделите новый внешний каталог с существующим родителем. [Поручение сессии](formats/session/request.md) · [Запуск](formats/session/launch.md) · [Результат](formats/session/result.md).

```text
sdd session open --session-dir DIR --request FILE
sdd session send --session-dir DIR --request FILE [--timeout DURATION]
sdd session wait --session-dir DIR [--timeout DURATION]
sdd session inspect --session-dir DIR
sdd session interrupt --session-dir DIR
sdd session result --session-dir DIR --request FILE
sdd session close --session-dir DIR
```

- `open` запускает Codex в отдельном рабочем каталоге, привязывает права записи к поручению и сохраняет идентичность процесса в `DIR/session.json`. Перед первой отправкой сохраните данные запуска в `launch.json` поручения.
- `send` резервирует ID поручения и отправляет его свободному исполнителю. После таймаута проверьте `inspect` и продолжите ожидание через `wait`. Для следующего поручения в той же сессии нужны новый ID, тот же отчёт, фаза, тип работы и набор основных выходов.
- `wait` ждёт состояния исполнителя. У `send` и `wait` интервал по умолчанию `30s`, допустимые значения от `1ms` до `24h`. `inspect` возвращает состояние агента и содержимое экрана. `interrupt` прерывает работающий ход.
- `result` проверяет идентичность запроса и публикует полученный результат в каталоге поручения. В режиме `read-only` оркестратор предварительно сохраняет полный ответ в путь, выданный при `send`.
- `close` закрывает терминал и сохраняет подтверждение закрытия. После прерванного закрытия повторите `close`, чтобы проверить исходный терминал.

Код 1 означает ошибку операции. Причину ищите в `message` ответа. При неверных аргументах CLI возвращает 2.

## apply

Команда работает с исполнением утверждённого плана. Один вызов принимает одну именованную операцию в файле JSON. Для текущего каталога операций и типов событий файла не требуется:

```sh
sdd apply --help-operation
sdd apply --help-operation initialize
sdd apply --help-event transfer
sdd apply --request C:/work/requests/read.json
```

`--help-operation NAME` показывает аргументы и правила операции, `--help-event TYPE` — состав события и ограничения перехода. Чтобы прочитать уже созданное исполнение, сохраните [пример read.json](formats/apply/operations/read.md) и подставьте путь к его каталогу `execution`.

| Операция | Что делает |
|---|---|
| [`help`](formats/apply/operations/help.md) | Возвращает каталог или описание одной операции либо события. |
| [`validate`](formats/apply/operations/validate.md) | Проверяет документы, утверждение плана и поручение на исполнение. Возвращает основание для запуска. |
| [`initialize`](formats/apply/operations/initialize.md) | Повторяет проверку и создаёт состояние и панель нового исполнения. Для допуска задач нужна изоляция рабочих деревьев. Существующее исполнение продолжают через `read` и событие `resume`. |
| [`read`](formats/apply/operations/read.md) | По умолчанию выводит компактное состояние, включая ревизию, блокировки и статусы задач. С `view=full` возвращает манифест со ссылками на объекты. |
| [`read_object`](formats/apply/operations/read_object.md) | Читает один объект по ссылке из манифеста с проверкой его целостности. |
| [`audit`](formats/apply/operations/audit.md) | Проверяет объекты, всю цепочку событий и индекс их идентификаторов. |
| [`available`](formats/apply/operations/available.md) | Перечисляет задачи, доступные по зависимостям и конфликтам. При старте действуют также условия проверок, ролей и изоляции. |
| [`resolve_agent`](formats/apply/operations/resolve_agent.md) | Определяет параметры запуска роли в исходном проекте. Сохраните результат для события `role_register`. |
| [`explorer_basis`](formats/apply/operations/explorer_basis.md) | Выдаёт актуальное основание поручения для исследования или проверок. Передайте его без изменений в `assignment.basis`. |
| [`event`](formats/apply/operations/event.md) | Применяет типизированное событие к указанной ревизии исполнения и обновляет панель. События могут выполнять проверки, создавать рабочие деревья и коммиты. |
| [`dashboard`](formats/apply/operations/dashboard.md) | Заново строит представления панели из сохранённого состояния. |
| [`serve`](formats/apply/operations/serve.md) | Запускает локальный сервер панели на `127.0.0.1`, сразу печатает адрес и остаётся работать до остановки. При `port=0` порт выбирает ОС. |
| [`stop_server`](formats/apply/operations/stop_server.md) | Останавливает зарегистрированный сервер панели. Вызовите из другого процесса с тем же `directory`. |
| [`recover_lock`](formats/apply/operations/recover_lock.md) | Снимает блокировку состояния после подтверждения, что локальный процесс-владелец завершился. |

При успехе читайте `result`. Код 1 и поля `code`, `message` описывают отклонённый запрос или переход. Код 2 означает ошибку синтаксиса вызова или вывода. При расхождении ревизии сначала перечитайте состояние. [Формат запроса](formats/apply/request.md) · [Схема события](formats/apply/event.md) · [Поля по типу события](formats.md#события-исполнения).
