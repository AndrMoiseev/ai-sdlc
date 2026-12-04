# JSON Schema документа рефакторинга

Схема описывает разобранный документ как объект `{meta, records}`. По `meta.work_kind`, `meta.document_type` и `meta.schema_version` выбираются правила для [предложения](refactoring-proposal.md), [дизайна](refactoring-design.md) или [плана задач](refactoring-tasks.md). Файлы проекта хранятся в Markdown.

Схема задаёт структуру метаданных и отдельных записей. Междокументные ссылки, зависимости и покрытие критериев дополнительно проверяет `sdd skill shared check-documents`. [Машиночитаемая схема](../../../skills/sdd-shared/schemas/refactoring.schema.json).

[Все форматы SDD CLI](../../formats.md).
