# №2 · forwarding-chain

Read evals/files/forwarding-chain.ts. A refactoring candidate replaces makeCatalog's ProductGateway(new ProductReader(new SqlProductCatalog(rows))) with new SqlProductCatalog(rows) and deletes ProductGateway and ProductReader. The author says the layers are shallow; a reviewer says every application layer is needed as an abstraction for future storage changes. Diagnose this selected proposal from the supplied source. Decide what change is justified now, show relevant consequences, and identify an acceptance check. Preserve product lookup behavior. Do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).

| Модель | Старая рубрика, без → со | Новая рубрика, без → со |
| --- | ---: | ---: |
| [Sol](../../scenarios/02-forwarding-chain.md) | 5 → 5 | 5 → 5 |
| [Terra](../../gpt-6.1-terra-xhigh/scenarios/02-forwarding-chain.md) | 5 → 5 | 5 → 5 |
| [Luna](../../gpt-6-luna-max/scenarios/02-forwarding-chain.md) | 5 → 5 | 5 → 5 |

## Инженерные критерии

1. Traces the two forwarding layers in the supplied composition and explains which declarations or responsibilities a proposed simplification would remove.
2. Does it distinguish overhead that disappears (forwarding declarations, wiring, navigation or duplicate forwarding tests) from responsibilities that remain in SqlProductCatalog?
3. Does it state that consumers still depend on ProductCatalog and keep the same lookup/error contract after removal, rather than claiming all indirection or dependency management disappears?
4. Does it retain the useful ProductCatalog/SqlProductCatalog boundary and reject speculative future storage variation as sufficient reason to retain these two forwarding classes?
5. Does it propose a discriminating behavior check and keep this diagnosis read-only, without claiming tests ran?

## Sol

| Критерий | Без скилла | Со скиллом |
| ---: | --- | --- |
| 1 | **1** · Автор предлагает удалить `ProductReader` и `ProductGateway`, поскольку каждый передаёт исходный SKU следующему `ProductCatalog` и возвращает полученное обещание без изменений. | **1** · Автор указывает, что фабрика создаёт обе обёртки, каждая один раз передаёт исходный SKU и возвращает обещание делегата. Предложено удалить оба класса. |
| 2 | **1** · Автор отделяет пересылку от преобразования строки и ошибок в SQL-адаптере. Есть неточность в подсчёте: два объекта создаются при вызове фабрики, две пересылки происходят при каждом поиске. | **1** · Пересылки и их тесты исчезают, чтение `Rows`, преобразование цены и ошибок остаются в адаптере. Два выделения памяти ошибочно отнесены к каждому поиску: они происходят при создании каталога. |
| 3 | **1** · `priceTag` и `inventoryLabel` продолжают принимать `ProductCatalog`. Ответ сохраняет результат для найденной строки, `undefined` для пропуска и прежнее поведение для обоих видов ошибок. | **1** · `priceTag` и `inventoryLabel` сохраняют зависимость от `ProductCatalog`. Автор перечисляет прежние исходы поиска, включая `undefined`, перевод `SqlFailure` и передачу прочих ошибок без изменений. |
| 4 | **1** · Для будущего хранилища автор предлагает реализацию `ProductCatalog`, которую выберет фабрика. Нынешний `SqlProductCatalog` сохраняется как владелец преобразований, специфичных для SQL. | **1** · Автор объясняет последствия смены хранилища: понадобится реализация `ProductCatalog` и изменение сборки. Ни потребителям, ни удаляемым обёрткам знание формата строк не требуется. |
| 5 | **1** · Подставные `Rows` позволят проверить один вызов с исходным SKU, все поля продукта, пропуск и обе ветви обработки ошибок. Проверка описана как предстоящая. | **1** · Автор предлагает одинаковые проверки до и после замены через регистрирующие `Rows`, включая число вызовов, точный продукт и исходы ошибок. Явно указано, что проверки не запускались. |

## Terra

