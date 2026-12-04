# Настройки проекта — `.sdd/settings.json`

`.sdd/settings.json` хранит проектные назначения ролей и настройки архитектурного аудита. Поле `schema_version` равно `1`. Роли обновляются через [план записи настроек](plan.md). `sdd skill setup set-collection-scope` сохраняет в `architect.collection` содержимое поля `scope` из проверенного запроса. Независимую сессию настраивает `sdd skill setup configure-session`.

[JSON Schema настроек](../../../skills/sdd-shared/schemas/settings.schema.json) · [Контракт настройки проекта](../../../skills/sdd-setup/references/api.md).

В `subagents.roles` ключом служит роль SDD, а значением — имя выбранного агента. В `agent_session` обязательны `adapter: "herdr"` и `sandbox`. Пример назначения одной роли:

```json
{
  "schema_version": 1,
  "subagents": {"roles": {"sdd-spec.explorer": "explorer"}}
}
```

[Все форматы SDD CLI](../../formats.md).
