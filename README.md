# Установка SDD CLI и скиллов SDD

Откройте терминал в корне рабочей копии Git, в которую хотите установить SDD. Для нового проекта сначала выполните `git init` в его каталоге. На Linux и macOS (x86-64 или ARM64) запустите от своего пользователя:

```sh
installer=$(mktemp) &&
  curl -fsSL https://raw.githubusercontent.com/AndrMoiseev/ai-sdlc/main/src/cli/internal/release/install.sh -o "$installer" &&
  bash "$installer"
```

Для запуска нужны Bash, Git и curl. Установка работает без `sudo`.

1. Выберите последний стабильный релиз (Enter) или последний релиз с учётом предварительных. Установщик покажет версию каждого варианта.
2. Выберите Codex, Claude Code или оба агента. Для Codex в план входят [проектные хуки SDD](docs/architecture/features/process-log.md#как-подключить-хуки-codex) в `.codex/hooks.json`.
3. Проверьте путь проекта, версию и список изменений. После подтверждения установщик при необходимости установит mise для вашего пользователя. В проекте он настроит uv и APM на `latest`, закрепит версию CLI и установит или обновит `aisdlc-core` из того же релиза.
4. Если установщик обнаружит Herdr App и выбранный релиз содержит моды, он предложит установить их для всех ваших проектов. По умолчанию этот шаг пропускается.
5. Если установщик показал команду для настройки `PATH`, выполните её в терминале. Откройте проект в новой сессии. В Codex проверьте и подтвердите команду `mise exec -- sdd hook codex` через `/hooks`. Запустите `$sdd-setup` в Codex или `/sdd-setup` в Claude Code.

Чтобы сверить установленный комплект без поиска обновлений, выполните из корня проекта
[`preflight`](src/cli/commands.md#preflight). Для Claude Code замените `codex` на `claude`.

```sh
MISE_AUTO_INSTALL=false MISE_EXEC_AUTO_INSTALL=false mise exec -- sdd preflight --target codex
```

Для проверки приложения и модов отдельно вызовите `$sdd-setup только Herdr` или `/sdd-setup только Herdr`. Сначала скилл сверит версию SDD и предложит доступные обновления. После смены версии продолжите в новой сессии. Установить или обновить [моды из проектного CLI](src/cli/commands.md#herdr) можно командой `mise exec -- sdd herdr install`. Из [вкладки спецификации sdd-spec](src/herdr/README.md#просмотр-спецификации) можно задать вопрос о выбранном фрагменте и продолжить обсуждение в чате агента. Для [показа презентации](src/herdr/README.md#запуск-презентации) есть отдельная вкладка.

Если в проекте есть `modules.yaml`, выберите [стек приложения](src/cli/commands.md#modules) в команде. Например, `mise exec -- sdd modules python lint` проверит импорты, а `mise exec -- sdd modules python open` откроет [схему модулей](src/herdr/README.md#схема-модулей). Для Go, Java и Kotlin/JVM укажите соответственно `go`, `java` или `kotlin` вместо `python`. В Herdr можно переходить внутрь модулей и смотреть, кому разрешено обращаться к их API.

В любом проекте можно попросить агента подготовить [интерактивную презентацию](src/cli/commands.md#presentation). Например, «Покажи на карте, как связаны модули доставки, и разбери повторную отправку по шагам. Правила формата прочитай через `mise exec -- sdd presentation --instructions`».

Когда [sdd-spec](docs/architecture/features/specification.md#когда-план-можно-передать) подтвердит готовность плана, в той же рабочей копии можно поручить его [sdd-apply](src/skills/sdd-apply/README.md). Например, «Выполни через sdd-apply весь план изменения `editor`». Агент передаст локальную ветку с коммитами задач и отчёт по критериям приёмки. Решение о слиянии и публикации остаётся за вами.

## Как устроены функции SDD

| Функция | Что можно узнать |
|---|---|
| [Архитектурные модули](docs/architecture/features/modules.md) | Как `modules.yaml` связывает разметку, линтер и схему Herdr? |
| [Архитектурный аудит](docs/architecture/features/architecture-audit.md) | Как из зависимостей JVM и истории Git получают идеи изменения границ? |
| [Подготовка и просмотр спецификации](docs/architecture/features/specification.md) | Как ответ пользователя попадает в документы, журнал и вкладку Herdr? |
| [Журнал процесса и хуки Codex](docs/architecture/features/process-log.md) | Как продолжить интервью в новом чате и собрать статистику нескольких сессий? |
| [Интерактивные презентации](docs/architecture/features/presentations.md) | Кто проверяет слайды и где сохраняются вопросы к ним? |
| [Выполнение плана в sdd-apply](docs/architecture/features/apply.md) | Как проверить результат двух независимых задач в одной ветке и продолжить работу в другом чате? |
| [Выполнение планов прежнего формата в sdd-apply-legacy](docs/architecture/features/execution.md) | Когда задача готова к запуску и что требуется для её приёмки? |
| [Агентские сессии и профили запуска](docs/architecture/features/agent-sessions.md) | Как роль получает профиль и как продолжить прерванное поручение? |
| [Обратная связь из Herdr](docs/architecture/features/feedback.md) | Что попадает в публичное обращение на GitHub и что остаётся на компьютере? |
| [Базовая проверка SDD](docs/architecture/features/preflight.md) | Почему скилл остановился и как сверить версии CLI и пакета? |
| [Установка и обновление SDD](docs/architecture/features/installation.md) | Почему после обновления проекта моды могут использовать другую версию CLI? |
