# Формат coverage-csv

В [конфигурации сбора](../collection-input.md) укажите `artifacts.coverage.format` равным `coverage-csv` и задайте `path` к отчёту.

Пофайловый CSV для ограниченного импорта. Колонки — `file`, `line_covered`, `line_total`, `branch_covered`, `branch_total`. Для каждого пути нужна одна строка.

[Правила импорта](../../../../skills/sdd-architect/references/collection.md#import-existing-reports).

[Все форматы SDD CLI](../../../formats.md).
