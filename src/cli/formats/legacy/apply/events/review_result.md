# Событие review_result

Завершить ревью с решением pass, changes или more_checks.

В [событии исполнения](../event.md) задайте `type: "review_result"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `role_id`, `verdict`, `findings`, `trace`. Дополнительно можно передать `test_integrity`, `out_of_scope`.

Поле `verdict` принимает `pass`, `changes`, `more_checks`.

Условия перехода показывает `sdd legacy apply help --event review_result`.

[Все форматы SDD CLI](../../../../formats.md).
