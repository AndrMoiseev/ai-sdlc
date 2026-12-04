# Событие revised_plan

Принять новое согласованное основание и поручение с сохранением принятых задач и бюджетов.

В [событии исполнения](../event.md) задайте `type: "revised_plan"`. Это событие всего исполнения. В `task_id` передайте `null`.

Обязательные поля `payload` — `instruction`. Дополнительно можно передать `completed_followups`, `accepted_scope`.

Условия перехода показывает `sdd skill apply help --event revised_plan`.

[Все форматы SDD CLI](../../../formats.md).
