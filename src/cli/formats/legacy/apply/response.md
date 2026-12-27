# Ответ legacy apply

В stdout CLI возвращает JSON-объект. При успехе `ok` равно `true`, данные операции находятся в `result`. При отклонённом запросе `ok` равно `false`, `code` указывает причину, а `message` содержит объяснение.

При конфликте ревизии перечитайте состояние операцией [read](operations/read.md) перед отправкой следующего события. [Коды выхода legacy apply](../../../commands.md#legacy-apply).

[Все форматы SDD CLI](../../../formats.md).
