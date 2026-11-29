# Формат class-csv

В [конфигурации сбора](../collection-input.md) укажите `artifacts.dependencies.format` равным `class-csv` и задайте `path` к отчёту.

CSV c заголовком `from,to`. Одна строка задаёт направленную зависимость между двумя классами.

[Правила импорта](../../../../skills/sdd-architect/references/collection.md#import-existing-reports).

```csv
from,to
com.acme.sales.OrderService,com.acme.catalog.api.Product
```

[Все форматы SDD CLI](../../../formats.md).
