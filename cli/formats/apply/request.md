# Запрос apply

`sdd skill apply <command> --request FILE` принимает JSON в UTF-8. Команда выбирает операцию. Передайте её именованные аргументы в JSON-объекте верхнего уровня. Большинству операций нужен `directory` — **каталог уже созданного исполнения**, например `/work/example/sdd/changes/add-export/execution`. Запускайте `validate`, `initialize` и [`initialize-from-spec2`](operations/initialize-from-spec2.md) из корня проекта. Дальнейшие операции получают исходный проект из сохранённого состояния исполнения.

По имени команды выберите [формат аргументов](../../formats.md#запросы-операций-apply). Например, [read](operations/read.md) читает сохранённое исполнение, а [event](operations/event.md) записывает событие.

[Ответ CLI](response.md).

[Все форматы SDD CLI](../../formats.md).
