# Отчёт структурной проверки check

`sdd skill shared check-documents` выводит JSON-отчёт версии 2 о проверке документов в выбранном каталоге работы. Для разбора структурной ошибки используйте `errors[].code`, `path`, `element_id` и `message`. Согласование отражается в `approval_status`. [Формат документов](../../../skills/sdd-shared/references/document-format.md) · [Формат рефакторинга](../../../skills/sdd-shared/references/document-format-refactoring.md) · [JSON Schema рефакторинга](../../../skills/sdd-shared/schemas/refactoring.schema.json).

[Все форматы SDD CLI](../../formats.md).
