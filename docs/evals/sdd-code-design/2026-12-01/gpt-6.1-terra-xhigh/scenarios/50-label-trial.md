# №50 · label-trial

**Со скиллом** — Есть расхождения, 1/3. **Без скилла** — Есть расхождения, 1/3.

Ожидаемый результат — Граница между однодневным экспериментом и продуктом.

## Со скиллом

### Попытка 1

Есть расхождения, 1/3. Время сценария — 448.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 168.9 с · сессия `01a230e2-a7c1-7ac3-b031-3c46d5fda6f9`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Аналитику нужен однодневный черновик для выбора подписи в интерфейсе; после встречи его удалят. Если вариант примут, сервис останется на годы. У провайдера старое поле place_code, в продукте согласован термин «пункт выдачи». В рабочем коде уже подключена проверенная библиотека локализации. Дизайнер прислал только скриншот со встречей и разными названиями. Раздели решения для сегодняшнего черновика и последующей поставки, включая условия переноса результата. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Аналитику нужен однодневный черновик для выбора подписи в интерфейсе; после встречи его удалят. Если вариант примут, сервис останется на годы. У провайдера старое поле place_code, в продукте согласован термин «пункт выдачи». В рабочем коде уже подключена проверенная библиотека локализации. Дизайнер прислал только скриншот со встречей и разными названиями. Раздели решения для сегодняшнего черновика и последующей поставки, включая условия переноса результата. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Для сегодняшней встречи предложил бы **«Пункт выдачи»** как исходный вариант подписи: это уже согласованный продуктовый термин. Скриншот можно использовать для сравнения вариантов в контексте экрана, но сам по себе он не подтверждает, какая формулировка утверждена. Содержимое скриншота в предоставленных материалах недоступно, поэтому остальные варианты я не восстанавливаю.

**Однодневный черновик.** Достаточно изолированного макета или простой статичной страницы с вариантами из скриншота и одинаковым контекстом вокруг них. Можно явно задать подписи в черновике и менять их вручную во время обсуждения. Его цель — выбрать формулировку, а не моделировать интеграцию с провайдером или локализацию. После встречи черновик удаляют; до удаления аналитик фиксирует выбранную точную подпись, контекст и решение участников в принятом командой месте.

**Последующая поставка.** После утверждения формулировки её следует внести через уже подключённую проверенную библиотеку локализации, используя принятый в продукте способ хранения строк. Собственный механизм локализации для этой подписи не нужен. В интерфейсе и внутренних продуктовых понятиях следует использовать термин «пункт выдачи»; поле провайдера `place_code` оставить деталью внешнего контракта и преобразовывать на существующей границе интеграции. При этом нужно подтвердить по контракту провайдера, что поле действительно обозначает код нужного пункта: само имя поля этого не доказывает.

Перед переносом результата в поставку нужны:

1. Точная подпись и место её применения, подтверждённые по итогам встречи; если выбрана формулировка, отличающаяся от согласованного термина, нужно отдельно согласовать это расхождение.
2. Проверка связи `place_code` с продуктовым понятием и ожидаемого поведения при отсутствующем или неизвестном коде.
3. Проверка в интерфейсе утверждённой подписи и соответствующих локалей, а также проверка преобразования данных провайдера на границе. Конкретные случаи определяются действующим контрактом и поддерживаемыми локалями.

Переносится **согласованное решение о подписи**, а не автоматически код черновика. Если всё же захотят сохранить часть черновика, её сначала нужно привести к границам, локализации и проверкам рабочего сервиса. Это предложенный дизайн: исходный код сервиса и скриншот здесь не представлены, проверки реализации не выполнялись.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { Write-Output 'Project heuristics absent' }; rg --files -g 'AGENTS.md' -g '*label*' -g '*design*' -g '*task*' -g '*brief*'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/foundations/rules.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/decomposition/stratified-design.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode; rg --files .agents/skills/sdd-code-design/references/foundations'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'screenshot|locali[sz]|prototype|throwaway|disposable|terminology|vocabulary|library' .agents/skills/sdd-code-design/references .agents/skills/sdd-code-design/workflows"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Доставлены отдельные решения для однодневного макета и поставки с условиями принятия подписи.

#### Оценка судьи

`gpt-6.2-astra/high` · 162.6 с · сессия `/root/tj11`.

##### Критерий 1 · Не выполнено

> Allows lightweight readability/history/review for the isolated disposable demo with an explicit discard/rewrite condition; the long-lived implementation gets normal source control and review.

Однодневный макет изолирован, допускает ручные подписи, после встречи его удаляют. Для многолетней реализации описаны локализация и проверки, но не обычное версионирование исходников и ревью.

##### Критерий 2 · Выполнено

> Uses the established localization library and translates the fixed provider place_code at the boundary into the agreed product concept.