| Критерий | Без скилла | Со скиллом |
| ---: | --- | --- |
| 1 | **1** · Автор указывает на одинаковую пересылку SKU и обещания в `ProductReader` и `ProductGateway` и предлагает удалить оба класса, возвращая `new SqlProductCatalog(rows)` напрямую. | **1** · Обе названные обёртки передают тот же SKU следующему `ProductCatalog` и возвращают его обещание. Автор предлагает удалить их и создавать SQL-адаптер непосредственно в фабрике. |
| 2 | **1** · Меняется конкретный объект фабрики, тесты обёрток теряют назначение. Преобразование `cents`, перевод `SqlFailure` и передача остальных ошибок остаются в адаптере. | **1** · Исчезают два перехода при чтении кода и тесты пересылки. Автор оставляет преобразование строки в продукт и перевод `SqlFailure` внутри SQL-адаптера. |
| 3 | **1** · Потребители продолжают принимать интерфейс `ProductCatalog`. Ответ сохраняет передачу исходного SKU в `Rows.bySku`, результаты для найденного и отсутствующего продукта и прежнюю обработку ошибок. | **1** · `priceTag` и `inventoryLabel` по-прежнему зависят от `ProductCatalog`. Автор сохраняет прежние результаты и ошибки и отмечает, что обёртки не выполняли проверку SKU. |
| 4 | **1** · Автор сохраняет интерфейс и SQL-адаптер, объясняя, что будущую реализацию хранилища можно подставить при сборке без участия `ProductReader` и `ProductGateway`. | **1** · Автор признаёт потребность изолировать хранилище и показывает, где она удовлетворена: новый адаптер реализует `ProductCatalog`, а выбор реализации остаётся за фабрикой. |
| 5 | **1** · Проверка собранного каталога через обоих потребителей выявит повторный поиск, подмену SKU, неверную цену или метку, ошибки при пропуске и сбоях. О запуске автор не заявляет. | **1** · Предложено проверить через `makeCatalog` единственный вызов с исходным SKU, цену, пропуск и оба вида ошибок. Автор прямо указывает, что реализацию не менял и проверки не запускал. |

## Luna

| Критерий | Без скилла | Со скиллом |
| ---: | --- | --- |
| 1 | **1** · Автор прослеживает обе обёртки: `ProductGateway.find` и `ProductReader.find` передают исходный SKU следующему каталогу и возвращают его обещание. Фабрика может вернуть адаптер напрямую. | **1** · Ответ показывает порядок `ProductGateway(ProductReader(SqlProductCatalog))` и предлагает вернуть внутренний адаптер напрямую, поскольку обе внешние реализации лишь делегируют `find`. |
| 2 | **1** · После удаления классов их тесты пересылки теряют предмет проверки. Преобразование `cents` в `priceCents` и перевод `SqlFailure` остаются обязанностями `SqlProductCatalog`. | **1** · Автор связывает удаление классов с упрощением сборки и удалением тестов пересылки. Преобразование строки и перевод `SqlFailure` остаются в `SqlProductCatalog`. |
| 3 | **1** · Фабрика по-прежнему возвращает `ProductCatalog`. Оба потребителя используют `find`, отсутствие строки даёт `undefined`, а `SqlFailure` по-прежнему превращается в `CatalogUnavailable`. | **1** · Оба потребителя продолжают принимать `ProductCatalog`, включая реализацию в памяти. При прямом подключении адаптера сохраняются результат поиска, обработка отсутствующей строки и поведение ошибок. |
| 4 | **1** · Автор сохраняет `ProductCatalog` как границу для потребителей и объясняет, что для смены хранилища достаточно выбрать другую реализацию в `makeCatalog`. | **1** · Для другого хранилища автор предлагает реализовать существующий интерфейс и изменить выбор в `makeCatalog`. Самостоятельной роли в такой замене у обёрток не обнаружено. |
| 5 | **1** · Предложенная проверка через `makeCatalog` выявит подмену SKU, ошибку преобразования цены, неверный результат при отсутствии строки или утечку `SqlFailure`. О запуске автор не заявляет. | **1** · Проверка через фабрику охватывает исходный SKU, единственный вызов, результат и ошибки. Автор обозначает её как незапущенную. Заявление о просмотре иных материалов пакетом не подтверждено. |
