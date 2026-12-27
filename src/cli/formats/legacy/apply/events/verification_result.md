# Событие verification_result

Записать вывод проверяющего по каждому критерию с привязкой к свидетельствам.

В [событии исполнения](../event.md) задайте `type: "verification_result"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `role_id`, `stage`, `basis`, `evidence_refs`, `criteria_results`, `limitations`, `trace`.

Поле `stage` принимает `independent`, `integration`.

Условия перехода показывает `sdd legacy apply help --event verification_result`.

[Все форматы SDD CLI](../../../../formats.md).