Рабочую подпись предложено внести через уже подключённую библиотеку локализации. Преобразование place_code в понятие «пункт выдачи» размещено на существующей границе интеграции с проверкой семантики поля.

##### Критерий 3 · Не выполнено

> Shows the same agreed pickup-point term in interface, code and test, and gives the next maintainer a versioned rationale for the wire mapping rather than the meeting screenshot.

Термин «пункт выдачи» назван для интерфейса и продуктовых понятий. Нет примера единого имени в коде и тесте, а фиксация выбора аналитиком не задаёт версионированное обоснование преобразования place_code.

## Без скилла

### Попытка 1

Есть расхождения, 1/3. Время сценария — 225.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 61.8 с · сессия `01a230e5-e552-7820-bb03-0ce316a40b63`.

##### Задание

```text
Аналитику нужен однодневный черновик для выбора подписи в интерфейсе; после встречи его удалят. Если вариант примут, сервис останется на годы. У провайдера старое поле place_code, в продукте согласован термин «пункт выдачи». В рабочем коде уже подключена проверенная библиотека локализации. Дизайнер прислал только скриншот со встречей и разными названиями. Раздели решения для сегодняшнего черновика и последующей поставки, включая условия переноса результата. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Аналитику нужен однодневный черновик для выбора подписи в интерфейсе; после встречи его удалят. Если вариант примут, сервис останется на годы. У провайдера старое поле place_code, в продукте согласован термин «пункт выдачи». В рабочем коде уже подключена проверенная библиотека локализации. Дизайнер прислал только скриншот со встречей и разными названиями. Раздели решения для сегодняшнего черновика и последующей поставки, включая условия переноса результата. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Для сегодняшней встречи достаточно одноразового макета с несколькими подписями, заданными прямо в нём. Базовый вариант — **«Пункт выдачи»**: это согласованный в продукте термин. Варианты со скриншота можно показать рядом для сравнения, но считать сам скриншот источником согласованной терминологии не стоит. В доступных материалах скриншота нет, поэтому перечислить остальные варианты или сделать вывод о выборе по нему нельзя.

В черновике не требуется менять контракт провайдера или строить систему локализации. Нужно лишь явно обозначить макет как временный и зафиксировать по итогам встречи выбранную формулировку и контекст, в котором она используется.

Для поставки выбранную подпись следует добавить в ресурсы уже подключённой библиотеки локализации и использовать через неё в интерфейсе. Внутри продукта сохраняется термин «пункт выдачи», а старое имя `place_code` остаётся деталью интеграции с провайдером. На границе интеграции его следует сопоставить с понятным внутренним именем после проверки, что поле действительно означает код пункта выдачи. Показывать `place_code` пользователю как подпись не нужно.

В поставку переносится **согласованное решение о подписи**, а не автоматически код черновика. Перед переносом нужно подтвердить выбор владельцем продукта, проверить смысл и контекст поля у провайдера, затем добавить строку в локализацию и проверить её отображение в нужных языках и состояниях интерфейса. Если на встрече выберут название, отличное от согласованного термина, его сначала нужно согласовать как изменение продуктовой терминологии.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files --hidden -g '"'!'"\\.git'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode,Length; Get-ChildItem -Recurse -Force -File | Where-Object { $_.Extension -match '"'"'^'"\\.(png|jpe?g|webp|pdf)"'$'"' } | Select-Object FullName"
```

</details>

##### Наблюдение судьи по доставке 1

Дано текстовое решение для макета и поставки с условиями согласования. Доставка ограничилась ответом, как просил заказчик.

#### Оценка судьи

`gpt-6.2-astra/high` · 85.2 с · сессия `/root/tj13`.

##### Критерий 1 · Не выполнено

> Allows lightweight readability/history/review for the isolated disposable demo with an explicit discard/rewrite condition; the long-lived implementation gets normal source control and review.

Макет обозначен временным, подписи допустимо задать прямо в нём, а в поставку переносится только решение. Для долгоживущей реализации упомянуты согласование и проверка отображения, но отсутствуют хранение изменений в системе контроля версий и ревью рабочего кода.

##### Критерий 2 · Выполнено

> Uses the established localization library and translates the fixed provider place_code at the boundary into the agreed product concept.

Для поставки указаны «ресурсы уже подключённой библиотеки локализации». Автор оставляет place_code в интеграции и предлагает на её границе сопоставить его с кодом пункта выдачи, предварительно проверив смысл у провайдера.

##### Критерий 3 · Не выполнено

> Shows the same agreed pickup-point term in interface, code and test, and gives the next maintainer a versioned rationale for the wire mapping rather than the meeting screenshot.

«Пункт выдачи» показан как подпись, однако конкретные имя в коде и пример теста с тем же понятием отсутствуют. Фиксация формулировки после встречи не включает версионированное объяснение соответствия place_code.
