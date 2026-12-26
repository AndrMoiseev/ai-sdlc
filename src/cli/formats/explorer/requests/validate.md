# Запрос skill shared validate-explorer-assignment

Команда `sdd skill shared validate-explorer-assignment --request FILE` читает один JSON-объект. Поля файла приведены ниже.

`assignment`, `capabilities`.

См. [поля поручения](../assignment.md) и [свидетельства возможностей](../capabilities.md).

В stdout `ready` сообщает, можно ли запускать поручение. `required` перечисляет необходимые возможности, `unavailable` — недоступные.

[Все форматы SDD CLI](../../../formats.md).
