# Событие checks_register

Зарегистрировать обязательный набор проверок до старта.

В [событии исполнения](../event.md) задайте `type: "checks_register"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `inventory`. Дополнительно можно передать `additional`.

Условия перехода показывает `sdd skill apply help --event checks_register`.

[Все форматы SDD CLI](../../../formats.md).
