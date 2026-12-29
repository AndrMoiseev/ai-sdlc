# Результат инспекции — `inspection.json`

`sdd skill setup inspect-roles --output FILE` сохраняет снимок проекта, обоих
файлов настроек и версии правил. В `roles` каждой роли соответствует фиксированное
имя [профиля запуска](settings.md). Профиль встречается в `agents` ровно один раз.

Каждая строка `agents` в снимке и сводке содержит три эффективных значения.
В примере пользователь наследует явно выбранный в проекте CLI.

```json
{
  "sdd-explorer": {
    "user": {"cli": "opencode", "explicit": false, "source": "project"},
    "project": {"cli": "opencode", "explicit": true, "source": "project"},
    "default": {"cli": "codex", "model": null, "effort": null, "explicit": true, "source": "default"}
  }
}
```

Поле `source` указывает исходный уровень, а `explicit` показывает, задан ли профиль
здесь явно. Колонка `user` определяет следующий запуск. Когда оба файла не задают
этот профиль, `source` во всех колонках равен `default`.

Массив `reconfigure_profiles` перечисляет уровни с неверным форматом профилей.
В `evidence.settings.user` и `evidence.settings.project` сохраняются пути и SHA-256
файлов. При отсутствии файла хэш равен `null`.

Группа `apply` в снимке и `summary.apply` в ответе показывают действующие
[лимиты выполнения плана](settings.md#лимиты-выполнения-плана). Здесь
лимит циклов унаследован, а таймаут задан в проекте.

```json
{
  "apply": {
    "max_cycles": {"value": 3, "source": "default"},
    "timeout_minutes": {"value": 45, "source": "project"}
  }
}
```

При ошибке `apply.error` содержит имя поля и причину. Ошибочное значение
в сводке отсутствует. Ошибка в `apply` не добавляет проект в `reconfigure_profiles`.

Передайте путь к файлу и SHA-256 из [ответа инспекции](response.md) в
[запрос планирования](plan-request.md).

[Все форматы SDD CLI](../../formats.md).
