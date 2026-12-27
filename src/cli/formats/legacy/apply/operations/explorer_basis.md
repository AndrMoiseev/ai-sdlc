# Запрос legacy apply read-explorer-basis

Выдаёт актуальное основание поручения для исследования или проверок. Передайте его без изменений в `assignment.basis`.

Вызовите `sdd legacy apply read-explorer-basis --request FILE`. Передайте в [файле запроса](../request.md) следующие аргументы.

`directory`, `kind` (`research` или `checks`). Исследование может относиться к задаче (`task_id`) или всему исполнению (`task_id: null`). Для проверок нужны `task_id` и `stage` (`baseline`, `self`, `independent` или `integration`).

Пример запроса для исследования всего исполнения.

```json
{
  "directory": "/work/example/sdd/changes/add-export/execution",
  "kind": "research",
  "task_id": null
}
```

[Все форматы SDD CLI](../../../../formats.md).
