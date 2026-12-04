# Результат восстановления explorer

В ответе `recover-explorer-result` поля `request`, `launch` и `result` содержат прочитанные артефакты. Поле `status` сообщает статус результата. Пока результат не получен, CLI возвращает `incomplete` и `result: null`.

При недоступных или несогласованных свидетельствах статус равен `unavailable`. Причину читайте в `reason`. См. [формат запроса](requests/recover.md).

[Все форматы SDD CLI](../../formats.md).
