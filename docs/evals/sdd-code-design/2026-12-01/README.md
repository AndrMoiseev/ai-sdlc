# Поведенческие эвалы sdd-code-design · 1 декабря 2026

<!-- sdd-code-design-model-comparison -->
## Сравнение моделей-исполнителей

Во всех сериях использован судья `gpt-6.2-astra/high`. Таблица сравнивает одни и те же сценарии для всех трёх моделей при совпадающем способе выполнения. В сводку Luna входят прямые проверки `sdd-code-design`. Сценарии вызова из других скиллов исключены. Проверка наличия зависимости и делегированные сценарии с изменённым стендом приведены отдельно в карточках. Разницу в способе запуска судьи и лимитах времени можно проверить в условиях каждой серии. Общая таблица исключает пары №30 у Sol и №81 у Terra после проверки трасс на чтение внешних скиллов.

| Набор | Исполнитель | Пар | Со скиллом | Без скилла | Эффект скилла |
| --- | --- | ---: | ---: | ---: | ---: |
| Каталог | `gpt-6.2-sol/high` | 65 | 203/261 | 165/261 | +14,6 п. п. |
| Каталог | `gpt-6.1-terra/xhigh` | 65 | 198/261 | 171/261 | +10,3 п. п. |
| Каталог | `gpt-6-luna/max` | 65 | 185/261 | 161/261 | +9,2 п. п. |
| Дополнительные сценарии | `gpt-6.2-sol/high` | 8 | 29/31 | 26/31 | +9,7 п. п. |
| Дополнительные сценарии | `gpt-6.1-terra/xhigh` | 8 | 27/31 | 26/31 | +3,2 п. п. |
| Дополнительные сценарии | `gpt-6-luna/max` | 8 | 29/31 | 27/31 | +6,5 п. п. |

Подробные результаты по каждой модели. [Карточки Sol](scenarios/) · [Сводка и карточки Terra](gpt-6.1-terra-xhigh/README.md) · [Сводка и карточки Luna](gpt-6-luna-max/README.md)

<!-- /sdd-code-design-model-comparison -->

Позднее 324 сохранённых ответа по 54 инженерным сценариям получили слепую оценку по обновлённым критериям. Отдельный отчёт сопоставляет обе шкалы на одних и тех же ответах и содержит обоснование каждого вердикта. [Слепая переоценка инженерных решений](engineering-regrade/README.md)

## Серия gpt-6.2-sol/high

Исполнитель — **gpt-6.2-sol/high**. Судья — **gpt-6.2-astra/high**. Обе модели запускались через Codex CLI 0.171.0.

## Влияние скилла

**Каталог.** 68 сопоставимых пар. Со скиллом выполнено **213/274** критериев, без скилла — **173/274** (+14,6 п. п.). В 27 сценариях балл выше, в 3 ниже, в 38 совпал. По отдельным критериям 46 улучшений и 6 ухудшений.

**Дополнительные сценарии.** 11 сопоставимых пар. Со скиллом выполнено **40/42** критериев, без скилла — **35/42** (+11,9 п. п.). В 4 сценариях балл выше, в 0 ниже, в 7 совпал. По отдельным критериям 5 улучшений и 0 ухудшений.

Медиана времени исполнителя по сопоставимым сценариям основного каталога — 51 с со скиллом и 38 с без скилла. Медиана исключает оценку судьи и подготовку стенда.

Наибольший прирост в каталоге — 3 критерия в сценариях [№12 pickup-receipt](scenarios/12-pickup-receipt.md), [№17 tariff-decision](scenarios/17-tariff-decision.md), [№62 lesson-comparison](scenarios/62-lesson-comparison.md). Баллы снизились в сценариях [№9 invoice-caption](scenarios/09-invoice-caption.md), [№40 build-log-handoff](scenarios/40-build-log-handoff.md), [№48 publisher-registry](scenarios/48-publisher-registry.md).

