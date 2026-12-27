# Событие check_run

Сверить полный набор зарегистрированных проверок и выполнить проверки, для которых нет применимого успешного результата.

В [событии исполнения](../event.md) задайте `type: "check_run"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `role_id`, `stage`. Дополнительно можно передать `timeout`.

Поле `stage` принимает `baseline`, `self`, `independent`, `integration`.

Условия перехода показывает `sdd legacy apply help --event check_run`.

[Все форматы SDD CLI](../../../../formats.md).
