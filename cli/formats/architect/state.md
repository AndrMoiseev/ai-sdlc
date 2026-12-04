# Состояние аудита — `state.json`

Состояние маршрута, фаза, поручения и их оценки, ссылки на план и результаты. Обновляется через `sdd skill architect write-audit-state`. [Схема CLI](../../internal/architect/assets/audit-state.schema.json) · [Пример состояния](../../../skills/sdd-architect/assets/audit-state.example.json)

Состояние хранится в каталоге одного аудита. Ответы ролей сверяйте с поручениями и основаниями, сохранёнными для соответствующей фазы.

В корневом объекте `schema_version` равно `1`, `report` задаёт имя каталога, `route` принимает `full` или `focused`. Обязательны также `phase`, `objective`, `constraints`, `basis`, `assignments`, `active_assignment`, `plan`, `remaining`, `blockers` и `next_step`. Для `constraints` у каждого ограничения укажите `text` и `source`.

[Все форматы SDD CLI](../../formats.md).