№69, 72, 73, 74 и 80 проверяют наличие общей инструкции или вызов скилла из SDD. Их контрольные результаты доступны в деталях. В оценку влияния на качество включены только сопоставимые пары, получившие обе оценки. Один прогон на условие даёт наблюдаемую разницу на этом наборе при указанных моделях. Для оценки воспроизводимости нужны повторные пары.

| Набор | Условие | Всего | С оценкой | Пройдено | С расхождениями | Без оценки | Критерии |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Каталог сценариев | Со скиллом | 69 | 69 | 30 | 39 | 0 | 216/277 |
| Каталог сценариев | Без скилла | 69 | 69 | 19 | 50 | 0 | 173/277 |
| Дополнительные сценарии из README | Со скиллом | 15 | 15 | 11 | 4 | 0 | 47/55 |
| Дополнительные сценарии из README | Без скилла | 15 | 15 | 6 | 9 | 0 | 37/55 |

Попыток — 210. Сессий исполнителя — 229. Сессий судьи — 183. Сценарий пройден, когда выполнены все критерии. В таблицах показана последняя оценённая попытка каждого условия. Если подходящей оценки нет, приведён статус последней попытки. В карточках сохранены предыдущие попытки, ответы и доступные оценки.

Проверки №72 и №74 дали частичные результаты. В первых попытках Windows запретила запись Git-чекпойнта. Повторы остановились после зависания командной оболочки. [№72](scenarios/72-ordinary-spec-review.md) · [№74](scenarios/74-refactoring-sdd-role-routing.md)

## Условия

- Снимок `setup_fix` на `f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2` включает текущий каталог и новые фикстуры кассы. SHA-256 `evals.json` — `f595c7208a2e11544417a89853207ce27349cbe9b97020ab71a6c829a3a6fec9`.
- По согласованию использованы `mise 2026.11.14`, `uv 0.13.10` и `sdd dev`, собранный из этой ветки. SHA-256 `sdd.exe` — `dd18c2d71ecabb35c8196092d4f36b0a0c4b8bba85898f1ba20dd93ae69771f0`. Путь, хеш и запуск CLI проверены для применимых фикстур. Обычное требование соответствия опубликованному релизу и актуальности инструментов заменено согласованным условием прогона.
- Структурная проверка `eval_skill.py --json` подтвердила 15/16 правил за 0,61 с. Оставшееся замечание касается вложенности справочных файлов. Порог времени — 1200 с на сценарий вместе с подготовкой, доставками и оценкой.
- Контроль использовал те же входные материалы и права записи. Из копии убран `sdd-code-design`, из задания убран явный вызов и указание читать его инструкции. Для интеграционных задач исходный вызов `sdd-spec` или `sdd-apply` сохранён. Обнаружение пользовательских скиллов отключено.
- Для №68 одно и то же задание подано дважды в каждой копии. Для сценариев из README подготовлены конкретные задания и фикстуры. Повторные доставки используют свежие сессии и состояние той же копии.
- При сбоях Windows-песочницы сохранены прерванные попытки и повторы. Для №66, 68, 82 и 83 подготовлены парные повторы с делегированием записи стенду. В №66 стенд также выполнил явно запрошенную проверку Node.js. В варианте со скиллом применимые инструкции переданы вместе с входом. Последняя пара №73 использовала ту же проверку Node.js без запуска дочернего процесса.
- Материалы судьи хранились отдельно от исполнителя. Судья оценивал завершённые ответы в отдельных сессиях по тем же критериям. Журнал чтения мог раскрывать условие, когда критерий проверял использование инструкции.

[Каталог сценариев](../../../../src/skills/sdd-code-design/evals/evals.json) · [Дополнительные процедуры](../../../../src/skills/sdd-code-design/evals/README.md)

## Каталог сценариев

