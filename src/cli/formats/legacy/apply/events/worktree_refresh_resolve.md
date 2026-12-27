# Событие worktree_refresh_resolve

Принять замену после разрешения конфликтов зарегистрированной ролью.

В [событии исполнения](../event.md) задайте `type: "worktree_refresh_resolve"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `intent_id`, `role_id`, `resolution`.

Условия перехода показывает `sdd legacy apply help --event worktree_refresh_resolve`.

[Все форматы SDD CLI](../../../../formats.md).
