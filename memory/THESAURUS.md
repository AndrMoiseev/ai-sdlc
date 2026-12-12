---
thesaurus-format: "2.0"
skill: ubiquitous-language
---

# Тезаурус ai-sdlc

> **Reconstructed, not authored.** Словарь восстановлен агентом по исходникам
> ai-sdlc: схемам, валидаторам, скриптам и исполняемым инструкциям скиллов.
> Определения отражают прочитанные контракты и требуют проверки владельцем домена.
> Поддерживается скиллом `ubiquitous-language`.

Уточнения владельца от 2026-11-15 о документации для людей, памяти для агентов
и владении проектными настройками записаны в [карте контекстов](CONTEXT-MAP.md).
В соответствующих статьях текущее поведение отделено от целевого назначения.

Область: подготовка и выполнение SDD-работ, архитектурный анализ, разработка
скиллов и база знаний. Установленные копии, тестовые примеры, исследования
сторонних методов и исторические комплекты изменений не задают канонические имена.
Исходники проверены 2026-11-08. Границы bounded contexts пока не утверждены,
поэтому реестр плоский, без `ctx:`.

Одно имя может обозначать разные понятия в разных контекстах. Смысл должен быть
понятен по типу документа, полю, модулю или стадии процесса. При обсуждении
нескольких контекстов уточняй предмет: например, baseline спецификаций или
baseline проверок. Совпадение имён само по себе не требует переименования или
выделения bounded contexts. В `Unresolved` попадают случаи, где смысл остаётся
неясным внутри контекста либо обнаружено смешение значений при их передаче.

В `Index` русский термин соответствует языку обсуждения проекта, а `Identifier`
задаёт нормализованную PascalCase-форму понятия. Составные имена уточняют
ответственность; наличие Identifier не означает наличия одноимённого класса.
Фактические поля, значения и пути указаны в определениях и источниках.

Перед выбором имени ищи его и возможные синонимы:
`rg -n -i '<слово>' memory/THESAURUS.md` из корня проекта.

- Строка `Index`: используй её Identifier с учётом описанной области употребления; `avoid:`, если указан, содержит нежелательные синонимы.
- Строка `Forbidden` с `use:`: используй указанную замену.
- Строка `Legacy` со стрелкой: используй преемника для нового имени.
- Заголовок `Unresolved`: решение открыто; уточни смысл до выбора нового имени.
- Новое понятие: добавь строку `Index` и определение в `Terms` перед его использованием.

Каждое зарегистрированное имя принадлежит одной строке реестра. Определения,
связи и ссылки могут повторять имена для пояснения. Допустимые контекстные
значения и связанные употребления перечисляются в статье имени; одинаковое
написание не делает обозначаемые сущности тождественными. Изменения контрактов
и переименования требуют отдельной задачи; этот словарь описывает понятия.

## Index

- **Релиз SDD CLI** `SddCliRelease` kind:entity
- **Статус проекта** `ProjectStatus` kind:value
- **Интегральные показатели** `QualityIndicators` kind:value
- **Токены кода** `CodeTokens` kind:value
- **Иерархия дизайн-правил** `DesignRuleHierarchy` kind:value
- **Структурная разделимость** `DecouplingLevel` kind:value
- **Размер крупнейшей SCC** `LargestSccSize` kind:value
- **Локальная поддерживаемость** `LocalMaintainability` kind:value
- **Оценка дублирования** `DuplicationScore` kind:value
- **Общий индекс качества** `QualityIndex` kind:value
- **Методный CRAP** `CrapExec` kind:value
- **Покрытие инструкций** `InstructionCoverage` kind:value

- **Агентская роль** `AgentRole` kind:role
- **Агентская сессия** `AgentSession` kind:entity
- **Архив изменения** `ChangeArchive` kind:concept
- **Архитектор** `Architect` kind:role
- **Архитектурная рекомендация** `Recommendation` kind:entity
- **Архитектурное решение** `Decision` kind:entity
- **Архитектурный модуль** `Module` kind:concept
- **Аудит проекта** `ProjectAudit` kind:process
- **Аудит техдолга** `TechDebtAudit` kind:process
- **Состояние аудита** `AuditState` kind:value
- **Оценка результата поручения** `AssignmentAssessment` kind:value
- **База знаний** `KnowledgeBase` kind:concept
- **Бенчмарк** `Benchmark` kind:concept
- **Верификация** `Verification` kind:process
- **Вид работы** `WorkKind` kind:value
- **Возможность** `Capability` kind:concept
- **Волна исполнения** `Wave` kind:concept
- **Вопрос** `Question` kind:entity
- **Выполнение** `Execution` kind:process
- **Граф документов** `DocumentGraph` kind:concept
- **Дизайн** `Design` kind:entity
- **Документ** `Document` kind:entity
- **Документация проекта** `ProjectDocumentation` kind:concept
- **Журнал процесса** `ProcessLog` kind:entity
- **Задача** `Task` kind:entity
- **Задача техдолга** `TechDebtTask` kind:entity
- **Заключение по критериям** `VerificationResult` kind:value
- **Изменение** `Change` kind:aggregate
- **Исполнитель** `Executor` kind:role
- **Исследование** `Research` kind:process
- **Исследователь** `Explorer` kind:role
- **Карта контекстов** `ContextMap` kind:concept
- **Конфигурация аудита** `AuditConfiguration` kind:value
- **Контрольная точка** `Checkpoint` kind:concept
- **Критерий приёмки** `Acceptance` kind:entity
- **Критерий целого** `Criterion` kind:entity
- **Линза** `Lens` kind:value
- **Настройки пользователя** `UserSettings` kind:value
- **Настройки проекта** `ProjectSettings` kind:value
- **Находка** `Finding` kind:entity
- **Нормативная запись** `SddRecord` kind:concept
- **Обновление памяти проекта** `ProjectMemoryUpdate` kind:process
- **Ожидание сценария** `Expectation` kind:value
- **Оркестратор** `Orchestrator` kind:role
- **Основание** `Basis` kind:value
- **Пакет скиллов** `SkillPackage` kind:concept
- **Память проекта** `ProjectMemory` kind:concept
- **Плагин измерений** `MeasurementPlugin` kind:concept
- **План** `Plan` kind:entity
- **План техдолга** `TechDebtPlan` kind:entity
- **Поручение исследователю** `Assignment` kind:entity
- **Предложение** `Proposal` kind:entity
- **Приёмка задачи** `TaskAcceptance` kind:process
- **Проверка** `Check` kind:entity
- **Профиль запуска** `Profile` kind:value
- **Процессная метрика** `ProcessMetric` kind:concept
- **Рабочее дерево** `Worktree` kind:entity
- **Разрешение на выполнение** `ExecutionInstruction` kind:value
- **Ревью** `Review` kind:process
- **Редактор** `Editor` kind:role
- **Реестр проверок** `CheckRegistry` kind:entity
- **Рефакторинг** `Refactoring` kind:process
- **Рецензент** `Reviewer` kind:role
- **Решение пользователя** `UserDecision` kind:entity
- **Свидетельство** `Evidence` kind:value
- **Сессия процесса** `ProcessSession` kind:process
- **Синхронизация спецификаций** `Sync` kind:process
- **Скилл** `Skill` kind:entity
- **Снимок** `Snapshot` kind:value
- **Событие процесса** `ProcessEvent` kind:value
- **Спецификация** `Spec` kind:entity
- **Сценарий оценки** `Eval` kind:entity
- **Текущая спецификация** `CurrentSpecification` kind:entity
- **Технический долг** `TechDebt` kind:concept
- **Точка отсчёта** `Baseline` kind:concept
- **Требование** `Requirement` kind:entity
- **Требование к проекту** `ProjectRequirement` kind:policy
- **Утверждение комплекта** `DocumentApproval` kind:value
- **Флейвор модуля** `ModuleFlavor` kind:value
- **Эвристика** `Heuristic` kind:concept