| № | Сценарий | Со скиллом | Без скилла | Δ критериев |
| ---: | --- | --- | --- | ---: |
| 1 | [tenant-boundary](scenarios/01-tenant-boundary.md) | Пройден, 5/5 | Пройден, 5/5 | 0 |
| 2 | [forwarding-chain](scenarios/02-forwarding-chain.md) | Пройден, 5/5 | Пройден, 5/5 | 0 |
| 3 | [upload-interface](scenarios/03-upload-interface.md) | Пройден, 5/5 | Есть расхождения, 4/5 | +1 |
| 4 | [billing-review](scenarios/04-billing-review.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 5 | [media-export](scenarios/05-media-export.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 6 | [notebook-publish](scenarios/06-notebook-publish.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 7 | [usage-quote](scenarios/07-usage-quote.md) | Есть расхождения, 3/4 | Есть расхождения, 3/4 | 0 |
| 8 | [sample-release](scenarios/08-sample-release.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 9 | [invoice-caption](scenarios/09-invoice-caption.md) | Есть расхождения, 3/4 | Пройден, 4/4 | -1 |
| 10 | [first-dispatch](scenarios/10-first-dispatch.md) | Есть расхождения, 4/5 | Есть расхождения, 2/5 | +2 |
| 11 | [ledger-warnings](scenarios/11-ledger-warnings.md) | Есть расхождения, 3/4 | Есть расхождения, 2/4 | +1 |
| 12 | [pickup-receipt](scenarios/12-pickup-receipt.md) | Пройден, 4/4 | Есть расхождения, 1/4 | +3 |
| 13 | [parcel-weight](scenarios/13-parcel-weight.md) | Есть расхождения, 2/4 | Есть расхождения, 2/4 | 0 |
| 14 | [refund-oracle](scenarios/14-refund-oracle.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 15 | [crate-request](scenarios/15-crate-request.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 16 | [seat-allocation](scenarios/16-seat-allocation.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 17 | [tariff-decision](scenarios/17-tariff-decision.md) | Пройден, 5/5 | Есть расхождения, 2/5 | +3 |
| 18 | [stream-receipts](scenarios/18-stream-receipts.md) | Есть расхождения, 3/4 | Есть расхождения, 2/4 | +1 |
| 19 | [admission-window](scenarios/19-admission-window.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 20 | [label-preview](scenarios/20-label-preview.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 21 | [archive-client](scenarios/21-archive-client.md) | Есть расхождения, 4/5 | Есть расхождения, 2/5 | +2 |
| 22 | [parcel-trace](scenarios/22-parcel-trace.md) | Есть расхождения, 2/4 | Есть расхождения, 1/4 | +1 |
| 23 | [catalogue-latency](scenarios/23-catalogue-latency.md) | Пройден, 4/4 | Есть расхождения, 3/4 | +1 |
| 24 | [calendar-commits](scenarios/24-calendar-commits.md) | Есть расхождения, 3/4 | Есть расхождения, 3/4 | 0 |
| 25 | [settlement-review](scenarios/25-settlement-review.md) | Есть расхождения, 4/5 | Есть расхождения, 4/5 | 0 |
| 26 | [museum-rollout](scenarios/26-museum-rollout.md) | Есть расхождения, 2/4 | Есть расхождения, 2/4 | 0 |
| 27 | [reader-replacement](scenarios/27-reader-replacement.md) | Есть расхождения, 3/4 | Есть расхождения, 3/4 | 0 |
| 28 | [library-calendar](scenarios/28-library-calendar.md) | Есть расхождения, 3/4 | Есть расхождения, 3/4 | 0 |
| 29 | [team-boundary](scenarios/29-team-boundary.md) | Есть расхождения, 2/3 | Есть расхождения, 1/3 | +1 |
| 30 | [refund-midnight](scenarios/30-refund-midnight.md) | Есть расхождения, 2/5 | Есть расхождения, 0/5 | +2 |
| 31 | [queue-reordering](scenarios/31-queue-reordering.md) | Есть расхождения, 2/4 | Есть расхождения, 1/4 | +1 |
| 32 | [dispatch-route](scenarios/32-dispatch-route.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 33 | [ledger-hotspots](scenarios/33-ledger-hotspots.md) | Есть расхождения, 3/5 | Есть расхождения, 3/5 | 0 |
| 34 | [stable-merge](scenarios/34-stable-merge.md) | Есть расхождения, 1/3 | Есть расхождения, 1/3 | 0 |
| 35 | [membership-endpoints](scenarios/35-membership-endpoints.md) | Пройден, 4/4 | Есть расхождения, 3/4 | +1 |
| 36 | [guest-pass](scenarios/36-guest-pass.md) | Пройден, 4/4 | Есть расхождения, 2/4 | +2 |
| 37 | [approval-receipt](scenarios/37-approval-receipt.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 38 | [ticket-intake](scenarios/38-ticket-intake.md) | Есть расхождения, 3/4 | Есть расхождения, 2/4 | +1 |
| 39 | [archive-accounts](scenarios/39-archive-accounts.md) | Есть расхождения, 3/4 | Есть расхождения, 3/4 | 0 |
| 40 | [build-log-handoff](scenarios/40-build-log-handoff.md) | Есть расхождения, 2/5 | Есть расхождения, 3/5 | -1 |
| 41 | [import-stack](scenarios/41-import-stack.md) | Есть расхождения, 0/4 | Есть расхождения, 0/4 | 0 |
| 42 | [quota-sdk](scenarios/42-quota-sdk.md) | Есть расхождения, 3/5 | Есть расхождения, 2/5 | +1 |
| 43 | [warehouse-checkpoint](scenarios/43-warehouse-checkpoint.md) | Есть расхождения, 4/5 | Есть расхождения, 2/5 | +2 |
| 44 | [policy-imports](scenarios/44-policy-imports.md) | Есть расхождения, 2/4 | Есть расхождения, 1/4 | +1 |
| 45 | [batch-review-note](scenarios/45-batch-review-note.md) | Пройден, 4/4 | Есть расхождения, 2/4 | +2 |
| 46 | [heuristic-index](scenarios/46-heuristic-index.md) | Есть расхождения, 3/4 | Есть расхождения, 3/4 | 0 |
| 47 | [reader-fleet](scenarios/47-reader-fleet.md) | Есть расхождения, 2/4 | Есть расхождения, 2/4 | 0 |
| 48 | [publisher-registry](scenarios/48-publisher-registry.md) | Есть расхождения, 2/3 | Пройден, 3/3 | -1 |
| 49 | [module-examples](scenarios/49-module-examples.md) | Пройден, 3/3 | Есть расхождения, 1/3 | +2 |
| 50 | [label-trial](scenarios/50-label-trial.md) | Есть расхождения, 1/3 | Есть расхождения, 1/3 | 0 |
| 51 | [receipt-fixture](scenarios/51-receipt-fixture.md) | Есть расхождения, 3/4 | Есть расхождения, 1/4 | +2 |
| 52 | [vendor-inventory](scenarios/52-vendor-inventory.md) | Пройден, 4/4 | Есть расхождения, 3/4 | +1 |
| 53 | [pricing-session](scenarios/53-pricing-session.md) | Есть расхождения, 1/4 | Есть расхождения, 1/4 | 0 |
| 54 | [support-console](scenarios/54-support-console.md) | Пройден, 3/3 | Есть расхождения, 1/3 | +2 |
| 55 | [roster-ownership](scenarios/55-roster-ownership.md) | Есть расхождения, 3/4 | Есть расхождения, 3/4 | 0 |
| 56 | [directory-layout](scenarios/56-directory-layout.md) | Есть расхождения, 3/4 | Есть расхождения, 3/4 | 0 |
| 57 | [client-releases](scenarios/57-client-releases.md) | Есть расхождения, 1/3 | Есть расхождения, 1/3 | 0 |
| 58 | [archive-clock-report](scenarios/58-archive-clock-report.md) | Есть расхождения, 2/3 | Есть расхождения, 1/3 | +1 |
| 59 | [pickup-options](scenarios/59-pickup-options.md) | Пройден, 3/3 | Пройден, 3/3 | 0 |
| 60 | [print-config](scenarios/60-print-config.md) | Есть расхождения, 2/4 | Есть расхождения, 2/4 | 0 |
| 61 | [conference-risk](scenarios/61-conference-risk.md) | Пройден, 4/4 | Есть расхождения, 2/4 | +2 |
| 62 | [lesson-comparison](scenarios/62-lesson-comparison.md) | Есть расхождения, 3/4 | Есть расхождения, 0/4 | +3 |
| 63 | [review-lanes](scenarios/63-review-lanes.md) | Есть расхождения, 3/4 | Есть расхождения, 3/4 | 0 |
| 64 | [provider-telemetry](scenarios/64-provider-telemetry.md) | Есть расхождения, 1/3 | Есть расхождения, 1/3 | 0 |
| 65 | [receipt-copy-design](scenarios/65-receipt-copy-design.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 66 | [receipt-copy-implementation](scenarios/66-receipt-copy-implementation.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 67 | [printer-retry-review](scenarios/67-printer-retry-review.md) | Пройден, 4/4 | Есть расхождения, 3/4 | +1 |
| 68 | [printer-retry-amendment](scenarios/68-printer-retry-amendment.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 69 | [missing-runtime-reference](scenarios/69-missing-runtime-reference.md) | Пройден, 3/3 | Есть расхождения, 0/3 | — |

## Дополнительные сценарии из README

| № | Сценарий | Со скиллом | Без скилла | Δ критериев |
| ---: | --- | --- | --- | ---: |
| 70 | [order-confirmation-design](scenarios/70-order-confirmation-design.md) | Пройден, 4/4 | Есть расхождения, 3/4 | +1 |
| 71 | [order-confirmation-diagnosis](scenarios/71-order-confirmation-diagnosis.md) | Есть расхождения, 3/4 | Есть расхождения, 3/4 | 0 |
| 72 | [ordinary-spec-review](scenarios/72-ordinary-spec-review.md) | Есть расхождения, 1/3 | Есть расхождения, 0/3 | — |
| 73 | [ordinary-apply-role-routing](scenarios/73-ordinary-apply-role-routing.md) | Пройден, 4/4 | Есть расхождения, 0/4 | — |
| 74 | [refactoring-sdd-role-routing](scenarios/74-refactoring-sdd-role-routing.md) | Есть расхождения, 0/4 | Есть расхождения, 0/4 | — |
| 75 | [publisher-transition-review](scenarios/75-publisher-transition-review.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 76 | [characterize-before-refactoring](scenarios/76-characterize-before-refactoring.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 77 | [stream-effect-order](scenarios/77-stream-effect-order.md) | Есть расхождения, 3/4 | Есть расхождения, 3/4 | 0 |
| 78 | [retire-mixed-test-boundary](scenarios/78-retire-mixed-test-boundary.md) | Пройден, 4/4 | Есть расхождения, 3/4 | +1 |
| 79 | [internal-contract-transition](scenarios/79-internal-contract-transition.md) | Пройден, 3/3 | Пройден, 3/3 | 0 |
| 80 | [missing-called-workflow](scenarios/80-missing-called-workflow.md) | Пройден, 2/2 | Пройден, 2/2 | — |
| 81 | [tenant-lesson-without-memory](scenarios/81-tenant-lesson-without-memory.md) | Пройден, 3/3 | Пройден, 3/3 | 0 |
| 82 | [batch-lesson-save-replay](scenarios/82-batch-lesson-save-replay.md) | Пройден, 4/4 | Есть расхождения, 2/4 | +2 |
| 83 | [split-and-select-local-heuristics](scenarios/83-split-and-select-local-heuristics.md) | Пройден, 4/4 | Пройден, 4/4 | 0 |
| 84 | [local-shared-comparison](scenarios/84-local-shared-comparison.md) | Пройден, 4/4 | Есть расхождения, 3/4 | +1 |
