# Профили запуска

SDD CLI фиксирует привязку каждой роли к профилю. Проект настраивает параметры шести профилей. Обе роли исследователя используют одни и те же параметры.

| Профиль | Агентские роли |
| --- | --- |
| `sdd-architect` | `sdd-spec.architect` |
| `sdd-explorer` | `sdd-spec.explorer`, `sdd-apply.explorer` |
| `sdd-spec-reviewer` | `sdd-spec.reviewer` |
| `sdd-editor` | `sdd-spec.editor` |
| `sdd-executor` | `sdd-apply.executor` |
| `sdd-reviewer` | `sdd-apply.reviewer` |

В `.sdd/settings.json` со `schema_version: 1` раздел `subagents` принимает только `profiles` с именами из таблицы. Поле `subagents.profiles.<имя>.cli` задаёт исполняемый файл из `PATH`. Для профилей без записи используется `codex`. SDD читает модель и effort из именованного TOML-определения и запускает Codex в режиме `approve-for-me`.

Если файл отсутствует или его содержимое не соответствует [текущему формату](../../../skills/sdd-shared/schemas/settings.schema.json), CLI использует `codex` для всех профилей. Чтение оставляет файл без изменений. При несоответствии формата `sdd-setup` предлагает настроить профили заново. Запись выполняется через обычный план с выбранными параметрами. Ошибки доступа к файлу и ошибки в определениях Codex выводятся отдельно.

Для другого CLI можно добавить `args`, например `{"cli":"my-agent","args":["chat","--label","code review"]}`. Каждый элемент массива передаётся как один аргумент в указанном порядке. Пробелы и пустые строки сохраняются. При пропущенном поле или пустом массиве CLI запускается без аргументов.

[Пример настроек](../../../skills/sdd-shared/templates/settings.example.json) · [Настройка профилей](../../../skills/sdd-setup/references/hosts.md) · [План записи](plan.md).
