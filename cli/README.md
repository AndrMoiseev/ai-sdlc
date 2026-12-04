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

Оба способа устанавливают самостоятельный бинарник для выбранной платформы. Скиллы для агентов устанавливаются отдельно через APM.

## Сборка

Из каталога `cli` выполните `go build ./cmd/sdd` с Go 1.22 или новее. Имя бинарника в Windows — `sdd.exe`, в Linux и macOS — `sdd`. Для команд, которые работают с репозиторием или запускают проверки проекта, нужны Git и инструменты, указанные в настройках проекта.

## CI и релизы

Адаптер ArchUnit для `lint kotlin-modules` входит в бинарник через `go:embed`. Чтобы пересобрать его после изменения Java-исходников, из каталога `cli/internal/modules/collector` запустите `sh gradlew jar` или `.\gradlew.bat jar` в Windows. Сборка сверяет SHA-256 библиотек. CI пересобирает JAR из исходников, проверяет его на двух Kotlin/JVM-сборках и включает проверенный JAR во все платформенные архивы.

GitHub Actions собирает CLI при изменениях в `cli/`, `.gitattributes`, лицензии или самом workflow. Сборки запускаются для pull request и при push в `main`. Сборку выбранной ветки можно также запустить вручную через **Actions → SDD CLI → Run workflow**. [Workflow](../.github/workflows/sdd-cli.yml)

| Платформа | Архив релиза |
|---|---|
| Windows x64 | `sdd-windows-amd64.zip` |
| Windows ARM64 | `sdd-windows-arm64.zip` |
| macOS Intel | `sdd-darwin-amd64.tar.gz` |
| macOS Apple Silicon | `sdd-darwin-arm64.tar.gz` |

Каждая сборка запускает `go test ./...`, упаковывает бинарник и лицензию, устанавливает полученный архив через mise и выполняет `sdd skill setup inspect-roles`. Только при отправке релизного тега workflow загружает проверенные архивы в GitHub Actions для публикации в релизе.

Чтобы выпустить CLI через интерфейс GitHub, в разделе **Releases** создайте релиз с новым тегом вида `sdd-vX.Y.Z`, выберите коммит выпуска и нажмите **Publish release**. Создание тега запустит сборку. После проверки коллектора и четырёх платформенных сборок workflow добавит в этот релиз четыре архива, `sdd.mise.toml` и `SHA256SUMS`.

Для предварительного релиза укажите тег `sdd-vX.Y.Z-rc.N` и отметьте **Set as a pre-release**. Нумерация кандидатов начинается с 1. При отправке тега через Git workflow определяет тип выпуска по тегу.

Можно также отправить тег через Git, например `git push origin sdd-v0.1.0`. Если релиза для тега ещё нет, workflow создаст черновик, загрузит файлы и опубликует его.
