# Файлы и форматы SDD CLI

На этой странице собраны данные, которые нужно подготовить перед вызовом команды или извлечь из ответа. [Синтаксис команд и коды выхода](commands.md).

## Модули приложения

`sdd modules lint` читает один `modules.yaml` из корня приложения. Например, продажи могут зависеть от публичного API каталога.

```yaml
basePackage: com.acme.shop
compositionRoot: bootstrap
modules:
  catalog: {exports: [api]}
  sales: {allowedDependencies: [catalog]}
```

В этом примере `sales → catalog.api` разрешена, а ссылка на `catalog.internal` выдаёт `TARGET_NOT_EXPORTED`. Цели за пределами импортированных классов приложения, включая внешние библиотеки, лежат за пределами проверки. При встраивании Kotlin-функций вызов может попасть в класс потребителя, а чтение `const val` может исчезнуть из байткода. Координаты в исходнике берутся из отладочной информации JVM. [Правила вложенности, экспорта, точек сборки и постепенного внедрения](../docs/decisions/adr/0003-declarative-module-boundaries.md)

В JSON поле `status` принимает `passed`, `violations` или `incomplete`. В `statistics` указаны число проверенных классов (`classes`), число классов вне объявленных модулей и пакета запуска (`uncoveredClasses`) и число прямых ссылок между проверенными классами (`dependencies`). В `diagnostics` у каждой записи есть `ruleId` и объяснение. Нарушение границы также содержит исходный и целевой JVM-классы, место обращения и связанные позиции в YAML (`relatedLocations` с номерами строк и JSON Pointer). [Флаги и коды выхода](commands.md#modules-lint)

## Настройка проекта

`setup` читает JSON в UTF-8, допускается BOM. При успехе в stdout приходит объект с `ok: true` и `result`, при ошибке операции — `ok: false`, `code: "sdd_setup"` и `message`. У команд с `--output` в `result` приходят `output_file`, `sha256` и `summary`. На диске лежит полный результат без внешней оболочки. Именно этот файл нужен для следующего шага.

### Инспекция, решения и план записи

1. Получите `inspection.json` через `setup inspect --output`. В нём сохранены проект, хост, роли, определения агентов, пресеты и сведения о версии правил. Для Claude Code файл `--available-agents` содержит JSON-массив имён, например `["general-purpose", "reviewer"]`. Подставляйте имена, фактически доступные в хосте.
2. В запросе для `setup plan` задайте `inspection_file` (абсолютный путь либо путь от файла запроса), `inspection_sha256` из ответа `inspect`, `roles` и `agents`. Вместо ссылки и хэша CLI также принимает полный объект в `inspection`. Выберите одну форму.
3. В `roles` запишите решение для **каждой** роли инспекции, в `agents` — решения по `model` и `effort` для каждого выбранного имени. Ниже показан **фрагмент** для одной роли. Заполните остальные записи по своей инспекции. `keep` сохраняет существующее значение, `default` выбирает пресет, `set` задаёт значение явно. `set` с `value: null` снимает назначение или явное поле профиля.

```json
{
  "inspection_file": "inspection.json",
  "inspection_sha256": "<sha256 из ответа inspect>",
  "roles": {
    "sdd-spec.explorer": {"action": "set", "value": "explorer"}
  },
  "agents": {
    "explorer": {
      "model": {"action": "default"},
      "effort": {"action": "set", "value": "high"}
    }
  }
}
```

`setup plan --output` сохраняет полный план с исходными и новыми текстами, хэшами и `plan_id`. Для `setup apply --plan` передайте этот файл целиком. Проектные назначения хранятся в `.sdd/settings.json`, версия схемы — 1. [Схема настроек](../skills/sdd-shared/schemas/settings.schema.json) · [Решения по ролям и проверка актуальности](../skills/sdd-setup/references/api.md).

### Настройка независимой сессии

`setup session` возвращает `result.agent_session`. Скопируйте значение целиком в `previous` запроса обновления. Например, первое включение при пустой настройке:

```json
{
  "previous": null,
  "selection": {"adapter": "herdr", "sandbox": "workspace-write", "effort": "high"}
}
```

`sandbox` принимает `read-only` или `workspace-write`. Поля `model` и `effort` необязательны. При их отсутствии действует выбор Codex. Для отключения передайте `selection: null` и прочитанное прежнее значение. Если оно изменилось с момента чтения, повторите чтение. [Описание профиля сессии](../skills/sdd-setup/references/api.md#независимая-сессия-codex).

## Документы и контрольные точки

`check` читает нормативный комплект из каталога работы. Для изменения в него входят proposal, спецификации и дизайн, для плана также задачи. У рефакторинга свои записи цели, критериев приёмки и итоговой проверки. Результат — JSON-отчёт версии 2. Для разбора структурной ошибки используйте `errors[].code`, `path`, `element_id` и `message`. Согласование отражается в `approval_status`. [Формат документов](../skills/sdd-shared/references/document-format.md) · [Формат рефакторинга](../skills/sdd-shared/references/document-format-refactoring.md) · [JSON Schema рефакторинга](../skills/sdd-shared/schemas/refactoring.schema.json).

`checkpoint` читает следующие JSON-файлы. Сохраняйте их в UTF-8 без BOM вне проверяемого дерева, чтобы они не попали в diff. Идентификаторы Git берите из актуального `inspect`.

| Аргумент | Содержимое файла |
|---|---|
| `--instruction` | Объект с непустыми строками `text` и `source`. Это фактическое поручение начать работу или зафиксировать результат и ссылка на его источник. |
| `--decision` | Объект с непустыми `id`, `response`, `source`, `date` и полем `accepted_commit`, равным ожидаемому HEAD. Сохраните решение пользователя о принятии именно этого коммита. |
| `--reviewed-changes` | Вложенный объект `reviewed_changes` из `inspect --review-changes` целиком. Он связывает проверенные пути с содержимым дерева и индекса. |

Ответ `checkpoint` включает `head`, `accepted_commit`, `checkpoint_ref`, `dirty`, `changes`, `status`, `diagnostics`, `exit_code`. Операции записи также сообщают `previous_accepted`, `created_commit` и `ref_updated`. Ссылка Git имеет вид `refs/sdd/checkpoints/<work_kind>/<change-id>/<worktree-key>` и относится к конкретному рабочему дереву. [Контракт контрольных точек](../skills/sdd-shared/references/api.md#git-checkpoint-operations).

## Поручения explorer

В `sdd explorer OP --request FILE` аргумент `FILE` указывает на один JSON-объект. Файл запроса к CLI и артефакт, который команда сохраняет для роли, имеют разное содержимое.

| OP | Поля запроса |
|---|---|
| `create-directory` | `excluded_roots` — непустой массив абсолютных путей исключённых каталогов, в том числе проекта и коллекций скиллов. |
| `validate` | `assignment`, `capabilities`. |
| `save-request` | `directory` из результата `create-directory`, `assignment`, непустой `selection` из `resolve-agent`, `capabilities`. Все `outputs` должны находиться внутри выделенного каталога. |
| `save-artifact` | `directory`, свободное имя файла `name` без компонентов пути, JSON-значение `value`. |
| `save-result` | `directory`, исходный `assignment` и `result`. |
| `recover` | `request`, `launch`, `result` — ссылки на сохранённые артефакты. Для ещё не полученного запуска или результата передайте `null`. `current_basis` — независимо прочитанное текущее основание. |

`assignment` содержит `id`, `kind`, `scope` (ключи `project`, `work`, `task`, отсутствующие идентификаторы обозначаются `null`), непустой объект `basis`, списки `read_scope` и `outputs`, объект `limits`. Для `kind: research` нужен `question`. Для `checks` укажите непустой список уникальных `check_ids`, `stage` и целую неотрицательную `registry_revision`. В `capabilities` сохраните наблюдения `launch`, `read`, `write_artifacts`, а для проверок также `run_command`. Каждая подтверждённая возможность содержит `available: true` и непустой `trace`.

У сохранённого результата должны совпасть `id`, `kind`, `scope`, `basis`. Он содержит `status` (`completed`, `incomplete` или `unavailable`), `launch` с фактическими `context_id` и `trace`, массив `limitations`. Для исследования нужны `answer`, `sources`, `inspected_scope`, `gaps`, `assumptions`, `questions`. Для проверок нужны `summary`, `raw_artifacts`, `diagnosis`. Операции сохранения возвращают ссылку с абсолютным `path` и `sha256`. Передайте её в `recover` без редактирования. [Контракт поручения](../skills/sdd-shared/references/explorer.md) · [Пример последовательности сохранения и восстановления](../skills/sdd-spec/references/explorer.md).

## Архитектурный аудит

У сбора есть два разных входных файла. Первый описывает проектную команду и проходит проверку при настройке проекта. Второй фиксирует область измерений одного аудита. Внутри конфигурации пути источников и отчётов задаются относительно корня проекта через `/`.

| Файл или аргумент | Содержимое и источник |
|---|---|
| `setup collection --request` | `collection.command` — массив аргументов, `collection.artifacts` — описания шести выходов (зависимости, история, размеры, Kotlin, сложность, покрытие). `tools` сопоставляет инструменты mise с программами, `scope` задаёт проверяемую область. [Готовый пример запроса](../skills/sdd-setup/assets/collection.example.json) · [Требования к отчётам](../skills/sdd-setup/references/collection.md) |
| `collection-input.json` | Корни исходников и классов, правила исключения, пакеты, соответствие модулей пакетам и область Gradle. Для ограниченного импорта также задают `artifacts`. [Пример конфигурации одного аудита](../skills/sdd-architect/assets/collection.example.json) · [Поля конфигурации](../skills/sdd-architect/references/collection.md) |
| `analysis_policy` | Пороги измерений, правила отбора и ранжирования. Полный снимок политики сохраняется в `collection.json`. [Схема CLI](internal/architect/assets/analysis-policy.schema.json) · [Встроенные значения](internal/architect/assets/analysis-policy.json) |
| `collection.json` | Манифест сбора с `route`, `status`, `parameters`, `analysis_policy`, `artifacts`, `outputs`, `selections`, `gaps`. Записи выборок читаются из указанных в нём файлов JSONL (по одному JSON-объекту на строку). |
| `rank --recommendations` | JSON с карточками рекомендаций для выбранного сбора. [Пример карточек](../skills/sdd-architect/assets/recommendations.example.json) |
| `state.json` | Состояние маршрута, фаза, поручения и их оценки, ссылки на план и результаты. Обновляется через `audit-state write`. [Схема CLI](internal/architect/assets/audit-state.schema.json) · [Пример состояния](../skills/sdd-architect/assets/audit-state.example.json) |

Каталог одного аудита имеет имя в UTC вида `2026-11-28T12-00-00Z`. Допустима дробная часть секунды до шести цифр. Например, в этом каталоге `configure` сохранит `memory/tech-debt/audits/2026-11-28T12-00-00Z/collection-input.json`, а `collect` запишет рядом `collection.json`.

## Независимая сессия

`session open`, `send` и `result` читают `memory/tech-debt/audits/<report>/assignments/<id>/request.json` исходного проекта. Укажите `role: "sdd-spec.explorer"`, имя каталога `report` и фазу `phase`. В `assignment` поместите область работы, основание, границы чтения и записи и лимиты. На верхнем уровне укажите `objective`, `constraints`, `instructions` с путями к инструкциям и `expected_result`. В `assignment.outputs` включите собственный `assignments/<id>/result.json`. Относительные выходные пути отсчитываются от каталога аудита. [Поля поручения аудита](../skills/sdd-architect/references/orchestration.md#save-the-request-before-dispatch).

Во внешнем каталоге сессии CLI хранит `session.json`, рабочий каталог `work/` и запись отправленного запроса. В каталоге поручения хранятся фактический `launch.json` и опубликованный `result.json`. При режиме `read-only` единственный выход поручения — результат: полный JSON-ответ в указанный временный файл записывает оркестратор. [Контракт независимой сессии и публикации результата](../skills/sdd-architect/references/agent-session.md).

## Исполнение плана

`sdd apply --request FILE` принимает JSON в UTF-8. Поле `operation` выбирает действие, `args` содержит именованные аргументы. Большинству операций нужен `directory` — **каталог уже созданного исполнения**, например `C:/work/example/sdd/changes/add-export/execution`. Для `initialize` и `validate` нужен корень проекта. В ответе `ok` показывает результат операции, успешные данные лежат в `result`, отказ содержит `code` и `message`.

Пример `read.json` для просмотра прогресса:

```json
{
  "operation": "read",
  "args": {"directory": "C:/work/example/sdd/changes/add-export/execution", "view": "compact"}
}
```

| Операция | Аргументы |
|---|---|
| `help` | Пустой `args` для списка. Для одной записи передайте либо `operation`, либо `event`. |
| `validate`, `initialize` | `project_root`, `instruction` с текстом фактического поручения `text` и его источником `source`. Можно задать `change` и `work_kind`. По умолчанию вид работы — `change`, явный `null` включает поиск в обоих корнях. Для инициализации передайте `isolation: true` после проверки изоляции. |
| `read` | `directory` и необязательный `view` (`compact` по умолчанию или `full`). |
| `read_object` | `directory`, `reference` из сохранённого манифеста. |
| `audit`, `available`, `dashboard`, `recover_lock`, `stop_server` | Только `directory`. |
| `serve` | `directory` и необязательный `port` от 0 до 65535. |
| `resolve_agent` | `directory`, `kind` (`executor`, `explorer` или `reviewer`), `host`, `parent_model` либо `native_inheritance: true`. Возможны `parent_effort` и `user_agent_dir`. Для Claude Code передайте `available_agents` как массив строк прямо в запросе. |
| `explorer_basis` | `directory`, `kind` (`research` или `checks`). Исследование может относиться к задаче (`task_id`) или всему исполнению (`task_id: null`). Для проверок нужны `task_id` и `stage` (`baseline`, `self`, `independent` или `integration`). |
| `event` | `directory` и объект `event`. |

Например, основание для исследовательского поручения на всё исполнение:

```json
{
  "operation": "explorer_basis",
  "args": {
    "directory": "C:/work/example/sdd/changes/add-export/execution",
    "kind": "research",
    "task_id": null
  }
}
```

### События исполнения

В `args.event` передайте уникальный пригодный для имени файла `event_id`, сохранённый `run_id`, целое `expected_revision` из актуального `read`, `type`, `task_id` и объект `payload`. Для события всего исполнения `task_id` равен `null`. Поля в таблице относятся к `payload`. Даже при отсутствии полей передавайте пустой объект `{}`. Для проверки области события, допустимых значений полей и условий перехода используйте `sdd apply --help-event TYPE`.

| Тип | Обязательные поля | Дополнительные поля | Действие |
|---|---|---|---|
| `worktree_create` | `workspace` | `resources` | Создать изолированное дерево для задачи. |
| `checks_register` | `inventory` | `additional` | Зарегистрировать обязательный набор проверок до старта. |
| `role_register` | `role_id`, `kind`, `context_id`, `fresh`, `host`, `launch_ref`, `capabilities` | `successor_of`, `agent_selection`, `model_observation`, `assignment`, `lens_id` | Зарегистрировать уже запущенный контекст роли и получить путь к пакету поручения. |
| `start` | `role_id`, `paths` | — | Начать доступную задачу с исполнителем и перечнем принадлежащих задаче файлов. |
| `role_result` | `role_id`, `result`, `trace` | — | Сохранить результат роли и свидетельство её работы. |
| `check_setup` | `check_id`, `command`, `description` | `cwd`, `configuration` | Уточнить команду запланированной проверки после исходного замера. |
| `candidate` | — | — | Зафиксировать файлы задачи в рабочем дереве после остановки записи и передать кандидат на проверку. |
| `check_run` | `role_id`, `stage` | `timeout` | Сверить полный набор зарегистрированных проверок и выполнить проверки, для которых нет применимого успешного результата. |
| `procedure_begin` | `check_id`, `role_id`, `stage` | `timeout` | Привязать детерминированную процедуру к чистому коммиту перед её выполнением. |
| `procedure_result` | `check_id`, `role_id`, `outcome`, `steps`, `trace` | — | Сохранить фактические шаги, исход и свидетельство выполнения процедуры. |
| `review_start` | `role_id` | — | Зарезервировать независимое ревью по одному аспекту после успешных проверок. |
| `verification_result` | `role_id`, `stage`, `basis`, `evidence_refs`, `criteria_results`, `limitations`, `trace` | — | Записать вывод проверяющего по каждому критерию с привязкой к свидетельствам. |
| `review_result` | `role_id`, `verdict`, `findings`, `trace` | `test_integrity`, `out_of_scope` | Завершить ревью с решением pass, changes или more_checks. |
| `checks_extend` | `additional` | `verification_result`, `review_round` | Добавить обязательные проверки по пробелу, выявленному при ревью. |
| `checks_revise` | `registry_revision`, `before`, `after`, `basis`, `preserves`, `reason`, `mapping` | — | Подготовить согласованную новую ревизию реестра проверок рефакторинга. |
| `repair` | `reason` | `defect_evidence`, `executor`, `paths` | Вернуть задачу исполнителю для исправления с указанием причины. |
| `transfer` | — | — | Сохранить пакет переноса проверенного кандидата после обоих ревью. |
| `integrate` | — | — | Перенести проверенный результат в ветку исполнения. При конфликте требуется обновление рабочего дерева. |
| `worktree_refresh` | `reason`, `evidence` | — | Сохранить незавершённую работу и подготовить замену дерева на текущем HEAD исполнения. |
| `worktree_refresh_resolve` | `intent_id`, `role_id`, `resolution` | — | Принять замену после разрешения конфликтов зарегистрированной ролью. |
| `commit` | — | — | Подтвердить интеграционный коммит и целостность перенесённых свидетельств. |
| `accept` | — | — | Принять подтверждённый результат задачи. |
| `worktree_remove` | — | — | Удалить принятое рабочее дерево после проверки остановки ролей и сохранности данных. |
| `block` | `reason`, `resume_condition` | — | Зафиксировать препятствие и условие продолжения, сохранив частичную работу. |
| `resume` | `host_trace`, `live_contexts` | `resolutions` | Сопоставить сохранённое состояние с Git, действующими контекстами и устранёнными блокировками. |
| `spec_conflict` | `reproduction`, `criteria`, `contract` | — | Сохранить воспроизведение противоречия с контрактом и вернуть работу на спецификацию. |
| `revised_plan` | `instruction` | `completed_followups`, `accepted_scope` | Принять новое согласованное основание и поручение с сохранением принятых задач и бюджетов. |
| `budget_extend` | `budget`, `limit`, `source`, `text` | — | Записать явное решение пользователя об увеличении конечного лимита задачи. |
| `finalize` | — | `recommendation_decisions` | Собрать итог исполнения по принятым задачам и подтверждённым коммитам. |

Например, при остановке всего исполнения оркестратор берёт `run_id` и `expected_revision` из последнего `read` и выделяет новый `event_id`. Значения идентификатора исполнения и ревизии ниже условные:

```json
{
  "operation": "event",
  "args": {
    "directory": "C:/work/example/sdd/changes/add-export/execution",
    "event": {
      "event_id": "block-001",
      "run_id": "<run_id из read>",
      "expected_revision": 3,
      "type": "block",
      "task_id": null,
      "payload": {
        "reason": "Недоступен обязательный набор проверок",
        "resume_condition": "Набор доступен в проектной среде"
      }
    }
  }
}
```

[Каталог полей, значений и условий событий, встроенный в CLI](internal/apply/help.json) · [Контракт выполнения задач](../skills/sdd-apply/references/api-tasks.md) · [Формат свидетельств проверок](../skills/sdd-apply/references/api-checks.md).
