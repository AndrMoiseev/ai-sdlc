# Запрос apply help

Возвращает каталог или описание одной операции либо события.

В [файле запроса](../request.md) укажите `operation: "help"`. Содержимое `args` описано ниже.

Пустой `args` для списка. Для одной записи передайте либо `operation`, либо `event`.

```json
{"operation": "help", "args": {"event": "block"}}
```

[Все форматы SDD CLI](../../../formats.md).
