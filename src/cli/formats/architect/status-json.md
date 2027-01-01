# Данные о проекте

`show-project-status` публикует `~/.sdd/architect/<ключ>/status.json` после полного сбора и подготовки `report.md`.
В версии `schema_version` 2 поля `audit` и `report` содержат пути к личному каталогу аудита и итоговому отчёту относительно каталога сводки. Время сбора записано в `collected_at`.
`scope`, `tools`, `history` и `coupling` описывают область, источники и пороги.

`project` охватывает все выбранные исходники. В `modules` для каждого объявленного поддерева
хранятся `internal_edges`, `incoming_edges`, `outgoing_edges`, `cyclic_files`, `internal_pairs`,
`boundary_pairs` и `cohesion` с полями `internal`, `boundary`, `status` и `value`.
У проекта тот же набор счётчиков без `cohesion`. [Как читать показатели](status-indicators.md).

[Все форматы SDD CLI](../../formats.md).
