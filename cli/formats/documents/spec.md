# Спецификация возможности — `specs/<capability>/spec.md`

Путь от корня проекта — `sdd/changes/<change-id>/specs/<capability>/spec.md`. В начале Markdown-файла укажите YAML-метаданные `schema_version: 1`, `document_type: spec`, `change_id`, `language`.

Поле `capability` в заголовке совпадает с каталогом. На уровне `##` запишите требование `REQ` с операцией `add`, `modify` или `remove`. Для последних двух укажите `source`. Под требованием поместите хотя бы один критерий `AC` уровня `###` с `requirement`, `conditions` и `expected`.

[Шаблон документа](../../../skills/sdd-spec/templates/spec.md) · [Правила формата](../../../skills/sdd-shared/references/document-format-normative.md).

[Все форматы SDD CLI](../../formats.md).
