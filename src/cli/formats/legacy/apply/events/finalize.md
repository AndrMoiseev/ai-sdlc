# Событие finalize

Собрать итог исполнения по принятым задачам и подтверждённым коммитам.

В [событии исполнения](../event.md) задайте `type: "finalize"`. Это событие всего исполнения. В `task_id` передайте `null`.

Все поля `payload` необязательны. Дополнительно можно передать `recommendation_decisions`.

Условия перехода показывает `sdd legacy apply help --event finalize`.

[Все форматы SDD CLI](../../../../formats.md).
