# Запрос apply explorer_basis

Выдаёт актуальное основание поручения для исследования или проверок. Передайте его без изменений в `assignment.basis`.

В [файле запроса](../request.md) укажите `operation: "explorer_basis"`. Содержимое `args` описано ниже.

`directory`, `kind` (`research` или `checks`). Исследование может относиться к задаче (`task_id`) или всему исполнению (`task_id: null`). Для проверок нужны `task_id` и `stage` (`baseline`, `self`, `independent` или `integration`).

Пример запроса для исследования всего исполнения.

```json
{
  "operation": "explorer_basis",
  "args": {
    "directory": "C:/work/example/sdd/changes/add-export/execution",
    "kind": "research",
    "task_id": null
  }
}
```

[Все форматы SDD CLI](../../../formats.md).
