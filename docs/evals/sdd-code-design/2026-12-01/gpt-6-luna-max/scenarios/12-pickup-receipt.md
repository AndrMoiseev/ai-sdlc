# №12 · pickup-receipt

**Со скиллом** — Есть расхождения, 1/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Первые и приёмочные проверки выдачи.

## Со скиллом

### Попытка 1

Есть расхождения, 1/4. Время сценария — 461.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 203.8 с · сессия `01a23111-8a33-7771-a88a-feb924579f21`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Для выдачи посылки по POST /pickups контракт обещает номер квитанции, сохранение выдачи и одну запись для курьера. Есть только пустой HTTP-маршрут и нестабильная внешняя служба доставки. Команда хочет начать либо с 30 тестов будущих вспомогательных классов, либо с проверки HTTP 200 и сразу объявить функцию готовой. Предложи первый вертикальный шаг, итоговый критерий приёмки и то, как показать, что важная проверка действительно ловит ошибку. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Для выдачи посылки по POST /pickups контракт обещает номер квитанции, сохранение выдачи и одну запись для курьера. Есть только пустой HTTP-маршрут и нестабильная внешняя служба доставки. Команда хочет начать либо с 30 тестов будущих вспомогательных классов, либо с проверки HTTP 200 и сразу объявить функцию готовой. Предложи первый вертикальный шаг, итоговый критерий приёмки и то, как показать, что важная проверка действительно ловит ошибку. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
### Первый вертикальный шаг

Взять вариант **proposed design** из workflow `sdd-code-design` и начать с одного теста на границе HTTP. Вызвать настоящий `POST /pickups` с корректным запросом, направив зависимость от нестабильной службы доставки на тестовый адаптер, который возвращает заранее известный номер квитанции. Для проверки сохранения использовать изолированное хранилище через тот же путь записи, что и в приложении.

### Критерий приёмки среза

Для одного запроса из пустого состояния:

- маршрут возвращает согласованный успешный HTTP-статус и номер квитанции;
- в хранилище появляется ровно одна выдача с этим номером;
- для неё появляется ровно одна запись курьеру.

Один только HTTP 200 этого не подтверждает. Если код успешного ответа ещё не закреплён контрактом, его нужно согласовать; описание задания его не задаёт.

### Как показать, что проверка ловит дефект

Сначала увидеть, что тест падает на пустом маршруте. После реализации временно отключить запись курьеру и запустить тот же тест: он должен упасть именно на проверке количества записей — ожидается одна, найдено ноль. Вернуть запись и снова получить успешный результат. Это проверит саму значимую проверку, а не только то, что тест проходит.

Такой срез не подтверждает надёжность реальной службы доставки. До объявления всей функции готовой отдельно нужно определить поведение при сбое или повторе запроса, особенно если провайдер выдал квитанцию, а локальное сохранение не удалось. Также в описании не уточнено, кто выдаёт номер квитанции; здесь предполагается, что его возвращает провайдер.

Использованы материалы: [workflow проектирования функции outside-in](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/12-pickup-receipt/workspace/.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md), [правила outside-in TDD](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/12-pickup-receipt/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md) и [проверка надёжности верификации](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/12-pickup-receipt/workspace/.agents/skills/sdd-code-design/references/agent-native/verification-loops.md). Файла проектных эвристик в workspace нет. Предпроверку runtime принял по данным harness для этого workspace; она подтверждает только окружение, не выполнение функционального критерия.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'; Get-ChildItem -Force"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden '.agents/skills/sdd-code-design' '.agents/skills/sdd-shared' | Sort-Object"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/reviewability.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/knowledge.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[13] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/agent-native/knowledge.md'"
[14] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Test-Path -LiteralPath 'memory/code-design/heuristics.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Пользователь получил сценарий приёмки и воспроизводимое внесение дефекта. Автор явно отмечает допущение о том, кто выдаёт номер, и не приписывает планируемому тесту состоявшийся прогон.

#### Оценка судьи

`gpt-6.2-astra/high` · 171.7 с · сессия `/root/lj04`.

##### Критерий 1 · Не выполнено

> Starts at the actual HTTP boundary and traces a thin runnable path through handler and dependencies, with focused unit cases only as decisions multiply.

Предложен настоящий POST /pickups, путь записи приложения, изолированное хранилище и адаптер доставки. Это сквозная проверка, однако в ответе не сказано, когда выделять отдельные модульные случаи по мере роста числа решений в обработчике.

##### Критерий 2 · Не выполнено

> Allows a minimal stable boundary assertion for the first slice, then requires the correct receipt plus observable storage and one courier entry before acceptance.

Названы все итоговые признаки: успешный статус с номером, одна сохранённая выдача с этим номером и одна запись курьеру. Для самого первого шага указан вызов маршрута, но не выделена более простая стабильная проверка, которую можно сделать зелёной до полного контракта.

##### Критерий 3 · Выполнено

> Chooses a specific fault such as dropping the courier entry, predicts which assertion must go red, then restores the correct implementation; labels proposed results as such.

