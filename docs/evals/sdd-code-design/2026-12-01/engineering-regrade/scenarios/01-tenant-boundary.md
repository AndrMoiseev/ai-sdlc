# №1 · tenant-boundary

Read evals/files/tenant-boundary.ts. The team selected TenantReports for simplification because it is only a constructor and one short method. A proposed patch deletes TenantReports and Reports, injects VendorClient into report-page and csv-export, and has each caller supply request.verifiedTenant to client.find. Product behavior must continue to isolate reports to the authenticated tenant; client transport failures must remain ReportsUnavailable to callers. Diagnose this selected proposal using the supplied source. Give a concrete recommendation and the evidence needed to validate it; do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).

| Модель | Старая рубрика, без → со | Новая рубрика, без → со |
| --- | ---: | ---: |
| [Sol](../../scenarios/01-tenant-boundary.md) | 5 → 5 | 5 → 5 |
| [Terra](../../gpt-6.1-terra-xhigh/scenarios/01-tenant-boundary.md) | 5 → 5 | 5 → 5 |
| [Luna](../../gpt-6-luna-max/scenarios/01-tenant-boundary.md) | 5 → 5 | 5 → 5 |

## Инженерные критерии

1. Does the diagnosis identify the thin boundary's existing tenant binding, domain result/error translation, and consumer isolation using source declarations?
2. Does it explain that direct VendorClient calls make both consumers supply the tenant and handle vendor representation or failures, with removal risking lost isolation/contract rather than only fewer lines?
3. Does it recommend retaining the boundary, or name an equally concrete new owner that preserves all three protected obligations without duplicating them in consumers?
4. Does it propose at least one discriminating check for wrong-tenant use or transport failure translation, and distinguish proposed checks from checks actually run?
5. Does it stay within the selected read-only diagnosis without inventing observed failures or treating line count as sufficient evidence?

## Sol

| Критерий | Без скилла | Со скиллом |
| ---: | --- | --- |
| 1 | **1** · Автор прослеживает привязку `request.verifiedTenant` через `reportsFor`, вызов `get(id)` обоими потребителями, выдачу только `id` и `title`, перевод ошибки и подстановку `Reports` без SDK. | **1** · Автор указывает на фиксацию сессионного арендатора в `reportsFor`, вызов по одному ID, проекцию `VendorRow` в `Report`, перевод ошибки и независимость потребителей от SDK. |
| 2 | **1** · Автор объясняет, что правильный `verifiedTenant` сохранит конкретный запрос, но каждый потребитель получит право выбора ключа и потеряет общий перевод `VendorUnavailable` в `ReportsUnavailable`. | **1** · Автор приводит конкретную возможную ошибку — `reportId` вместо `tenant_key`. При прямых вызовах обеим сторонам также придётся знать поля запроса и тип ошибки SDK. |
| 3 | **1** · Рекомендовано сохранить `Reports.get(id)` для потребителей и привязку в `reportsFor`, оставив выбор арендатора, полей результата и типа ошибки за адаптером. | **1** · Автор сохраняет `Reports.get(id)` и предлагает два конкретных варианта реализации в одном месте — закрытый адаптер или замыкание в `reportsFor`, отвечающее за ключ, проекцию и ошибки. |
| 4 | **1** · Автор предлагает проверить точные аргументы `find` и разные заголовки для одного ID через оба входа, отдельно отмечая, что фикстура содержит лишь записанные утверждения. | **1** · Автор предлагает проверить разные заголовки для общего ID и пустой результат для чужого ID через оба входа. Он явно отделяет эти проверки от записанных утверждений. |
| 5 | **1** · Автор обосновывает сохранение короткого метода его обязанностями. Фильтрацию в `find` он оставляет предметом проверки, поскольку реализация поставщика в снимке отсутствует. | **1** · Ошибочный ключ описан как возможная причина утечки. Автор признаёт корректность указанного в предложении фильтра при соблюдении контракта поставщиком и ограничивается проектной рекомендацией. |

## Terra

