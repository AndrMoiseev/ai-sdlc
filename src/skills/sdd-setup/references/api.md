# Команды SDD CLI

Запускай `mise exec -- sdd skill setup <command>` из корня проекта.
CLI возвращает `{"ok":true,"result":...}` либо `{"ok":false,"code":"sdd_setup","message":...}`
с ненулевым кодом выхода при ошибке. JSON читается как UTF-8, включая BOM.

Для `audit-project`, `inspect-typespec`, `check-detekt`, `inspect-roles` и
`plan-roles` используй `--output <new-file.json>`. CLI сохраняет полный
результат без оболочки. В stdout получишь `result.output_file`, `sha256` файла
и `summary` для обсуждения. Создай рабочий каталог заранее, вне проекта и
коллекций скиллов. CLI отклоняет существующие файлы и перенаправленные пути.
При повторном чтении/планировании выбирай новое имя файла.
Без `--output` stdout содержит полный `result`.

Открывай описание только нужной операции.

- [Чтение, планирование и запись профилей и лимитов](roles.md).
- [Отметки ktlint и detekt](progress.md).
- [Проверка отдельного шага JVM](check-jvm-step.md) или [полный аудит](audit-project.md).
- [Проверка TypeSpec](typespec.md#inspect-typespec) и [сверка detekt](detekt.md#check-detekt).
