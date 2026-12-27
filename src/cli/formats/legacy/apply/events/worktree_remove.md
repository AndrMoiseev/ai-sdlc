# Событие worktree_remove

Удалить принятое рабочее дерево после проверки остановки ролей и сохранности данных.

В [событии исполнения](../event.md) задайте `type: "worktree_remove"`. Укажите идентификатор задачи в `task_id`.

Передайте пустой объект `payload: {}`.

Условия перехода показывает `sdd legacy apply help --event worktree_remove`.

[Все форматы SDD CLI](../../../../formats.md).
