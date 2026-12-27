# Отчёт проверки границ модулей

В режиме `--model-only` оба линтера возвращают `check: declaration` без статистики.
Статусы `passed`, `violations` и `incomplete` соответствуют кодам выхода 0, 1 и 2.

Правила `SHARED_TO_REGULAR`, `SHARED_TO_SERVICE` и `SERVICE_TO_REGULAR`
указывают на запрещённое сочетание видов модулей. Добавление разрешения
в `allowedDependencies` такую связь не откроет. Для общих модулей
`INVALID_FIELD` указывает в том числе на явный `inheritParentDependencies`,
а `INVALID_DEPENDENCY` — на попытку объявить связь с общим модулем другого уровня.

## Go

Команда [`sdd lint go-modules --format json`](../../commands.md#lint-go-modules)
возвращает `check: go-imports`. В `statistics` указаны число рабочих пакетов
`packages`, число пакетов без владельца `uncoveredPackages` и число прямых
связей `dependencies`. Пакеты запуска входят в число охваченных. Повторные
импорты одного пакета из разных файлов другого дают одну связь. Из сторонних
пакетов учитываются только цели, перечисленные в `external`, и их подпакеты.

При нарушении `source` и `target` содержат пути импорта, `location` указывает
на импорт в исходнике, а `relatedLocations` на связанные разрешения или звенья
цикла. Ошибка чтения пути модуля (`GO_MODULE`), сбора (`GO_COLLECTION`) или
обработки импортов (`GO_FACTS`) прерывает проверку со статусом `incomplete`.

## Kotlin/JVM

Команда `sdd lint kotlin-modules --format json` выводит результаты проверки [декларации модулей](../../internal/formats/modules/declaration.md).

В JSON поле `status` принимает `passed`, `violations` или `incomplete`. В `statistics` поля `classes` и `uncoveredClasses` учитывают только классы приложения. Первое показывает общее число проверенных классов, второе — число классов вне объявленных модулей и пакета запуска. В `dependencies` входят прямые ссылки между классами приложения и обращения из приложения к объявленным внешним пакетам.

В `diagnostics` у каждой записи есть `ruleId` и объяснение. Нарушение правила доступа также содержит исходный и целевой JVM-классы, место обращения и связанные позиции в YAML (`relatedLocations` с номерами строк и JSON Pointer). Для внешней цели `targetModule` содержит полный ключ из `external`. [Флаги и коды выхода](../../commands.md#lint-kotlin-modules)

При повторном использовании алиаса в `external` линтер выдаёт `DUPLICATE_ALIAS`. Поле `location` указывает на повторное объявление, а `relatedLocations` — на первое.

Для `CYCLIC_DEPENDENCY` поле `message` содержит цепочку модулей. Поле `location` указывает на замыкающую связь, а `relatedLocations` перечисляет остальные связи по порядку. Для цикла в декларации это позиции элементов `allowedDependencies` в YAML. Для цикла в коде линтер приводит по одному месту обращения между классами на каждую связь.

[Все форматы SDD CLI](../../formats.md).
