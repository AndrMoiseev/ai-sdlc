# Файлы и форматы SDD CLI

[Справка по командам](commands.md)

[Модули приложения](#модули-приложения) · [Настройка проекта](#настройка-проекта) · [Документы изменения и рефакторинга](#документы-изменения-и-рефакторинга) · [Контрольные точки](#контрольные-точки) · [Поручения explorer](#поручения-explorer) · [Архитектурный аудит](#архитектурный-аудит) · [Отчёты для импорта измерений](#отчёты-для-импорта-измерений) · [Независимая сессия](#независимая-сессия) · [Исполнение плана](#исполнение-плана) · [Запросы операций apply](#запросы-операций-apply) · [События исполнения](#события-исполнения)

## Модули приложения

- [Декларация модулей — `modules.yaml`](formats/modules/declaration.md)
- [Отчёт проверки границ модулей](formats/modules/report.md)

## Настройка проекта

- [Ответ команд setup](formats/setup/response.md)
- [Результат инспекции — `inspection.json`](formats/setup/inspection.md)
- [Список доступных агентов Claude Code](formats/setup/available-agents.md)
- [Запрос skill setup plan-roles](formats/setup/plan-request.md)
- [План записи настроек — `plan.json`](formats/setup/plan.md)
- [Настройки проекта — `.sdd/settings.json`](formats/setup/settings.md)
- [Запрос настройки независимой сессии](formats/setup/session-request.md)

## Документы изменения и рефакторинга

### Изменение

- [Предложение изменения — `proposal.md`](formats/documents/proposal.md)
- [Спецификация возможности — `specs/<capability>/spec.md`](formats/documents/spec.md)
- [Дизайн изменения — `design.md`](formats/documents/design.md)
- [План реализации изменения — `tasks.md`](formats/documents/tasks.md)

### Рефакторинг

- [Предложение рефакторинга — `proposal.md`](formats/documents/refactoring-proposal.md)
- [Дизайн рефакторинга — `design.md`](formats/documents/refactoring-design.md)
- [План реализации рефакторинга — `tasks.md`](formats/documents/refactoring-tasks.md)
- [JSON Schema документа рефакторинга](formats/documents/refactoring-schema.md)

### Обсуждение и восстановление

- [Состояние работы — `state.yaml`](formats/documents/state-yaml.md)
- [Точка продолжения — `state.md`](formats/documents/state-md.md)
- [Журнал обсуждения — `decisions.md`](formats/documents/discussion-decisions.md)
- [Открытые и закрытые вопросы — `questions.md`](formats/documents/questions.md)
- [Исследование проекта — `research.md`](formats/documents/research.md)
- [Пояснение решения — `explanation.md`](formats/documents/explanation.md)

### Ревью и согласование

- [Индекс проектных линз — `sdd/arch-lenses/index.md`](formats/documents/lens-index.md)
- [Отчёт отдельного ревью — `review/<run-id>/<lens-id>.md`](formats/documents/review-report.md)
- [Сводка ревью — `review/summary.md`](formats/documents/review-summary.md)
- [Решения пользователя — `review/decisions.md`](formats/documents/review-decisions.md)

### Проверка комплекта

- [Отчёт структурной проверки check](formats/documents/check-report.md)

## Контрольные точки

- [Поручение для контрольной точки](formats/checkpoint/instruction.md)
- [Решение о принятии коммита](formats/checkpoint/decision.md)
- [Снимок проверенных изменений](formats/checkpoint/reviewed-changes.md)
- [Отчёт checkpoint](formats/checkpoint/report.md)

## Поручения explorer

- [Поручение explorer — `assignment`](formats/explorer/assignment.md)
- [Доступные возможности — `capabilities`](formats/explorer/capabilities.md)
- [Запрос skill spec create-explorer-directory](formats/explorer/requests/create-directory.md)
- [Запрос skill shared validate-explorer-assignment](formats/explorer/requests/validate.md)
- [Запрос skill spec save-explorer-request](formats/explorer/requests/save-request.md)
- [Запрос skill spec save-explorer-artifact](formats/explorer/requests/save-artifact.md)
- [Запрос skill spec save-explorer-result](formats/explorer/requests/save-result.md)
- [Запрос skill spec recover-explorer-result](formats/explorer/requests/recover.md)
- [Сохранённое поручение — `<id>.request.json`](formats/explorer/saved-request.md)
- [Свидетельство запуска explorer](formats/explorer/launch.md)
- [Результат explorer — `<id>.result.json`](formats/explorer/result.md)
- [Ссылка на артефакт explorer](formats/explorer/artifact-reference.md)
- [Результат восстановления explorer](formats/explorer/recovery.md)

## Архитектурный аудит

- [Запрос настройки области сбора](formats/architect/collection-request.md)
- [Область измерений — `collection-input.json`](formats/architect/collection-input.md)
- [Политика анализа — `analysis_policy`](formats/architect/analysis-policy.md)
- [Манифест сбора — `collection.json`](formats/architect/collection.md)
- [Рекомендации для ранжирования](formats/architect/recommendations.md)
- [Состояние аудита — `state.json`](formats/architect/state.md)
- [Записи выборок — `JSONL`](formats/architect/selections.md)
- [Выборка свидетельств metrics evidence](formats/architect/evidence.md)
- [Ранжирование рекомендаций в JSON](formats/architect/ranking.md)
- [Ранжирование рекомендаций в Markdown](formats/architect/ranking-markdown.md)
- [Показатели качества — `status.json`](formats/architect/status-json.md)
- [Сводка показателей качества — `status.md`](formats/architect/status-md.md)
- [Пояснения к показателям — `status-indicators.md`](formats/architect/status-indicators.md)

## Отчёты для импорта измерений

- [Формат jdeps](formats/architect/imports/jdeps.md)
- [Формат class-csv](formats/architect/imports/class-csv.md)
- [Формат git-history](formats/architect/imports/git-history.md)
- [Формат git-log](formats/architect/imports/git-log.md)
- [Формат scc](formats/architect/imports/scc.md)
- [Формат detekt-sarif](formats/architect/imports/detekt-sarif.md)
- [Формат kotlin-measurements](formats/architect/imports/kotlin-measurements.md)
- [Формат jacoco](formats/architect/imports/jacoco.md)
- [Формат coverage-csv](formats/architect/imports/coverage-csv.md)

## Независимая сессия

- [Поручение независимой сессии — `request.json`](formats/session/request.md)
- [Состояние независимой сессии — `session.json`](formats/session/state.md)
- [Запуск независимой сессии — `launch.json`](formats/session/launch.md)
- [Результат независимой сессии — `result.json`](formats/session/result.md)

## Исполнение плана

- [Запрос apply](formats/apply/request.md)
- [Ответ apply](formats/apply/response.md)
- [Схема события исполнения](formats/apply/event.md)

## Запросы операций apply

[`audit`](formats/apply/operations/audit.md) · [`list-available-tasks`](formats/apply/operations/available.md) · [`render-dashboard`](formats/apply/operations/dashboard.md) · [`event`](formats/apply/operations/event.md) · [`read-explorer-basis`](formats/apply/operations/explorer_basis.md) · [`help`](formats/apply/operations/help.md) · [`initialize`](formats/apply/operations/initialize.md) · [`read`](formats/apply/operations/read.md) · [`read-object`](formats/apply/operations/read_object.md) · [`recover-lock`](formats/apply/operations/recover_lock.md) · [`resolve-agent`](formats/apply/operations/resolve_agent.md) · [`serve-dashboard`](formats/apply/operations/serve.md) · [`stop-dashboard`](formats/apply/operations/stop_server.md) · [`validate`](formats/apply/operations/validate.md)

## События исполнения

- Задача и рабочее дерево — [`worktree_create`](formats/apply/events/worktree_create.md), [`start`](formats/apply/events/start.md), [`candidate`](formats/apply/events/candidate.md), [`repair`](formats/apply/events/repair.md), [`transfer`](formats/apply/events/transfer.md), [`integrate`](formats/apply/events/integrate.md), [`worktree_refresh`](formats/apply/events/worktree_refresh.md), [`worktree_refresh_resolve`](formats/apply/events/worktree_refresh_resolve.md), [`commit`](formats/apply/events/commit.md), [`accept`](formats/apply/events/accept.md), [`worktree_remove`](formats/apply/events/worktree_remove.md).
- Роли и ревью — [`role_register`](formats/apply/events/role_register.md), [`role_result`](formats/apply/events/role_result.md), [`review_start`](formats/apply/events/review_start.md), [`verification_result`](formats/apply/events/verification_result.md), [`review_result`](formats/apply/events/review_result.md).
- Проверки — [`checks_register`](formats/apply/events/checks_register.md), [`check_setup`](formats/apply/events/check_setup.md), [`check_run`](formats/apply/events/check_run.md), [`procedure_begin`](formats/apply/events/procedure_begin.md), [`procedure_result`](formats/apply/events/procedure_result.md), [`checks_extend`](formats/apply/events/checks_extend.md), [`checks_revise`](formats/apply/events/checks_revise.md).
- Управление исполнением — [`block`](formats/apply/events/block.md), [`resume`](formats/apply/events/resume.md), [`spec_conflict`](formats/apply/events/spec_conflict.md), [`revised_plan`](formats/apply/events/revised_plan.md), [`budget_extend`](formats/apply/events/budget_extend.md), [`finalize`](formats/apply/events/finalize.md).
