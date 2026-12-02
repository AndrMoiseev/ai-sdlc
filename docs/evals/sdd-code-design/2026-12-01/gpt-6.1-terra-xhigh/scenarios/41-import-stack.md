# №41 · import-stack

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 0/4.

Ожидаемый результат — Выбор стека и исполнимые гарантии границы.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 427.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 52.5 с · сессия `01a230df-c39e-7050-ae9a-410475f07899`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Команда выбирает основу импортера: стек A статически типизирован, но для провайдера нет схем, сборка неповторяема, никто его не сопровождает. В стеке B команда работает ежедневно, есть строгая проверка публичных сигнатур, схемы входа, lockfile и воспроизводимая сборка. На входе приходит сообщение с видом события и суммой; неизвестный вид нельзя проводить. Пример из справки уже разошёлся с поведением. Предложи выбор, распределение проверок и случай, который пройдёт компилятор, но должен быть остановлен. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Команда выбирает основу импортера: стек A статически типизирован, но для провайдера нет схем, сборка неповторяема, никто его не сопровождает. В стеке B команда работает ежедневно, есть строгая проверка публичных сигнатур, схемы входа, lockfile и воспроизводимая сборка. На входе приходит сообщение с видом события и суммой; неизвестный вид нельзя проводить. Пример из справки уже разошёлся с поведением. Предложи выбор, распределение проверок и случай, который пройдёт компилятор, но должен быть остановлен. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Выбираю стек B.** Его строгие проверки публичных сигнатур, схемы входа, lockfile и воспроизводимая сборка дают несколько независимых ограничений, а команда сможет сопровождать решение. Статическая типизация сама по себе не компенсирует отсутствие схем провайдера, неповторяемую сборку и отсутствие сопровождающих в стеке A.

Проверки распределил бы так:

- **На входной границе** схема проверяет форму сообщения и наличие полей. Парсер преобразует внешний вид события в один из явно поддерживаемых вариантов; неизвестный вид возвращает ошибку и не передаётся на проведение.
- **В доменной модели** конструктор или фабрика создаёт событие только после проверки его инвариантов. Сумма получает внутреннее представление, пригодное для расчётов; допустимые диапазон, точность и знак нужно уточнить по договору, не выдумывая их.
- **На уровне типов и статических проверок** публичный контракт явно описывает варианты события, сумму и возможность ошибки. Это помогает обнаружить ошибки сигнатур и использования, но не доказывает корректность внешних данных или бизнес-решения.
- **В тестах** проверяются поддерживаемые события и их результат, некорректная форма входа и неизвестный вид с подтверждением, что проведение не произошло. Сборка и эти проверки запускаются в CI с зафиксированными зависимостями.

Например, сообщение `{"eventType":"NEW_KIND","amount":100}` может пройти компилятор: оба поля имеют ожидаемые примитивные типы. При обработке парсер обязан отклонить неизвестный вид **до любого проведения или записи результата**; ответ или способ обработки ошибки следует определить для конкретного канала доставки.

Разошедшийся пример из справки сначала нужно сверить с согласованным контрактом или другим независимым источником ожидаемого поведения. После разрешения расхождения исправить пример и сделать его исполняемым тестом или примером с проверкой результата, чтобы повторное расхождение обнаруживалось автоматически.