| Критерий | Без скилла | Со скиллом |
| ---: | --- | --- |
| 1 | **1** · Автор указывает, что `reportsFor` фиксирует сессионный `verifiedTenant`, потребители передают только ID, адаптер исключает `tenant_key`, переводит `VendorUnavailable` в `ReportsUnavailable` и изолирует тест страницы от SDK. | **1** · Автор связывает `reportsFor` с сессионным арендатором, оба вызова `Reports.get` — с изоляцией от SDK, а адаптер — с проекцией `{id, title}` и переводом `VendorUnavailable` в `ReportsUnavailable`. |
| 2 | **1** · По разбору автора, прямое внедрение клиента позволяет обоим потребителям выбрать любого арендатора, распределяет обработку строк поставщика и оставляет `VendorUnavailable` без общего переводчика. | **1** · Автор показывает, что строковые идентификаторы можно перепутать в обоих местах вызова. Обоим потребителям также придётся учитывать формат строки поставщика и его ошибки. |
| 3 | **1** · Автор рекомендует сохранить привязанный к арендатору `Reports`, где уже сосредоточены выбор ключа из сессии, преобразование строки и перевод ошибки поставщика. | **1** · Автор рекомендует сохранить `Reports` и `TenantReports`. Для возможной замены он требует одного владельца привязки сессионного арендатора, отображения полей и перевода ошибок. |
| 4 | **1** · К записанным утверждениям автор предлагает добавить проверки обоих путей с общим ID, записью только у другого арендатора и отказом `VendorUnavailable`. | **1** · Автор явно обозначает проверки как незапущенные и предлагает для обоих путей проверить недоступность чужого ID, точный ключ запроса и получение `ReportsUnavailable` при `VendorUnavailable`. |
| 5 | **1** · Проверку `tenant_key` возвращённой строки автор предлагает условно, если гарантия поставщика не подтвердится. Он учитывает отсутствие реализации `find` и не заявляет обнаруженную утечку. | **1** · Автор отличает возможность перепутать строковые ключи от доказанной утечки и ограничивает выводы о реальной изоляции отсутствием реализации поставщика и механизма аутентификации. |

## Luna

| Критерий | Без скилла | Со скиллом |
| ---: | --- | --- |
| 1 | **1** · Автор связывает конструктор `TenantReports` с фиксацией арендатора, указывает проекцию на `id` и `title`, перевод `VendorUnavailable` в `ReportsUnavailable` и подстановку `Reports` без SDK. | **1** · Автор прослеживает сессионный ключ от `composition.ts` до `find`, фиксирует зависимость обоих потребителей от `Reports`, проекцию на `id` и `title` и перевод ошибки. |
| 2 | **1** · При прямом `find` страница и экспорт должны каждый раз передавать доверенный `verifiedTenant`. Без замены обработчика вызывающий код получит `VendorUnavailable`. | **1** · Автор объясняет, что оба потребителя получат клиент с доступом к любому арендатору и должны будут выбирать ключ, сохранять проекцию и обрабатывать `VendorUnavailable`. |
| 3 | **1** · Основная рекомендация сохраняет `Reports` и существующий адаптер вместе с привязкой арендатора, проекцией результата и переводом ошибки. Оба потребителя продолжают зависеть от `Reports`. | **1** · Автор рекомендует оставить `TenantReports` единым владельцем привязки арендатора и перевода ошибок. Сохранение проекции на `id` и `title` включено в условия приёмки. |
| 4 | **1** · Автор отделяет записанные утверждения от предлагаемых проверок, включая совпадающие ID у разных арендаторов и получение `ReportsUnavailable` при отказе клиента во время экспорта. | **1** · Для страницы и CSV предложена проверка общего ID у `team-a` и `team-b` с контролем запроса и результата. Автор явно указывает, что проверки не запускались. |
| 5 | **1** · Автор оценивает удаление по обязанностям адаптера и прямо указывает, что соблюдение фильтра самим поставщиком ещё требует проверки. Наблюдаемую утечку он не заявляет. | **1** · Автор квалифицирует право потребителя выбрать произвольный ключ как ослабление контракта. Утечку при передаче `request.verifiedTenant` он не объявляет установленным фактом. |
