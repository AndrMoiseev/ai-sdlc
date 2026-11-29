# Запрос explorer save-request

Команда `sdd explorer save-request --request FILE` читает один JSON-объект. Поля файла приведены ниже.

`directory` из результата `create-directory`, `assignment`, непустой `selection` из `resolve-agent`, `capabilities`. Все `outputs` должны находиться внутри выделенного каталога.

На диске появится [пакет поручения](../saved-request.md).

[Все форматы SDD CLI](../../../formats.md).
