# Событие check_setup

Уточнить команду запланированной проверки после исходного замера.

В [событии исполнения](../event.md) задайте `type: "check_setup"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `check_id`, `command`, `description`. Дополнительно можно передать `cwd`, `configuration`.

Условия перехода показывает `sdd legacy apply help --event check_setup`.

[Все форматы SDD CLI](../../../../formats.md).
