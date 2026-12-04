# Запрос настройки независимой сессии

`skill setup configure-session` возвращает `result.agent_session`. Скопируйте значение целиком в `previous` запроса обновления. Пример первого включения при пустой настройке приведён ниже.

```json
{
  "previous": null,
  "selection": {"adapter": "herdr", "sandbox": "workspace-write", "effort": "high"}
}
```

`sandbox` принимает `read-only` или `workspace-write`. Поля `model` и `effort` необязательны. При их отсутствии действует выбор Codex. Для отключения передайте `selection: null` и прочитанное прежнее значение. Если оно изменилось с момента чтения, повторите чтение. [Описание профиля сессии](../../../skills/sdd-setup/references/api.md#независимая-сессия-codex).

[Все форматы SDD CLI](../../formats.md).
