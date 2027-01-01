# Отчёт структурной проверки check

`sdd documents check` выводит JSON-отчёт версии 2 о проверке документов в выбранном каталоге работы. Для разбора структурной ошибки используйте `errors[].code`, `path`, `element_id` и `message`. Согласование отражается в `approval_status`. [Формат документов](../../internal/formats/documents/format.md) · [Формат рефакторинга](../../internal/formats/documents/refactoring.md) · [JSON Schema рефакторинга](../../internal/formats/documents/schema.json).

[Все форматы SDD CLI](../../formats.md).
