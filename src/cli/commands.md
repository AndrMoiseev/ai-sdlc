# Команды SDD CLI

Самостоятельные инструменты вызываются как `sdd <домен> <команда>`. Для модулей укажите стек сразу после `modules`. Операции скиллов имеют форму `sdd skill <владелец> <команда>`. Имена владельцев показывает `sdd skill --help`. Замороженные команды вынесены в отдельный раздел `sdd legacy --help`.

Большинство команд, которые начинают работу с проектом, принимают текущий рабочий каталог CLI за корень проекта. Запускайте их через mise из этого каталога. Например, из активной сессии автора можно проверить план изменения `add-export` командой

```sh
mise exec -- sdd skill spec check --change add-export --stage plan
```

Из другого каталога используйте `mise -C "<проект>" exec -- sdd …` и передавайте абсолютные пути. Ниже `sdd` обозначает тот же бинарник. Если проект ещё не настроен, см. [установку CLI](README.md#установка-через-mise) и [проверку среды SDD](#preflight).

| Задача | Команда |
|---|---|
| Версия CLI | [version](#version) |
| Сверка CLI и установленных скиллов | [preflight](#preflight) |
| Проверка и обновление SDD в проекте | [release](#release) |
| Установка, проверка и удаление проектных хуков | [hook](#hook) |
| Установка, обновление и удаление модов Herdr | [herdr](#herdr) |
| Как вести интервью с пользователем | [interview --instructions](#interview) |
| Как подготовить, проверить и открыть презентацию | [presentation](#presentation) |
| Интерактивная схема из `modules.yaml` в Herdr | [modules](#modules) |
| Правила модулей и формат `modules.yaml` | [`modules <стек> --instructions`](#modules) |
| Проверка границ модулей Python | [modules python lint](#modules-python-lint) |
| Проверка границ модулей Go | [modules go lint](#modules-go-lint) |
| Проверка границ модулей Java | [modules java lint](#modules-java-lint) |
| Проверка границ модулей Kotlin/JVM | [modules kotlin lint](#modules-kotlin-lint) |
| Подготовка проекта и настройки | [skill setup](#skill-setup) |
| Роли, поручения и агентские сессии | [agent](#agent) |
| Измерения и состояние аудита | [skill architect](#skill-architect) |
| Подготовка и просмотр спецификации, решения, вопросы и результаты ревью | [skill spec](#skill-spec) |
| Технические события Codex для активной сессии подготовки | [hook codex](#hook-codex) |
| Проверка документов и плана с записями `sdd_record` | [documents](#documents) |
| Контрольные точки Git | [checkpoint](#checkpoint) |
| Реализация проверенного плана `sdd-change` в локальной ветке | [skill apply](#skill-apply) |
| Выполнение плана в `sdd-apply-legacy` | [legacy apply](#legacy-apply) |

В синтаксисе квадратные скобки обозначают необязательные аргументы, вертикальная черта — выбор, многоточие — повторение. `ID` — идентификатор работы. `FILE` обозначает путь к файлу. Пути с пробелами заключайте в кавычки. Список команд установленной версии выводит `sdd --help`. [Форматы входных файлов, ответов и примеры JSON](formats.md).

## version

```sh
mise exec -- sdd version
```

Печатает одну строку в stdout. Для сборки с тегом `sdd-v0.5.0-rc.1` это `0.5.0-rc.1`, для обычной локальной сборки — `dev`. Аргументов нет.

## preflight

Запускайте из корня проекта для того агента, в котором работаете.

```sh
MISE_AUTO_INSTALL=false MISE_EXEC_AUTO_INSTALL=false mise exec -- sdd preflight --target codex
MISE_AUTO_INSTALL=false MISE_EXEC_AUTO_INSTALL=false mise exec -- sdd preflight --target claude
```

**Стабильный контракт для скиллов.** Вызов `sdd preflight --target codex`
или `sdd preflight --target claude` возвращает 0 только при успешной сверке.
Любой другой код, отсутствие CLI или неизвестная команда останавливают запуск.
Покажите диагностику и предложите `$sdd-setup`. Текст вывода предназначен
для человека. Скиллы принимают решение по коду выхода. Обе формы вызова
и это правило сохраняются с первого релиза команды. Справка `--help`
не выполняет проверку.

В пользовательском проекте CLI сверяет активную установку в mise, путь
и версию запущенного бинарника. Затем сопоставляет установленный комплект
со встроенным. Проверяет каждый скилл, включая внешние зависимости, его
`.sdd-bundle`, пути, содержимое и признак исполняемости файлов. Лишний
файл внутри скилла, симлинк вместо файла или оставшийся скилл с маркером
из предыдущего комплекта требуют восстановления. Сторонние скиллы с другими
именами и файлы APM на проверку не влияют.

Оба агента используют `.agents/skills`. Для `--target claude` обязателен
симлинк `.claude/skills` → `../.agents/skills` в том же проекте. CLI читает
файлы через каталог выбранного агента.

В [рабочей копии ai-sdlc](../../AGENTS.md#sdd-cli-в-этом-репозитории) сборка
`dev` проверяет путь `scripts/bin/sdd`, относительные ссылки на одноимённые
каталоги в `src/skills/`, наличие каталогов внешних зависимостей и доступность
всех `SKILL.md`. Маркеры в этой копии не нужны.

В рамках одной сессии результат можно использовать при передаче работы другому
скиллу. Повторите проверку при смене проекта, агента, среды, настроек mise,
бинарника или скиллов. `sdd-setup` выполняет её при каждом явном вызове.

Команда работает локально, без установки и изменения проекта. Поиск новых
релизов выполняется отдельно. [Как устроена сверка и восстановление](../../docs/architecture/features/preflight.md).

## release

Из корня рабочей копии Git выполните `mise exec -- sdd release check`, чтобы узнать версию CLI и доступные теги стабильного релиза и релиза с учётом RC. Чтобы обновить проектный CLI и его скиллы, передайте выбранный тег и агентов (`codex`, `claude` или `codex,claude`).

```sh
mise exec -- sdd release update sdd-v1.2.0 codex,claude
```

Команда закрепляет новый CLI в mise и вызывает его для установки скиллов в `.agents/skills`. При выборе Claude Code она
**удаляет каталог `.claude/skills` со всем содержимым** и ставит на его место
симлинк на `../.agents/skills`. Правильная ссылка остаётся на месте. Команда
заменяет неверную ссылку, сохраняя её цель. При частичном обновлении
устраните ошибку и повторите команду с тем же тегом.

Чтобы восстановить скиллы текущей версии без сети, выполните из корня
пользовательского проекта команду релизного CLI.

```sh
mise exec -- sdd release install-skills
```

Она распакует изменившиеся и отсутствующие скиллы в `.agents/skills`.
**При конфликте CLI предупреждает и заменяет весь каталог**, включая
локальные правки и сторонние файлы под тем же именем. Симлинк с таким
именем заменяется с сохранением его цели. Скиллы с действующим маркером
`.sdd-bundle`, которых больше нет в релизе, удаляются. Другие каталоги,
ссылка Claude Code, настройки mise, хуки и файлы APM остаются на месте.
Включите изменённые каталоги вместе с маркерами в коммит проекта.
Проверьте результат через [preflight](#preflight).

## herdr

Моды входят в бинарник SDD. Управление комплектом работает без сети и открытого окна Herdr. Изменения видны всем проектам пользователя в выбранном каталоге Herdr. Приложение и ядро проверяет `sdd-setup` после выбора версии SDD.

| Команда | Результат |
| --- | --- |
| `mise exec -- sdd herdr status` | Показывает состояние в JSON без записи. |
| `mise exec -- sdd herdr install` | Устанавливает недостающие моды и обновляет устаревшие. Повторный запуск с тем же комплектом ничего не меняет. |
| `mise exec -- sdd herdr uninstall` | Удаляет управляемые копии из комплекта текущего CLI. |

Для [обратной связи](../herdr/README.md#обратная-связь) моды вызывают установивший их CLI. Служебная команда `sdd herdr feedback prepare [FILE]` создаёт закрытый временный каталог в `cache/` Herdr. Если передан абсолютный путь к `modules.yaml`, `spec.md` или `presentation.json`, команда копирует входные файлы просмотрщика и возвращает их список с размерами и SHA-256. Без пути каталог остаётся пустым.

Когда пользователь включает контекст на открытой схеме модулей, мод добавляет к `prepare` параметр `--diagram COLOR` с цветом временной рамки. CLI получает кадр окна через `herdr-app shot`, вырезает область внутри рамки и удаляет полный кадр. В список файлов попадает только снимок схемы `diagram.png` и выбранный для просмотра `modules.yaml`. Если границы не удалось подтвердить, CLI возвращает предупреждение без снимка.

Только при нажатии **Опубликовать на GitHub** мод записывает в этот каталог `.issue.json` с текстом и выбором пользователя и вызывает `sdd herdr feedback publish DIRECTORY`. CLI сверяет копии с контрольными суммами и создаёт публичную issue в `AndrMoiseev/ai-sdlc` через [`gh api`](https://cli.github.com/manual/gh_api). Команда возвращает ссылку на issue и пути к выбранным вложениям для ручной загрузки. При закрытии формы мод удаляет временные копии. PNG и ZIP остаются отдельными файлами в системном временном каталоге.

Домашний каталог Herdr задаёт `HERDR_APP_HOME`. Если переменная пуста, CLI использует `$XDG_CONFIG_HOME/herdr-app` или `~/.config/herdr-app`. Путь должен быть абсолютным. Моды находятся в подкаталоге `mods`.

В ответе `status` поля `version` и `home` обозначают версию CLI и домашний каталог Herdr. Для каждого мода в `mods` указаны имя, состояние `state` и, если известна, установленная версия SDD в `installed_version`.

| Состояние | Значение |
| --- | --- |
| `missing` | Мод ещё не установлен. |
| `current` | Версия и файлы совпадают с комплектом CLI. |
| `outdated` | Изменилась версия, содержимое сборки или путь к CLI, который использует мод. |
| `newer` | Другой проект установил более новую копию. Обе команды оставят её на месте. |
| `modified` | После установки изменили, удалили или добавили файлы. Список путей находится в `changes`. |
| `unmanaged` | Путь занят, например вручную скопированным модом без записи об установке. |

При `modified` или `unmanaged` операция останавливается до изменения комплекта. Сохраните свою копию вне каталога модов, затем повторите команду. CLI хранит версию и SHA-256 файлов в `.sdd-herdr.json`. При замене и удалении он сохраняет файлы редактора Herdr `gpui-kit.d.ts` и `jsconfig.json`.

Стабильная версия старше её RC, номера версий и RC сравниваются как числа. Сборка `dev` уступает любому релизу. Совместимые версии используют одно имя. При несовместимом изменении [просмотрщик](../herdr/README.md) следующего поколения получит имя `sdd-presentation-v2` и сможет работать рядом с `sdd-presentation`. Моды других поколений видны в `other_mods` и остаются на месте при установке и удалении.

Чтобы обновить комплект после смены проектного релиза, выполните `sdd herdr install` из обновлённого CLI. Команда `sdd release update` обновляет CLI, скиллы и ранее подключённые проектные хуки.

## modules

Выберите стек приложения в команде. Значения `python`, `go`, `java` и `kotlin` определяют
правила разбора `modules.yaml`, проверки кода и чтения схемы. Поля `stack` в YAML нет.

```text
sdd modules <стек> --instructions
sdd modules <стек> lint [--file <путь>/modules.yaml] [--model-only] [--format text|json]
sdd modules <стек> read [--file <путь>/modules.yaml]
sdd modules <стек> open [--file <путь>/modules.yaml]
```

Встроенная справка `--instructions` доступна без проекта и сети. Остальные команды
по умолчанию используют `./modules.yaml`. При `--file` корнем приложения становится
каталог указанного файла. Команды `java lint` и `kotlin lint` принимают также `--gradle-project`.

`lint --model-only` проверяет декларацию и циклы в разрешениях. Полный `lint`
проверяет ещё и зависимости в коде. По умолчанию вывод текстовый.
Флаг `--format json` даёт [структурированный отчёт](formats/modules/report.md).
Код выхода 0 означает успех, 1 означает нарушение декларации или границ,
2 означает ошибку запуска или неполные данные.

Пример чтения и просмотра [схемы магазина](../../docs/examples/modules/shop/modules.yaml)
из корня этого репозитория.

```sh
mise exec -- sdd modules kotlin read --file docs/examples/modules/shop/modules.yaml
mise exec -- sdd modules kotlin open --file docs/examples/modules/shop/modules.yaml
```

`open` открывает [схему модулей](../herdr/README.md#схема-модулей) в запущенном Herdr с [установленным комплектом модов](#herdr). Вкладка получает стек и абсолютный путь к файлу, читает его самостоятельно и обновляется после сохранения. Если файл ещё не создан, вкладка дождётся его появления. При запуске из чата агента в Herdr на схеме можно [задать ему вопрос](../herdr/README.md#вопрос-по-схеме) об открытом уровне, модуле или зависимости.

`read` проверяет декларацию тем же кодом, что и `--model-only` выбранного линтера, и печатает JSON с полями `stack`, `basePackage` и `modules`. Для каждого модуля `id` указывает на его место в декларации, `parent` содержит идентификатор родителя или пустую строку для верхнего уровня. В каждой связи из `dependencies` поле `target` указывает на цель, `declaredBy` на модуль, который объявил разрешение. Унаследованное разрешение сохраняет ссылку на предка. Автоматический доступ к общим API и экспорту предков в этот список не входит.

В записи модуля могут быть [назначение `purpose` и вопросы к реализации `questions`](internal/formats/modules/common.md#назначение-модуля-и-вопросы-к-реализации). Команда пропускает неизвестные поля и перечисляет их в корневом массиве `warnings` в том же формате, что и [линтеры](formats/modules/report.md). Если предупреждений нет, массив отсутствует.

Если у [внешнего модуля](internal/formats/modules/declaration.md#внешние-модули) задан `alias`, `read` выводит его отдельным полем. Схема показывает алиас, а `name`, `fullName` и `package` содержат полный ключ библиотеки. При смене алиаса обновите ссылки на него в `allowedDependencies`. Идентификатор модуля на схеме останется прежним.

В JSON `inheritParentDependencies: true` означает, что наследование действует. У общего подмодуля общего родителя оно включено автоматически, хотя в YAML поле для `shared` запрещено.

В Go команда `read` берёт `basePackage` из директивы `module` соседнего `go.mod`,
а `package` указывает полный путь импорта. В Python схема содержит `sourceRoot`
и полные имена импорта в `package`. При отсутствии базового пакета `basePackage`
равен пустой строке. Для Java и Kotlin/JVM поле `basePackage` обязательно.
Обе команды читают одну и ту же декларацию JVM. В поле `stack` команда
`modules java read` возвращает `java`, а `modules kotlin read` возвращает `kotlin`.
Команда `open` передаёт выбранный стек во вкладку Herdr.

Для просмотра и проверки модели не нужны Gradle, Go или Python.
При ошибке чтения или проверки `read` пишет диагностику в stderr и завершается с кодом 1.

### modules python lint

Укажите [корень исходников и пакеты Python](internal/formats/modules/python.md).
В [примере магазина](../../docs/examples/modules/python-shop/modules.yaml)
исходники лежат в `src/shop/`. Заказы получают цену товара из `shop.catalog`.
Из корня репозитория выполните

```sh
mise exec -- sdd modules python --instructions
mise exec -- sdd modules python lint --model-only --file docs/examples/modules/python-shop/modules.yaml
mise exec -- sdd modules python lint --format json --file docs/examples/modules/python-shop/modules.yaml
```

Полная проверка требует uv и системный Python 3.10 или новее с поддержкой
синтаксиса проекта. CLI читает импорты из `.py` без запуска приложения
и установки зависимостей. Он учитывает импорты для типов и разрешает
статически известные цели `importlib.import_module` и `__import__`.
Для вычисляемых целей смотрите предупреждения в [отчёте](formats/modules/report.md#python).

В `exclude` пути отсчитываются от `sourceRoot`. Тесты по умолчанию участвуют
в проверке. У исключённых файлов пропускаются исходящие импорты. При обращении
к этим файлам из остального кода действуют обычные права доступа.

### modules go lint

В каталоге с `go.mod` создайте [декларацию Go](internal/formats/modules/go.md).
Для примера из [исходников SDD CLI](modules.yaml) выполните из корня репозитория

```sh
cd src/cli
mise exec -- sdd modules go --instructions
mise exec -- sdd modules go lint --model-only
mise exec -- sdd modules go lint --format json
```

Проверка `--model-only` читает `modules.yaml` и путь модуля из `go.mod`. Полный запуск получает прямые импорты
через `go list -mod=readonly` для `./...` с отключённым `go.work`. В область
входит один Go-модуль со всеми командами, без тестов и вложенных Go-модулей.
Учитываются файлы для текущей конфигурации сборки. Для зависимостей может
потребоваться доступ к сети. После проверки границ отдельно запускайте тесты проекта.

### modules java lint

В проекте Java с Gradle прочитайте правила и проверьте [зависимости JVM-классов](#проверка-jvm-классов).

```sh
mise exec -- sdd modules java --instructions
mise exec -- sdd modules java lint
```

### modules kotlin lint

В проекте Kotlin/JVM с Gradle используйте те же [правила проверки JVM-классов](#проверка-jvm-классов).

```sh
mise exec -- sdd modules kotlin --instructions
mise exec -- sdd modules kotlin lint
```

### Проверка JVM-классов

Для Java и Kotlin/JVM добавьте [`modules.yaml`](internal/formats/modules/declaration.md)
в корень приложения. Обе команды проверяют все классы из выбранных наборов `main`.
Если в проекте есть и Java, и Kotlin, достаточно одной проверки.
В обоих случаях [отчёт](formats/modules/report.md#java-и-kotlinjvm) содержит `check: jvm-dependencies`.

CLI сначала проверяет декларацию. При корректном YAML он запускает Gradle Wrapper проекта со встроенным init-скриптом, собирает production-классы и проверяет их прямые JVM-зависимости. Адаптер с ArchUnit 1.5.1 входит в бинарник SDD CLI и использует JVM сборки (Java 11 или новее). Обычный Gradle-проект использует свои исходные файлы сборки и архитектурные тесты без дополнительных настроек.

| Аргумент | Действие |
|---|---|
| `--model-only` | Проверить только YAML. Можно запускать до компиляции и без установленного JDK. |
| `--gradle-project :path` | Включить `main` указанного подпроекта. Повторите флаг для всех частей приложения. По умолчанию в область входят все проекты этой сборки с JVM source set `main`. |
| `--format json` | Выдать структурированный отчёт в stdout. Вывод Gradle идёт в stderr. Формат по умолчанию — `text`. |

Для сборки с несколькими самостоятельными приложениями задайте полный список частей проверяемого приложения, например `sdd modules java lint --gradle-project :shop --gradle-project :catalog`. Чтобы проверять обращения к сторонним библиотекам, перечислите их пакеты в [разделе `external`](internal/formats/modules/declaration.md#внешние-модули).

Файл с результатом импорта Gradle хранит в `.gradle/sdd/modules/`. При изменении разрешений линтер повторно использует данные о классах. Изменение байткода, списка внешних пакетов, области анализа или коллектора актуализирует их. Импорт ArchUnit в JVM архитектурных тестах выполняется отдельно.

## interview

```sh
mise exec -- sdd interview --instructions
```

Команда печатает в stdout [методику интервью](internal/formats/interview.md) и завершается.
Текст встроен в CLI и доступен без проекта, сети и установленных скиллов.
В основе методики лежит [grill-me Мэтта Покока](https://github.com/mattpocock/skills/blob/main/skills/productivity/grill-me/SKILL.md).
В SDD агент обсуждает по одному решению за ход и ждёт ответа в чате.

Поручите агенту прочитать вывод команды и укажите предмет обсуждения.
Например, [sdd-change](../skills/sdd-change/README.md) применяет методику на каждом
этапе подготовки изменения. Скилл определяет, что обсудить, где сохранить
решения и когда продолжить работу. CLI не читает ответы и не хранит состояние интервью.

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

[Правила формата](internal/formats/presentation/overview.md) общие для всех презентаций. Профильные скиллы определяют, о чём рассказать конкретной аудитории. Например, [sdd-change](../skills/sdd-change/references/spec/presentation.md) помогает представить решение команде по материалам изменения.

## agent

`sdd agent --instructions` выводит правила координации. Выберите одну или
несколько тем, например `sdd agent --instructions coordination sessions`.
Темы `architect` и `explorer` описывают роли, `assignment` задаёт формат
сохранённого поручения исследователю. Все темы раздела перечисляет
`sdd agent --instructions --help`.

Команды управляют независимыми сессиями по адресу терминала Herdr. Запускайте их из терминала оркестратора. SDD открывает именованный профиль и находит выбранный для него CLI в `PATH`. [Настройки профилей](formats/setup/settings.md)

```text
sdd agent open-session --profile NAME [--role ROLE [--review R-N] [--lens LENS]] [--cwd DIR] [--parent-model ID] [--parent-effort LEVEL]
sdd agent send-assignment [--previous A-N] [--timeout DURATION] ADDRESS TEXT
sdd agent wait-session [--timeout DURATION] ADDRESS
sdd agent inspect-session ADDRESS
sdd agent interrupt-session ADDRESS
sdd agent read-session-result ADDRESS
sdd agent close-session ADDRESS
```

Для запуска роли передайте имя профиля из `sdd agent resolve`. CLI ищет профиль в личных настройках, затем в проекте оркестратора и далее берёт встроенное значение. Флаг `--cwd` задаёт рабочий каталог агента. При наследовании передайте наблюдаемые параметры родителя. Сохраните `result.terminal_address` из [ответа запуска](formats/session/launch.md) в состоянии своей работы. Для всех дальнейших вызовов используйте этот адрес в том же Herdr.

Если интерактивный CLI работает без статуса Herdr, успешная отправка возвращает `reason: sent` и `ended: false`. Проверьте результат по файлу, указанному в поручении, или по экрану терминала.

Поручение передаётся одним текстовым аргументом и может содержать переводы строк. Например, `sdd agent send-assignment t7 'Прочитай задание в docs/review.md'`. Относительный путь должен быть доступен из рабочего каталога агента. После таймаута отправки проверьте экран и продолжите ожидание по тому же адресу. Интервал ожидания по умолчанию 30 секунд, допустимы значения от 1 мс до 24 часов. Проверяйте завершение по поручению и полученным артефактам. `inspect-session` показывает текущий экран и состояние, `read-session-result` читает доступную историю завершившегося хода. Для точного длинного результата укажите файл в поручении. `interrupt-session` прерывает ход, `close-session` подтверждает завершение указанного терминала. Код 1 означает ошибку операции, код 2 — ошибку аргументов.

### Выбор агента

```text
sdd agent resolve --role ROLE [--parent-model ID] [--parent-effort LEVEL]
```

Возвращает профиль, параметры запуска и источники выбора. Для запуска передайте `result.launch.profile` в `sdd agent open-session`. Ненулевой код означает, что зависимый запуск требует исправления.

### Проверка поручения исследователю

`sdd agent validate-explorer-assignment --request FILE` проверяет поручение и доступные возможности среды. Результат содержит `ready`, `required` и `unavailable`. Код 1 означает, что хосту недостаёт возможностей. [Поля запроса и коды выхода](formats/explorer/requests/validate.md).

### Поручения при подготовке спецификации

Из активной сессии автора укажите `--role sdd-spec.explorer` для исследования.
Для [оценки инвариантов](../skills/sdd-change/references/spec/invariants.md#поручение-архитектору)
укажите `--role sdd-spec.architect` с профилем `sdd-architect`. Обе роли
работают без `--review` и `--lens` и сдают отчёт с `facts` и `gaps`.
Рецензенту передайте `--role sdd-spec.reviewer --review R-1 --lens consistency`
либо `--lens simplicity`, судье — `--role sdd-spec.judge --review R-1`.
Роль должна соответствовать профилю. Другие процессы, включая аудит с тем же
профилем исследователя, запускаются без этой привязки.

Запрос на запуск и получение адреса CLI записывает отдельно. Перед отправкой
текста он выдаёт `assignment_id` и добавляет в сообщение команду `report`.
`result.delivered` означает, что Herdr подтвердил доставку. После ошибки
проверьте номер, экран и `skill spec read --change ID --assignment A-N`.
Полный результат находится в `result.assignment.report`. Для дополнения
к нему передайте `--previous A-N` при новой отправке.
[Как устроены запуск и доставка](../../docs/decisions/research/0022-sdd-spec-process-log/journal.md#поручения-через-herdr).

## hook

Выполняйте команды из корня проекта. Встроенный [набор хуков Codex](internal/setup/assets/codex-hooks.json)
устанавливается в `.codex/hooks.json` текущего каталога. Сеть и APM для этого не нужны.

| Команда | Результат |
|---|---|
| `mise exec -- sdd hook status` | Массив состояний всех поддерживаемых агентов. Сейчас это Codex. |
| `mise exec -- sdd hook status codex` | Один объект состояния без записи. |
| `mise exec -- sdd hook install codex` | Добавляет недостающие обработчики, обновляет подписи и убирает повторы и устаревшие записи SDD. |
| `mise exec -- sdd hook install codex --if-present` | Обновляет только уже подключённые хуки. В состоянии `missing` ничего не записывает. |
| `mise exec -- sdd hook uninstall codex` | Удаляет обработчики SDD. Если в документе больше ничего нет, удаляет файл. |

Пример ответа после установки

```json
{"agent":"codex","path":".codex/hooks.json","state":"installed","expected":12,"installed":12,"missing":[]}
```

`installed` в числовом поле считает события из комплекта с хотя бы одной
записью SDD. В `state` значение `installed` означает точное соответствие
комплекту. При `missing` нет записей SDD, при `outdated` сверяйте списки
`missing`, `renamed`, `duplicates` и `obsolete`. В `renamed` перечислены
события, для которых нужно обновить подпись `statusMessage` в `/hooks`.
Повторная установка актуального набора оставляет файл как есть.

CLI распознаёт обработчики по типу `command` и точной команде
`mise exec -- sdd hook codex`. Подпись берётся из шаблона SDD. Соседние
команды и их подписи сохраняются. Если у обработчика SDD есть дополнительные
параметры помимо подписи или фильтр группы, файл
повреждён или путь проходит через символическую ссылку, CLI сообщает
`conflict` и причину в `reason`. Сначала разберите конфликт в проекте.
Проверка статуса возвращает 0 и при обнаруженном конфликте. Установка
и удаление возвращают итоговое состояние, при конфликте код выхода 1.
Неверные аргументы дают код 2.

У каждого пользователя свои разрешения. Состояние `installed` описывает
файл проекта. Проверьте доверие в Codex через `/hooks`.

## hook codex

Командный хук `mise exec -- sdd hook codex` принимает событие Codex через stdin.
Если привязка к подготовке отсутствует, команда ничего не записывает.
При успехе stdout пуст, код выхода 0. При сбое код 1, сообщение в stderr.
[Настройка и состав данных](../../docs/architecture/features/process-log.md#как-подключить-хуки-codex).

## skill setup

`sdd skill setup --instructions profiles` выводит правила выбора профиля
и привязки ролей. Для JSON Schema запросите тему `schema`, для примера
настроек запросите `example`. Каждую тему с JSON запрашивайте отдельно.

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

Повторяйте аргументы наблюдений для каждой области. У JUnit и ArchUnit передайте обнаруженную версию и основание, у ktlint, detekt и JaCoCo — область, статус и свидетельство. Например, `--ktlint :app satisfied "CI выполнил :app:ktlintCheck"`. `--jacoco-module` перечисляет модули, для которых ожидается покрытие. `check-jvm-step` проверяет один шаг и возвращает его `status`. Для JUnit и ArchUnit используйте `--observation`, для JDK — `--jdk`. [Проверка шага JVM](../skills/sdd-setup/references/check-jvm-step.md) и [значения наблюдений для аудита](../skills/sdd-setup/references/audit-project.md).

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

- `inspect-roles` показывает роли и параметры профиля на уровнях пользователя, проекта и встроенных значений. Для каждой ячейки указаны источник и признак явной настройки. В `summary.apply` поля `max_cycles` и `timeout_minutes` показывают значение `value` и источник `source` каждого лимита. Ошибка настройки видна в `apply.error` и в `apply_error` сводки хода настройки.
- `plan-roles` принимает необязательную группу `apply` рядом с `agents` для изменения [лимитов проекта](formats/setup/settings.md#лимиты-выполнения-плана). Команда проверяет оба файла, явный выбор уровня для каждого изменения и рассчитывает операции и `plan_id`. При `--output` на диске сохраняется полный план, а в stdout остаётся сводка.
- `apply-roles` проверяет план, берёт блокировку `.sdd/.setup.lock` на каждом изменяемом уровне и возвращает изменённые пути в `changed`. Если исходные данные успели измениться, повторите `inspect-roles` и `plan-roles` с актуальными решениями.

Пример использует внешний каталог `/work/requests` и подготовленный в нём `profiles.json`.

```sh
sdd skill setup inspect-roles --output /work/requests/inspection.json
sdd skill setup plan-roles --request /work/requests/profiles.json --output /work/requests/plan.json
sdd skill setup apply-roles --plan /work/requests/plan.json
```

## skill architect

Аудит архитектуры и сбор метрик доступны только для Kotlin/JVM на Gradle.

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
3. `collect-metrics` читает `modules.yaml` из корня проекта. Если файла нет, команда просит создать его и завершает работу до запуска сборки или импорта. По умолчанию команда собирает зависимости рабочих JVM-классов через Gradle и историю совместных изменений из Git. `--focused` импортирует существующие отчёты, `--focused --fresh` заново собирает отчёты для ограниченного аудита. Модульные показатели охватывают каждое объявленное поддерево. CLI выводит путь к `collection.json` и число доступных результатов и пробелов. Если в `modules.yaml` есть неизвестные поля, команда перечисляет их в `warnings`. Манифест указывает на копию декларации, измерения и выборки. Для повторного сбора нужен новый каталог аудита. [Формат манифеста](formats/architect/collection.md)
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

## skill spec

Команды работают с каталогом `sdd/changes/ID/` в текущей рабочей копии.
Выполняйте их от корня проекта. Общий префикс — `mise exec -- sdd skill spec`.

```text
start --change ID
read (--change ID | --file PATH) [--links | --event J-N | --review R-N | --assignment A-N | --events [--after N] | --link URL]
ask --change ID
decide --change ID
progress --change ID
check --change ID [--stage brief|requirements|acceptance|design|plan]
review start --change ID
review finish --change ID
report --change ID --assignment A-N
finish --change ID
open --file PATH
```

`read`, `open` и `check` работают без stdin. Остальные операции принимают
один объект JSON через stdin. В ответе `ok` показывает успех, `result` содержит
результат, `event_ids` перечисляет события операции в локальном журнале.
При ошибке смотрите `error.code` и `error.message`. Код выхода 2 означает
ошибку вызова или формы запроса, 1 — отказ операции или отрицательную сверку.
[Контракты полей](../../docs/decisions/research/0022-sdd-spec-process-log/contracts.md) ·
[Пример интервью и ревью](../../docs/decisions/research/0022-sdd-spec-process-log/example.md).

### Начало, интервью и завершение

```sh
mise exec -- sdd skill spec start --change add-export <<'JSON'
{"assignment":"Подготовь план выгрузки отчёта."}
JSON
mise exec -- sdd skill spec read --change add-export
```

`start` связывает сессию автора с изменением. Для продолжения передайте `{}`,
после отмены или завершения укажите новое поручение. `ask` выбирает один вопрос
и включает ожидание. `decide` сохраняет один ответ, все его решения и изменения
вопросов. Например, `revision` заменяет действующее решение по `supersedes`.
`progress` записывает результат и следующий шаг. Для продвижения на этап вперёд
сначала успешно проверьте текущий этап. Для возврата укажите причину.

Ход подготовки, исходные ответы, проверки, поручения и отчёты восстанавливаются
из [журнала процесса](../../docs/architecture/features/process-log.md).
В Git вместе с документами попадает `decisions.jsonl` с содержательными решениями
и дословными ответами. При `projection_failed` действие уже записано в SQLite.
Устраните причину и повторите `start` с `{}` в том же чате для выгрузки файла.
Повторять решение не нужно.

По запросу на ревью откройте `review start`, выдайте [поручения](#поручения-при-подготовке-спецификации)
и после `report` запишите итоги через `review finish`. `finish` принимает
`paused`, `cancelled` или `completed`. При завершении CLI заново сверяет
комплект, проверяет вопросы, итоги ревью и оценку полноты. Готовность
полного плана определяется по проверенной редакции в Git. Реализация
автоматически не запускается.

### Чтение и просмотр в Herdr

`read --change ID` возвращает `result.state` с точкой продолжения, вопросами,
действующими решениями, работой агентов, последней сверкой и ревью.
Без локальной истории `history_available` равен `false`, `state` равен `null`.
`--assignment` выдаёт поручение с исходным отчётом, `--review` — ревью с отчётами
и итогами, `--events` — события после указанного номера SQLite в порядке записи.
Для каждого дополнительного запроса выберите один селектор.

Для [связей разделов с решениями](../skills/sdd-change/references/spec/decision-links.md)
добавьте `--links` к чтению изменения или файла.

```sh
mise exec -- sdd skill spec read --change add-export --links
mise exec -- sdd skill spec read --file sdd/changes/add-export/spec.md --links
```

`result.sections` перечисляет все прочитанные разделы в порядке документов.
У каждого есть `file`, `title`, при наличии `id` и массив `events` из
`basis.events`. Раздел без таких ссылок получает `events: []`.
Команда сохраняет `state`, `history_available` и те же предупреждения,
число событий и связи с вопросами (`warnings`, `event_count`,
`question_events`), что и полное чтение. Содержимое разделов, сводка
изменений и тексты решений в выборку не входят. Для дословного ответа
запросите `--event J-N`. Для просмотра цели ссылки у файла есть отдельный
селектор `--link URL`.

Для [просмотра в Herdr](../herdr/README.md#просмотр-спецификации) укажите путь к корневому файлу изменения.

```sh
mise exec -- sdd skill spec open --file sdd/changes/add-export/spec.md
```

`open` открывает вкладку в запущенном Herdr с [установленным комплектом модов](#herdr). Путь можно указать до создания каталога и документов. Вкладка сама покажет их по мере сохранения. При запуске из терминала Herdr команда определяет его пространство по `HC_TERMINAL_ID`. Идентификатор вкладки доступен в `result.tab`.

Кнопка [Вопрос агенту](../herdr/README.md#вопрос-агенту) доступна, пока работает сессия агента, из которой вызвали `open`. После отправки вопроса с контекстом Herdr переключается на вкладку этого агента. При открытии из палитры или обычного терминала кнопки нет.

`sdd skill spec read --file PATH/TO/spec.md` выводит в JSON разделы, критерии, инварианты, связи задач и состояние для мода. Для журнала команда возвращает число событий `event_count` и последние связанные записи для открытых вопросов в `question_events`.

В `event_summaries` попадают только решения, на которые ссылаются разделы
через `events`. Ключом служит номер события, подписью — начало `decision`
до конца первого предложения или до 160 символов. Отдельный запрос с `--event J-1`
возвращает в `result.history` выбранное событие и всю цепочку связанных с ним записей
в порядке появления в журнале, включая дословные ответы.

Команда работает без Herdr и ничего не создаёт. Пока документов нет, `sections` пуст. Состояние доступно независимо от документов. Ошибки разбора блоков связей и журнала решений попадают в `warnings`. Без локальной истории `read` берёт решения из `decisions.jsonl`. Для проверки полноты и связей используйте `check`.

В тексте раздела и в его кратком описании `read` превращает полное имя
в обратных кавычках в ссылку, если нашёл раздел или действующий `AC` либо `INV`
в этом комплекте. Для ссылок по метке команда подставляет адрес из определения
метки и сохраняет авторскую подпись. Чтение не меняет файлы на диске.

Для части со ссылками, цветовыми акцентами или блоком кода с указанием языка команда
добавляет к `markdown` массив `blocks`.
Для вводного абзаца `summary` такой массив называется `summary_blocks`.
В каждом абзаце `runs` содержит фрагменты текста в порядке чтения.
У фрагмента есть текст `text`, признаки оформления `strong`, `code`,
`italic`, `strike` и адрес ссылки `link`, если они применимы.
У пункта списка есть маркер `marker`. В таблице `rows` содержит строки
с ячейками из таких же фрагментов. Для блока кода с указанием языка
объект `code` содержит язык `language` и сам код `text` без строк ограждения.
Блоки без пометки языка, обычные цитаты и сложные списки сохраняют
разметку в поле `markdown`. Цвета выбирает просмотрщик.

Отдельная цитата с первой строкой `> **Иллюстративный пример из учебного магазина**`
попадает в `parts` с подписью в `example` и текстом в `markdown`. После слов
«Иллюстративный пример» укажите источник. Начинайте каждую строку блока
с `>`. В цитатах работают явные ссылки. Идентификаторы в обратных кавычках
остаются текстом, даже если в плане есть одноимённая задача.

При переходе к файлу проекта мод вызывает `read --file PATH/TO/spec.md --link '../../../src/export.go#L12-L20'`.
В ответе будут путь от корня проекта `path`, номера первой и последней строк
`first` и `last` и сам текст `text`. Можно указать заголовок Markdown
или весь файл. Просмотр доступен для текста в UTF-8 до 4 МиБ в пределах проекта.
Для отдельного примера вне `sdd/changes/ID/` границей служит каталог `spec.md`.
Параметры `--link` и `--event` взаимоисключающие. Обычный `read` ссылки не открывает.

Для `CON-…`, `ASM-…`, `REQ-…`, `INV-…` и `DEC-…` команда передаёт связи в `sections[].basis`,
даже если локальной истории нет. Разобранный блок связей исключается из
`parts`. Примеры конфигурации на YAML остаются в тексте.

В разделах `REQ-…`, `INV-…` и `DEC-…` поле `level` задаёт уровень заголовка, а `summary`
содержит первый абзац в Markdown. По ним Herdr строит деревья и обзоры
«Основные требования» и «Ключевые решения» в порядке документа.
Обычные подзаголовки не добавляют требований или решений. У незавершённого
раздела без первого абзаца в обзоре виден заголовок.

### Сверка комплекта

`check` читает действующие решения, `decisions.jsonl`, `spec.md`, вынесенные
части дизайна и плана и `context.md`, если он есть. Без `--stage` полнота
проверяется до текущего этапа включительно. Явный этап не меняет ход подготовки.
В ответе есть результат сверки, диагностика, имена документов, требования,
следующие локальные номера, решения, задачи, связи и открытые вопросы.
Открытый вопрос допускает сверку черновика и препятствует завершению.

На любом этапе `check` обходит все файлы `.md` и `.markdown` в каталоге изменения
и подкаталогах. Он проверяет ссылки и изображения, пропуская примеры кода.
Путь считается от документа со ссылкой. Для локальных файлов проверяются
границы проекта, существование файла и указанный раздел, идентификатор
или диапазон строк. Дополнительные заметки не добавляют задач в план.

В основном тексте `spec.md`, `design.md` и `tasks.md` проверка отклоняет
номера событий вида `J-1` и ссылки на эти события, даже с другой подписью.
Она показывает файл и строку каждого упоминания. В тексте объясните
решение и его причину. Номера перенесите в `events` блока `yaml trace`
соответствующего ограничения, допущения, требования или решения.
Для перехода к разделу используйте содержательную подпись, например
`[выбор периода](spec.md#REQ-export)`. Отдельные иллюстрации и блоки
кода в проверку текста не входят. Их явные ссылки в Markdown проходят
обычную проверку адресов.

Для публичных HTTP(S)-адресов команда проверяет доступность страницы.
Для ссылок GitHub на файл в конкретном коммите с полным хешем она сверяет
номера строк вида `#L12-L20` или заголовок Markdown с исходным файлом до 4 МиБ.
Если удалось проверить только страницу, ссылка с фрагментом попадает
в `link_warnings`. Проверьте переход к нужному разделу отдельно.
Ошибки содержат файл, строку, адрес и причину. Ответ HTTP 400, 404 или 410
считается ошибкой. Если сеть, ограничения доступа или лимит времени помешали
проверке, адрес попадает в `link_warnings`. Проверка локальных ссылок работает и без сети.

Запишите основания и связи в одном [блоке `yaml trace`](../skills/sdd-change/references/spec/document-links.md#связи-в-markdown)
внутри соответствующего раздела Markdown. Обозначьте [ограничения и допущения](../skills/sdd-change/references/spec/conditions.md)
отдельными заголовками в `spec.md`. Оба вида разделов необязательны.
С этапа `brief` у каждого из них должен быть вводный абзац.

- Ограничению `CON-…` нужны действующее решение в `events` или источник в `sources`.
  Допустимо указать оба. Для `context.md` и ссылок вида `context.md#порядок-строк`
  CLI проверяет наличие материала и указанного раздела. В `sources` он также
  проверяет отдельные HTTP(S)-адреса и явные пути с `./` или `../`.
  Описания источников в свободной форме остаются текстом.
- Для допущения `ASM-…` опишите последствия ошибки в `impact` и способ
  проверки в `verification`. Оба значения должны быть непустыми строками.
  Известные основания можно указать в `events` и `sources`.

В требованиях и решениях ссылайтесь на эти разделы через `constraints`
и `assumptions`. Для обоснования нужны `events`, `sources` или `constraints`.
Одного допущения недостаточно. Проверка оснований действует с этапа
`requirements` для требований и с `design` для решений.
У `REQ` укажите `scenarios` со ссылками на собственные критерии. На этапе `acceptance` CLI проверит покрытие перечисленных сценариев.

Вложенность заголовков `REQ` или решений в одном файле задаёт родителя.
В блоке связей поле `depends_on` перечисляет дополнительные прямые зависимости
требований (`REQ`, `INV`) друг от друга или решения от решений. Например, у `REQ-email`
можно указать `depends_on: [REQ-report]`. Упоминание в тексте само по себе
связи не создаёт. CLI проверяет вложенность и дополнительные связи на циклы
вместе. Отсутствующая цель, повтор, ссылка на себя или дублирование родителя
также вызовут ошибку. Поле `decisions` у требования связывает его с решениями.
Порядок выполнения задаёт `depends_on` в задачах плана.

На этапе `plan` у каждой [задачи](../skills/sdd-change/references/spec/plan.md#план-на-уровне-компонентов)
обязательны два поля. В `covers` перечислите полные имена обязательств (`AC` и `INV`),
в `depends_on` — задачи-предшественники или `[]`. Каждое действующее обязательство
должно входить в `covers` хотя бы одной задачи. Способ проверки выбирают при
выполнении. Если задача содержит явные проверки в `verification`, у каждой
нужны непустое описание `test_description` и список `criteria` с одним или
несколькими обязательствами из `covers`. Без таких проверок поле в JSON пропущено.

С этапа `requirements` каждому требованию верхнего уровня нужен вводный абзац
сразу после заголовка и собственное основание. С `acceptance` у каждого
`REQ`, включая родителя, должен быть свой `AC` до первого дочернего раздела.
Критерий `AC-1` в `REQ-report` получает имя `AC-report-1` в `parts[].acceptance`.

[Инвариант](../skills/sdd-change/references/spec/documents.md#инварианты-и-контрпримеры)
задайте отдельным разделом без вложенных требований. Его имя уже полное.
Первый абзац содержит правило и область. С `acceptance` нужен непустой список
разных контрпримеров после абзаца `**Контрпримеры**`, по абзацу на пункт.

````markdown
## INV-export-access. Доступ к заказам

В каждом CSV бухгалтер видит только доступные ему заказы.

```yaml trace
events: [J-1]
decisions: [DEC-export]
```

**Контрпримеры**

- В CSV попал заказ из недоступного подразделения.
````

В `read` раздел имеет `id`, `summary`, текст с примерами в `parts` и связи
в `basis`. Номера контрпримеров отсчитывайте с единицы внутри редакции.
При наличии [модели](../skills/sdd-change/references/spec/invariants.md#модель-и-проверка)
добавьте у `INV` поле `models: [Orders]` в `yaml trace`. Начиная с `design`
CLI проверяет каталог `models/Orders/` изменения или, для сохранённой модели,
`sdd/models/Orders/`. Обязательны непустые `Orders.tla`, `Orders.cfg`, `README.md`.
Каждый каталог новой редакции должен быть связан с `INV`. Команда не запускает TLC.
При определении готовности CLI учитывает правки в каталоге изменения,
`sdd/invariants/` и `sdd/models/`.

С этапа `design` каждому решению, включая вложенные, нужны
вводный абзац и непустой [индекс изменений](../skills/sdd-change/references/spec/changes.md#индекс-изменений)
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
решениях. За [сравнение с работающим кодом](../skills/sdd-change/references/spec/design.md),
полноту контрактов и достоверность расчётов отвечает автор.

В полном ответе `read --file PATH` исходный индекс доступен в
`sections[].basis.changes`. Полное чтение и `check` также выводят общий `changes` по области и имени объекта.
Например, `changes.modules.export` содержит `operation: "modified"` и массив
`decisions` со всеми участвующими `DEC-…` в порядке документа. При расхождении
между решениями `read` сохраняет разделы, выдаёт `warnings` и опускает сводку.
Если часть решений ещё не заполнена, сводка включает только известные объекты.
`check --stage plan` проверяет индекс всего плана.

В отчёте `check` найдите по событию в `by_event` или по источнику в `by_source`
разделы, где на него ссылаются. У записей в `constraints` и `assumptions`
поле `used_by` перечисляет требования и решения, которые прямо используют
условие. В `requirements` находятся `REQ-…` и `INV-…`, в `decisions` — `DEC-…`.
Поля `parent` и `children` показывают вложенность, `depends_on` и `dependents` —
дополнительные связи в обе стороны. Пустые связи пропущены. У `REQ` в `criteria`
видны собственные критерии, в `next_acceptance` — следующий локальный номер.
У `INV` в `counterexamples` видны контрпримеры, в `models` — связанные модели.
В обоих случаях `decisions` перечисляет связанные решения. По этим полям можно [проследить последствия правки](../skills/sdd-change/references/spec/workflow.md#как-пересмотреть-показанную-часть).

## skill apply

[Скилл sdd-change](../skills/sdd-change/README.md) выполняет готовый план
после [явного подтверждения показанной редакции](../skills/sdd-change/references/apply/orchestration.md#подтверждение-реализации).
Вызывайте команду из корня исходной
копии Git. Рабочие сессии вызывают `read` и `report` из назначенного дерева.
Исполнителю доступен `run`. Рецензент тестов вызывает `mutate` из отдельного
дерева Git, которое CLI готовит при `assign` с `lens: tests`. В stdin передайте один объект JSON.

```sh
printf '%s\n' '{}' | mise exec -- sdd skill apply read --change editor
```

Для статуса оркестратору достаточно `{}`. При восстановлении
`{"after":0}` добавляет всю историю, положительный номер ограничивает
её последующими событиями. Участник в терминале задачи передаёт только
`{}` и получает своё поручение и доступные роли материалы. Порядок
чтения описан в [контракте поручений](formats/apply/README.md#поручения-и-проверка).

| Этап | Операции |
|---|---|
| Начало, восстановление, вопросы и новая редакция | `start`, `read`, `hold`, `answer`, `sync` |
| Подготовка проверок и дерева Git | `checks`, `prepare` |
| Постановка задачи, ревью брифа и поручения по реализации | `assign`, `observe`, `report`, `close` |
| Регрессия и подтверждение | `run`, `confirm` |
| Проверка чувствительности тестов при ревью | [`mutate`](formats/apply/README.md#мутации-в-дереве-ревью) |
| Совмещение и коммит задачи | `align`, `transfer` |
| Приёмка ветки и исправления | `accept`, `add-task`, `finish` |

До выдачи задачи исполнителю постановщик готовит [бриф задачи](formats/apply/README.md#бриф-задачи).
Рецензент `requirements` сверяет его со спецификацией и планом. Оставьте
эту сессию открытой для ревью реализации по тому же брифу.

Через `checks` укажите [формат отчёта тестов](formats/apply/README.md#результаты-тестов)
и необходимость сравнения с основой. В `run.targets` укажите тесты для подтверждения
обязательств брифа. По одной версии нужны заключения `requirements`, `quality`
и `tests`. Только рецензент `tests` выбирает и запускает мутации.

[Форматы запросов, ответов и повторов](formats/apply/README.md).
Команды используют общий [журнал процесса](../../docs/architecture/features/process-log.md).
`finish` возвращает проверенный локальный коммит. Публикацию и слияние
пользователь решает отдельно.

## documents

`sdd documents --instructions` выводит общую часть формата. Добавьте темы
по задаче, например `sdd documents --instructions format normative tasks`.
Для обсуждения, ревью и рефакторинга есть темы `discussion`, `review`
и `refactoring`. Тема `current` описывает текущие спецификации.
Для получения JSON запросите отдельно `versions` (версии документов)
или `schema` (схема рефакторинга).

### Проверка документов и плана

Эти команды работают с записями `sdd_record`. Комплект с корневым `spec.md`
проверяет [sdd skill spec check](#skill-spec).

```text
sdd documents check --change ID [--work-kind change|refactoring]
sdd documents check-plan --change ID [--work-kind change|refactoring]
```

`check` проверяет структуру документов работы и связи между ними. `check-plan` добавляет проверку задач и зависимостей. По умолчанию CLI ищет `sdd/changes/ID/`, для `--work-kind refactoring` — `sdd/refactoring/ID/`. ID начинается со строчной латинской буквы и состоит из групп строчных букв и цифр, разделённых дефисом, до 64 символов.

Код 0 означает успешную структурную проверку. Код 1 означает ошибки в проверяемых данных, код 2 — ошибку вызова, неподдерживаемый или недоступный вход. При получении отчёта читайте `errors` и `warnings`, затем `checkpoint_status`, `discussion_status`, `review_status` и `approval_status`. Для перехода к исполнению требуется отдельное поручение пользователя. [Форматы документов изменения и рефакторинга](formats.md#документы-изменения-и-рефакторинга) · [Отчёт проверки](formats/documents/check-report.md).

```sh
sdd documents check --change split-storage --work-kind refactoring
```

## checkpoint

`sdd checkpoint --instructions` выводит правила работы с контрольными точками Git.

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

## Legacy

Команды этого раздела заморожены до удаления прежнего инструмента.
Добавлять в них новые функции запрещено.

### legacy apply

По поручению пользователя [sdd-apply-legacy](../skills/sdd-apply-legacy/README.md)
выполняет планы прежнего формата. Новый комплект `sdd-change` для этого не подходит. Для запуска
нужен `state/state.yaml` в каталоге изменения. Если этот файл отсутствует или
рядом с `spec.md` лежит конфликтующий `state.yaml`, CLI остановит запуск.
Начатое исполнение можно возобновить без повторной инициализации.

Имя операции следует за `sdd legacy apply`. Параметр `--request FILE` указывает JSON-файл с аргументами операции. Каталог операций и типов событий можно открыть без файла.

```sh
sdd legacy apply help
sdd legacy apply help --operation initialize
sdd legacy apply help --event transfer
sdd legacy apply read --request /work/requests/read.json
```

`help --operation NAME` показывает аргументы и правила операции, `help --event TYPE` — состав события и ограничения перехода. Чтобы прочитать уже созданное исполнение, сохраните [пример read.json](formats/legacy/apply/operations/read.md) и подставьте путь к его каталогу `execution`.

| Операция | Что делает |
|---|---|
| [`help`](formats/legacy/apply/operations/help.md) | Возвращает каталог или описание одной операции либо события. |
| [`validate`](formats/legacy/apply/operations/validate.md) | Проверяет план, открытые вопросы и поручение на исполнение. Возвращает основание для запуска. |
| [`initialize`](formats/legacy/apply/operations/initialize.md) | Принимает план прежнего формата в `spec.md` или `tasks.md` без отдельного утверждения. При незакрытом вопросе останавливается до создания состояния исполнения. |
| [`read`](formats/legacy/apply/operations/read.md) | По умолчанию выводит компактное состояние, включая ревизию, блокировки и статусы задач. С `view=full` возвращает манифест со ссылками на объекты. |
| [`read-object`](formats/legacy/apply/operations/read_object.md) | Читает один объект по ссылке из манифеста с проверкой его целостности. |
| [`audit`](formats/legacy/apply/operations/audit.md) | Проверяет объекты, всю цепочку событий и индекс их идентификаторов. |
| [`list-available-tasks`](formats/legacy/apply/operations/available.md) | При активном исполнении без блокировок перечисляет ожидающие задачи, все зависимости которых приняты. При запуске CLI отдельно проверяет файлы, ресурсы, роли, изоляцию и регистрацию проверок. |
| [`resolve-agent`](formats/legacy/apply/operations/resolve_agent.md) | Определяет параметры запуска роли в исходном проекте. Сохраните результат для события `role_register`. |
| [`read-explorer-basis`](formats/legacy/apply/operations/explorer_basis.md) | Выдаёт актуальное основание поручения для исследования или проверок. Передайте его без изменений в `assignment.basis`. |
| [`event`](formats/legacy/apply/operations/event.md) | Применяет типизированное событие к указанной ревизии исполнения и обновляет панель. События могут выполнять проверки, создавать рабочие деревья и коммиты. |
| [`render-dashboard`](formats/legacy/apply/operations/dashboard.md) | Заново строит представления панели из сохранённого состояния. |
| [`serve-dashboard`](formats/legacy/apply/operations/serve.md) | Запускает локальный сервер панели на `127.0.0.1`, сразу печатает адрес и остаётся работать до остановки. При `port=0` порт выбирает ОС. |
| [`stop-dashboard`](formats/legacy/apply/operations/stop_server.md) | Останавливает зарегистрированный сервер панели. Вызовите из другого процесса с тем же `directory`. |
| [`recover-lock`](formats/legacy/apply/operations/recover_lock.md) | Снимает блокировку состояния после подтверждения, что локальный процесс-владелец завершился. |

При успехе читайте `result`. Код 1 и поля `code`, `message` описывают отклонённый запрос или переход. Код 2 означает ошибку синтаксиса вызова или вывода. При расхождении ревизии сначала перечитайте состояние. [Формат запроса](formats/legacy/apply/request.md) · [Схема события](formats/legacy/apply/event.md) · [Поля по типу события](formats.md#события-исполнения).
