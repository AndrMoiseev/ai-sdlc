# Снимок проверенных изменений

Передайте файл через `--reviewed-changes FILE`. Содержимое файла — вложенный объект `reviewed_changes` из `inspect --review-changes` целиком. Он связывает проверенные пути с содержимым дерева и индекса.

Сохраните JSON в UTF-8 без BOM вне проверяемого дерева. Передайте файл в `checkpoint create` после просмотра diff и индекса.

[Контракт контрольных точек](../../internal/formats/checkpoint/operations.md).

[Все форматы SDD CLI](../../formats.md).
