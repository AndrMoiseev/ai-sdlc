# Запрос skill setup plan-roles

В JSON-файле для `sdd skill setup plan-roles --request FILE` задайте `inspection_file` (абсолютный путь либо путь от файла запроса), `inspection_sha256` из ответа `inspect-roles` и `agents`. Вместо ссылки и хэша можно передать полный снимок в `inspection`.

В `agents` укажите `cli` для каждого профиля из [инспекции](inspection.md). Имена профилей фиксированы. CLI отклоняет запрос с полем `roles`, пропущенными или лишними профилями. Для `codex` добавьте решения по `model` и `effort`. Для другого CLI достаточно записи вида `{"cli":"opencode"}`. Необязательное поле `args` задаёт полный список аргументов, например `["chat","--label","code review"]`. Чтобы сохранить текущие аргументы, перенесите их из инспекции. Пропущенное поле и `[]` означают запуск без аргументов.

В примере обе роли исследователя запускают `opencode`. Для полей Codex `keep` сохраняет существующее значение, `default` выбирает пресет профиля, `set` задаёт значение явно. `set` с `value: null` снимает явное поле модели или effort в профиле.

```json
{
  "inspection_file": "inspection.json",
  "inspection_sha256": "<sha256 из ответа inspect-roles>",
  "agents": {
    "sdd-architect": {"cli": "codex", "model": {"action": "default"}, "effort": {"action": "default"}},
    "sdd-explorer": {"cli": "opencode"},
    "sdd-spec-reviewer": {"cli": "codex", "model": {"action": "default"}, "effort": {"action": "default"}},
    "sdd-editor": {"cli": "codex", "model": {"action": "default"}, "effort": {"action": "default"}},
    "sdd-executor": {"cli": "codex", "model": {"action": "default"}, "effort": {"action": "set", "value": "high"}},
    "sdd-reviewer": {"cli": "codex", "model": {"action": "default"}, "effort": {"action": "default"}}
  }
}
```

В [плане записи](plan.md) поле `selected_agents` показывает параметры каждого профиля и роли, на которые они распространяются.

[Все форматы SDD CLI](../../formats.md).
