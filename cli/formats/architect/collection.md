# Манифест сбора — `collection.json`

Манифест сбора с `route`, `status`, `parameters`, `analysis_policy`, `artifacts`, `outputs`, `selections`, `gaps`. Записи выборок читаются из указанных в нём файлов JSONL (по одному JSON-объекту на строку).

`parameters.module_declaration` указывает на копию `raw/modules.yaml` внутри аудита. Она содержит дерево модулей, по которому рассчитаны показатели.

Каталог одного аудита имеет имя в UTC вида `2026-11-28T12-00-00Z`. Допустима дробная часть секунды до шести цифр. Например, в этом каталоге `configure` сохранит `memory/tech-debt/audits/2026-11-28T12-00-00Z/collection-input.json`, а `collect` запишет рядом `collection.json`. Записи выборок описаны в [формате JSONL](selections.md).

[Все форматы SDD CLI](../../formats.md).