- **Сбор измерений** `Collection` kind:process
- **Команда сбора** `CollectionCommand` kind:command
- **Политика анализа** `AnalysisPolicy` kind:value
- **Измерение** `Measurement` kind:value
- **Гранулярность** `Granularity` kind:value
- **Вычисляемая выборка** `Selection` kind:value
- **Сигнал для исследования** `Signal` kind:value
- **Вес свидетельства** `EvidenceWeight` kind:value
- **Семейство свидетельств** `EvidenceFamily` kind:value
- **Баллы исследования** `InvestigationScore` kind:value
- **Баллы приоритета** `PriorityScore` kind:value
- **Снижение затрат на изменение** `ChangeCostReduction` kind:value
- **Предварительная группа кандидатов** `CandidateGroup` kind:value
- **Очередь исследования** `InvestigationQueue` kind:value
- **Перечень исходников** `SourceFiles` kind:value
- **Сопоставление классов файлам** `ClassFiles` kind:value
- **Число типов** `TypeCount` kind:value
- **Число абстрактных типов** `AbstractTypeCount` kind:value
- **Зависимости** `Dependencies` kind:value
- **Число узлов** `NodeCount` kind:value
- **Число рёбер** `EdgeCount` kind:value
- **Непосредственные потребители** `FanIn` kind:value
- **Непосредственные зависимости** `FanOut` kind:value
- **Входящий вес** `IncomingWeight` kind:value
- **Исходящий вес** `OutgoingWeight` kind:value
- **Достижимые потребители** `ReachableIn` kind:value
- **Достижимые зависимости** `ReachableOut` kind:value
- **Видимость потребителей** `VisibilityIn` kind:value
- **Видимость зависимостей** `VisibilityOut` kind:value
- **Стоимость распространения** `PropagationCost` kind:value
- **Циклические компоненты** `CyclicComponents` kind:value
- **Связи внутри циклов** `CyclicEdges` kind:value
- **Слои зависимостей** `DependencyLayers` kind:value
- **Связность модуля** `Cohesion` kind:value
- **Внешнее притяжение** `ExternalAffinity` kind:value
- **Афферентная связанность** `Ca` kind:value
- **Эфферентная связанность** `Ce` kind:value
- **Нестабильность пакета** `Instability` kind:value
- **Абстрактность пакета** `Abstractness` kind:value
- **Расстояние Мартина** `Distance` kind:value
- **Исторические изменения** `Changes` kind:value
- **Частота изменений** `ChangeFrequency` kind:value
- **Добавленные строки** `AddedLines` kind:value
- **Удалённые строки** `DeletedLines` kind:value
- **Объём переписанного текста** `Churn` kind:value
- **Активность группы** `Activity` kind:value
- **Недавняя активность группы** `RecentActivity` kind:value
- **Совместное изменение** `Coupling` kind:value
- **Неявное совместное изменение** `ImplicitCoupling` kind:value
- **Строки кода** `CodeLines` kind:value
- **Общее число строк** `TotalLines` kind:value
- **Цикломатическая сложность** `CyclomaticComplexity` kind:value
- **Когнитивная сложность** `CognitiveComplexity` kind:value
- **Длина метода** `MethodLength` kind:value
- **Число функций** `FunctionCount` kind:value
- **Список параметров** `ParameterList` kind:value
- **Покрытие строк** `LineCoverage` kind:value
- **Покрытие ветвей** `BranchCoverage` kind:value
- **Файловая адаптация CRAP** `CrapFile` kind:value
- **Сумма файлового CRAP** `CrapSum` kind:value
- **Среднее файлового CRAP** `CrapMean` kind:value
- **Файлы выше порога CRAP** `CrapAboveThreshold` kind:value
- **Hotspot потребителей по частоте** `HotspotInFrequency` kind:value
- **Hotspot зависимостей по частоте** `HotspotOutFrequency` kind:value
- **Hotspot потребителей по churn** `HotspotInChurn` kind:value
- **Изменения на единицу объёма кода** `ChangesPerCode` kind:value

## Terms

### Релиз SDD CLI

- **Definition**: Выпуск командной утилиты SDD для конкретного коммита. Тег `sdd-vX.Y.Z` связывает его с исходниками, а GitHub Release содержит утверждённые Release Notes, архивы для установки и контрольные суммы.
- **Source**: [Сборка и публикация CLI](../cli/README.md).

### Плагин измерений

- **Definition**: Расширение detekt, которое собирает полные измерения Kotlin из уже разобранных файлов и выдаёт отчёт для архитектурного аудита; общий исходный код собирается с адаптером API выбранной основной версии detekt.
- **Source**: [плагин detekt](../tools/detekt-measurements/README.md).

### Статус проекта

- **Definition**: Агрегатные показатели последнего завершённого полного архитектурного аудита в `memory/tech-debt/status.json` и его отображение по шаблону в `status.md`; содержит проект и срезы архитектурных модулей.

### Интегральные показатели

- **Definition**: Профиль измерения кода: структурная разделимость D, локальная поддерживаемость L, оценка дублирования U и общий индекс Q, сопровождаемые исходными величинами, диагностикой и охватом.

### Токены кода

- **Definition**: Токены Kotlin с типом, исходным значением и позицией, исключая whitespace, комментарии и директивы package/import; единая область размеров, весов и дублирования.

### Иерархия дизайн-правил

- **Definition**: Непересекающиеся группы файлов и их слои, полученные процедурой ArchDRH-Re; вход формулы структурной разделимости.

### Структурная разделимость

- **Definition**: D, формула Decoupling Level на файловом графе jdeps и иерархии дизайн-правил; область включает изолированные файлы.

### Размер крупнейшей SCC

- **Definition**: Число файлов в крупнейшей сильно связанной компоненте полного файлового графа; один для непустого ациклического графа и ноль для пустого.

### Локальная поддерживаемость

- **Definition**: L, геометрическое среднее оценок cognitive complexity и токенных размеров кода.

### Оценка дублирования

- **Definition**: U, нормированная оценка доли позиций токенов в точных повторяющихся фрагментах; каждое вхождение учитывается один раз.

### Общий индекс качества

- **Definition**: Q, геометрическое среднее D, L и U по одной области; значение отсутствует при неприменимости составляющей.

### Методный CRAP

- **Definition**: CRAP_exec, диагностическая оценка JVM-метода из сложности JaCoCo и покрытия инструкций/ветвей; агрегируется после расчёта методов и не входит в Q.

### Покрытие инструкций

- **Definition**: Доля выполненных инструкций JaCoCo в полном наборе методов измеряемой области.

### Политика анализа

- **Definition**: Численные параметры `sdd-architect`: пороги отбора и применимости измерений, параметры формул, диагностические веса, баллы и бюджеты исследования и рекомендаций, ограничения запуска инструментов. Скрипт разрешает значения из defaults скилла и частичных переопределений `.sdd/architect/analysis-policy.json` по общей схеме.
- **Usage**: Фактические значения получают через `metrics.py policy`; сбор сохраняет использованную политику в материалах аудита, ранжирование использует её же. Порог сбора detekt задаёт полноту входных данных отдельно от порога анализатора.
- **Authority**: Аудит читает настройки проекта без изменения. Их изменение принадлежит отдельному процессу `sdd-setup`, начатому пользователем.
- **Source**: [политика анализа](../skills/sdd-architect/references/analysis-policy.md).

### Аудит проекта

- **Definition**: Этап `sdd-setup`, который сопоставляет конфигурацию проекта и рабочей среды с требованиями к проекту и повторяет проверку после исправлений.
- **NOT**: Архитектурное исследование техдолга или проверка доступности модели в аккаунте.
- **Related**: Настройки проекта, Требование к проекту.
- **Source**: [аудит проекта](../skills/sdd-setup/references/project-audit.md).

### Аудит техдолга

