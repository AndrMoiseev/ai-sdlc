# Запрос apply

`sdd apply --request FILE` принимает JSON в UTF-8. Поле `operation` выбирает действие, `args` содержит именованные аргументы. Большинству операций нужен `directory` — **каталог уже созданного исполнения**, например `C:/work/example/sdd/changes/add-export/execution`. Запускайте `validate` и `initialize` из корня проекта. Дальнейшие операции получают исходный проект из сохранённого состояния исполнения.

По полю `operation` выберите [формат аргументов](../../formats.md#запросы-операций-apply). Например, [read](operations/read.md) читает сохранённое исполнение, а [event](operations/event.md) записывает событие.

[Ответ CLI](response.md).

[Все форматы SDD CLI](../../formats.md).
