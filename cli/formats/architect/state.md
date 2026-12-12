# Состояние аудита — `state.json`

Состояние маршрута, фаза, поручения и их оценки, ссылки на материалы и результаты. Обновляется через `sdd skill architect write-audit-state`. [Схема CLI](../../internal/architect/assets/audit-state.schema.json) · [Пример состояния](../../../skills/sdd-architect/assets/audit-state.example.json)

Состояние хранится в личном каталоге одного аудита. Ответы ролей сверяйте с поручениями и основаниями, сохранёнными для соответствующей фазы.

В корневом объекте `schema_version` равно `2`, `report` задаёт имя каталога, `route` принимает `full` или `focused`. Обязательны также `phase`, `objective`, `constraints`, `basis`, `assignments`, `active_assignment`, `investigation`, `remaining`, `blockers` и `next_step`. Для `constraints` у каждого ограничения укажите `text` и `source`.

В `phase` допустимы `configuration`, `evidence`, `analysis`, `report`, `publication` и `complete`. Для завершения нужен опубликованный [отчёт](report.md). Фаза `publication` отвечает за обновление личной сводки только при полном аудите.

До анализа и при разборе отдельного вопроса без очереди поле `investigation` равно `null`.
В начале работы по очереди оно равно `[]`. Добавляйте по одной записи вида
`{"group":"group-0001","ideas":["returns"]}` на каждую разобранную группу.
Укажите `[]` при отсутствии идей и повторите тот же идентификатор, если одна
идея подтверждается в нескольких зонах.

`check-audit-state` сверяет записи с началом [очереди](selections.md). В результате
`investigation` содержит `examined_groups`, `distinct_ideas` и либо `next_group`,
либо `stop_reason` (`idea_limit` или `queue_exhausted`). Пропуск группы, продолжение
после остановки, превышение лимита идей и преждевременный переход к отчёту дают ошибку.

[Все форматы SDD CLI](../../formats.md).
