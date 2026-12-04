# Отчёт проверки границ модулей

Команда `sdd lint kotlin-modules --format json` выводит результаты проверки [декларации модулей](declaration.md).

В JSON поле `status` принимает `passed`, `violations` или `incomplete`. В `statistics` указаны число проверенных классов (`classes`), число классов вне объявленных модулей и пакета запуска (`uncoveredClasses`) и число прямых ссылок между проверенными классами (`dependencies`). В `diagnostics` у каждой записи есть `ruleId` и объяснение. Нарушение границы также содержит исходный и целевой JVM-классы, место обращения и связанные позиции в YAML (`relatedLocations` с номерами строк и JSON Pointer). [Флаги и коды выхода](../../commands.md#lint-kotlin-modules)

[Все форматы SDD CLI](../../formats.md).
