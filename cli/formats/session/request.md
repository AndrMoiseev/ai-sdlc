# Поручение независимой сессии — `request.json`

`skill architect open-session`, `send-assignment` и `read-session-result` читают `memory/tech-debt/audits/<report>/assignments/<id>/request.json` исходного проекта. Укажите `role: "sdd-spec.explorer"`, имя каталога `report` и фазу `phase`. В `assignment` поместите область работы, основание, границы чтения и записи и лимиты. На верхнем уровне укажите `objective`, `constraints`, `instructions` с путями к инструкциям и `expected_result`. В `assignment.outputs` включите собственный `assignments/<id>/result.json`. Относительные выходные пути отсчитываются от каталога аудита. [Поля поручения аудита](../../../skills/sdd-architect/references/orchestration.md#save-the-request-before-dispatch).

[Все форматы SDD CLI](../../formats.md).
