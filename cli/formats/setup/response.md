# Ответ команд setup

`setup` читает JSON в UTF-8, допускается BOM. При успехе в stdout приходит объект с `ok: true` и `result`, при ошибке операции — `ok: false`, `code: "sdd_setup"` и `message`. У команд с `--output` в `result` приходят `output_file`, `sha256` и `summary`. На диске лежит полный результат без внешней оболочки. Именно этот файл нужен для следующего шага.

[Все форматы SDD CLI](../../formats.md).
