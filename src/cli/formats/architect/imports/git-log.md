# Формат git-log

В [конфигурации сбора](../collection-input.md) задайте `artifacts.history.format` равным `git-log`.
Сохраните двоичный вывод Git с разделителями NUL без фильтра по путям. Для окна
наблюдения добавьте `--since` и `--until` и укажите даты в описании отчёта.

```sh
git log --first-parent --no-merges --find-renames --name-status -z --format=tformat:%x00%H%x00%cs
```

CLI учитывает переименования при чтении от новых коммитов к старым.

[Все форматы SDD CLI](../../../formats.md).