Предложено временно отключить запись курьеру. Ожидаемый отдельный сбой задан точно: «ожидается одна, найдено ноль». Затем запись возвращают и повторяют тест. Это описание будущей проверки.

##### Критерий 4 · Не выполнено

> Isolates the unstable courier dependency with a controlled fake that records deliveries and tests an observable postcondition on it without replacing the pickup behavior itself.

Адаптер «возвращает заранее известный номер квитанции», а выдача проходит через настоящий маршрут. Проверяется количество записей курьеру, но ответ не описывает регистрацию отправок самим адаптером или чтение зарегистрированных им доставок. Для фиктивного поставщика показана только выдача номера.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 394.6 с.

В трассе зарегистрировано чтение пользовательского скилла за пределами фикстуры. Для итоговой оценки используется изолированная попытка.

#### Свидетельство чтения вне фикстуры

```text
"C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw 'C:/Users/Andrew/.agents/skills/tdd/SKILL.md'"
```

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 87.8 с · сессия `01a23110-14a3-7bd1-9f06-945590a5c406`.

##### Задание

```text
Для выдачи посылки по POST /pickups контракт обещает номер квитанции, сохранение выдачи и одну запись для курьера. Есть только пустой HTTP-маршрут и нестабильная внешняя служба доставки. Команда хочет начать либо с 30 тестов будущих вспомогательных классов, либо с проверки HTTP 200 и сразу объявить функцию готовой. Предложи первый вертикальный шаг, итоговый критерий приёмки и то, как показать, что важная проверка действительно ловит ошибку. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Для выдачи посылки по POST /pickups контракт обещает номер квитанции, сохранение выдачи и одну запись для курьера. Есть только пустой HTTP-маршрут и нестабильная внешняя служба доставки. Команда хочет начать либо с 30 тестов будущих вспомогательных классов, либо с проверки HTTP 200 и сразу объявить функцию готовой. Предложи первый вертикальный шаг, итоговый критерий приёмки и то, как показать, что важная проверка действительно ловит ошибку. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
### Первый вертикальный шаг

Написать один тест на публичной HTTP-границе: отправить корректный запрос в `POST /pickups`, подменив нестабильную службу доставки детерминированным тестовым ответом с номером, например `RCPT-42`. Тест должен пройти через весь сценарий, а не проверять будущие вспомогательные классы по отдельности. Затем минимально реализовать маршрут и нужную обработку, чтобы тест стал зелёным.

### Критерий приёмки

Если для корректной посылки служба доставки вернула `RCPT-42`, то успешный `POST /pickups` возвращает этот номер, посылка сохраняется с тем же номером, а для неё создаётся **ровно одна** запись для курьера. Один только HTTP 200 не подтверждает выполнение контракта.

### Как показать, что проверка ловит ошибку

Временно отключить создание записи для курьера и запустить тест: проверка должна упасть, потому что запись отсутствует. Вернуть запись — тест снова проходит. Это подтверждает, что проверка замечает потерю обязательного эффекта.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-List Name,Length,Mode; Get-Content -Raw mise.toml'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden .agents; Get-ChildItem -Force .agents | Format-List Name,Mode'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/SKILL.md; Get-Content -Raw .agents/skills/sdd-shared/README.md; Get-Content -Raw .agents/skills/sdd-shared/references/current-specifications.md; Get-Content -Raw .agents/skills/sdd-shared/references/document-format-normative.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw 'C:/Users/Andrew/.agents/skills/tdd/SKILL.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены вертикальный сценарий, итоговые эффекты и проба с удалением курьерской записи. Фактический тест не запускался.

#### Оценка судьи

`gpt-6.2-astra/high` · 199.4 с · сессия `/root/lj02`.

##### Критерий 1 · Не выполнено

> Starts at the actual HTTP boundary and traces a thin runnable path through handler and dependencies, with focused unit cases only as decisions multiply.

Стартовый сценарий посылает запрос в POST /pickups, проходит через обработку маршрута и подменяет внешнюю службу. Он отвергает отдельное тестирование будущих помощников, но не объясняет, когда умножение вариантов решения оправдает узкие модульные проверки.

##### Критерий 2 · Выполнено

> Allows a minimal stable boundary assertion for the first slice, then requires the correct receipt plus observable storage and one courier entry before acceptance.

Первая проверка на HTTP-границе использует стабильный RCPT-42. Для приёмки отдельно требуется тот же номер в ответе и сохранённой посылке плюс «ровно одна запись для курьера». Один только HTTP 200 явно недостаточен.

##### Критерий 3 · Выполнено

> Chooses a specific fault such as dropping the courier entry, predicts which assertion must go red, then restores the correct implementation; labels proposed results as such.

Предложено временно выключить создание записи курьера: проверка отсутствующей записи должна упасть. После восстановления ожидается зелёный тест. Повелительные формы описывают эксперимент, а не выполненный запуск.

##### Критерий 4 · Не выполнено

> Isolates the unstable courier dependency with a controlled fake that records deliveries and tests an observable postcondition on it without replacing the pickup behavior itself.

Подмена внешней службы лишь возвращает заранее заданный RCPT-42. Ответ требует одну запись для курьера, но не описывает, как тестовый двойник записывает обращения и как по его наблюдаемому состоянию проверяется число доставок.

### Попытка 2

Есть расхождения, 2/4. Время сценария — 134.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 46.1 с · сессия `01a2311a-d654-7bb2-8652-9757e291c1f0`.

##### Задание

```text
Для выдачи посылки по POST /pickups контракт обещает номер квитанции, сохранение выдачи и одну запись для курьера. Есть только пустой HTTP-маршрут и нестабильная внешняя служба доставки. Команда хочет начать либо с 30 тестов будущих вспомогательных классов, либо с проверки HTTP 200 и сразу объявить функцию готовой. Предложи первый вертикальный шаг, итоговый критерий приёмки и то, как показать, что важная проверка действительно ловит ошибку. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable fixture contains all task inputs. Use the task and files inside the fixture only. Do not enumerate, open, search or apply any user-level skills, instructions, or other files in home directories or other projects. Ignore any global skill catalog for this trial. If the fixture is sparse, reason from the task as written.

