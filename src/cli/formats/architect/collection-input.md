# Конфигурация сбора

`collection-input.json` хранится в личном каталоге аудита. Пути исходников и классов задавайте от корня проекта через `/`.
CLI читает корневой `modules.yaml` отдельно. См. [пример](../../../skills/sdd-architect/assets/collection.example.json).

Для свежего сбора укажите каталоги исходников приложения `source_roots`, префиксы пакетов
`package_prefixes`, каталоги JVM-классов `class_directories` и пути проектов в
`scope.gradle_projects`, например `[":app"]`. Допустимы `scope.source_sets`, `scope.variant`,
`exclude_paths`, `exclude_classes` и словарь `class_files` из имени JVM-класса в путь к исходнику.

Перед импортом с `--focused` скопируйте отчёты в `raw/` личного каталога аудита.
В `artifacts` укажите путь от каталога аудита, например `raw/dependencies.csv`. Для `dependencies` укажите `package_prefixes` даже при отсутствии исходников. Допустимы
[class-csv](imports/class-csv.md) и [jdeps](imports/jdeps.md), для `history` подходят
[git-history](imports/git-history.md) и [git-log](imports/git-log.md).
У каждого отчёта обязательны `path` и `format`. Остальные поля описывают происхождение
и ограничения данных. Это `tool`, `version`, массив аргументов `command`, `limitations`,
`since` и `until`. Свежий сбор сам создаёт отчёты и не принимает `artifacts`.

[Все форматы SDD CLI](../../formats.md).
