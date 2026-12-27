# Событие role_result

Сохранить результат роли и свидетельство её работы.

В [событии исполнения](../event.md) задайте `type: "role_result"`. Укажите идентификатор задачи в `task_id`. Для события всего исполнения передайте `null`.

Обязательные поля `payload` — `role_id`, `result`, `trace`.

Условия перехода показывает `sdd legacy apply help --event role_result`.

[Все форматы SDD CLI](../../../../formats.md).
