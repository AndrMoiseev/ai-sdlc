# Схема события исполнения

В `args.event` передайте уникальный `event_id` из латинских букв, цифр, `_` и `-`, сохранённый `run_id`, неотрицательное целое `expected_revision` из актуального `read`, `type`, `task_id` и объект `payload`. Для события всего исполнения `task_id` равен `null`. Поля `payload` зависят от [типа события](../../formats.md#события-исполнения). Даже при отсутствии полей передавайте пустой объект `{}`. Для проверки области события, допустимых значений полей и условий перехода используйте `sdd apply --help-event TYPE`.

Например, при остановке всего исполнения оркестратор берёт `run_id` и `expected_revision` из последнего `read` и выделяет новый `event_id`. Значения идентификатора исполнения и ревизии в примере условны.

```json
{
  "operation": "event",
  "args": {
    "directory": "C:/work/example/sdd/changes/add-export/execution",
    "event": {
      "event_id": "block-001",
      "run_id": "<run_id из read>",
      "expected_revision": 3,
      "type": "block",
      "task_id": null,
      "payload": {
        "reason": "Недоступен обязательный набор проверок",
        "resume_condition": "Набор доступен в проектной среде"
      }
    }
  }
}
```

[JSON Schema события](../../../skills/sdd-apply/schemas/event.schema.json) · [Поля и условия переходов](../../internal/apply/help.json) · [Контракт выполнения задач](../../../skills/sdd-apply/references/api-tasks.md) · [Свидетельства проверок](../../../skills/sdd-apply/references/api-checks.md).

[Все форматы SDD CLI](../../formats.md).
