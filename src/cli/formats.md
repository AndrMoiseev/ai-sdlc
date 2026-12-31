# Файлы и форматы SDD CLI

[Справка по командам](commands.md)

[Модули приложения](#модули-приложения) · [Настройка проекта](#настройка-проекта) · [Документы изменения и рефакторинга](#документы-изменения-и-рефакторинга) · [Контрольные точки](#контрольные-точки) · [Поручения explorer](#поручения-explorer) · [Архитектурный аудит](#архитектурный-аудит) · [Отчёты для импорта измерений](#отчёты-для-импорта-измерений) · [Независимая сессия](#независимая-сессия) · [Legacy](#legacy)

## Модули приложения

- [Декларация модулей Java и Kotlin/JVM](internal/formats/modules/declaration.md)
- [Декларация модулей Go](internal/formats/modules/go.md)
- [Декларация модулей Python](internal/formats/modules/python.md)
- [Отчёт проверки границ модулей](formats/modules/report.md)

## Настройка проекта

- [Ответ команд setup](formats/setup/response.md)
- [Результат инспекции — `inspection.json`](formats/setup/inspection.md)
- [Запрос skill setup plan-roles](formats/setup/plan-request.md)
- [План записи настроек — `plan.json`](formats/setup/plan.md)
- [Профили запуска пользователя и проекта](formats/setup/settings.md)

## Документы изменения и рефакторинга

### Комплект sdd-change

- [Один документ](../skills/sdd-change/templates/compact/spec.md) или [спецификация](../skills/sdd-change/templates/split/spec.md), [дизайн](../skills/sdd-change/templates/split/design.md) и [план](../skills/sdd-change/templates/split/tasks.md)
- [Ограничения и допущения](../skills/sdd-change/references/spec/conditions.md) и [пример исследования в `context.md`](../skills/sdd-change/templates/split/context.md)
- [Состав технического решения](../skills/sdd-change/references/spec/design.md), [индекс `changes`](../skills/sdd-change/references/spec/changes.md#индекс-изменений) и [пример с контрактами и расчётом хранения](../skills/sdd-change/templates/background/design.md)
- [Журнал решений](../skills/sdd-change/references/spec/decisions.md), [состояние](../skills/sdd-change/references/spec/trace.md) и [ссылки на критерии](../skills/sdd-change/references/spec/document-links.md#устойчивые-ссылки)
- [Журнал процесса и выгрузка `decisions.jsonl`](../../docs/decisions/research/0022-sdd-spec-process-log/journal.md)
- [Запросы и результаты операций](../../docs/decisions/research/0022-sdd-spec-process-log/contracts.md) и [команды записи и сверки](commands.md#skill-spec)

### Записи для команд documents

Следующие форматы с `sdd_record` относятся к [проверкам документов и плана](commands.md#documents).
Для планов `sdd-change` используйте [формат комплекта](#комплект-sdd-change).

#### Изменение

- [Предложение изменения — `proposal.md`](formats/documents/proposal.md)
- [Спецификация возможности — `specs/<capability>/spec.md`](formats/documents/spec.md)
- [Дизайн изменения — `design.md`](formats/documents/design.md)
- [План реализации изменения — `tasks.md`](formats/documents/tasks.md)

#### Рефакторинг

- [Предложение рефакторинга — `proposal.md`](formats/documents/refactoring-proposal.md)
- [Дизайн рефакторинга — `design.md`](formats/documents/refactoring-design.md)
- [План реализации рефакторинга — `tasks.md`](formats/documents/refactoring-tasks.md)
- [JSON Schema документа рефакторинга](formats/documents/refactoring-schema.md)

#### Обсуждение и восстановление

- [Состояние работы — `state.yaml`](formats/documents/state-yaml.md)
- [Точка продолжения — `state.md`](formats/documents/state-md.md)
- [Журнал обсуждения — `decisions.md`](formats/documents/discussion-decisions.md)
- [Открытые и закрытые вопросы — `questions.md`](formats/documents/questions.md)

#### Ревью и согласование

- [Индекс проектных линз — `sdd/arch-lenses/index.md`](formats/documents/lens-index.md)
- [Отчёт отдельного ревью — `review/<run-id>/<lens-id>.md`](formats/documents/review-report.md)
- [Сводка ревью — `review/summary.md`](formats/documents/review-summary.md)
- [Решения пользователя — `review/decisions.md`](formats/documents/review-decisions.md)

#### Проверка комплекта

- [Отчёт структурной проверки check](formats/documents/check-report.md)

## Реализация плана

- [Команды skill apply, журнал, поручения, прогоны и приёмка](formats/apply/README.md)
- [Лимит циклов и срок поручения](formats/setup/settings.md#лимиты-выполнения-плана)

## Контрольные точки

- [Поручение для контрольной точки](formats/checkpoint/instruction.md)
- [Решение о принятии коммита](formats/checkpoint/decision.md)
- [Снимок проверенных изменений](formats/checkpoint/reviewed-changes.md)
- [Отчёт checkpoint](formats/checkpoint/report.md)

## Поручения explorer

- [Поручение explorer — `assignment`](formats/explorer/assignment.md)
- [Доступные возможности — `capabilities`](formats/explorer/capabilities.md)
- [Запрос agent validate-explorer-assignment](formats/explorer/requests/validate.md)

## Архитектурный аудит

- [Область измерений — `collection-input.json`](formats/architect/collection-input.md)
- [Политика анализа — `analysis_policy`](formats/architect/analysis-policy.md)
- [Манифест сбора — `collection.json`](formats/architect/collection.md)
- [Состояние аудита — `state.json`](formats/architect/state.md)
- [Записи выборок — `JSONL`](formats/architect/selections.md)
- [Данные по запросу read-evidence](formats/architect/evidence.md)
- [Итоговый отчёт — `report.md`](formats/architect/report.md)
- [Показатели архитектуры — `status.json`](formats/architect/status-json.md)
- [Сводка показателей архитектуры — `status.md`](formats/architect/status-md.md)
- [Пояснения к показателям — `status-indicators.md`](formats/architect/status-indicators.md)

## Отчёты для импорта измерений

- [Формат jdeps](formats/architect/imports/jdeps.md)
- [Формат class-csv](formats/architect/imports/class-csv.md)
- [Формат git-history](formats/architect/imports/git-history.md)
- [Формат git-log](formats/architect/imports/git-log.md)

## Независимая сессия

- [Ответ запуска агентской сессии](formats/session/launch.md)

## Legacy

Здесь собраны форматы замороженных [команд выполнения плана](commands.md#legacy-apply)
для `sdd-apply-legacy`.

### Исполнение плана

- [Запрос apply](formats/legacy/apply/request.md)
- [Ответ apply](formats/legacy/apply/response.md)
- [Схема события исполнения](formats/legacy/apply/event.md)

### Запросы операций apply

[`audit`](formats/legacy/apply/operations/audit.md) · [`list-available-tasks`](formats/legacy/apply/operations/available.md) · [`render-dashboard`](formats/legacy/apply/operations/dashboard.md) · [`event`](formats/legacy/apply/operations/event.md) · [`read-explorer-basis`](formats/legacy/apply/operations/explorer_basis.md) · [`help`](formats/legacy/apply/operations/help.md) · [`initialize`](formats/legacy/apply/operations/initialize.md) · [`read`](formats/legacy/apply/operations/read.md) · [`read-object`](formats/legacy/apply/operations/read_object.md) · [`recover-lock`](formats/legacy/apply/operations/recover_lock.md) · [`resolve-agent`](formats/legacy/apply/operations/resolve_agent.md) · [`serve-dashboard`](formats/legacy/apply/operations/serve.md) · [`stop-dashboard`](formats/legacy/apply/operations/stop_server.md) · [`validate`](formats/legacy/apply/operations/validate.md)

### События исполнения

- Задача и рабочее дерево — [`worktree_create`](formats/legacy/apply/events/worktree_create.md), [`start`](formats/legacy/apply/events/start.md), [`candidate`](formats/legacy/apply/events/candidate.md), [`repair`](formats/legacy/apply/events/repair.md), [`transfer`](formats/legacy/apply/events/transfer.md), [`integrate`](formats/legacy/apply/events/integrate.md), [`worktree_refresh`](formats/legacy/apply/events/worktree_refresh.md), [`worktree_refresh_resolve`](formats/legacy/apply/events/worktree_refresh_resolve.md), [`commit`](formats/legacy/apply/events/commit.md), [`accept`](formats/legacy/apply/events/accept.md), [`worktree_remove`](formats/legacy/apply/events/worktree_remove.md).
- Роли и ревью — [`role_register`](formats/legacy/apply/events/role_register.md), [`role_result`](formats/legacy/apply/events/role_result.md), [`review_start`](formats/legacy/apply/events/review_start.md), [`verification_result`](formats/legacy/apply/events/verification_result.md), [`review_result`](formats/legacy/apply/events/review_result.md).
- Проверки — [`checks_register`](formats/legacy/apply/events/checks_register.md), [`check_setup`](formats/legacy/apply/events/check_setup.md), [`check_run`](formats/legacy/apply/events/check_run.md), [`procedure_begin`](formats/legacy/apply/events/procedure_begin.md), [`procedure_result`](formats/legacy/apply/events/procedure_result.md), [`checks_extend`](formats/legacy/apply/events/checks_extend.md).
- Управление исполнением — [`block`](formats/legacy/apply/events/block.md), [`resume`](formats/legacy/apply/events/resume.md), [`spec_conflict`](formats/legacy/apply/events/spec_conflict.md), [`budget_extend`](formats/legacy/apply/events/budget_extend.md), [`finalize`](formats/legacy/apply/events/finalize.md).
