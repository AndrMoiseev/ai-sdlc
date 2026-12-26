# Решение о принятии коммита

Передайте файл через `--decision FILE`. Файл содержит объект с непустыми `id`, `response`, `source`, `date` и полем `accepted_commit`, равным ожидаемому HEAD. Сохраните решение пользователя о принятии именно этого коммита.

Сохраните JSON в UTF-8 без BOM вне проверяемого дерева. Идентификаторы коммитов для операции берите из актуального `skill shared inspect-checkpoint`.

[Контракт контрольных точек](../../../skills/sdd-shared/references/api.md#git-checkpoint-operations).

[Все форматы SDD CLI](../../formats.md).
