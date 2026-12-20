# Команды SDD CLI

Самостоятельные инструменты вызываются как `sdd <домен> <команда>`. Операции скиллов имеют форму `sdd skill <владелец> <команда>`. Имена владельцев показывает `sdd skill --help`.

Большинство команд, которые начинают работу с проектом, принимают текущий рабочий каталог CLI за корень проекта. Запускайте их через mise из этого каталога. Например, чтобы проверить план изменения `add-export`, выполните:

```sh
mise exec -- sdd skill shared check-plan --change add-export
```

Из другого каталога используйте `mise -C "<проект>" exec -- sdd …` и передавайте абсолютные пути. Ниже `sdd` обозначает тот же бинарник. Если проект ещё не настроен, см. [установку CLI](README.md#установка-через-mise) и [проверку среды SDD](../skills/sdd-shared/references/runtime-setup.md#базовые-проверки).

| Задача | Команда |
|---|---|
| Версия CLI | [version](#version) |
| Проверка и обновление SDD в проекте | [release](#release) |
| Установка, обновление и удаление модов Herdr | [herdr](#herdr) |
| Как подготовить, проверить и открыть презентацию | [presentation](#presentation) |
| Интерактивная схема из `modules.yaml` в Herdr | [modules](#modules) |
| Правила модулей и формат `modules.yaml` | [lint kotlin-modules --instructions](#lint-kotlin-modules) |
| Проверка границ модулей Kotlin/JVM | [lint kotlin-modules](#lint-kotlin-modules) |
| Подготовка проекта и настройки | [skill setup](#skill-setup) |
| Управление агентскими сессиями | [agent](#agent) |
| Измерения и состояние аудита | [skill architect](#skill-architect) |
| Просмотр спецификации в Herdr, журнал решений, состояние и сверка комплекта `sdd-spec2` | [skill spec2](#skill-spec2) |
| Ревью спецификации и материалы исследователя | [skill spec](#skill-spec) |
| Выполнение плана | [skill apply](#skill-apply) |
| Проверка комплекта, роли и контрольные точки | [skill shared](#skill-shared) |

В синтаксисе квадратные скобки обозначают необязательные аргументы, вертикальная черта — выбор, многоточие — повторение. `ID` — идентификатор работы. `FILE` обозначает путь к файлу. Пути с пробелами заключайте в кавычки. Список команд установленной версии выводит `sdd --help`. [Форматы входных файлов, ответов и примеры JSON](formats.md).

## version

```sh
mise exec -- sdd version
```

Печатает одну строку в stdout. Для сборки с тегом `sdd-v0.5.0-rc.1` это `0.5.0-rc.1`, для обычной локальной сборки — `dev`. Аргументов нет.

## release

Из корня рабочей копии Git выполните `mise exec -- sdd release check`, чтобы узнать версию CLI и доступные теги стабильного релиза и релиза с учётом RC. Чтобы обновить проектный CLI и скиллы `aisdlc-core`, передайте выбранный тег и цели APM, например `mise exec -- sdd release update sdd-v1.2.0 codex,claude`. При частичном обновлении устраните ошибку и повторите команду с тем же тегом.

## herdr

Моды входят в бинарник SDD. Команды работают без сети и открытого окна Herdr. Изменения видны всем проектам пользователя в выбранном каталоге Herdr. Приложение и ядро проверяет `sdd-setup` после выбора версии SDD.

| Команда | Результат |
| --- | --- |
| `mise exec -- sdd herdr status` | Показывает состояние в JSON без записи. |
| `mise exec -- sdd herdr install` | Устанавливает недостающие моды и обновляет устаревшие. Повторный запуск с тем же комплектом ничего не меняет. |
| `mise exec -- sdd herdr uninstall` | Удаляет управляемые копии из комплекта текущего CLI. |

Домашний каталог Herdr задаёт `HERDR_APP_HOME`. Если переменная пуста, CLI использует `$XDG_CONFIG_HOME/herdr-app` или `~/.config/herdr-app`. Путь должен быть абсолютным. Моды находятся в подкаталоге `mods`.

В ответе `status` поля `version` и `home` обозначают версию CLI и домашний каталог Herdr. Для каждого мода в `mods` указаны имя, состояние `state` и, если известна, установленная версия SDD в `installed_version`.

| Состояние | Значение |
| --- | --- |
| `missing` | Мод ещё не установлен. |
| `current` | Версия и файлы совпадают с комплектом CLI. |
| `outdated` | Изменилась версия, содержимое сборки или путь к CLI для чтения спецификации. |
| `newer` | Другой проект установил более новую копию. Обе команды оставят её на месте. |
| `modified` | После установки изменили, удалили или добавили файлы. Список путей находится в `changes`. |
| `unmanaged` | Путь занят, например вручную скопированным модом без записи об установке. |

При `modified` или `unmanaged` операция останавливается до изменения комплекта. Сохраните свою копию вне каталога модов, затем повторите команду. CLI хранит версию и SHA-256 файлов в `.sdd-herdr.json`. При замене и удалении он сохраняет файлы редактора Herdr `gpui-kit.d.ts` и `jsconfig.json`.

Стабильная версия старше её RC, номера версий и RC сравниваются как числа. Сборка `dev` уступает любому релизу. Совместимые версии используют одно имя. При несовместимом изменении [просмотрщик](../herdr/README.md) следующего поколения получит имя `sdd-presentation-v2` и сможет работать рядом с `sdd-presentation`. Моды других поколений видны в `other_mods` и остаются на месте при установке и удалении.

Чтобы обновить комплект после смены проектного релиза, выполните `sdd herdr install` из обновлённого CLI. Команда `sdd release update` меняет только CLI и скиллы проекта.

## modules

Из корня приложения с [декларацией модулей](formats/modules/declaration.md) выполните `mise exec -- sdd modules open`. Для другого каталога укажите путь к файлу. Следующие команды открывают и читают [учебный пример магазина](../docs/examples/modules/shop/modules.yaml) из документации.

```sh
mise exec -- sdd modules open --file docs/examples/modules/shop/modules.yaml
mise exec -- sdd modules read --file docs/examples/modules/shop/modules.yaml
```

`open` открывает [схему модулей](../herdr/README.md#схема-модулей) в запущенном Herdr с [установленным комплектом модов](#herdr). Вкладка читает файл самостоятельно и обновляется после сохранения. Если файл ещё не создан, вкладка дождётся его появления. При запуске из чата агента в Herdr на схеме можно [задать ему вопрос](../herdr/README.md#вопрос-по-схеме) об открытом уровне, модуле или зависимости.

`read` проверяет декларацию тем же кодом, что и `lint kotlin-modules --model-only`, и печатает JSON с полями `basePackage` и `modules`. Для каждого модуля `id` указывает на его место в декларации, `parent` содержит идентификатор родителя или пустую строку для верхнего уровня. В каждой связи из `dependencies` поле `target` указывает на цель, `declaredBy` на модуль, который объявил разрешение. Унаследованное разрешение сохраняет ссылку на предка. Автоматический доступ к общим API и экспорту предков в этот список не входит.

Для обеих команд путь по умолчанию — `./modules.yaml`. Сборка Gradle для просмотра не нужна. При ошибке чтения или проверки `read` пишет диагностику в stderr и завершается с кодом 1.

## presentation

Чтобы агент мог подготовить презентацию в любом проекте, укажите ему команду `sdd presentation --instructions`. Она печатает краткую справку по формату, рабочий пример из двух файлов и таблицу выбора компонентов. Для справки достаточно установленного CLI. Она доступна без сети, Node.js, Herdr и скиллов SDD.

```sh
mise exec -- sdd presentation --instructions
mise exec -- sdd presentation --instructions map sequence states
mise exec -- sdd presentation --instructions decisionTable comparisonMatrix
mise exec -- sdd presentation --instructions code diff entityDiagram reveal
mise exec -- sdd presentation --help
```

Без имён разделов выводится `overview`. Имена остальных разделов совпадают со значениями `body.kind`. В одном вызове можно передать несколько имён через пробел. Каждый раздел выводится один раз в запрошенном порядке. При неизвестном имени команда перечислит доступные разделы и завершится с кодом 2 без частичного ответа.

```sh
mise exec -- sdd presentation check docs/delivery/presentation.json
mise exec -- sdd presentation open docs/delivery/presentation.json
```

Для этих двух команд нужен `node` в PATH. Обе используют загрузчик и схему из данного CLI. `check` проверяет весь комплект без Herdr и сообщает число слайдов и источников. При ошибке в слайде с известным `body.kind` CLI подскажет команду для чтения нужного раздела. `open` выполняет ту же проверку перед открытием вкладки. Для показа запустите Herdr App с [установленным модом](#herdr).

Без агентской сессии [вопросы к презентации](../herdr/README.md#вопросы-к-презентации) можно сохранить в личном каталоге Herdr. При открытии из терминала агента появляется возможность отправить вопрос в этот чат после подтверждения. Сохранённые вопросы автоматически не отправляются.

[Правила формата](formats/presentation/overview.md) общие для всех презентаций. Профильные скиллы определяют, о чём рассказать конкретной аудитории. Например, [sdd-spec2](../skills/sdd-spec2/references/presentation.md) помогает представить решение команде по материалам изменения.

## lint kotlin-modules

Чтобы прочитать правила модулей и примеры `modules.yaml`, выполните `mise exec -- sdd lint kotlin-modules --instructions`. Справочник встроен в бинарник и доступен без проекта и сети.

Для проверки добавьте `modules.yaml` в корень приложения и запускайте из него одну команду локально и в CI.

```sh
mise exec -- sdd lint kotlin-modules
```

CLI сначала проверяет декларацию. При корректном YAML он запускает Gradle Wrapper проекта со встроенным init-скриптом, собирает production-классы и проверяет их прямые JVM-зависимости. Адаптер с ArchUnit 1.5.1 входит в бинарник SDD CLI и использует JVM сборки (Java 11 или новее). Обычный Gradle-проект использует свои исходные файлы сборки и архитектурные тесты без дополнительных настроек.

| Аргумент | Действие |
|---|---|
| `--instructions` | Вывести справочник модулей и завершить команду. |
| `--model-only` | Проверить только YAML. Можно запускать до компиляции и без установленного JDK. |
| `--gradle-project :path` | Включить `main` указанного подпроекта. Повторите флаг для всех частей приложения. По умолчанию в область входят все проекты этой сборки с JVM source set `main`. |
| `--format json` | Выдать структурированный отчёт в stdout. Вывод Gradle идёт в stderr. Формат по умолчанию — `text`. |

Для сборки с несколькими самостоятельными приложениями задайте полный список частей проверяемого приложения, например `sdd lint kotlin-modules --gradle-project :shop --gradle-project :catalog`. Чтобы проверять обращения к сторонним библиотекам, перечислите их пакеты в [разделе `external`](formats/modules/declaration.md#внешние-модули).

Файл с результатом импорта Gradle хранит в `.gradle/sdd/modules/`. При изменении разрешений линтер повторно использует данные о классах. Изменение байткода, списка внешних пакетов, области анализа или коллектора актуализирует их. Импорт ArchUnit в JVM архитектурных тестах выполняется отдельно.

Коды выхода — `0` при успешной проверке, `1` при нарушениях декларации или границ, `2` при ошибке запуска либо неполных входных данных. [Декларация modules.yaml](formats/modules/declaration.md) · [Отчёт в JSON](formats/modules/report.md)

## agent

Команды управляют независимыми сессиями по адресу терминала Herdr. Запускайте их из терминала оркестратора. SDD открывает именованный профиль и находит выбранный для него CLI в `PATH`. [Настройки профилей](formats/setup/settings.md)

```text
sdd agent open-session --profile NAME [--cwd DIR] [--parent-model ID] [--parent-effort LEVEL]
sdd agent send-assignment [--timeout DURATION] ADDRESS TEXT
sdd agent wait-session [--timeout DURATION] ADDRESS
sdd agent inspect-session ADDRESS
sdd agent interrupt-session ADDRESS
sdd agent read-session-result ADDRESS
sdd agent close-session ADDRESS
```

Для запуска роли передайте имя профиля из `resolve-agent`. CLI ищет профиль в личных настройках, затем в проекте оркестратора и далее берёт встроенное значение. Флаг `--cwd` задаёт рабочий каталог агента. При наследовании передайте наблюдаемые параметры родителя. Сохраните `result.terminal_address` из [ответа запуска](formats/session/launch.md) в состоянии своей работы. Для всех дальнейших вызовов используйте этот адрес в том же Herdr.

Если интерактивный CLI работает без статуса Herdr, успешная отправка возвращает `reason: sent` и `ended: false`. Проверьте результат по файлу, указанному в поручении, или по экрану терминала.

Поручение передаётся одним текстовым аргументом и может содержать переводы строк. Например, `sdd agent send-assignment t7 'Прочитай задание в docs/review.md'`. Относительный путь должен быть доступен из рабочего каталога агента. После таймаута отправки проверьте экран и продолжите ожидание по тому же адресу. Интервал ожидания по умолчанию 30 секунд, допустимы значения от 1 мс до 24 часов. Проверяйте завершение по поручению и полученным артефактам. `inspect-session` показывает текущий экран и состояние, `read-session-result` читает доступную историю завершившегося хода. Для точного длинного результата укажите файл в поручении. `interrupt-session` прерывает ход, `close-session` подтверждает завершение указанного терминала. Код 1 означает ошибку операции, код 2 — ошибку аргументов.

## skill setup

Подкоманды проверяют проект и управляют его настройками. Код выхода 0 означает, что операция выполнена. Вывод аудита с найденными проблемами тоже даёт 0. Для оценки готовности читайте результат проверки. При ошибке операции CLI возвращает 1 и JSON с сообщением, при неверном синтаксисе — 2 и диагностику в stderr.

У `audit-project`, `inspect-typespec`, `check-detekt`, `inspect-roles` и `plan-roles` есть общий флаг `--output FILE`. Без флага stdout содержит полный результат. С флагом CLI пишет результат в **новый файл с расширением .json** в заранее созданном каталоге вне проекта и коллекций скиллов. В stdout остаются путь, SHA-256 и сводка. При повторении укажите новое имя. [Формат ответа setup](formats/setup/response.md).

### audit-project и check-jvm-step

```text
sdd skill setup audit-project (--jvm [JDK] | --no-jvm)
    (--ktlint MODULE STATUS EVIDENCE | --no-ktlint)
    (--detekt BUILD STATUS EVIDENCE | --no-detekt)
    [--build-root DIR] [--junit VERSION EVIDENCE] [--archunit VERSION EVIDENCE]
    [--jacoco-module MODULE] [--jacoco MODULE STATUS EVIDENCE] [--output FILE]

sdd skill setup check-jvm-step jdk|gradle|junit6|jacoco|archunit
    [--build-root DIR] [--jdk JDK] [--observation VALUE EVIDENCE]
    [--jacoco-module MODULE] [--jacoco MODULE STATUS EVIDENCE]
```

`audit-project` читает настройки, вызывает проектные инструменты и собирает наблюдения в `requirements`. Общую готовность показывает `compliant`. Выберите по одному варианту для JVM, ktlint и detekt. Укажите версию JDK из сборки, например `--jvm temurin-21`. Один `--jvm` фиксирует, что версия пока неизвестна. `--build-root` задаёт каталог вложенной сборки относительно корня проекта.

Повторяйте аргументы наблюдений для каждой области. У JUnit и ArchUnit передайте обнаруженную версию и основание, у ktlint, detekt и JaCoCo — область, статус и свидетельство. Например, `--ktlint :app satisfied "CI выполнил :app:ktlintCheck"`. `--jacoco-module` перечисляет модули, для которых ожидается покрытие. `check-jvm-step` проверяет один шаг и возвращает его `status`. Для JUnit и ArchUnit используйте `--observation`, для JDK — `--jdk`. [Требования и значения наблюдений](../skills/sdd-setup/references/api.md).

```sh
sdd skill setup audit-project --no-jvm --no-ktlint --no-detekt
sdd skill setup check-jvm-step gradle --build-root backend
```

### inspect-typespec и check-detekt

```text
sdd skill setup inspect-typespec [--package-dir DIR] [--output FILE]
sdd skill setup check-detekt --version VERSION --defaults FILE
    [--config YAML] [--standalone] [--ktlint] [--accept KEY|all] [--output FILE]
```

`inspect-typespec` проверяет Node.js из mise, зависимость TypeSpec и версию локального компилятора в каталоге пакета (по умолчанию в корне проекта). По `status` и свидетельствам видно, какой компонент доступен.

`check-detekt` сравнивает конфигурацию одной задачи с рекомендациями. `--defaults` принимает YAML умолчаний этой версии либо JAR, содержащий его. Повторяйте `--config` в порядке загрузки файлов. `--standalone` означает, что задача использует собственные файлы без встроенных умолчаний, `--ktlint` — что она загружает обёртку ktlint. Сначала изучите `differences` с недостающими проверками и ослабленными параметрами, затем передайте `--accept` для выбранных ключей или `all`. Команда предлагает изменения в `yaml_edits`. Запись конфигурации выполняется отдельно.

### progress

```text
sdd skill setup progress [--applicable [STEP ...]]
    [--reset STEP ... | --complete STEP | --failed STEP]
    [--check-exit-code N]...
```

Прогресс сохраняется для `ktlint` и `detekt`. Профили запуска проверяются отдельно для каждого пользователя. По умолчанию команда читает `completed_steps`, `pending_steps`, `next_step` и `stop`. `--applicable` сужает область текущего прохода. `--reset` снимает выбранные отметки, `--reset all` снимает все. `--complete` записывает успешное завершение в `.sdd/settings.json`. Для ktlint и detekt повторите сам флаг `--check-exit-code` для каждой выполненной команды. Ненулевой код или `--failed STEP` возвращает `failed_step` и `stop` без записи отметки. При успешной проверке переходите к следующему применимому шагу.

Если формат `.sdd/settings.json` не соответствует текущему, `progress` возвращает `reconfigure_profiles: ["project"]`. До повторной настройки `--reset` и `--complete` оставляют файл без изменений.

### inspect-roles, plan-roles и apply-roles

SDD CLI фиксирует [привязки ролей к профилям запуска](formats/setup/settings.md). Чтобы настроить личные или проектные профили, сохраните [инспекцию](formats/setup/inspection.md) и подготовьте [запрос с решениями по профилям](formats/setup/plan-request.md). `plan-roles` покажет точный diff. После его проверки передайте [сохранённый план](formats/setup/plan.md) в `skill setup apply-roles`.

```text
sdd skill setup inspect-roles [--output FILE]
sdd skill setup plan-roles --request FILE [--output FILE]
sdd skill setup apply-roles --plan FILE
```

- `inspect-roles` показывает роли и параметры профиля на уровнях пользователя, проекта и встроенных значений. Для каждой ячейки указаны источник и признак явной настройки.
- `plan-roles` проверяет оба файла, явный выбор уровня для каждого изменения и рассчитывает операции и `plan_id`. При `--output` на диске сохраняется полный план, а в stdout остаётся сводка.
- `apply-roles` проверяет план, берёт блокировку `.sdd/.setup.lock` на каждом изменяемом уровне и возвращает изменённые пути в `changed`. Если исходные данные успели измениться, повторите `inspect-roles` и `plan-roles` с актуальными решениями.

Пример использует внешний каталог `/work/requests` и подготовленный в нём `profiles.json`.

```sh
sdd skill setup inspect-roles --output /work/requests/inspection.json
sdd skill setup plan-roles --request /work/requests/profiles.json --output /work/requests/plan.json
sdd skill setup apply-roles --plan /work/requests/plan.json
```

## skill architect

Запускайте команды из корня рабочей копии. Команда `sdd skill architect audit-paths [--id ID]`
возвращает идентификатор `id` и три абсолютных пути без создания файлов. Без `--id`
CLI берёт текущее время UTC. Для продолжения передайте прежний идентификатор,
например `2026-11-14T14-30-00Z`.

- `audit_dir` (далее `AUDIT`) хранит всё рабочее содержимое аудита в `~/.sdd/architect/<ключ>/audits/<id>/`.
  Ключ равен SHA-256 канонического абсолютного пути рабочей копии. `COLLECTION` обозначает `AUDIT/collection.json`.
- `status_dir` обозначает личный каталог `~/.sdd/architect/<ключ>/` с последней сводкой.
- `report` указывает на единственный файл аудита в проекте, `memory/tech-debt/audits/<id>/report.md`.

[Конфигурация сбора, отчёты и схемы](formats.md#архитектурный-аудит).

### Измерения

```text
sdd skill architect read-policy [--defaults | --collection COLLECTION] [--get KEY] [--output FILE]
sdd skill architect configure-collection [--input FILE] --output AUDIT/collection-input.json
sdd skill architect collect-metrics --config AUDIT/collection-input.json --output AUDIT [--focused] [--fresh]
sdd skill architect read-evidence --collection COLLECTION --output FILE
    (--group ID | --files PATH ... | --co-change PATH1 PATH2 | --dependencies PATH ...)
sdd skill architect publish-report --report-dir AUDIT
sdd skill architect show-project-status --collection COLLECTION
```

1. `read-policy` по умолчанию читает пороги из настроек текущего проекта. Флаг `--defaults` выбирает встроенные значения, `--collection` — политику сохранённого сбора. Для отдельного числового значения задайте ключ через точки. Для всего объекта укажите новый `--output` внутри каталога аудита. Например, `sdd skill architect read-policy --defaults --get signals.cycle.minimum_members`.
2. `configure-collection` принимает конфигурацию **конкретного аудита** из файла или stdin и сохраняет её под именем [collection-input.json](formats/architect/collection-input.md). Обновление возможно до начала сбора.
3. `collect-metrics` читает `modules.yaml` из корня проекта. Если файла нет, команда просит создать его и завершает работу до запуска сборки или импорта. По умолчанию команда собирает зависимости рабочих JVM-классов через Gradle и историю совместных изменений из Git. `--focused` импортирует существующие отчёты, `--focused --fresh` заново собирает отчёты для ограниченного аудита. Модульные показатели охватывают каждое объявленное поддерево. CLI выводит путь к `collection.json` и число доступных результатов и пробелов. Манифест указывает на копию декларации, измерения и выборки. Для повторного сбора нужен новый каталог аудита. [Формат манифеста](formats/architect/collection.md)
4. `read-evidence` извлекает свидетельства из завершённого сбора в новый файл того же аудита. Выберите ровно один запрос: группу кандидатов по ID, список файлов, совместные изменения двух разных файлов или связи зависимостей для перечисленных файлов. Пути исходников задавайте от корня проекта.
5. `publish-report` проверяет `AUDIT/report-draft.md` и записывает [итоговый отчёт](formats/architect/report.md) в проект без перезаписи. Ссылки на личные материалы запрещены.
6. `show-project-status` обновляет `status.json`, `status.md` и `status-indicators.md` в личном `status_dir`. Для этого нужны завершённый полный сбор, оба источника, рассчитанные показатели архитектуры и опубликованный отчёт.

Для команд измерения код 2 означает ошибку синтаксиса или выполнения. При остановке сбора причину можно также найти в `collection.json`, если он уже создан.

### Состояние аудита

```text
sdd skill architect read-audit-state --report-dir AUDIT
sdd skill architect check-audit-state --report-dir AUDIT
sdd skill architect write-audit-state --report-dir AUDIT [--input FILE]
```

`read-audit-state` проверяет структуру [state.json](formats/architect/state.md) и печатает документ. `check-audit-state` дополнительно сверяет поручения, результаты, наблюдения хоста и обязательные файлы аудита. Возвращает `valid` и `issues`, при расхождениях даёт код 1. Во время исследования сверяет пройденную часть очереди и указывает в `investigation` следующую группу или причину остановки. `write-audit-state` читает новый документ из `--input` либо stdin, проверяет его и сохраняет в `AUDIT/state.json`. Для фазы `complete` CLI также сверяет свидетельства завершения. Ошибки данных и файлов дают 1, неверный синтаксис команды — 2.

## skill spec2

Для [просмотра в Herdr](../herdr/README.md#просмотр-спецификации) укажите путь к корневому файлу изменения.

```sh
mise exec -- sdd skill spec2 open --file sdd/changes/add-export/spec.md
```

`open` открывает вкладку в запущенном Herdr с [установленным комплектом модов](#herdr). Путь можно указать до создания каталога и документов. Вкладка сама покажет их по мере сохранения. При запуске из терминала Herdr команда определяет его пространство по `HC_TERMINAL_ID`. Команда возвращает идентификаторы пространства, вкладки и панели.

Кнопка [Вопрос агенту](../herdr/README.md#вопрос-агенту) доступна, пока работает сессия агента, из которой вызвали `open`. После отправки вопроса с контекстом Herdr переключается на вкладку этого агента. При открытии из палитры или обычного терминала кнопки нет.

`sdd skill spec2 read --file PATH/TO/spec.md` выводит в JSON разделы, критерии, связи задач и состояние для мода. Для ссылок на журнал команда возвращает число событий `event_count` и последние связанные записи для открытых вопросов в `question_events`. Флаг `--event J-1` добавляет в `history` выбранное событие и всю цепочку связанных с ним записей в порядке появления в журнале.

Команда работает без Herdr и ничего не создаёт. Пока документов нет, `sections` пуст. Состояние доступно независимо от документов. Ошибки разбора блоков связей, состояния и журнала попадают в `warnings`. Для проверки полноты и связей используйте `check`.

Для `CON-…`, `ASM-…`, `REQ-…` и `DEC-…` команда передаёт связи в `sections[].basis`,
даже если каталога `state/` нет. Разобранный блок связей исключается из
`parts`. Примеры конфигурации на YAML остаются в тексте.

В разделах `REQ-…` и `DEC-…` поле `level` задаёт уровень заголовка, а `summary`
содержит первый абзац в Markdown. По ним Herdr строит деревья и обзоры
«Основные требования» и «Ключевые решения» в порядке документа.
Обычные подзаголовки не добавляют требований или решений. У незавершённого
раздела без первого абзаца в обзоре виден заголовок.

Из корня проекта работайте с изменением в `sdd/changes/ID/`.

```text
sdd skill spec2 append-event --change ID --request FILE
sdd skill spec2 save-state --change ID --request FILE
sdd skill spec2 check --change ID [--stage brief|requirements|acceptance|design|plan]
```

Первая команда принимает событие в JSON. Она присваивает ему `id` и
`recorded_by`, добавляет строку в `state/journal.jsonl` и выводит её содержимое.
Отмена и замена требуют ссылки `supersedes` на существующее решение.
Вторая команда принимает полный снимок хода работы в YAML и заменяет
`state/state.yaml` без обращения к журналу и документам. Связи в снимок
не входят. [Формат запросов](../skills/sdd-spec2/references/trace.md).

`check` читает оба файла, `spec.md`, вынесенные части дизайна и плана и `context.md`, если он есть.
Без `--stage` полнота проверяется до этапа из состояния включительно.
В отчёте JSON возвращаются имена документов, требования, следующие локальные
номера, решения, задачи, связи с событиями и открытые вопросы. При исполнении
используется уровень `plan`. Непустой список вопросов препятствует запуску
исполнения, но позволяет проверить черновик. Успех даёт код 0, ошибка данных
или операции — код 1 и поле `error`, ошибка аргументов или вывода — код 2.

Запишите основания и связи в одном [блоке `yaml trace`](../skills/sdd-spec2/references/trace.md#связи-в-markdown)
внутри соответствующего раздела Markdown. Обозначьте [ограничения и допущения](../skills/sdd-spec2/references/conditions.md)
отдельными заголовками в `spec.md`. Оба вида разделов необязательны.
С этапа `brief` у каждого из них должен быть вводный абзац.

- Ограничению `CON-…` нужны действующее решение в `events` или источник в `sources`.
  Допустимо указать оба. Для `context.md` и ссылок вида `context.md#порядок-строк`
  CLI проверяет наличие материала и указанного раздела. Внешние источники
  и файлы проекта по адресам из `sources` CLI не открывает.
- Для допущения `ASM-…` опишите последствия ошибки в `impact` и способ
  проверки в `verification`. Оба значения должны быть непустыми строками.
  Известные основания можно указать в `events` и `sources`.

В требованиях и решениях ссылайтесь на эти разделы через `constraints`
и `assumptions`. Для обоснования нужны `events`, `sources` или `constraints`.
Одного допущения недостаточно. Проверка оснований действует с этапа
`requirements` для требований и с `design` для решений.
В требовании укажите также `scenarios` со ссылками на собственные
критерии. На этапе `acceptance` CLI проверит покрытие перечисленных сценариев.

Вложенность заголовков требований или решений в одном файле задаёт родителя.
В блоке связей поле `depends_on` перечисляет дополнительные прямые зависимости
требования от требований или решения от решений. Например, у `REQ-email`
можно указать `depends_on: [REQ-report]`. Упоминание в тексте само по себе
связи не создаёт. CLI проверяет вложенность и дополнительные связи на циклы
вместе. Отсутствующая цель, повтор, ссылка на себя или дублирование родителя
также вызовут ошибку. Поле `decisions` у требования связывает его с решениями.
Порядок выполнения задаёт `depends_on` в задачах плана.

С этапа `requirements` каждому требованию верхнего уровня нужен вводный абзац
сразу после заголовка. С этапа `acceptance` каждое требование, включая родителя,
должно иметь собственный критерий. Запишите критерии до первого вложенного
требования. С этапа `design` каждому решению, включая вложенные, нужны
вводный абзац и непустой [индекс изменений](../skills/sdd-spec2/references/trace.md#индекс-изменений)
в его блоке `yaml trace`. Например, для обработчика почтовых копий

```yaml
events: [J-1, J-2]
changes:
  modules: {modified: [export]}
  dependencies: {removed: ["export -> mail"]}
```

Укажите только затронутые области. Для своей области используйте префикс
`x-` и название, например `x-Интерфейс`. В обычном Markdown заголовки
разделов свободные. В каждой области допустимы операции `added`,
`modified` и `removed` с непустыми списками имён. Внутри области объект
определяется точной строкой с учётом регистра. CLI проверяет уже записанные
данные на любом этапе. Ошибку вызывают неизвестная область или операция,
повтор объекта в одном решении и разные операции для одного объекта в разных
решениях. За [сравнение с работающим кодом](../skills/sdd-spec2/references/design.md),
полноту контрактов и достоверность расчётов отвечает автор.

В `read` исходный индекс доступен в `sections[].basis.changes`. Команды
`read` и `check` также выводят общий `changes` по области и имени объекта.
Например, `changes.modules.export` содержит `operation: "modified"` и массив
`decisions` со всеми участвующими `DEC-…` в порядке документа. При расхождении
между решениями `read` сохраняет разделы, выдаёт `warnings` и опускает сводку.
Если часть решений ещё не заполнена, сводка включает только известные объекты.
`check --stage plan` проверяет индекс и при передаче в исполнение.

В отчёте `check` найдите по событию в `by_event` или по источнику в `by_source`
разделы, где на него ссылаются. У записей в `constraints` и `assumptions`
поле `used_by` перечисляет требования и решения, которые прямо используют
условие. Объекты `requirements` и `decisions` содержат записи по именам
`REQ-…` и `DEC-…`. Поля `parent` и `children` показывают вложенность, `depends_on`
и `dependents` — дополнительные связи в обе стороны. Пустые связи пропущены.
В записи требования `criteria` содержит его собственные критерии, `decisions` —
связанные решения. По этим полям можно [проследить последствия правки](../skills/sdd-spec2/references/workflow.md#как-пересмотреть-показанную-часть).

## skill spec

### Инструкции для ревью

```text
sdd skill spec render-simplicity-instructions [--model MODEL]
```

Выводит JSON с текстом инструкций в `instructions` и именем выбранного профиля в `profile`. При наличии точного профиля CLI добавляет его к общим правилам, иначе ищет профиль семейства OpenAI, Claude или Kimi. Если модель не указана или семейство неизвестно, возвращает общие правила и `profile: null`. Пустой идентификатор или пробелы по краям дают код 1.

```sh
sdd skill spec render-simplicity-instructions --model kimi-k3
```

### Материалы исследователя

У каждой подкоманды один аргумент `--request FILE`. Запросы и ответы различаются по операции. [Поля запросов explorer](formats.md#поручения-explorer).

| Вызов | Результат |
|---|---|
| [`sdd skill spec create-explorer-directory --request FILE`](formats/explorer/requests/create-directory.md) | Создаёт каталог в системной временной области с учётом исключённых корней. Выводит абсолютный путь как JSON-строку. |
| [`sdd skill spec save-explorer-request --request FILE`](formats/explorer/requests/save-request.md) | Проверяет возможности, выбор агента и расположение разрешённых выходов. Записывает новый `<id>.request.json`. |
| [`sdd skill spec save-explorer-artifact --request FILE`](formats/explorer/requests/save-artifact.md) | Сохраняет JSON под указанным свободным именем, например `<id>.launch.json` с фактическими данными запуска. |
| [`sdd skill spec save-explorer-result --request FILE`](formats/explorer/requests/save-result.md) | Сверяет результат с идентификатором, типом, областью и основанием поручения. Записывает новый `<id>.result.json`. |
| [`sdd skill spec recover-explorer-result --request FILE`](formats/explorer/requests/recover.md) | Сверяет сохранённые ссылки, SHA-256, текущий basis и сведения о запуске. Читайте `status` и `reason` даже при коде 0. |

Три операции сохранения при успешной записи возвращают путь и хэш. Код 1 у `save-explorer-request` означает, что хосту недостаёт возможностей, код 2 — ошибка аргументов, чтения, формата или записи. После сохранения запроса роль запускает оркестратор.

## skill apply

Команда выполняет план из `sdd-spec` или `sdd-spec2` по поручению пользователя. Для `state.yaml` в корне изменения используйте `validate` и `initialize`. Для `state/state.yaml` используйте `initialize-from-spec2`. Если есть оба файла или нет ни одного, запуск останавливается.

Имя операции следует за `sdd skill apply`. Параметр `--request FILE` указывает JSON-файл с аргументами операции. Каталог операций и типов событий можно открыть без файла.

```sh
sdd skill apply help
sdd skill apply help --operation initialize
sdd skill apply help --event transfer
sdd skill apply read --request /work/requests/read.json
```

`help --operation NAME` показывает аргументы и правила операции, `help --event TYPE` — состав события и ограничения перехода. Чтобы прочитать уже созданное исполнение, сохраните [пример read.json](formats/apply/operations/read.md) и подставьте путь к его каталогу `execution`.

| Операция | Что делает |
|---|---|
| [`help`](formats/apply/operations/help.md) | Возвращает каталог или описание одной операции либо события. |
| [`validate`](formats/apply/operations/validate.md) | Проверяет документы, утверждение плана и поручение на исполнение. Возвращает основание для запуска. |
| [`initialize`](formats/apply/operations/initialize.md) | Повторяет проверку и создаёт состояние и панель нового исполнения. Для допуска задач нужна изоляция рабочих деревьев. Существующее исполнение продолжают через `read` и событие `resume`. |
| [`initialize-from-spec2`](formats/apply/operations/initialize-from-spec2.md) | Принимает план `sdd-spec2` в `spec.md` или `tasks.md` без отдельного утверждения. При незакрытом вопросе останавливается до создания состояния исполнения. |
| [`read`](formats/apply/operations/read.md) | По умолчанию выводит компактное состояние, включая ревизию, блокировки и статусы задач. С `view=full` возвращает манифест со ссылками на объекты. |
| [`read-object`](formats/apply/operations/read_object.md) | Читает один объект по ссылке из манифеста с проверкой его целостности. |
| [`audit`](formats/apply/operations/audit.md) | Проверяет объекты, всю цепочку событий и индекс их идентификаторов. |
| [`list-available-tasks`](formats/apply/operations/available.md) | Перечисляет задачи, доступные по зависимостям и конфликтам. При старте действуют также условия проверок, ролей и изоляции. |
| [`resolve-agent`](formats/apply/operations/resolve_agent.md) | Определяет параметры запуска роли в исходном проекте. Сохраните результат для события `role_register`. |
| [`read-explorer-basis`](formats/apply/operations/explorer_basis.md) | Выдаёт актуальное основание поручения для исследования или проверок. Передайте его без изменений в `assignment.basis`. |
| [`event`](formats/apply/operations/event.md) | Применяет типизированное событие к указанной ревизии исполнения и обновляет панель. События могут выполнять проверки, создавать рабочие деревья и коммиты. |
| [`render-dashboard`](formats/apply/operations/dashboard.md) | Заново строит представления панели из сохранённого состояния. |
| [`serve-dashboard`](formats/apply/operations/serve.md) | Запускает локальный сервер панели на `127.0.0.1`, сразу печатает адрес и остаётся работать до остановки. При `port=0` порт выбирает ОС. |
| [`stop-dashboard`](formats/apply/operations/stop_server.md) | Останавливает зарегистрированный сервер панели. Вызовите из другого процесса с тем же `directory`. |
| [`recover-lock`](formats/apply/operations/recover_lock.md) | Снимает блокировку состояния после подтверждения, что локальный процесс-владелец завершился. |

При успехе читайте `result`. Код 1 и поля `code`, `message` описывают отклонённый запрос или переход. Код 2 означает ошибку синтаксиса вызова или вывода. При расхождении ревизии сначала перечитайте состояние. [Формат запроса](formats/apply/request.md) · [Схема события](formats/apply/event.md) · [Поля по типу события](formats.md#события-исполнения).

## skill shared

### Проверка документов и плана

```text
sdd skill shared check-documents --change ID [--work-kind change|refactoring]
sdd skill shared check-plan --change ID [--work-kind change|refactoring]
```

`check-documents` проверяет структуру документов работы и связи между ними. `check-plan` добавляет проверку задач и зависимостей. По умолчанию CLI ищет `sdd/changes/ID/`, для `--work-kind refactoring` — `sdd/refactoring/ID/`. ID начинается со строчной латинской буквы и состоит из групп строчных букв и цифр, разделённых дефисом, до 64 символов.

Код 0 означает успешную структурную проверку. Код 1 означает ошибки в проверяемых данных, код 2 — ошибку вызова, неподдерживаемый или недоступный вход. При получении отчёта читайте `errors` и `warnings`, затем `checkpoint_status`, `discussion_status`, `review_status` и `approval_status`. Для перехода к исполнению требуется отдельное поручение пользователя. [Форматы документов изменения и рефакторинга](formats.md#документы-изменения-и-рефакторинга) · [Отчёт проверки](formats/documents/check-report.md).

```sh
sdd skill shared check-documents --change split-storage --work-kind refactoring
```

### Контрольные точки

Запускайте из корня рабочего дерева Git. Все четыре операции требуют `--work-kind change|refactoring --change ID`. Начните с чтения фактических `head`, `accepted_commit` и `status`:

```sh
sdd skill shared inspect-checkpoint --work-kind change --change add-export
```

| Операция | Дополнительные аргументы | Когда применять и что изменится |
|---|---|---|
| `inspect-checkpoint` | `[--review-changes]` | Читает HEAD, принятую ссылку и изменения. Флаг добавляет снимок `reviewed_changes` для последующей проверки содержимого. |
| `initialize-checkpoint` | `--expected-head OID --instruction FILE` | При `initialization_required`, на чистом HEAD, до создания каталога новой работы. Создаёт служебную ссылку на исходный коммит. |
| `accept-checkpoint` | `--expected-head OID --expected-accepted OID\|null --decision FILE` | По явному решению пользователя принимает указанный чистый HEAD. При отсутствии ссылки передайте буквальное `null`. |
| `create-checkpoint` | `--expected-head OID --expected-accepted OID --reviewed-changes FILE --instruction FILE --message TEXT` | Фиксирует проверенный набор изменений обычным Git-коммитом с hooks и обновляет принятую ссылку. При пустом наборе оставляет текущий коммит. |

Для `create-checkpoint` проверьте полный diff и индекс. Сохраните в отдельный файл вложенный объект `reviewed_changes` из `inspect-checkpoint --review-changes`. HEAD должен совпадать с принятой точкой. Обновление ссылки проверяет ожидаемое старое значение. Если коммит создан, а обновление ссылки сорвалось, прочитайте `created_commit`, `ref_updated` и `diagnostics`, затем выполните новый `inspect-checkpoint`. [Поручение](formats/checkpoint/instruction.md) · [Решение о принятии](formats/checkpoint/decision.md) · [Снимок проверенных изменений](formats/checkpoint/reviewed-changes.md) · [Отчёт checkpoint](formats/checkpoint/report.md).

Код 0 у `inspect-checkpoint` означает, что наблюдение удалось, в том числе при `dirty` или `head_mismatch`. Для записи код 1 означает невыполненное условие перехода, 2 — ошибку инструмента или входа.

### Выбор агента

```text
sdd skill shared resolve-agent --role ROLE [--parent-model ID] [--parent-effort LEVEL]
```

Возвращает профиль, параметры запуска и источники выбора. Для запуска передайте `result.launch.profile` в `sdd agent open-session`. Ненулевой код означает, что зависимый запуск требует исправления.

### Проверка поручения исследователю

`sdd skill shared validate-explorer-assignment --request FILE` проверяет поручение и доступные возможности среды. Результат содержит `ready`, `required` и `unavailable`. Код 1 означает, что хосту недостаёт возможностей. [Поля запроса и коды выхода](formats/explorer/requests/validate.md).
