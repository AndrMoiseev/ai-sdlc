# sdd

[Справка по командам SDD CLI](commands.md)

## Установка через mise

Для установки последней стабильной версии CLI выполните команду из каталога проекта. Проверено с mise 2026.11.8.

```sh
mise use 'github:AndrMoiseev/ai-sdlc[version_prefix=sdd-v]@latest'
```

Чтобы попробовать предварительный релиз, возьмите точный номер из GitHub Releases и подставьте его вместо `0.5.0-rc.1`.

```sh
mise use 'github:AndrMoiseev/ai-sdlc[version_prefix=sdd-v,prerelease=true]@0.5.0-rc.1'
```

Для фиксации версии и проверки SHA-256 скачайте `sdd.mise.toml` из выбранного релиза. Сохраните его как `mise.toml` в новом проекте или перенесите таблицу `[tools."github:AndrMoiseev/ai-sdlc"]` в существующую конфигурацию. Затем выполните `mise install`. При обновлении замените таблицу целиком, чтобы обновить версию и контрольные суммы вместе. [Релизы CLI](https://github.com/AndrMoiseev/ai-sdlc/releases) · [GitHub-бэкенд mise](https://mise.jdx.dev/dev-tools/backends/github.html)

CLI и скиллы SDD выпускаются вместе. Для работы в проекте используйте
[установщик SDD](../../README.md), который разворачивает встроенные скиллы из выбранного CLI.
После ручной установки CLI выполните из корня проекта
`mise exec -- sdd release install-skills`. Для Claude Code нужна также
ссылка `.claude/skills` → `../.agents/skills`.
Команда [`preflight`](commands.md#preflight) сверяет установку для выбранного агента.

Для подключения [хуков Codex](commands.md#hook) из установленного CLI выполните в корне проекта `mise exec -- sdd hook install codex` и проверьте команды через `/hooks` в Codex. Шаблон встроен в бинарник. При установке SDD через `install.sh` для Codex этот шаг записи выполняет сам установщик.

Бинарник также содержит [моды Herdr](commands.md#herdr) с версией SDD. Для первой установки и последующих обновлений выполните `mise exec -- sdd herdr install`. Для проверки состояния используйте `mise exec -- sdd herdr status`.

## Сборка

Для сборки нужен Go 1.22 или новее. Каталоги `src/cli/` и [`src/herdr/`](../herdr/) должны находиться рядом. Из каталога `src/cli` выполните `go build ./cmd/sdd`. На Linux и macOS команда создаёт бинарник `sdd`. Для команд, которые работают с репозиторием или запускают проверки проекта, нужны Git и инструменты, указанные в настройках проекта.

Обычная сборка `dev` читает [исходники из рабочей копии](../../docs/architecture/features/installation.md#работа-над-самим-sdd).
Для релиза CI из корня чистой рабочей копии запускает
[сборку скиллов](cmd/pack-skills/main.go) и включает её результат в бинарник
с тегом сборки `sdd_bundle`. Скомпилировать тот же комплект можно без APM.

```sh
go -C src/cli run -mod=readonly ./cmd/pack-skills > src/cli/internal/release/skills.zip &&
  go -C src/cli build -mod=readonly -tags=sdd_bundle -trimpath -ldflags "-X main.version=$version" -o "$output" ./cmd/sdd
```

Задайте `version` без префикса `sdd-v` и укажите путь к бинарнику в `output`.
Файл `skills.zip` временный, Git его игнорирует. Перед каждой сборкой
создавайте его заново. [Как обновлять внешние зависимости](../../docs/architecture/features/installation.md#обновление-внешних-зависимостей).

## Границы модулей CLI

Из каталога `src/cli` выполните `mise exec -- sdd modules go lint`.
Команда сверит прямые импорты с [разрешениями CLI](modules.yaml).
Для просмотра схемы выполните `mise exec -- sdd modules go open`.
[Правила и параметры проверки](commands.md#modules-go-lint).

## CI и релизы

Сборщик [импортов Python](internal/modules/python_imports.py) встроен в CLI.
Для его проверки из корня репозитория нужны uv и системный Python 3.10 или новее.
CI запускает этот тест на Linux.

```sh
mise exec -- go -C src/cli test -mod=readonly -tags=integration -count=1 -run '^TestPythonModuleLint$' ./internal/modules
mise exec -- sdd modules python lint --file docs/examples/modules/python-shop/modules.yaml
```

Команды `modules java lint` и `modules kotlin lint` используют общий адаптер ArchUnit. Он входит в бинарник через `go:embed`. Чтобы пересобрать его после изменения Java-исходников, из каталога `src/cli/internal/modules/collector` запустите `sh gradlew jar`. Сборка сверяет SHA-256 библиотек. CI пересобирает JAR из исходников, проверяет его на проекте Java и смешанной сборке Kotlin/JVM с Java и включает проверенный JAR во все платформенные архивы.

Локальный [Go-модуль Herdr](../herdr/assets.go) встраивает [исходники модов](../herdr/mods/) и загрузчик презентаций в бинарник через `go:embed`. За состав комплекта, версии и установку отвечает [CLI](internal/herdr/). Перед сборкой CI проверяет [обратную совместимость с последним стабильным релизом](../herdr/README.md#обратная-совместимость).

[GitHub Actions](../../.github/workflows/sdd-cli.yml) собирает CLI для всех pull request и при каждом push в `main`, независимо от того, какие файлы изменились. Сборку выбранной ветки можно также запустить вручную через **Actions → SDD CLI → Run workflow**.

Для слияния в `main` обязательна проверка `SDD CLI checks`. Она проходит, только если успешно завершились проверки Herdr и коллектора ArchUnit, а также сборки на всех четырёх платформах. Если GitHub отменил задание из-за нехватки раннеров, в разделе **Actions** откройте запуск и выберите **Re-run failed jobs**.

| Платформа | Архив релиза |
|---|---|
| Linux x86-64 (Ubuntu 24.04 LTS) | `sdd-linux-amd64.tar.gz` |
| Linux ARM64 (Ubuntu 24.04 LTS) | `sdd-linux-arm64.tar.gz` |
| macOS Intel | `sdd-darwin-amd64.tar.gz` |
| macOS Apple Silicon | `sdd-darwin-arm64.tar.gz` |

Каждая сборка запускает `go test ./...`, упаковывает бинарник и лицензию, устанавливает полученный архив через mise и выполняет `sdd skill setup inspect-roles`. Во временном проекте она устанавливает скиллы из CLI, проверяет маркеры и сравнивает файлы с рабочей копией. Во временном каталоге Herdr она устанавливает моды из архива, проверяет версии и точное совпадение файлов с исходниками, затем удаляет комплект. Только при отправке релизного тега workflow загружает проверенные архивы в GitHub Actions для публикации в релизе.

Чтобы выпустить CLI через интерфейс GitHub, в разделе **Releases** создайте релиз с новым тегом вида `sdd-vX.Y.Z`, выберите коммит выпуска и нажмите **Publish release**. Создание тега запустит сборку. После проверки коллектора и сборок Linux и macOS workflow добавит в релиз семь файлов. В `SHA256SUMS` записаны контрольные суммы остальных шести файлов — четырёх архивов, конфигурации `sdd.mise.toml` и установщика `install.sh`.

Для предварительного релиза укажите тег `sdd-vX.Y.Z-rc.N` и отметьте **Set as a pre-release**. Нумерация кандидатов начинается с 1. При отправке тега через Git workflow определяет тип выпуска по тегу.

Можно также отправить тег через Git, например `git push origin sdd-v0.1.0`. Если релиза для тега ещё нет, workflow создаст черновик, загрузит файлы и опубликует его.
