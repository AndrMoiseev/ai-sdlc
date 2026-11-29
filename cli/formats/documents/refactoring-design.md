# Дизайн рефакторинга — `design.md`

Путь от корня проекта — `sdd/refactoring/<change-id>/design.md`. В начале Markdown-файла укажите YAML-метаданные `schema_version: 1`, `document_type: design`, `change_id`, `language` и `work_kind: refactoring`.

Записи `criterion` с ID `AC` задают результат (`purpose: result`) и сохраняемые свойства (`purpose: preservation`). Укажите `scope`, `conditions` и `expected`. Запись `decision` с ID `DEC` связывает решение с критериями через `criteria`.

[Шаблон документа](../../../skills/sdd-spec/templates/refactoring-design.md) · [Правила формата](../../../skills/sdd-shared/references/document-format-refactoring.md) · [Проекция документа в JSON](refactoring-schema.md).

[Все форматы SDD CLI](../../formats.md).
