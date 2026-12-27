# Событие review_start

Зарезервировать независимое ревью по одному аспекту после успешных проверок.

В [событии исполнения](../event.md) задайте `type: "review_start"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `role_id`.

Условия перехода показывает `sdd legacy apply help --event review_start`.

[Все форматы SDD CLI](../../../../formats.md).
