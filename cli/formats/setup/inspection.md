# Результат инспекции — `inspection.json`

`sdd skill setup inspect-roles --output FILE` сохраняет снимок проекта, хоста, [профилей запуска](settings.md) и версии правил. Словарь `roles` показывает фиксированное имя профиля для каждой роли. Например, `roles["sdd-apply.explorer"]` равно `sdd-explorer`.

В `agents` каждый профиль представлен один раз. Запись содержит текущий `cli`, заданные аргументы `args`, сведения об определении Codex в `codex` и пресет модели и effort в `profile_default`.

При несоответствии формата `.sdd/settings.json` снимок и сводка содержат `reconfigure_profiles: true`. В этом случае `agents` показывает значения по умолчанию для всех профилей. В `evidence.settings` сохраняется хэш исходного файла для проверки перед записью.

Передайте путь к файлу и SHA-256 из [ответа inspect](response.md) в [запрос планирования](plan-request.md).

[Все форматы SDD CLI](../../formats.md).
