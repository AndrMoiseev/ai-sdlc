# Запрос legacy apply resolve-agent

Передайте `directory` выполнения и `kind` (`executor`, `explorer` или `reviewer`). Поля `parent_model` и `parent_effort` передают наблюдаемые значения для наследования. SDD CLI определяет [профиль по роли](../../../setup/settings.md) и ищет его параметры в настройках пользователя, затем в исходном проекте и далее во встроенных значениях. Сохраните результат как `agent_selection` при регистрации с `host: herdr`.

[Все форматы SDD CLI](../../../../formats.md).
