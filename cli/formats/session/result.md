# Результат независимой сессии — `result.json`

Публикуется в `assignments/<id>/result.json`. Идентичность (`assignment_id`, `report`, `phase`, `role`, `scope` и для explorer `kind`) сверяется с [поручением](request.md). `basis` фиксирует исходное основание, `observed_basis` — фактически изученные материалы.

Укажите `status` (`completed`, `partial` или `blocked`), `completed`, `artifacts`, `findings`, `inspected_scope`, `limitations`, `remaining`, `launch` и `writing_stopped`. Для исследования приложите ответ с источниками, для проверок — исходы и ссылки на логи. В режиме `read-only` оркестратор записывает полный ответ во временный файл и передаёт его команде `skill architect read-session-result` для публикации.

[Контракт независимой сессии](../../../skills/sdd-architect/references/agent-session.md).

[Все форматы SDD CLI](../../formats.md).
