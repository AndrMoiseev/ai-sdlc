# Запрос настройки независимой сессии

`skill setup configure-session` возвращает `result.agent_session`. Скопируйте значение целиком в `previous` запроса обновления. Пример первого включения при пустой настройке приведён ниже.

```json
{
  "previous": null,
  "selection": {"adapter": "hc", "sandbox": "approve-for-me", "effort": "high"}
}
```

Поле `sandbox` обязательно. Допустимые значения — `read-only`, `workspace-write`, `approve-for-me` и `danger-full-access`. Выберите `approve-for-me` для записи в проект и автоматической оценки запросов на расширение прав, в том числе для сетевых команд. В режиме `danger-full-access` команды Codex выполняются без песочницы с файловыми и сетевыми правами процесса Herdr.

Поля `model` и `effort` необязательны. При их отсутствии действует выбор Codex. Для отключения сессии передайте `selection: null` и прочитанное прежнее значение. Если оно изменилось с момента чтения, повторите чтение. [Описание профиля сессии](../../../skills/sdd-setup/references/api.md#независимая-сессия-codex).

[Все форматы SDD CLI](../../formats.md).
