# Запрос настройки команды сбора

`collection.command` — массив аргументов, `collection.artifacts` — описания шести выходов (зависимости, история, размеры, Kotlin, сложность, покрытие). `tools` сопоставляет инструменты mise с программами, `scope` задаёт проверяемую область. [Готовый пример запроса](../../../skills/sdd-setup/assets/collection.example.json) · [Требования к отчётам](../../../skills/sdd-setup/references/collection.md)

Подготовьте этот JSON для `sdd setup collection --request FILE`. Команда проверяет проектный сбор и сохраняет настройку в [настройках проекта](../setup/settings.md).

[Форматы выходных отчётов](../../formats.md#отчёты-для-импорта-измерений).

[Все форматы SDD CLI](../../formats.md).
