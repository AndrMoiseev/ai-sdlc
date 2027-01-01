# Большая функция по частям

[Каталог](README.md) · [fabrika](https://github.com/smixs/fabrika/blob/9dac1da2d85372b9afd3702b7ef1d3345fb660e2/skills/fabrika/SKILL.md) · [df-router](https://github.com/smixs/fabrika/blob/9dac1da2d85372b9afd3702b7ef1d3345fb660e2/skills/df-router/SKILL.md) · [docs/adr/0014-ordinary-edit-without-gates.md](https://github.com/smixs/fabrika/blob/9dac1da2d85372b9afd3702b7ef1d3345fb660e2/docs/adr/0014-ordinary-edit-without-gates.md) · [df L450-L483](https://github.com/smixs/fabrika/blob/9dac1da2d85372b9afd3702b7ef1d3345fb660e2/bin/df#L450-L483)

Составной запрос в существующем проекте. У `df` нет отдельного режима для большого размера. `feature` нужен при подготовке выпуска.

| Шаг | Условие и действие | Скиллы Fabrika | Параллель в SDD |
|---|---|---|---|
| 1 | Сверить состояние и разделить новый продукт, миграцию и расширение. Если границы неясны, выяснить решения с человеком. Сам объём не доказывает, что нужен `new`. | [`df-router`](df-router.md), [`grilling`](grilling.md) | `sdd-spec` уточняет постановку, фиксирует ограничения, выделяет связанные требования. |
| 2 | Наметить самодостаточные части. Если уже есть спецификация и билеты, можно использовать граф зависимостей. Для обычных частей обязательного файла `07-tasks.md` нет. | [`df-router`](df-router.md), [`implement-spec`](implement-spec.md) | В плане SDD каждому критерию нужна задача. Оркестратор использует действующую редакцию и зависимости. |
| 3 | Проводить каждую часть с тестом как [обычную правку](light.md). При разделении между агентами разнести файлы и общие ресурсы. Деньги, доступ и персональные данные ведут в [отдельную приёмку](critical.md). | [`df-router`](df-router.md), [`agent-comms`](agent-comms.md), [`acceptance`](acceptance.md) | В `sdd-apply` для каждой задачи обязательны полный прогон и два независимых ревью, включая малые части. |
| 4 | После очередной части проверить интеграцию и решить, остались ли части. Повторить цикл либо перед выпуском открыть [feature](feature.md) с единой целью и проверкой. | [`df-router`](df-router.md) | В SDD после каждого переноса пересчитывается доступность задач, после последнего проверяются все критерии на итоговом коммите. |
| 5 | Если запланирован выпуск, проверить код и тесты всей версии и передать её на независимую приёмку. Если нужна только доработка, закончить отчётом, не запуская выпуск. | [`acceptance`](acceptance.md), [`post-release`](post-release.md) | Результат `finish` — локальная ветка и отчёт в обоих случаях. |

Один обзор перед выпуском не отменяет проверок критического кода при промежуточных коммитах. Самостоятельный [исполнитель спецификации](implement-spec.md) описывает более строгую организацию параллельной работы, чем короткая рекомендация маршрутизатора.

**Источники SDD** · [этапы подготовки](https://github.com/AndrMoiseev/ai-sdlc/blob/759ef187fb4ac439652291d97212bdd4b5b428e8/src/skills/sdd-spec/references/workflow.md) · [решения и план](https://github.com/AndrMoiseev/ai-sdlc/blob/759ef187fb4ac439652291d97212bdd4b5b428e8/src/skills/sdd-spec/references/plan.md) · [распределение задач](https://github.com/AndrMoiseev/ai-sdlc/blob/759ef187fb4ac439652291d97212bdd4b5b428e8/src/skills/sdd-apply/references/orchestration.md) · [перенос и приёмка](https://github.com/AndrMoiseev/ai-sdlc/blob/759ef187fb4ac439652291d97212bdd4b5b428e8/src/skills/sdd-apply/references/transfer.md)
