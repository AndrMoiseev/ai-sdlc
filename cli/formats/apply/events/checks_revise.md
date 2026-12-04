# Событие checks_revise

Подготовить согласованную новую ревизию реестра проверок рефакторинга.

В [событии исполнения](../event.md) задайте `type: "checks_revise"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `registry_revision`, `before`, `after`, `basis`, `preserves`, `reason`, `mapping`.

Условия перехода показывает `sdd skill apply help --event checks_revise`.

[Все форматы SDD CLI](../../../formats.md).
