# Событие checks_extend

Добавить обязательные проверки по пробелу, выявленному при ревью.

В [событии исполнения](../event.md) задайте `type: "checks_extend"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `additional`. Дополнительно можно передать `verification_result`, `review_round`.

Условия перехода показывает `sdd legacy apply help --event checks_extend`.

[Все форматы SDD CLI](../../../../formats.md).
