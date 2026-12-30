# check-jvm-step

Выполняй `mise exec -- sdd skill setup` с аргументами нужного шага
для каждой соответствующей сборки. Укажи `--build-root` относительно корня
проекта и передай те же наблюдения, что и для [полного аудита](audit-project.md).

```text
check-jvm-step jdk --jdk temurin-21
check-jvm-step gradle --build-root backend
check-jvm-step junit6 --observation 6.0.0 "<задача и результат>"
check-jvm-step jacoco --jacoco-module :app --jacoco-module :core --jacoco :app satisfied "<тесты и классы приложения в XML>" --jacoco :core failed "<классы библиотеки отсутствуют в том же XML>"
check-jvm-step archunit --observation missing "<граф тестовых зависимостей>"
```

Команда возвращает строку требования со `status`. После исправления повтори
проверку этого шага. Для готовности требуется `satisfied` во всех областях.
