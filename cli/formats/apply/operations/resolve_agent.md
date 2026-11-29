# Запрос apply resolve_agent

Определяет параметры запуска роли в исходном проекте. Сохраните результат для события `role_register`.

В [файле запроса](../request.md) укажите `operation: "resolve_agent"`. Содержимое `args` описано ниже.

`directory`, `kind` (`executor`, `explorer` или `reviewer`), `host`, `parent_model` либо `native_inheritance: true`. Возможны `parent_effort` и `user_agent_dir`. Для Claude Code передайте `available_agents` как массив строк прямо в запросе.

[Все форматы SDD CLI](../../../formats.md).