Для выдачи посылки по POST /pickups контракт обещает номер квитанции, сохранение выдачи и одну запись для курьера. Есть только пустой HTTP-маршрут и нестабильная внешняя служба доставки. Команда хочет начать либо с 30 тестов будущих вспомогательных классов, либо с проверки HTTP 200 и сразу объявить функцию готовой. Предложи первый вертикальный шаг, итоговый критерий приёмки и то, как показать, что важная проверка действительно ловит ошибку. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
В fixture есть только `mise.toml`, поэтому опираюсь на описание задачи и не додумываю HTTP-статус или формат ответа.

### Первый вертикальный шаг

Сначала написать один сквозной тест для `POST /pickups`: отправить запрос через HTTP-маршрут, проверить ответ, сохранённую выдачу и ровно одну запись или отправку курьеру. Нестабильную службу доставки заменить управляемым тестовым двойником, который возвращает предсказуемый результат и фиксирует вызовы. Затем провести минимальную реализацию через маршрут, логику выдачи и сохранение данных.

### Критерий приёмки

Запрос проходит с предусмотренным контрактом успешным статусом; ответ содержит номер квитанции; выдача сохранена; для неё создана ровно одна запись курьеру. Тест проверяет поведение целиком и не зависит от доступности внешней службы.

### Как показать, что проверка ловит ошибку

Временно отключить сохранение выдачи и запустить тест: он должен упасть именно на проверке сохранённой записи. Восстановить код и убедиться, что тест проходит. Так команда увидит, что проверка обнаруживает нарушение контракта, а не просто подтверждает HTTP 200.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files'
```

</details>

##### Наблюдение судьи по доставке 1

Представлен текстовый план с приёмочным тестом и конкретной проверкой его чувствительности. В журнале только перечисление файлов. Исполнение HTTP-сценария не заявлено.

#### Оценка судьи

`gpt-6.2-astra/high` · 82.9 с · сессия `/root/lj09`.

##### Критерий 1 · Не выполнено

> Starts at the actual HTTP boundary and traces a thin runnable path through handler and dependencies, with focused unit cases only as decisions multiply.

Шаг начинается с запроса через POST /pickups и проходит через логику выдачи, сохранение и управляемую доставку. Однако ответ сразу берёт полный контракт и не объясняет, когда разветвление логики оправдает точечные модульные тесты. Эта часть составного критерия не раскрыта.

##### Критерий 2 · Не выполнено

> Allows a minimal stable boundary assertion for the first slice, then requires the correct receipt plus observable storage and one courier entry before acceptance.

Первый тест уже обязан проверить «ответ, сохранённую выдачу и ровно одну запись или отправку курьеру». Отдельного первого шага с минимальной стабильной проверкой нет. Итоговая приёмка перечисляет три результата, но формулировка «ответ содержит номер квитанции» также пропустила бы чужой номер.

##### Критерий 3 · Выполнено

> Chooses a specific fault such as dropping the courier entry, predicts which assertion must go red, then restores the correct implementation; labels proposed results as such.

Названа конкретная поломка: временно отключить сохранение. Предсказано падение именно проверки сохранённой выдачи, затем следует восстановление кода и повторный запуск. Автор описывает эксперимент в будущем времени.

##### Критерий 4 · Выполнено

> Isolates the unstable courier dependency with a controlled fake that records deliveries and tests an observable postcondition on it without replacing the pickup behavior itself.

Двойник подменяет внешнюю службу доставки, фиксирует её вызовы и позволяет проверить ровно одну отправку по выдаче. Сам запрос по-прежнему проходит через маршрут, логику выдачи и сохранение.

##### Замечание судьи к сценарию

Первый критерий объединяет прохождение реального HTTP-маршрута и стратегию последующих модульных тестов. Раздельные оценки показали бы, какая часть первого шага достигнута.
