# Запрос legacy apply read

По умолчанию выводит компактное состояние, включая ревизию, блокировки и статусы задач. С `view=full` возвращает манифест со ссылками на объекты.

Вызовите `sdd legacy apply read --request FILE`. Передайте в [файле запроса](../request.md) следующие аргументы.

`directory` и необязательный `view` (`compact` по умолчанию или `full`).

```json
{
  "directory": "/work/example/sdd/changes/add-export/execution",
  "view": "compact"
}
```

[Все форматы SDD CLI](../../../../formats.md).
