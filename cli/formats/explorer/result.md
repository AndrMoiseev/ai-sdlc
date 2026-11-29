# Результат explorer — `<id>.result.json`

У сохранённого результата должны совпасть `id`, `kind`, `scope`, `basis`. Он содержит `status` (`completed`, `incomplete` или `unavailable`), `launch` с фактическими `context_id` и `trace`, массив `limitations`. Для исследования нужны `answer`, `sources`, `inspected_scope`, `gaps`, `assumptions`, `questions`. Для проверок нужны `summary`, `raw_artifacts`, `diagnosis`.

[Контракт explorer](../../../skills/sdd-shared/references/explorer.md).

[Все форматы SDD CLI](../../formats.md).
