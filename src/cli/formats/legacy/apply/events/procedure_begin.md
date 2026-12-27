# Событие procedure_begin

Привязать детерминированную процедуру к чистому коммиту перед её выполнением.

В [событии исполнения](../event.md) задайте `type: "procedure_begin"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `check_id`, `role_id`, `stage`. Дополнительно можно передать `timeout`.

Поле `stage` принимает `baseline`, `self`, `independent`, `integration`.

Условия перехода показывает `sdd legacy apply help --event procedure_begin`.

[Все форматы SDD CLI](../../../../formats.md).
