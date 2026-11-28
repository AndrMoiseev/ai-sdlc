# sdd

`sdd` — CLI на Go для рабочих команд SDD. `sdd-setup`, `sdd-spec`, `sdd-apply` и `sdd-architect` используют проектную версию через `mise exec -- sdd` из корня проекта. Для запуска из другого каталога укажите корень через `mise -C "<проект>" exec -- sdd`.

## Установка через mise

Для установки последней стабильной версии CLI выполните эти команды из каталога проекта. Проверено с mise 2026.11.8.

```sh
mise use 'github:AndrMoiseev/ai-sdlc[version_prefix=sdd-v]@latest'
mise exec -- sdd --help
```

Команда `mise exec -- sdd version` выводит версию установленного CLI одной строкой. Для тега `sdd-v0.5.0-rc.1` она выведет `0.5.0-rc.1`, а при обычной сборке из исходников — `dev`.

Чтобы попробовать предварительный релиз, возьмите точный номер из GitHub Releases и подставьте его вместо `0.5.0-rc.1`.

```sh
mise use 'github:AndrMoiseev/ai-sdlc[version_prefix=sdd-v,prerelease=true]@0.5.0-rc.1'
```

Для фиксации версии и проверки SHA-256 скачайте `sdd.mise.toml` из выбранного релиза. Сохраните его как `mise.toml` в новом проекте или перенесите таблицу `[tools."github:AndrMoiseev/ai-sdlc"]` в существующую конфигурацию. Затем выполните `mise install`. При обновлении замените таблицу целиком, чтобы обновить версию и контрольные суммы вместе. [Релизы CLI](https://github.com/AndrMoiseev/ai-sdlc/releases) · [GitHub-бэкенд mise](https://mise.jdx.dev/dev-tools/backends/github.html)

Оба способа устанавливают самостоятельный бинарник для выбранной платформы. Скиллы для агентов устанавливаются отдельно через APM.

## Независимые сессии Codex

Для независимого explorer в архитектурном аудите доступны команды
`sdd setup session` и `sdd session`. Первую запускает мастер настройки проекта,
вторая управляет отдельным Codex CLI через локальный сервер Herdr TUI.
[Настройка](../skills/sdd-setup/references/api.md#независимая-сессия-codex) ·
[Запуск и возврат результата](../skills/sdd-architect/references/agent-session.md)

## Сборка

Из каталога `cli` выполните `go build ./cmd/sdd` с Go 1.22 или новее. Имя бинарника в Windows — `sdd.exe`, в Linux и macOS — `sdd`. Для команд, которые работают с репозиторием или запускают проверки проекта, нужны Git и инструменты, указанные в настройках проекта.

## CI и релизы

GitHub Actions собирает CLI при изменениях в `cli/`, `.gitattributes`, лицензии или самом workflow. Сборки запускаются для pull request и при push в `main`. Сборку выбранной ветки можно также запустить вручную через **Actions → SDD CLI → Run workflow**. [Workflow](../.github/workflows/sdd-cli.yml)

| Платформа | Архив релиза |
|---|---|
| Windows x64 | `sdd-windows-amd64.zip` |
| Windows ARM64 | `sdd-windows-arm64.zip` |
| macOS Intel | `sdd-darwin-amd64.tar.gz` |
| macOS Apple Silicon | `sdd-darwin-arm64.tar.gz` |

Каждая сборка запускает `go test ./...`, упаковывает бинарник и лицензию, устанавливает полученный архив через mise и выполняет `sdd setup inspect`. Только при отправке релизного тега workflow загружает проверенные архивы в GitHub Actions для публикации в релизе.

Чтобы выпустить CLI через интерфейс GitHub, в разделе **Releases** создайте релиз с новым тегом вида `sdd-vX.Y.Z`, выберите коммит выпуска и нажмите **Publish release**. Создание тега запустит сборку. Когда пройдут все четыре задания, workflow добавит в этот релиз четыре архива, `sdd.mise.toml` и `SHA256SUMS`.

Для предварительного релиза укажите тег `sdd-vX.Y.Z-rc.N` и отметьте **Set as a pre-release**. Нумерация кандидатов начинается с 1. При отправке тега через Git workflow определяет тип выпуска по тегу.

Можно также отправить тег через Git, например `git push origin sdd-v0.1.0`. Если релиза для тега ещё нет, workflow создаст черновик, загрузит файлы и опубликует его.

## Команды

Столбец Python указывает путь внутри [эталонной версии в Git](https://github.com/AndrMoiseev/ai-sdlc/tree/89b40724dfaa44259dcf64781f30493b42b52191/skills). Сравнительные тесты извлекают её отдельно.

| Команда CLI | Эталон Python | Назначение |
|---|---|---|
| `sdd setup <команда>` | `sdd-setup/scripts/setup.py` | Маршрут настройки, инструменты проекта, настройка ролей через `inspect`, `plan` и `apply` |
| `sdd architect metrics <команда>` | `sdd-architect/scripts/metrics.py` | Сбор метрик, свидетельства, ранжирование и статус аудита |
| `sdd architect audit-state <команда>` | `sdd-architect/scripts/audit_state.py` | Чтение, запись и проверка состояния аудита |
| `sdd check` | `sdd-spec/scripts/check.py` | Документы, граф задач и согласование изменения или рефакторинга |
| `sdd resolve-agent` | `sdd-spec/scripts/resolve_agent.py` | Выбор исполнителя и параметров модели |
| `sdd simplicity` | `sdd-spec/scripts/simplicity.py` | Профиль проверки простоты для указанной модели |
| `sdd explorer validate --request <файл>` | `sdd_shared.explorer.check_capabilities` | Проверка сохранённых `assignment` и `capabilities` перед запуском роли. Код 0 означает готовность, 1 — недоступные возможности, 2 — ошибку запроса. |
| `sdd explorer create-directory\|save-request\|save-artifact\|save-result\|recover --request FILE` | `sdd-spec/scripts/explorer.py` | Временный каталог, создание артефактов без перезаписи, проверка результата и восстановление по SHA-256, basis и launch. Поля запросов приведены в [инструкции explorer](../skills/sdd-spec/references/explorer.md). |
| `sdd checkpoint <команда>` | `sdd-shared/scripts/checkpoint.py` | Операции Git `inspect`, `initialize`, `accept` и `create` |
| `sdd apply --request <файл>` | `sdd-apply/scripts/execute.py` | 14 операций исполнения, включая `event` с 29 типами событий |

`setup inspect` записывает версию правил настройки ролей CLI в `evidence.role_contract_version`. Перед планированием и применением CLI повторно проверяет эту версию, настройки проекта, каталог агентов и профили по умолчанию. Если инспекция или план созданы версией CLI, которая требовала `sdd-shared`, заново выполните `setup inspect` и `setup plan`. При вызове `setup inspect` уберите прежние флаги `--sdd-shared` и `--sdd-spec`.

Примеры для PowerShell

```powershell
.\sdd.exe setup --help
.\sdd.exe check --project-root C:\work\example --change sample-change --stage plan
.\sdd.exe checkpoint inspect --project-root C:\work\example --change sample-change --work-kind change
.\sdd.exe apply --help-operation
.\sdd.exe apply --help-event transfer
.\sdd.exe apply --request C:\work\requests\read.json
```

Перед регистрацией explorer запросите основание через `sdd apply --request <файл>`. Для исследования всего исполнения запрос имеет вид `{"operation":"explorer_basis","args":{"directory":"<execution>","kind":"research","task_id":null}}`. Для проверки передайте `kind: checks`, ID задачи и `stage`. Используйте `result` как `assignment.basis`.

Файл запроса для чтения состояния имеет вид `{"operation":"read","args":{"directory":"C:/work/example/sdd/changes/sample-change/execution"}}`. Для `check` код 0 означает успешную структурную проверку, 1 — ошибку структуры, 2 — ошибку входных данных. Состояние согласования команда возвращает отдельно в `approval_status`.

## Сравнение с Python

Из корня репозитория, настроив uv по правилам проекта, запустите наборы последовательно. Нужны системный Python 3.11 или новее, uv, Go и Git. Для сравнения используется зафиксированный коммит Python. Каждый запуск извлекает его во внешний временный каталог и собирает текущую версию Go. [Правила окружения](../AGENTS.md) · [Реестр сценариев и эталонный коммит](../sdd/changes/sdd-cli/scenarios.md)

В сценариях настройки ролей Python использует извлечённый `sdd-shared`, а CLI запускается отдельно. Тесты проверяют хэш Python-модуля и версию контракта CLI для каждой реализации, затем сравнивают роли, профили, изменения файлов и результат применения плана.

```powershell
$python = uv python find --system --no-managed-python '>=3.11'
$tmp = [IO.Directory]::CreateDirectory((Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString('N')))).FullName
& $python -B (Resolve-Path cli/tests/spec.py) spec --basetemp $tmp
& $python -B (Resolve-Path cli/tests/spec.py) checkpoint --basetemp $tmp
& $python -B (Resolve-Path cli/tests/setup.py) --basetemp $tmp
& $python -B (Resolve-Path cli/tests/architect.py) --basetemp $tmp
& $python -B (Resolve-Path cli/tests/apply.py) --basetemp $tmp
```

Запускатели сверяют код выхода, потоки вывода и эффекты команды. Проверки Git читают реальные refs, деревья, индекс и патчи. Проверки исполнения дополнительно читают объекты по сохранённым SHA-256, запускают команды фикстуры и обращаются к локальному HTTP-серверу. Номера портов, UUID и время сопоставляются по формату и связям с другими результатами. Входы о действиях ролей моделируются записями протокола. Путь к рабочему каталогу печатается для разбора расхождений.
