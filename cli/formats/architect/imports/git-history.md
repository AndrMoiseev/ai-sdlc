# Формат git-history

В [конфигурации сбора](../collection-input.md) укажите `artifacts.history.format` равным `git-history` и задайте `path` к отчёту.

JSON истории за окно политики до текущей даты UTC. Постройте отчёт по first-parent с учётом переименований и размера каждого набора изменений, исключая merge-коммиты. [Образец формирования отчёта](../../../../skills/sdd-setup/assets/history_report.py).

[Правила импорта](../../../../skills/sdd-architect/references/collection.md#import-existing-reports).

В корневом объекте укажите `format: "git-history"`, `first_parent: true`, `renames: true`, границы окна `since` и `until` и массив `commits`. Для коммита сохраняются `revision`, `date`, `production_files` и `changes` по относительным путям. Для бинарного файла `added` и `deleted` равны `null`, для текстового — неотрицательным целым.

[Все форматы SDD CLI](../../../formats.md).
