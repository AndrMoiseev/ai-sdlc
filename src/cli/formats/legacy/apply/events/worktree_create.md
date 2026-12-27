# Событие worktree_create

Создать изолированное дерево для задачи.

В [событии исполнения](../event.md) задайте `type: "worktree_create"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `workspace`. Дополнительно можно передать `resources`.

Условия перехода показывает `sdd legacy apply help --event worktree_create`.

[Все форматы SDD CLI](../../../../formats.md).
