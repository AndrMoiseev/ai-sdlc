# Запрос skill apply resolve-agent

Определяет параметры запуска роли в исходном проекте. Сохраните результат для события `role_register`.

Вызовите `sdd skill apply resolve-agent --request FILE`. Передайте в [файле запроса](../request.md) следующие аргументы.

`directory`, `kind` (`executor`, `explorer` или `reviewer`), `host`, `parent_model` либо `native_inheritance: true`. Возможны `parent_effort` и `user_agent_dir`. Для Claude Code передайте `available_agents` как массив строк прямо в запросе.

[Все форматы SDD CLI](../../../formats.md).