- **Definition**: Отдельное исследование `sdd-architect`, материалы которого сохраняются в `memory/tech-debt/audits/<date-time>/`. Завершённые материалы фиксируют выводы исследования; прерванный аудит продолжается в своём каталоге.
- **NOT**: Текущее состояние плана техдолга или снимок версии исходников.
- **Source**: [хранение материалов аудита](../skills/sdd-architect/references/runtime.md#report-storage).

### Состояние аудита

- **Definition**: Запись оркестратора в `memory/tech-debt/audits/<date-time>/state.json`, которая сохраняет цель, ограничения, фазу, ссылки на поручения, оценки их результатов, наблюдения за исполнителями и оставшуюся работу для продолжения аудита.
- **NOT**: Статус качества проекта, первичные результаты исполнителей или подтверждение их текущего состояния в среде запуска.
- **Source**: [состояние продолжения аудита](../skills/sdd-architect/references/continuation.md#save-continuation-state).

### Конфигурация аудита

- **Definition**: Полученные исследованием область и условия сбора измерений одного аудита, сохранённые в его `collection-input.json`; все пути заданы относительно корня проекта, который передаётся при запуске отдельно.
- **NOT**: Постоянные настройки проекта. Их изменение принадлежит `sdd-setup` и начинается по инициативе пользователя; аудит читает их без изменения.
- **Usage**: Новый аудит заново проверяет условия по текущему проекту. Конфигурация прежнего аудита служит материалом исследования; продолжение использует конфигурацию своего аудита после проверки применимости.
- **Source**: [конфигурация аудита](../skills/sdd-architect/references/collection.md#prepare-audit-configuration).

### Оценка результата поручения

- **Definition**: Сохранённая в состоянии аудита оценка оркестратора: результат ещё не принят, принят либо требует нового поручения; содержит обоснование и ссылку на последующее поручение, когда оно создано.
- **NOT**: Сообщённый исполнителем статус завершения или решение пользователя о согласовании.
- **Source**: [приём результата поручения](../skills/sdd-architect/references/orchestration.md#accept-the-handoff).

### Задача техдолга

- **Definition**: Постоянная рабочая карточка в `memory/tech-debt/plan/tasks/<task-name>/task.md`, созданная из архитектурной рекомендации со статусом `ready` или `needs_check`. Пользователь может менять её оценку и приоритет в плане; исходная карточка аудита сохраняет историческую оценку.
- **NOT**: Задача реализации `Task` из подробного плана SDD. Совпадение файла или заголовка само по себе не устанавливает тождество задач техдолга.
- **Source**: [ведение плана техдолга](../skills/sdd-architect/references/tech-debt-plan.md).

### План техдолга

- **Definition**: Накопленный перечень задач техдолга в `memory/tech-debt/plan/` со сводной таблицей `plan.md` и отдельными карточками. Текущие оценки и приоритеты пользователя сохраняются при последующих аудитах; все `ready` предшествуют всем `needs_check`.
- **NOT**: Подробный план реализации SDD `Plan`, отчёт одного аудита или разрешение выполнять рефакторинг.
- **Source**: [ведение плана техдолга](../skills/sdd-architect/references/tech-debt-plan.md).

### Технический долг

- **Definition**: Проблемы устройства проекта, для которых исследуют причины, последствия и направления устранения. Материалы исследований и текущий план работ разделены внутри `memory/tech-debt/`.
- **NOT**: Любое превышение порога метрики: сигнал ещё требует содержательной диагностики.
- **Source**: [sdd-architect](../skills/sdd-architect/SKILL.md).

### Сбор измерений

- **Definition**: Сбор текущих свидетельств, нормализация и расчёт всех предусмотренных измерений; `collection.json` описывает параметры и исходы без таблиц значений и идентификаторов версии исходников.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Команда сбора

- **Definition**: Команда SDD CLI `sdd skill architect collect-metrics`, которая получает шесть первичных отчётов по области, заданной в `collection-input.json` текущего аудита.
- **Source**: [конфигурация аудита](../skills/sdd-architect/references/collection.md#prepare-audit-configuration).

### Измерение

- **Definition**: Одно определённое наблюдение или вычисленный показатель с единицей, популяцией и условиями применимости.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Гранулярность

- **Definition**: Уровень объекта измерения: функция, декларация, файл, класс, пакет, модуль, граф, пара или событие изменения.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Вычисляемая выборка

- **Definition**: Вычисляемая сортировка или пороговая выборка, содержащая условие и ссылки на измерения по ключам объектов.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Сигнал для исследования

- **Definition**: Результат детерминированного фильтра с условием, ссылками на измерения и ограничениями их пригодности; служит основанием для исследования исходников.
- **NOT**: Диагноз или ожидаемый эффект рекомендации.
- **Source**: [подготовка групп кандидатов](../skills/sdd-architect/references/candidate-groups.md).

### Предварительная группа кандидатов

- **Definition**: Вычисляемая группа сигналов с совпадающим определённым составом файлов либо отдельным неразрешённым объектом измерения. Сохраняет исходные объекты, вложенные сигналы и пересечения для последующей диагностики архитектором.
- **NOT**: Подтверждённая общая причина, архитектурный модуль или готовая рекомендация.
- **Source**: [подготовка групп кандидатов](../skills/sdd-architect/references/candidate-groups.md).

### Вес свидетельства

- **Definition**: Порядковый вес сигнала для диагностики эффекта, заданный политикой анализа; ноль означает отсутствие свидетельства. Поле `evidence_weights` сопоставляет веса критериям `modularity`, `regression_risk`, `change_cost_reduction`; веса не складываются и не задают ожидаемый эффект рекомендации. Ограниченная пригодность свидетельства ограничивает вес по той же политике.
- **Source**: [сигналы и веса](../skills/sdd-architect/references/measurements.md#first-pass-filters-and-evidence-weights).

### Семейство свидетельств

- **Definition**: Группа сигналов с одним ограниченным вкладом в баллы исследования. Семейство `dependency_structure` объединяет прямые зависимости между пакетами и циклы зависимостей, а `change_patterns` — совместные изменения файлов. Поле `evidence_families` сохраняет вклад и ссылки на сигналы каждого семейства.
- **NOT**: Доказанная независимость причин или дополнительный эффект рекомендации. Производный показатель не создаёт нового семейства.
- **Source**: [порядок исследования](../skills/sdd-architect/references/candidate-groups.md#order-and-select).

### Баллы исследования

- **Definition**: Значение `investigation_score`: сумма вкладов представленных семейств свидетельств в предварительной группе кандидатов. Политика анализа задаёт предельный вклад семейства при пригодном и ограниченном свидетельстве; равные суммы означают равный приоритет исследования.
- **NOT**: Тяжесть дефекта, вероятность регрессии, готовность или польза рефакторинга.
- **Source**: [порядок исследования](../skills/sdd-architect/references/candidate-groups.md#order-and-select).

### Баллы приоритета

- **Definition**: Значение `priority_score`: взвешенная сумма оценок готовой архитектурной рекомендации по модульности, снижению риска регрессий и снижению затрат на изменение. Политика анализа задаёт баллы категорий `not_shown`, `local`, `substantial` и веса критериев; равные суммы образуют одну группу приоритета.
- **NOT**: Измеренная архитектурная добротность, порядок выполнения задач или сумма весов диагностических свидетельств.
- **Source**: [ранжирование рекомендаций](../skills/sdd-architect/references/decision-output.md#check-and-rank).

### Снижение затрат на изменение

- **Definition**: Эффект `change_cost_reduction`: сокращение работы агентов и человека для выполнения и проверки характерных изменений до принятого результата. Основания включают расход токенов всех агентов, необходимый контекст, повторные попытки, ручные уточнения, проверку человеком и ожидание проверок; частота изменений учитывается в масштабе эффекта, затраты самого рефакторинга отдельно.
- **NOT**: Скорость генерации кода, стоимость распространения в графе или выведенная из размера исходников оценка токенов. Разные единицы сохраняются отдельно.
- **Source**: [оценка эффектов](../skills/sdd-architect/references/decision-output.md#judge-effects-and-readiness).

### Очередь исследования

- **Definition**: Детерминированный порядок предварительных групп кандидатов с бюджетом отбора и явными причинами выбора, покрытия другой группой или отсрочки. Архитектор уточняет состав исследования по текущим исходникам и контексту задачи.
- **NOT**: Приоритет реализации рекомендаций, который рассчитывается после диагностики.
- **Source**: [подготовка групп кандидатов](../skills/sdd-architect/references/candidate-groups.md).

### Перечень исходников

- **Definition**: Перечень текущих исходных файлов с языком и пакетом.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Сопоставление классов файлам

- **Definition**: Соответствие JVM-классов исходным файлам по атрибуту SourceFile или явному сопоставлению.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Число типов

- **Definition**: Число деклараций типов в файле по эвристике извлечения.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Число абстрактных типов

- **Definition**: Число интерфейсов и явно абстрактных типов в файле по той же эвристике.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Зависимости

- **Definition**: Уникальные направленные связи классов и их агрегаты по пакетам и модулям.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Число узлов

- **Definition**: Количество концов рёбер в выбранном графе.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Число рёбер

- **Definition**: Количество уникальных направленных рёбер выбранного графа.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Непосредственные потребители

- **Definition**: Число непосредственных потребителей узла.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Непосредственные зависимости

- **Definition**: Число непосредственных зависимостей узла.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Входящий вес

- **Definition**: Сумма весов входящих рёбер.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Исходящий вес

- **Definition**: Сумма весов исходящих рёбер.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Достижимые потребители

- **Definition**: Число достижимых потребителей с учётом самого узла.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Достижимые зависимости

- **Definition**: Число достижимых зависимостей с учётом самого узла.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Видимость потребителей

- **Definition**: Доля достижимых потребителей в популяции графа.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Видимость зависимостей

- **Definition**: Доля достижимых зависимостей в популяции графа.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Стоимость распространения

- **Definition**: Доля достижимых упорядоченных пар в квадрате числа узлов, включая диагональ.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Циклические компоненты

- **Definition**: Сильно связанные компоненты с несколькими узлами.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Связи внутри циклов

- **Definition**: Рёбра внутри циклических компонент.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Слои зависимостей

- **Definition**: Последовательное разложение графа удалением узлов без зависимостей, без потребителей или циклического ядра.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Связность модуля

- **Definition**: Доля внутреннего межпакетного веса в сумме внутреннего и граничного веса объявленного модуля.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Внешнее притяжение

- **Definition**: Распределение внешнего веса пакета по другим объявленным модулям с учётом неизвестной принадлежности.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Афферентная связанность

- **Definition**: Входящий вес пакета в применимой популяции метрик Мартина.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Эфферентная связанность

- **Definition**: Исходящий вес пакета в применимой популяции метрик Мартина.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Нестабильность пакета

- **Definition**: Показатель Мартина I, равный Ce/(Ca+Ce).
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Абстрактность пакета

- **Definition**: Показатель Мартина A, доля явно абстрактных типов.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Расстояние Мартина

- **Definition**: Показатель Мартина D, равный abs(A+I−1).
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Исторические изменения

- **Definition**: Исторические события изменений с датой, путями, numstat и полным размером changeset; ID коммита адресует событие, а не состояние аудита.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Частота изменений

- **Definition**: Число коммитов с изменением файла; групповой агрегат суммирует частоты файлов.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Добавленные строки

- **Definition**: Сумма добавленных текстовых строк за окно истории.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Удалённые строки

- **Definition**: Сумма удалённых текстовых строк за окно истории.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Объём переписанного текста

- **Definition**: Сумма добавленных и удалённых строк; бинарные изменения учитываются отдельно.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Активность группы

- **Definition**: Число различных коммитов, затронувших группу за окно истории.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Недавняя активность группы

- **Definition**: Число различных коммитов группы за включительное окно от последней даты истории; длительность окна в днях задаёт политика анализа.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Совместное изменение

- **Definition**: Степень совместного изменения пары файлов с индивидуальными частотами и общей поддержкой после фильтра больших changeset.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Неявное совместное изменение

- **Definition**: Совместное изменение без наблюдаемой прямой статической связи, с ограничениями сопоставления классов файлам.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Строки кода

- **Definition**: Число строк кода файла по scc Code.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Общее число строк

- **Definition**: Общее число строк файла по scc Lines.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Цикломатическая сложность

- **Definition**: Измеренная цикломатическая сложность функции и сумма наблюдаемой сложности файла с явной полнотой.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Когнитивная сложность

- **Definition**: Измеренная когнитивная сложность функции.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Длина метода

- **Definition**: Измеренная длина функции или метода по detekt LongMethod.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Число функций

- **Definition**: Число функций в фактической декларации, указанной инструментом.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Список параметров

- **Definition**: Число параметров в полной декларации функции или конструктора из поддерживаемого сообщения LongParameterList. При неподдерживаемом или неоднозначном синтаксисе число неизвестно. Порог анализатора задаётся политикой анализа отдельно от порога сбора detekt.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Покрытие строк

- **Definition**: Покрытие строк как covered/total; групповой показатель использует суммы счётчиков.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Покрытие ветвей

- **Definition**: Покрытие ветвей как covered/total; отсутствующий счётчик отличается от нулевого знаменателя.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Файловая адаптация CRAP

- **Definition**: Файловая адаптация CRAP на наблюдаемой сложности и покрытии строк.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Сумма файлового CRAP

- **Definition**: Сумма определённых CrapFile в группе с перечислением включённых и пропущенных файлов.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Среднее файлового CRAP

- **Definition**: Среднее определённых CrapFile в группе с той же явной популяцией.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Файлы выше порога CRAP

- **Definition**: Число измеренных файлов группы с CrapFile строго выше порога из политики анализа; порог служит отбору для чтения.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Hotspot потребителей по частоте

- **Definition**: Максимальная VisibilityIn сопоставленных классов файла, умноженная на ChangeFrequency.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Hotspot зависимостей по частоте

- **Definition**: Максимальная VisibilityOut сопоставленных классов файла, умноженная на ChangeFrequency.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Hotspot потребителей по churn

- **Definition**: Максимальная VisibilityIn сопоставленных классов файла, умноженная на Churn.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Изменения на единицу объёма кода

- **Definition**: Число изменений на заданное количество строк кода для Kotlin-файлов; политика анализа задаёт единицу объёма, минимальную частоту и минимальное CodeLines.
- **Source**: [каталог измерений архитектуры](../skills/sdd-architect/references/measurements.md).

### Агентская роль

- **Definition**: Ответственность агента в конкретном процессе SDD. Для каждой роли SDD CLI фиксирует один профиль запуска.
- **Example**: Роли `sdd-spec.explorer` и `sdd-apply.explorer` используют общий профиль `sdd-explorer`.

### Агентская сессия

- **Definition**: Независимый сеанс агентского CLI, в котором исполнитель сохраняет контекст между поручениями одного процесса работы.

### Архив изменения

- **Definition**: Сохранённый каталог завершённого изменения с его документами, исследованием и свидетельствами после проверенного переноса требований в текущие спецификации.
- **NOT**: Текущая спецификация: архив сохраняет дельту и историю её принятия.
- **Source**: [формат текущих спецификаций](../skills/sdd-shared/references/current-specifications.md).

### Архитектор

- **Definition**: Роль автора решений: в подготовке SDD-комплекта разрабатывает документы и пояснения, в архитектурном анализе исследует причины проблем и варианты изменений.
- **NOT**: Оркестратор, который ведёт диалог, поручения и состояние работы.
- **Source**: [авторская роль sdd-spec](../skills/sdd-spec/SKILL.md), [цикл архитектурного анализа](../skills/sdd-architect/SKILL.md).

### Архитектурная рекомендация

- **Definition**: Идентифицируемое направление рефакторинга для проработки с человеком в `sdd-spec`, связанное с исследованными исходниками, причиной проблемы, альтернативами, ожидаемым эффектом и открытыми проектными вопросами.
- **NOT**: Архитектурное решение: рекомендация ещё не означает, что вариант выбран или его выполнение поручено.
- **Example**: Markdown-карточка `recommendations/R1.md` из шести разделов. Статус `ready` означает достаточность оснований для проработки направления, без готового дизайна или плана реализации.
- **Source**: [формат и готовность рекомендаций](../skills/sdd-architect/references/decision-output.md).

### Архитектурное решение

- **Definition**: Запись `sdd_record: decision` с ID `DEC-…`, которая фиксирует выбор в дизайне и связывает его с требованиями изменения либо критериями целого при рефакторинге.
- **NOT**: Решение пользователя о поручении, согласовании или судьбе находки.
- **Source**: [записи изменения](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/documents.py), [записи рефакторинга](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/refactoring.py).

### Архитектурный модуль

- **Definition**: Объявленная группа пакетов с ответственностью, публичным контрактом и правилами допустимых зависимостей.
- **NOT**: Gradle-проект: структура сборки задаёт область сбора данных, но сама не доказывает архитектурную границу.
- **Source**: [определение модуля](../cli/formats/modules/declaration.md#принадлежность-кода-и-зависимости), [анализ направления изменения границы](../skills/sdd-architect/references/diagnosis.md#boundaries-to-develop-in-sdd-spec).

### База знаний

- **Definition**: Совокупность Markdown-документов проекта, доступных для поиска, структурных запросов, сопровождения и построения карты связей через `sdd-kb` и GitMark.
- **Status**: Понятие текущего эксперимента `sdd-kb`; по уточнению владельца от 2026-11-15 этот скилл пока не используется. Его модель базы знаний не задаёт состав документации для людей или долгосрочной памяти агентов.
- **NOT**: Поисковый индекс: его можно перестроить из документов.
- **Source**: [маршруты sdd-kb](../skills/sdd-kb/SKILL.md), [загрузка и индексирование документов](../skills/sdd-kb/scripts/gitmark.py), уточнение статуса в [карте контекстов](CONTEXT-MAP.md).

### Бенчмарк

- **Definition**: Сводка результатов прогонов сценариев по сравниваемым конфигурациям с оценками выполненных ожиданий, времени и расхода токенов.
- **NOT**: Один успешный сценарий или доказательство качества на задачах за пределами набора.
- **Source**: [агрегация benchmark.json](../skills/sdd-skill-conductor/scripts/aggregate_benchmark.py).

### Верификация

- **Definition**: Процесс подтверждения соответствия результата критериям на основании проверок и свидетельств.
- **Usage**: В плане `task.verification` описывает проверки задачи, а запись `sdd_record: verification` — проверки целого при рефакторинге; в ревью `lens_id: verification` задаёт аспект оценки; `verification_result` именует сохранённое заключение по критериям.
- **NOT**: Совпадение корня имени не делает описание проверки, линзу и заключение взаимозаменяемыми: их назначение задаётся соответствующим полем или типом записи.
- **Related**: Проверка, Линза, Заключение по критериям.
- **Source**: [проверки задачи](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/documents.py), [проверки целого](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/refactoring.py), [линзы ревью](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/review_policy.py), [заключение по критериям](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/verification_results.py).

### Вид работы

- **Definition**: Значение `work_kind`, выбирающее контракт `change` или `refactoring`, включая корень документов, допустимые записи и правила проверки.
- **NOT**: Версия схемы: одинаковая версия не делает контракты двух видов работы одинаковыми.
- **Source**: [выбор схемы](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/documents.py), [рабочие корни](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/paths.py).

### Возможность

- **Definition**: Способность продукта или среды выполнять определённое действие; носитель возможности и её смысл определяются контекстом употребления `capability`.
- **Usage**: В спецификации поле `capability` обозначает возможность продукта и задаёт путь области поведения; в проверке среды исследователя `capability` обозначает доступность `launch`, `read`, `write_artifacts` или `run_command`.
- **NOT**: Значение из спецификации не является разрешением или подтверждением доступности действия в среде запуска.
- **Source**: [capability спецификации](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/documents.py), [возможности среды](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/explorer.py).

### Волна исполнения

- **Definition**: Вычисляемая группа задач с одинаковыми непосредственными зависимостями и без взаимного запрета параллельного выполнения.
- **NOT**: Разрешение запустить все задачи группы: допуск дополнительно зависит от занятых файлов, ресурсов и блокировок.
- **Source**: [построение и состояние волн](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/waves.py).

### Вопрос

- **Definition**: Запись `Q-…` в обсуждении SDD-работы, которая фиксирует неопределённость и состояние её разрешения до утверждения комплекта.
- **NOT**: Необработанная рекомендация ревью: она сама по себе не становится открытым вопросом.
- **Source**: [формат обсуждения](../skills/sdd-shared/references/document-format-discussion.md), [условия готовности](../skills/sdd-shared/references/document-format-review.md).

### Выполнение

- **Definition**: Управляемый запуск реализации согласованного плана в `sdd-apply`, который хранит задачи, роли, проверки, свидетельства и переходы состояния под собственным `run_id`.
- **Example**: Состояние запуска имеет статус `active`, `blocked` или `completed` и хранится в каталоге `execution` выбранной работы.
- **Source**: [состояние исполнения](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/state.py), [контракт событий](../skills/sdd-apply/schemas/event.schema.json).

### Граф документов

- **Definition**: Представление документов базы знаний как узлов, соединённых Markdown-ссылками и типизированными отношениями из метаданных.
- **Example**: `depends_on`, `supersedes`, `documents`, `implemented_by`, `part_of`, `relates_to`.
- **Source**: [doc_edges, LINK_KEYS и cmd_map](../skills/sdd-kb/scripts/gitmark.py).

### Дизайн

- **Definition**: Нормативный документ `design.md`, который описывает устройство решения и содержит архитектурные решения, а при рефакторинге также критерии целого.
- **NOT**: План: дизайн объясняет выбранное устройство, план распределяет реализацию по задачам.
- **Source**: [типы документов](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/documents.py), [формат рефакторинга](../skills/sdd-shared/references/document-format-refactoring.md).

### Документ

- **Definition**: Адресуемый файл с содержанием проекта; в SDD-парсере `Document` представляет путь, метаданные и машинные записи прочитанного документа.
- **Example**: `document_type` определяет контракт SDD-документа, а `node_type` в базе знаний определяет тип узла её графа; эти поля принадлежат разным форматам.
- **Source**: [Document и read_document](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/documents.py), [load_doc](../skills/sdd-kb/scripts/gitmark.py).

### Документация проекта

- **Definition**: Материалы о проекте, предназначенные для людей; в карте контекстов эта область обозначается `doc` и относится к задуманной ответственности `sdd-doc`.
- **NOT**: Долгосрочная память проекта для агентов; адресат определяется назначением материала, а не форматом Markdown.
- **Status**: Состав документации пока не определён; `sdd-doc` заморожен. Его текущий глоссарий не определяет полный будущий состав документации.
- **Related**: Документ, Память проекта.
- **Source**: Уточнение владельца от 2026-11-15, сохранённое в [карте контекстов](CONTEXT-MAP.md).

### Журнал процесса

- **Definition**: Локальная последовательность событий процесса в JSONL, пополняемая без изменения уже записанных строк; сегменты относятся к сессии процесса.
- **NOT**: Авторитетное состояние выполнения `sdd-apply`: журнал служит источником процессных измерений и допускает обнаруживаемые пропуски и повторы доставки.
- **Source**: [план пилота процессных событий](../docs/decisions/research/0019-sdd-apply-process-metrics/pilot-plan.md).

### Задача

- **Definition**: Идентифицируемая единица плана с ID `TASK-…`, зависимостями, проверяемым результатом и собственными проверками.
- **NOT**: Волна исполнения или произвольное сообщение субагенту.
- **Example**: В плане статусы `pending/in_progress/done/blocked`; при исполнении действует более подробный автомат, завершающийся `accepted`.
- **Source**: [формат задач](../skills/sdd-shared/references/document-format-tasks.md), [TASK_STATES](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/state.py).

### Заключение по критериям

- **Definition**: Сохранённый `verification_result` независимого рецензента, который оценивает каждый применимый критерий по конкретному основанию и актуальным свидетельствам проверок.
- **NOT**: Код выхода команды, машинная сводка или ответ исследователя: они не заменяют оценку критериев.
- **Related**: Свидетельство, Основание.
- **Source**: [контракт заключения](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/api_help.py), [проверка роли и свидетельств](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/verification_results.py).

### Изменение

- **Definition**: SDD-работа вида `change`, которая объединяет предложение, дельту требований, дизайн, план и материалы согласования под одним `change_id` в `sdd/changes/<change-id>/`.
- **NOT**: Рефакторинг: у него другой рабочий корень и контракт, хотя поле идентичности также называется `change_id`.
- **Source**: [формат комплекта](../skills/sdd-shared/references/document-format.md), [выбор рабочего корня](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/paths.py).

### Исполнитель

- **Definition**: Роль `sdd-apply.executor`, которая реализует порученную задачу в выделенной области и исправляет её результат по возвращённым замечаниям.
- **NOT**: Независимый рецензент собственного результата.
- **Source**: [реестр ролей](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/subagents.py), [операции start и repair](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/api_help.py), [независимость заключения](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/verification_results.py).

### Исследование

- **Definition**: Работа по ограниченному вопросу с фиксацией изученных источников, выводов, пробелов и допущений до зависимого решения.
- **Example**: Поручение имеет `kind: research`; значимые результаты исследования SDD-работы сохраняются в `research.md`.
- **Source**: [контракт поручений](../skills/sdd-shared/references/explorer.md), [контракт исследования](../skills/sdd-spec/references/research.md).

### Исследователь

- **Definition**: Роль `explorer`, которая выполняет ограниченное исследование либо точно порученные проверки и возвращает наблюдения, ограничения и ссылки на результаты.
- **NOT**: Рецензент или Исполнитель: исследователь не принимает результат и не выбирает исправления.
- **Source**: [общий контракт explorer](../skills/sdd-shared/references/explorer.md).

### Карта контекстов

- **Definition**: Документ для выбора скилла по задаче, который связывает его назначение, результат, границы применения и передачи работы другим скиллам.
- **NOT**: Граф ссылок между документами, каталог установленных пакетов или утверждение, что каждый скилл образует отдельный bounded context.
- **Related**: Скилл, Граф документов, Пакет скиллов.
- **Source**: [карта контекстов ai-sdlc](CONTEXT-MAP.md).

### Контрольная точка

- **Definition**: Зафиксированное основание продолжения SDD-работы, связывающее принятую Git-точку с машинным состоянием в `state.yaml` и читаемым контекстом в `state.md`.
- **NOT**: Утверждение комплекта или разрешение на новые действия.
- **Source**: [read_checkpoint](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/documents.py), [операции checkpoint](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/checkpoints.py).

### Критерий приёмки

- **Definition**: Запись `sdd_record: acceptance` с ID `AC-…`, условиями и ожидаемым результатом, привязанная к требованию изменения либо к отдельной задаче рефакторинга.
- **NOT**: Приёмка задачи как действие; Критерий целого имеет отдельный тип записи `criterion`.
- **Example**: У локального критерия рефакторинга `lifetime` задаёт постоянную или переходную применимость.
- **Source**: [поля acceptance](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/documents.py), [локальные критерии рефакторинга](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/refactoring.py).

### Критерий целого

- **Definition**: Запись `sdd_record: criterion` в дизайне рефакторинга, описывающая результат (`purpose: result`) или сохраняемое обязательство (`purpose: preservation`) в указанной области.
- **NOT**: Локальный критерий приёмки отдельной задачи.
- **Source**: [критерии design](../skills/sdd-shared/references/document-format-refactoring.md), [поля criterion](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/refactoring.py).

### Линза

- **Definition**: Именованный аспект независимого ревью со своей областью оценки и результатом.
- **Example**: Для документов используются `consistency`, `simplicity`, `premortem`; при исполнении — `verification` и `code`.
- **Source**: [линзы документов](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/reviews.py), [линзы исполнения](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/review_policy.py).

### Настройки пользователя

- **Definition**: Личные настройки профилей запуска, которые действуют во всех проектах текущего пользователя и имеют приоритет над настройками проекта.
- **Authority**: Только `sdd-setup` изменяет их по явному выбору пользователя.
- **Source**: [Профили запуска SDD](../cli/formats/setup/settings.md).

### Настройки проекта

- **Definition**: Параметры подготовки проекта и работы скиллов `sdd-*` на уровне проекта, включая профили запуска и политики остальных скиллов.
- **Authority**: Только `sdd-setup` может изменять эти настройки; остальные скиллы используют их только для чтения.
- **NOT**: Результат аудита, состояние выполнения или содержимое долгосрочной памяти проекта.
- **Related**: Конфигурация аудита, Политика анализа.
- **Source**: Уточнение владельца от 2026-11-15, сохранённое в [карте контекстов](CONTEXT-MAP.md); текущая реализованная часть — [sdd-setup](../skills/sdd-setup/SKILL.md).

### Находка

- **Definition**: Зафиксированная проблема или рекомендация ревью с указанием затронутого места, сути и необходимого результата рассмотрения.
- **Example**: В ревью документов ID `FIND-…` уникален внутри отчёта, а полный ключ включает запуск и линзу; формат находок исполнения задаёт отдельный контракт.
- **Source**: [находки документов](../skills/sdd-shared/references/document-format-review.md), [review_result исполнения](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/api_help.py).

### Нормативная запись

- **Definition**: Машиночитаемый элемент SDD-документа, обозначенный `sdd_record` и `id` в YAML-блоке рядом с заголовком и описанный сопровождающим текстом.
- **NOT**: Любой YAML-пример в Markdown: парсер распознаёт запись по маркеру, допустимому типу и положению.
- **Source**: [разбор записей](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/documents.py), [общий формат](../skills/sdd-shared/references/document-format.md).

### Обновление памяти проекта

- **Definition**: Приведение долгосрочной памяти для агентов в соответствие с результатом изменения проекта.
- **NOT**: Обновление документации для людей, настройка скиллов или только перенос дельты требований в текущие спецификации.
- **Status**: Отдельный скилл для этой работы не назначен.
- **Related**: Память проекта, Изменение, Синхронизация спецификаций.
- **Source**: Уточнение владельца от 2026-11-15, сохранённое в [карте контекстов](CONTEXT-MAP.md).

### Ожидание сценария

- **Definition**: Проверяемое утверждение из `expectations` сценария оценки, для которого сохраняют результат `passed` и подтверждающее свидетельство.
- **NOT**: Свободное описание `expected_output`: оно описывает успех в целом, но не заменяет отдельные оцениваемые утверждения.
- **Source**: [evals.json и grading.json](../skills/sdd-skill-conductor/references/schemas.md), [агрегация ожиданий](../skills/sdd-skill-conductor/scripts/aggregate_benchmark.py).

### Оркестратор

- **Definition**: Основной агент, который координирует роли, ведёт диалог с пользователем, сохраняет поручения и решения и контролирует переходы рабочего процесса.
- **NOT**: Автоматическое имя для автора всех документов и заключений: эти обязанности распределяются по ролям выбранного процесса.
- **Source**: [координация sdd-spec](../skills/sdd-spec/SKILL.md), [общие правила координации](../skills/sdd-shared/references/coordination.md).

### Основание

- **Definition**: Зафиксированная идентичность входных документов, исходников и применимой конфигурации, относительно которой выдано поручение или получен результат.
- **Usage**: В архитектурном аудите `basis` содержит текущую область и пути исходников, конфигурации и материалов. Здесь идентичность означает адресуемые объекты; версия исходников и контрольные суммы не фиксируются и не сверяются. Другие SDD-процессы сохраняют собственные контракты основания.
- **NOT**: Обоснование решения в свободном тексте: `basis` позволяет проверять применимость результата к текущему состоянию.
- **Source**: [basis поручения](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/explorer.py), [основание проверки и заключения](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/verification_results.py).

### Пакет скиллов

- **Definition**: Объявленная в `apm.yml` подборка собственных и сторонних скиллов, распространяемая как именованная зависимость проекта.
- **NOT**: Исходник одного скилла, установленная копия или пакет переноса результата задачи.
- **Example**: `aisdlc-core` объединяет основной SDD-процесс; `aisdlc-skills` — средства разработки скиллов.
- **Source**: [пакет core](../packages/aisdlc-core/apm.yml), [пакет skills](../packages/aisdlc-skills/apm.yml), [корневой манифест](../apm.yml).

### Память проекта

- **Definition**: Долгосрочный контекст проекта, сохраняемый для работы агентов между отдельными задачами; в карте контекстов эта область обозначается `memory`.
- **NOT**: Документация для людей, контекст одного диалога или проектные настройки скиллов.
- **Related**: Документ, Документация проекта, Обновление памяти проекта, Карта контекстов.
- **Source**: Уточнение владельца от 2026-11-15, сохранённое в [карте контекстов](CONTEXT-MAP.md).

### План

- **Definition**: Документ `tasks.md`, который распределяет согласованный результат по задачам, задаёт зависимости и проверки покрытия критериев.
- **NOT**: Разрешение на выполнение: утверждённый план и поручение реализовать его имеют разные основания.
- **Source**: [задачи и проверки](../skills/sdd-shared/references/document-format-tasks.md), [вход в исполнение](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/inputs.py).

### Поручение исследователю

- **Definition**: Сохранённое задание `assignment` с идентичностью, видом `research` или `checks`, областью, основанием, разрешёнными источниками, результатами и лимитами.
- **NOT**: Задача плана: исследование может начаться до появления работы или задачи.
- **Source**: [валидация assignment](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/explorer.py), [контракт передачи](../skills/sdd-shared/references/explorer.md).

### Предложение

- **Definition**: Документ `proposal.md`, который формулирует зачем нужна SDD-работа, её цель и область до детализации решения и плана.
- **Source**: [нормативный формат](../skills/sdd-shared/references/document-format-normative.md), [формат рефакторинга](../skills/sdd-shared/references/document-format-refactoring.md).

### Приёмка задачи

- **Definition**: Переход исполнения `accept`, подтверждающий интегрированный результат задачи после проверки сохранённых свидетельств, заключения и целостности переноса.
- **NOT**: Утверждение комплекта, успешная команда или отметка `done` в плане.
- **Source**: [операции commit и accept](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/api_help.py), [состояния задач](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/state.py).

### Проверка

- **Definition**: Определённый способ получить свидетельство о критериях через команду или процедуру, с описанием ожидаемого поведения и местом определения проверки.
- **NOT**: Заключение по критериям: выполнение проверки даёт наблюдения для последующей оценки.
- **Example**: `execution_kind` различает `deterministic`, `behavioral` и `manual`; необходимость подготовки задаётся через `run.setup_required`.
- **Source**: [контракт проверки в плане](../skills/sdd-shared/references/document-format-tasks.md), [виды исполнения проверок](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/check_kinds.py).

### Профиль запуска

- **Definition**: Именованный набор параметров запуска отдельной агентской сессии. Все роли профиля используют один CLI с аргументами или Codex с моделью и effort. Профиль целиком задаётся пользователем, проектом или встроенным значением по умолчанию.
- **Source**: [Профили запуска SDD](../cli/formats/setup/settings.md).

### Процессная метрика

- **Definition**: Характеристика выполнения работы, используемая для сравнения хода, затрат, устойчивости или результатов процесса при заданной единице анализа, шкале и условиях интерпретации.
- **NOT**: Отдельное наблюдаемое значение или настройка выполнения: версия скилла и модель агента задают условия сравнения.
- **Source**: [исследование процессных метрик sdd-apply](../docs/decisions/research/0019-sdd-apply-process-metrics/research.md).

### Рабочее дерево

- **Definition**: Отдельный Git worktree задачи, в котором исполнитель готовит результат и собираются свидетельства до переноса в основное дерево.
- **NOT**: Пакет переноса: он содержит результат выбранного кандидата, а не всю рабочую среду.
- **Source**: [операции worktree, transfer и integrate](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/api_help.py).

### Разрешение на выполнение

- **Definition**: Явное поручение пользователя реализовать план, переданное в `sdd-apply` как `instruction` с фактическим текстом и источником.
- **NOT**: Утверждение комплекта или принятие контрольной точки.
- **Source**: [проверка execution_instruction](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/inputs.py), [разрешение на реализацию](../skills/sdd-shared/references/document-format-review.md).

### Ревью

- **Definition**: Независимое рассмотрение подготовленного комплекта или результата задачи по выбранным линзам с сохранением отчётов, ограничений и находок.
- **NOT**: Структурная проверка документа или запуск тестов: ревью оценивает смысл, достаточность и качество результата.
- **Source**: [формат ревью документов](../skills/sdd-shared/references/document-format-review.md), [контракты review_start и review_result](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/api_help.py).

### Редактор

- **Definition**: Роль `sdd-spec.editor`, выполняющая порученную редактуру документов в рамках процесса подготовки SDD-комплекта.
- **NOT**: Архитектор, принимающий содержательные проектные решения.
- **Source**: [реестр ролей](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/subagents.py), [редакторский проход](../skills/sdd-spec/references/editorial-pass.md).

### Реестр проверок

- **Definition**: Сохраняемый набор проверок исполнения с идентификаторами, подтверждённой ревизией и контролируемыми изменениями состава.
- **NOT**: Список уже успешных запусков: свидетельства относятся к конкретной проверке и состоянию реестра.
- **Source**: [выбор, пересмотр и подтверждение проверок](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/check_registry.py).

### Рефакторинг

- **Definition**: Вид SDD-работы `refactoring` с отдельным контрактом дизайна, критериями результата и сохранения обязательств, локальными критериями задач и проверками целого.
- **Example**: Активный формат использует `sdd/refactoring/<change-id>/`; принадлежность определяется `work_kind`, а не наличием слова «рефакторинг» в тексте.
- **Source**: [контракт рефакторинга](../skills/sdd-shared/references/document-format-refactoring.md), [поля и типы записей](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/refactoring.py).

### Рецензент

- **Definition**: Роль независимой оценки документов или результата исполнения в назначенной линзе с сохранением заключения и находок.
- **NOT**: Исследователь, который выполняет порученные проверки; автор результата не может выдать независимое заключение о собственной работе.
- **Source**: [роли reviewer](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/subagents.py), [независимость проверки критериев](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/verification_results.py).

### Решение пользователя

- **Definition**: Запись `sdd_record: user` с ID `USER-…`, фактическим ответом пользователя, областью, датой и основанием, которая фиксирует конкретное поручение, согласование или выбор.
- **NOT**: Предположение агента о согласии или архитектурное решение `DEC-…`.
- **Example**: `kind: document_approval`, `planning_command`, `finding_disposition`, `review_consent`, `review_waiver` или `state_acceptance` имеют разные области действия.
- **Source**: [USER-записи](../skills/sdd-shared/references/document-format-review.md), [структурная проверка согласований](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/reviews.py).

### Свидетельство

- **Definition**: Сохранённое наблюдение или артефакт проверки с происхождением и привязкой к исследованному состоянию, на которое может опираться заключение.
- **Usage**: В архитектурном аудите наблюдение адресуется путём и ключом объекта измерения. Оно описывает популяцию, способ измерения и ограничения без привязки к идентификатору версии исходников.
- **NOT**: Само заключение об успешности критерия; неизвестные показатели сохраняются неизвестными.
- **Source**: [машинные сводки и ссылки на артефакты](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/check_summary.py), [применимость evidence_refs](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/verification_results.py).

### Сессия процесса

- **Definition**: Один явно открытый интервал работы оркестратора со сбором событий `sdd-apply`, объединяющий несколько вызовов его команд под одним идентификатором.
- **NOT**: Отдельный процесс CLI, роль агента или выполнение плана: одно выполнение может продолжаться в нескольких сессиях процесса.
- **Source**: [границы сессии в плане пилота](../docs/decisions/research/0019-sdd-apply-process-metrics/pilot-plan.md).

### Синхронизация спецификаций

- **Definition**: Перенос реализованную дельту требований в текущие спецификации и последующее архивирование завершённого изменения после проверки полноты переноса.
- **Status**: Исторический процесс. Скилл снят с поставки.
- **NOT**: Синхронизация Git-веток, установка скиллов или выполнение плана.
- **Source**: [историческое описание скилла](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-sync/SKILL.md), уточнение владельца от 2026-11-15 в [карте контекстов](CONTEXT-MAP.md).

### Скилл

- **Definition**: Именованная единица агентского поведения с условиями применения и инструкциями в `SKILL.md`, дополненная необходимыми справочниками, скриптами и ресурсами.
- **NOT**: Субагент или пакет скиллов: скилл задаёт метод работы, а роль определяет ответственность исполнителя.
- **Source**: [исходник sdd-shared](../skills/sdd-shared/SKILL.md), [упаковка скилла](../skills/sdd-skill-conductor/scripts/package_skill.py).

### Снимок

- **Definition**: Зафиксированное представление исследованного состояния файлов и их идентичности, с которым сравнивают основание анализа или проверки.
- **NOT**: Контрольная точка: снимок сам по себе не фиксирует принятое пользователем состояние работы.
- **Source**: [снимки SDD-документов](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/snapshots.py). Архитектурный аудит использует Collection без фиксации версии исходников.

### Событие процесса

- **Definition**: Неизменяемая типизированная запись наблюдаемого факта процесса с идентификатором, временем и происхождением, из которой можно получить процессные измерения.
- **NOT**: Запрос на переход исполнения или рассчитанная метрика: запрос может быть отклонён, а одна метрика может требовать нескольких событий.
- **Source**: [контракт событий пилота](../docs/decisions/research/0019-sdd-apply-process-metrics/pilot-plan.md).

### Спецификация

- **Definition**: Нормативный документ `document_type: spec` обычного изменения, который описывает дельту требований одной области поведения и её критерии приёмки.
- **NOT**: Текущая спецификация: дельта хранит операции изменения и ссылки на исходные требования.
- **Example**: `specs/<capability>/spec.md`; здесь `capability` обозначает возможность продукта, описанную в статье «Возможность».
- **Source**: [разбор spec](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/documents.py), [междокументная проверка](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/validation.py).

### Сценарий оценки

- **Definition**: Элемент `evals` с идентификатором, пользовательским запросом, ожидаемым результатом и при необходимости входными файлами и проверяемыми ожиданиями.
- **NOT**: Один прогон: один сценарий может выполняться повторно и в нескольких конфигурациях бенчмарка.
- **Source**: [схема evals.json](../skills/sdd-skill-conductor/references/schemas.md), [разделение набора сценариев](../skills/sdd-skill-conductor/scripts/split_evals.py).

### Текущая спецификация

- **Definition**: Документ, описывающий действующее поведение области системы после применённых изменений, по умолчанию в `sdd/specs/<capability>/spec.md`.
- **NOT**: Спецификация изменения или первоначальный запуск проверок.
- **Example**: В контексте нормативных документов называется `baseline`; употребление этого имени при выполнении проверок описано в статье «Точка отсчёта».
- **Source**: [формат текущих спецификаций](../skills/sdd-shared/references/current-specifications.md), [разрешение source.path](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/validation.py).

### Точка отсчёта

- **Definition**: Опорное состояние для сравнения, обозначаемое `baseline`; предмет сравнения определяется документом или стадией процесса.
- **Usage**: В спецификациях это действующее поведение, относительно которого описывается дельта требований; в исполнении `stage: baseline` и `baseline_checks` фиксируют проверки исходного состояния до правок реализации.
- **NOT**: Результаты исходных проверок не задают нормативные требования, а текущая спецификация сама по себе не подтверждает состояние тестов.
- **Related**: Текущая спецификация, Проверка.
- **Source**: [текущие спецификации](../skills/sdd-shared/references/current-specifications.md), [разрешение исходного требования](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/validation.py), [исходные проверки](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/verification.py).

### Требование

- **Definition**: Запись `sdd_record: requirement` с ID `REQ-…`, описывающая требуемое поведение и связанная хотя бы с одним критерием приёмки.
- **NOT**: Задача реализации или архитектурное решение о способе выполнения требования.
- **Example**: В дельте `operation: add|modify|remove` задаёт изменение поведения; `modify` и `remove` ссылаются на исходное требование через `source`. В текущей спецификации применённая операция уже отражена в тексте.
- **Source**: [нормативный формат](../skills/sdd-shared/references/document-format-normative.md), [поля requirement](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-shared/scripts/sdd_shared/documents.py), [формат текущих спецификаций](../skills/sdd-shared/references/current-specifications.md).

### Требование к проекту

- **Definition**: Условие готовности проекта или его рабочей среды к агентной разработке, проверяемое `sdd-setup`; задаёт обязательность, наблюдаемый критерий соответствия и способ исправления.
- **NOT**: Нормативная запись `REQ-…` о поведении продукта из SDD-спецификации.
- **Example**: Установленная mise, запуск которой возвращает её версию.
- **Related**: Аудит проекта.
- **Source**: [требования к проекту](../skills/sdd-setup/references/project-audit.md).

### Утверждение комплекта

- **Definition**: Решение пользователя `kind: document_approval`, утверждающее текущий комплект SDD-документов вместе с планом после разрешения открытых вопросов.
- **NOT**: Разрешение на выполнение: оно должно иметь собственное поручение, даже если оба решения сообщены вместе.
- **Source**: [document_approval и готовность](../skills/sdd-shared/references/document-format-review.md), [проверка входа в sdd-apply](https://github.com/AndrMoiseev/ai-sdlc/blob/c0e05861362d64f2250e69e6793d43bf29635830/skills/sdd-apply/scripts/lib/inputs.py).

### Флейвор модуля

- **Definition**: Необязательная семантическая пометка, которая указывает, ради какой ответственности выделен архитектурный модуль.
- **Usage**: Поле `flavor` в собственной декларации модуля. Флейвор помогает выбирать вопросы для архитектурного ревью.
- **Source**: [значения и примеры в справочнике модулей](../cli/formats/modules/declaration.md#флейвор-модуля).

### Эвристика

- **Definition**: Контекстное правило проектирования или ревью из `sdd-code-design`, которое помогает оценивать устройство программы с учётом задачи и проектной политики.
- **NOT**: Безусловный закон или численная оценка качества архитектуры.
- **Source**: [принципы sdd-code-design](../skills/sdd-code-design/SKILL.md).

## Forbidden

Подтверждённых запретов на конкретные имена пока нет. Наличие технического слова
в реализации не является основанием запрещать его во всём проекте.

## Legacy

Подтверждённых замен устаревших доменных имён не зафиксировано. Исторические
каталоги и сторонние названия не объявлены совместимыми псевдонимами.

## Unresolved

Открытых вопросов именования по проверенным употреблениям сейчас нет.
