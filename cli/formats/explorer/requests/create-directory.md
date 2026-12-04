# Запрос skill spec create-explorer-directory

Команда `sdd skill spec create-explorer-directory --request FILE` читает один JSON-объект. Поля файла приведены ниже.

`excluded_roots` — непустой массив абсолютных путей исключённых каталогов, в том числе проекта и коллекций скиллов.

Полученный путь передают в [save-request](save-request.md) и другие операции сохранения.

[Все форматы SDD CLI](../../../formats.md).
