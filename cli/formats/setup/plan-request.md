# Запрос skill setup plan-roles

В JSON-файле для `sdd skill setup plan-roles --request FILE` задайте `inspection_file` (абсолютный путь либо путь от файла запроса), `inspection_sha256` из ответа `inspect`, `roles` и `agents`. Вместо ссылки и хэша CLI также принимает полный объект в `inspection`. Выберите одну форму.

В `roles` запишите решение для **каждой** роли инспекции, в `agents` — решения по `model` и `effort` для каждого выбранного имени. Ниже показан **фрагмент** для одной роли. Заполните остальные записи по своей инспекции. `keep` сохраняет существующее значение, `default` выбирает пресет, `set` задаёт значение явно. `set` с `value: null` снимает явное поле модели или effort в профиле.

```json
{
  "inspection_file": "inspection.json",
  "inspection_sha256": "<sha256 из ответа inspect>",
  "roles": {
    "sdd-spec.explorer": {"action": "set", "value": "explorer"}
  },
  "agents": {
    "explorer": {
      "model": {"action": "default"},
      "effort": {"action": "set", "value": "high"}
    }
  }
}
```

Исходные роли берутся из [инспекции](inspection.md). Результат операции — [план записи](plan.md).

[Все форматы SDD CLI](../../formats.md).
