# Запрос apply read

По умолчанию выводит компактное состояние, включая ревизию, блокировки и статусы задач. С `view=full` возвращает манифест со ссылками на объекты.

В [файле запроса](../request.md) укажите `operation: "read"`. Содержимое `args` описано ниже.

`directory` и необязательный `view` (`compact` по умолчанию или `full`).

```json
{
  "operation": "read",
  "args": {"directory": "C:/work/example/sdd/changes/add-export/execution", "view": "compact"}
}
```

[Все форматы SDD CLI](../../../formats.md).
