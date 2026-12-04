# Снимок проверенных изменений

Передайте файл через `--reviewed-changes FILE`. Содержимое файла — вложенный объект `reviewed_changes` из `inspect --review-changes` целиком. Он связывает проверенные пути с содержимым дерева и индекса.

Сохраните JSON в UTF-8 без BOM вне проверяемого дерева. Передайте файл в `skill shared create-checkpoint` после просмотра diff и индекса.

[Контракт контрольных точек](../../../skills/sdd-shared/references/api.md#git-checkpoint-operations).

[Все форматы SDD CLI](../../formats.md).
