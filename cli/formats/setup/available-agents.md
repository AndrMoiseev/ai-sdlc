# Список доступных агентов Claude Code

Аргумент `--available-agents FILE` команд `skill setup inspect-roles` и `resolve-agent` указывает на JSON-файл. Его содержимое — массив строк с именами агентов, доступных в текущем хосте.

```json
["general-purpose", "reviewer"]
```

В [запросе skill apply resolve-agent](../apply/operations/resolve_agent.md) такой массив передают непосредственно в `available_agents`.

[Все форматы SDD CLI](../../formats.md).
