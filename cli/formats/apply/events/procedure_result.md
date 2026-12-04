# Событие procedure_result

Сохранить фактические шаги, исход и свидетельство выполнения процедуры.

В [событии исполнения](../event.md) задайте `type: "procedure_result"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `check_id`, `role_id`, `outcome`, `steps`, `trace`.

Поле `outcome` принимает `passed`, `failed`, `unavailable`, `skipped`, `unstable`.

Условия перехода показывает `sdd skill apply help --event procedure_result`.

[Все форматы SDD CLI](../../../formats.md).
