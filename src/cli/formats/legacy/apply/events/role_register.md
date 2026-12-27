# Событие role_register

Зарегистрировать уже запущенный контекст роли и получить путь к пакету поручения.

В [событии исполнения](../event.md) задайте `type: "role_register"`. Укажите идентификатор задачи в `task_id`. Для события всего исполнения передайте `null`.

Обязательные поля `payload` — `role_id`, `kind`, `context_id`, `fresh`, `host`, `launch_ref`, `capabilities`, `agent_selection`. Дополнительно можно передать `successor_of`, `model_observation`, `assignment`, `lens_id`.

Поле `kind` принимает `executor`, `reviewer`, `explorer`. Передайте `herdr` в поле `host`, адрес терминала в `context_id` и результат `resolve-agent` в `agent_selection`. Поле `lens_id` принимает `verification`, `code`.

Условия перехода показывает `sdd legacy apply help --event role_register`.

[Все форматы SDD CLI](../../../../formats.md).
