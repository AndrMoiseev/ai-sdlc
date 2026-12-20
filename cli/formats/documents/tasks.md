# План реализации изменения — `tasks.md`

Путь от корня проекта — `sdd/changes/<change-id>/tasks.md`. В начале Markdown-файла укажите YAML-метаданные `schema_version: 1`, `document_type: tasks`, `change_id`, `language`.

Для каждой записи `task` укажите стабильный `TASK-ID`, номер, зависимости `depends_on`, статус, `covers` и `verification`. Каждый критерий `AC` закрепляется за одной задачей.

[Правила формата](../../../skills/sdd-shared/references/document-format-tasks.md).

[Все форматы SDD CLI](../../formats.md).
