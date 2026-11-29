# Формат git-log

В [конфигурации сбора](../collection-input.md) укажите `artifacts.history.format` равным `git-log` и задайте `path` к отчёту.

Текстовый журнал изменений Git для ограниченного импорта (`collect --focused`). В полном аудите используется [git-history](git-history.md).

[Правила импорта](../../../../skills/sdd-architect/references/collection.md#import-existing-reports).

Начните запись о коммите строкой `--<хэш>--<YYYY-MM-DD>--<автор>`. За ней идут строки `numstat` с тремя колонками через табуляцию: добавленные строки, удалённые строки, путь. Для бинарного файла первые две колонки содержат `-`. При экспорте используйте `-c core.quotePath=false` и `--no-renames`.

[Все форматы SDD CLI](../../../formats.md).
