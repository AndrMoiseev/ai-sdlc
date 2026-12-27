# Событие repair

Вернуть задачу исполнителю для исправления с указанием причины.

В [событии исполнения](../event.md) задайте `type: "repair"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `reason`. Дополнительно можно передать `defect_evidence`, `executor`, `paths`.

Условия перехода показывает `sdd legacy apply help --event repair`.

[Все форматы SDD CLI](../../../../formats.md).
