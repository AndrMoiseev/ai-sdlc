# Формат git-history

В [конфигурации сбора](../collection-input.md) задайте `artifacts.history.format` равным `git-history`.
Документ JSON содержит коммиты по первому родителю без слияний. Укажите уникальные
идентификаторы, даты и пути всех изменённых файлов с учётом переименований.

```json
{
  "format": "git-history", "first_parent": true, "renames": true,
  "since": "2026-01-01", "until": "2026-01-31",
  "commits": [
    {"revision": "abc123", "date": "2026-01-15", "files": ["src/A.kt", "src/B.kt"]}
  ]
}
```

[Все форматы SDD CLI](../../../formats.md).
