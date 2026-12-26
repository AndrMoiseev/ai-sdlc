# Манифест сбора

В личном каталоге аудита `collection.json` содержит режим `route` (`full` или `focused`), `status`, использованную
[политику](analysis-policy.md), `parameters` с путём к `raw/modules.yaml`, сведения об источниках
`artifacts.dependencies` и `artifacts.history`, результаты расчётов `outputs`,
[выборки](selections.md) в `selections` и ограничения `gaps`.
Полный сбор добавляет `architecture_indicators` с путём к `metrics/architecture-indicators.json`.

До завершения сбора `status` равен `incomplete`. При отказе обязательного источника
он принимает значение `blocked`. Успешный сбор получает `complete`.
Проверяйте статус каждой таблицы перед чтением. При ограниченном сборе возможны
`unavailable` и `error`. Пустая таблица даёт нулевое число записей только при успешном расчёте.
Путь и полный ключ строки определяют [измерение](../../../skills/sdd-architect/references/measurements.md).

[Все форматы SDD CLI](../../formats.md).
