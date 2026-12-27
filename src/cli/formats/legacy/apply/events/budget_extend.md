# Событие budget_extend

Записать явное решение пользователя об увеличении конечного лимита задачи.

В [событии исполнения](../event.md) задайте `type: "budget_extend"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `budget`, `limit`, `source`, `text`.

Поле `budget` принимает `review`, `test`.

Условия перехода показывает `sdd legacy apply help --event budget_extend`.

[Все форматы SDD CLI](../../../../formats.md).
