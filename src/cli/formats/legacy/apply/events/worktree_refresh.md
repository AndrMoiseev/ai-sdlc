# Событие worktree_refresh

Сохранить незавершённую работу и подготовить замену дерева на текущем HEAD исполнения.

В [событии исполнения](../event.md) задайте `type: "worktree_refresh"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `reason`, `evidence`.

Условия перехода показывает `sdd legacy apply help --event worktree_refresh`.

[Все форматы SDD CLI](../../../../formats.md).
