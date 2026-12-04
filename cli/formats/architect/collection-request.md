# Запрос настройки области сбора

Поле `scope` задаёт измеряемые источники, Gradle-проекты и тестовые задачи. [Готовый пример запроса](../../../skills/sdd-setup/assets/collection.example.json) · [Настройка области и проверка сбора](../../../skills/sdd-setup/references/collection.md)

Подготовьте этот JSON для `sdd skill setup set-collection-scope --request FILE`. Команда проверяет описание области и сохраняет его в [настройках проекта](../setup/settings.md). Каталоги классов могут появиться при компиляции. Для проверки работоспособности `sdd skill architect collect-metrics` запускает инструменты и создаёт шесть отчётов.

[Форматы выходных отчётов](../../formats.md#отчёты-для-импорта-измерений).

[Все форматы SDD CLI](../../formats.md).
