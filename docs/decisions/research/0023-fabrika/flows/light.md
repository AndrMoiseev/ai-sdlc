# Обычная правка · `light`

[Каталог](README.md) · [df-router](https://github.com/smixs/fabrika/blob/9dac1da2d85372b9afd3702b7ef1d3345fb660e2/skills/df-router/SKILL.md) · [fabrika](https://github.com/smixs/fabrika/blob/9dac1da2d85372b9afd3702b7ef1d3345fb660e2/skills/fabrika/SKILL.md) · [docs/adr/0014-ordinary-edit-without-gates.md](https://github.com/smixs/fabrika/blob/9dac1da2d85372b9afd3702b7ef1d3345fb660e2/docs/adr/0014-ordinary-edit-without-gates.md) · [df L437-L463](https://github.com/smixs/fabrika/blob/9dac1da2d85372b9afd3702b7ef1d3345fb660e2/bin/df#L437-L463) · [df L2069-L2100](https://github.com/smixs/fabrika/blob/9dac1da2d85372b9afd3702b7ef1d3345fb660e2/bin/df#L2069-L2100)

Один ясный баг, поле, команда или небольшая правка экрана. В репозитории уже установлен `df`, а другие задачи не блокируют изменение кода.

| Шаг | Условие и действие | Скиллы Fabrika | Параллель в SDD |
|---|---|---|---|
| 1 | Проверить, что смысл один, нет переноса данных или выпуска. При неясной причине сначала воспроизвести сбой. Если уже активен другой маршрут, прочитать `next`. | [`df-router`](df-router.md), [`diagnosing-bugs`](diagnosing-bugs.md) | До выбора SDD такую правку можно делать вне пары. Внутри `sdd-spec` даже компактное изменение получает критерии. |
| 2 | Изменить поведение вместе с тестом без `init`, анкет и документов. Если нужен цикл от падающего теста, применить TDD. Для явной просьбы «как фабрика» дополнительно показать пойманную ошибку. | [`fabrika`](fabrika.md), [`tdd`](tdd.md) | В `sdd-apply` исполнитель получает задачу плана и критерии. Один успешный тест не заменяет полный прогон. |
| 3 | Просмотреть сигналы об ослаблении тестов и секретах. Обычный флаг требует разбора, подозрение на секрет может остановить коммит. Если проявился критический признак, перейти к [независимой приёмке критической правки](critical.md). | `df` (CLI), [`secrets`](secrets.md), [`acceptance`](acceptance.md) | Рецензент качества оценивает достаточность проверок независимо от такого детектора. |
| 4 | При коммите Git проверяет индекс. Если преград нет, сообщить, что изменилось, какой пример проверен и где осталась неопределённость. Для выкладки начать [feature](feature.md). | Git, `df` (CLI), [`fabrika`](fabrika.md) | Только `transfer` создаёт коммит задачи, а за ним следует проверка целой ветки. Публикация отдельна. |

Ориентир в 200 строк из маршрутизатора не равен автоматическому запрету. Код вычисляет `big`, но `PLAN` не превращает `light` в `new`. Также `light` не требует записи `run test` для каждого обычного коммита.

**Источники SDD** · [этапы подготовки](https://github.com/AndrMoiseev/ai-sdlc/blob/759ef187fb4ac439652291d97212bdd4b5b428e8/src/skills/sdd-spec/references/workflow.md) · [работа исполнителя](https://github.com/AndrMoiseev/ai-sdlc/blob/759ef187fb4ac439652291d97212bdd4b5b428e8/src/skills/sdd-apply/references/executor.md) · [ревью и судья](https://github.com/AndrMoiseev/ai-sdlc/blob/759ef187fb4ac439652291d97212bdd4b5b428e8/src/skills/sdd-apply/references/review.md) · [перенос и приёмка](https://github.com/AndrMoiseev/ai-sdlc/blob/759ef187fb4ac439652291d97212bdd4b5b428e8/src/skills/sdd-apply/references/transfer.md)