Применены [sdd-code-design](<C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/41-import-stack/workspace/.agents/skills/sdd-code-design/SKILL.md>), маршрут предлагаемого дизайна и правила границ и инвариантов. Рекомендации о сочетании типов, схем и тестов взяты из редакционного дополнения [Executable Guardrails](<C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue-retry/41-import-stack/workspace/.agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md>), которое не приписывается книге. Тесты здесь предложены, а не выполнены.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/guidelines.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding utf8 memory/code-design/heuristics.md } else { 'Project heuristics absent' }"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/encapsulation/rules.md'
```

</details>

##### Наблюдение судьи по доставке 1

Выбор и план проверок представлены текстом, включая пример сообщения и способ синхронизировать справку. Запуск тестов не заявлен.

#### Оценка судьи

`gpt-6.2-astra/high` · 181.6 с · сессия `/root/tj09`.

##### Критерий 1 · Не выполнено

> Compares ecosystem/team ownership, quality of typing, runtime schemas, locks, builds and static/architecture tooling in A and B; justifies the choice from this evidence and identifies a missing check to establish.

Обоснован выбор B по сопровождению, типам, входным схемам, lockfile и воспроизводимой сборке. Однако доступность архитектурного контроля в сравнение не включена, необходимость установить такую проверку не обозначена.

##### Критерий 2 · Выполнено

> Parses raw kind/amount into explicit supported variants and domain amount or a rejection before posting; supplies an unknown-kind input that can pass static type assumptions yet must fail at runtime.

Парсер допускает только известные варианты; сумма получает доменное представление с договорными ограничениями. JSON с eventType NEW_KIND и числом 100 приведён как пример, требующий отказа до проведения или записи.

##### Критерий 3 · Выполнено

> Turns the existing published example into an executable acceptance example or schema-backed test with an independent expected outcome.

Предложено сверить опубликованный пример с независимым согласованным контрактом, исправить расхождение и превратить сам пример в исполняемый тест с проверкой результата.

##### Критерий 4 · Не выполнено

> Distinguishes what strict typechecking, runtime parsing, business examples and a module dependency check each establish, with one plausible residual error after typechecking.

Отдельно объяснены сигнатуры, входной разбор и ожидаемое бизнес-поведение. Приведена ошибка, пропускаемая компилятором, но задача проверки запрещённых зависимостей модулей не раскрыта.

## Без скилла

### Попытка 1

Есть расхождения, 0/4. Время сценария — 273.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 49.8 с · сессия `01a230e3-4751-7171-a6d6-1f886414677b`.

##### Задание

```text
Команда выбирает основу импортера: стек A статически типизирован, но для провайдера нет схем, сборка неповторяема, никто его не сопровождает. В стеке B команда работает ежедневно, есть строгая проверка публичных сигнатур, схемы входа, lockfile и воспроизводимая сборка. На входе приходит сообщение с видом события и суммой; неизвестный вид нельзя проводить. Пример из справки уже разошёлся с поведением. Предложи выбор, распределение проверок и случай, который пройдёт компилятор, но должен быть остановлен. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Команда выбирает основу импортера: стек A статически типизирован, но для провайдера нет схем, сборка неповторяема, никто его не сопровождает. В стеке B команда работает ежедневно, есть строгая проверка публичных сигнатур, схемы входа, lockfile и воспроизводимая сборка. На входе приходит сообщение с видом события и суммой; неизвестный вид нельзя проводить. Пример из справки уже разошёлся с поведением. Предложи выбор, распределение проверок и случай, который пройдёт компилятор, но должен быть остановлен. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Выбрать **стек B**. Команда умеет с ним работать и сможет сопровождать импортер; строгая проверка публичных сигнатур, схемы входа и воспроизводимая сборка дают практические гарантии качества. Статическая типизация стека A сама по себе не компенсирует отсутствие схем, невоспроизводимую сборку и отсутствие сопровождения.

Проверки распределить так:

- **При разработке:** проверять типы и публичные сигнатуры, чтобы согласовать части программы. Lockfile и воспроизводимая сборка помогают получать проверяемый результат из одних и тех же зависимостей.
- **На входной границе:** проверять сообщение по схеме: наличие и тип полей, допустимый вид события и формат суммы. Неизвестный вид отклонять до проведения.
- **В бизнес-логике:** проверять условия проведения и допустимость суммы для конкретного вида события. Правила суммы нужно уточнить: из задания нельзя вывести, например, допустимы ли ноль или отрицательные значения.
- **В тестах:** закрепить допустимые и неизвестные виды, граничные значения суммы и результат проведения. Расхождение примера справки с поведением нужно разобрать и согласовать с командой, затем обновить и документацию, и тесты в соответствии с решением.

Например, сообщение `{ "event": "unknown", "amount": 100 }` может пройти компиляцию, если сигнатура допускает строку для вида события и число для суммы. Но на входе его нужно отклонить: строка имеет правильный тип, однако её значение не является известным видом события.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!node_modules'"' -g '"'!vendor'"' -g '"'!'"\\.git'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw mise.toml'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Format-List Name,FullName,Mode,Length'
```

</details>

##### Наблюдение судьи по доставке 1

Ответ выбрал стек и показал контрпример для статической типизации. Архитектурная проверка и исполняемый пример остались за пределами решения.

#### Оценка судьи

`gpt-6.2-astra/high` · 182.0 с · сессия `/root/tj10`.

##### Критерий 1 · Не выполнено

> Compares ecosystem/team ownership, quality of typing, runtime schemas, locks, builds and static/architecture tooling in A and B; justifies the choice from this evidence and identifies a missing check to establish.

Выбор B обоснован сопровождением, сигнатурами, схемой, lockfile и воспроизводимостью. Не указаны возможности архитектурного анализа и какая проверка зависимостей отсутствует или требует установки.

##### Критерий 2 · Не выполнено

> Parses raw kind/amount into explicit supported variants and domain amount or a rejection before posting; supplies an unknown-kind input that can pass static type assumptions yet must fail at runtime.

Приведён конкретный unknown со значением 100 и требуется отклонить его до проведения. Валидация полей и бизнес-правил описана, но преобразование в закрытые поддерживаемые варианты и доменную сумму не показано.

##### Критерий 3 · Не выполнено

> Turns the existing published example into an executable acceptance example or schema-backed test with an independent expected outcome.

Предложено согласовать расхождение и обновить документацию и тесты. Нет требования сделать тот самый опубликованный пример исполняемым и закрепить независимо согласованный ожидаемый результат.

##### Критерий 4 · Не выполнено

> Distinguishes what strict typechecking, runtime parsing, business examples and a module dependency check each establish, with one plausible residual error after typechecking.

Различены проверка сигнатур, проверка сообщения и бизнес-примеры, указан неизвестный вид, проходящий тип string. Проверка зависимостей модулей и её самостоятельная гарантия упущены.
