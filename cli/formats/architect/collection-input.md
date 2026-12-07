# Область измерений — `collection-input.json`

Здесь задают корни исходников и классов, правила исключения, пакеты и область Gradle. Для ограниченного импорта также указывают `artifacts`. Иерархию модулей сборщик читает из `modules.yaml` в корне проекта. [Декларация модулей](../modules/declaration.md) · [Пример конфигурации аудита](../../../skills/sdd-architect/assets/collection.example.json) · [Поля конфигурации](../../../skills/sdd-architect/references/collection.md)

Укажите пути от корня проекта через `/`. Файл относится к одному аудиту. Для свежего сбора укажите непустые списки `source_roots`, `package_prefixes`, `class_directories`, `scope.gradle_projects` и `scope.test_tasks` по текущей конфигурации сборки. Каталоги классов могут появиться при компиляции.

[Форматы импортируемых отчётов](../../formats.md#отчёты-для-импорта-измерений).

[Все форматы SDD CLI](../../formats.md).
