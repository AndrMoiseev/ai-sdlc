# Запрос skill setup plan-roles

В запросе `sdd skill setup plan-roles --request FILE` укажите `inspection_file`
(абсолютный путь или путь от файла запроса), `inspection_sha256` из ответа
инспекции и `agents`. Вместо ссылки и хэша можно передать полный снимок
в `inspection`.

В `agents` включите только изменяемые [профили](settings.md). Для каждого явно
выберите `scope` со значением `user` или `project`. Уровень по умолчанию доступен
только для чтения. Привязки ролей фиксированы. CLI отклоняет неизвестные имена,
дополнительные поля и решения без уровня.

| Действие | Содержимое | Результат |
|---|---|---|
| `set` | Полный объект `profile` | Закрепляет значение на выбранном уровне |
| `inherit` | Только `scope` и `action` | Снимает явную настройку и возвращает наследование |

В примере пользователь выбирает свой CLI для всех трёх ролей исследователя,
настраивает исполнителя для команды и снимает личную настройку редактора.

```json
{
  "inspection_file": "inspection.json",
  "inspection_sha256": "<sha256 из ответа inspect-roles>",
  "agents": {
    "sdd-explorer": {"scope": "user", "action": "set", "profile": {"cli": "opencode"}},
    "sdd-executor": {"scope": "project", "action": "set", "profile": {"cli": "codex", "model": "gpt-6.1-sol", "effort": "high"}},
    "sdd-editor": {"scope": "user", "action": "inherit"}
  }
}
```

[План записи](plan.md) содержит в `selected_agents` затронутые роли,
уровень правки и ожидаемые значения всех трёх колонок.

[Все форматы SDD CLI](../../formats.md).
