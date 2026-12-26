# Доступные возможности — `capabilities`

В `capabilities` сохраните наблюдения `launch`, `read`, `write_artifacts`, а для проверок также `run_command`. Каждая подтверждённая возможность содержит `available: true` и непустой `trace`.

Значение `available` может быть `false` или `null`. В этом случае укажите причину ограничения в `reason`. `validate` возвращает `ready`, `required` и `unavailable`.

[Контракт explorer](../../../skills/sdd-shared/references/explorer.md).

[Все форматы SDD CLI](../../formats.md).
