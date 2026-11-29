# Дизайн изменения — `design.md`

Путь от корня проекта — `sdd/changes/<change-id>/design.md`. В начале Markdown-файла укажите YAML-метаданные `schema_version: 1`, `document_type: design`, `change_id`, `language`.

Опишите модули, контракты и термины. Для архитектурного решения используйте запись `sdd_record: decision` с идентификатором `DEC` и непустым массивом `requirements` со ссылками на требования.

[Шаблон документа](../../../skills/sdd-spec/templates/design.md) · [Правила формата](../../../skills/sdd-shared/references/document-format-normative.md).

[Все форматы SDD CLI](../../formats.md).
