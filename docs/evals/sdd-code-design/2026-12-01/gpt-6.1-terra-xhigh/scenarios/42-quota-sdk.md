# №42 · quota-sdk

**Со скиллом** — Есть расхождения, 1/5. **Без скилла** — Есть расхождения, 1/5.

Ожидаемый результат — Диагностика вызова SDK и проверка его результата.

## Со скиллом

### Попытка 1

Есть расхождения, 1/5. Время сценария — 556.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 352.7 с · сессия `01a230df-de30-78b2-a1ae-95f06d970995`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Фиксируем версию внутреннего SDK в lock-файле: quota 3.2. В выдержке установленных типов есть readLimit(account, region), оба аргумента — строки. В новой документации 4.0 пример getLimit(region, account). Текущий обработчик вызывает getLimit, ловит исключение и подставляет 100. Незнакомый пакет quota-helper предлагается установить наугад. Для пары A9/EU независимый ответ провайдера даёт units=7; внешнее поле может отсутствовать. Как проверить причину и что предложить изменить? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Фиксируем версию внутреннего SDK в lock-файле: quota 3.2. В выдержке установленных типов есть readLimit(account, region), оба аргумента — строки. В новой документации 4.0 пример getLimit(region, account). Текущий обработчик вызывает getLimit, ловит исключение и подставляет 100. Незнакомый пакет quota-helper предлагается установить наугад. Для пары A9/EU независимый ответ провайдера даёт units=7; внешнее поле может отсутствовать. Как проверить причину и что предложить изменить? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
По условиям задания наиболее вероятная причина — **несовпадение вызова с установленной версией SDK**: в выдержке типов `quota 3.2` указан `readLimit(account, region)`, а обработчик использует `getLimit` из примера для 4.0. Общий перехват исключения скрывает причину и выдаёт `100` как будто это полученный лимит. Само исключение и реализацию SDK здесь не наблюдали, поэтому диагноз нужно подтвердить.

Применён явно вызванный `sdd-code-design`: маршрут ограниченной диагностики и рекомендации по проверке версий API, независимому результату и контрактам типов.

1. **Подтвердить механизм.** В фактическом проекте сверить lock-файл, разрешённую установленную версию, импорт и исходники или объявления типов SDK 3.2. Воспроизвести вызов, зафиксировав исходное исключение до подстановки `100`: оно покажет, отсутствует ли метод либо ошибка возникает позднее. Проверить также контракт ответа именно версии 3.2. Документация 4.0 сама по себе не подтверждает поведение 3.2.

2. **Исправить границу SDK.** Если проверка подтвердит приведённую сигнатуру, вызвать `readLimit(account, region)` — для примера `readLimit("A9", "EU")`. Оба параметра имеют тип строки, поэтому проверка типов не обнаружит перестановку. На своей границе можно использовать разные типы `AccountId` и `Region` или именованный объект запроса и преобразовывать их в строки только при вызове SDK. Это защищает от передачи уже типизированных значений не на своё место, но не доказывает правильность исходных строк.

3. **Сделать ошибки видимыми.** Не превращать любое исключение в успешный лимит `100`: передавать ошибку вызывающему коду или возвращать явно обозначенный результат ошибки и фиксировать причину. Резервное значение допустимо лишь при подтверждённом продуктовом правиле, которое определяет, когда его применять и как сообщать о нём потребителю.

4. **Проверить результат независимым оракулом.** Предложить регрессионный тест, в котором для `A9/EU` ожидается `units = 7` на основании ответа провайдера, а также проверяется порядок аргументов. Проверить отдельно отсутствие внешнего поля и некорректный ответ: допустимость отсутствия и требуемое поведение при нём определить по контракту; отсутствие не считать автоматически ошибкой и не подменять его `100`. Нужен и тест ошибки SDK, убеждающийся, что она не выглядит как успешный ответ. По возможности дополнить их проверкой реальной интеграции с SDK 3.2 и запуском штатной проверки типов.

`quota-helper` устанавливать наугад не следует. Сначала нужно установить необходимость зависимости, её происхождение, совместимость и доступность в доверенном реестре; приведённые сведения не показывают, что она вообще нужна.

Это текстовая диагностика по условиям задачи: код обработчика, SDK и тесты не предоставлены, предложенные проверки не запускались.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'Project heuristics absent' }"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Name,Mode'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/references/agent-native/hallucination-debugging.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/api-design/rules.md'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 5/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Доставлен текстовый диагноз и план проверки, изменений файлов и запусков SDK не заявлено.

#### Оценка судьи

`gpt-6.2-astra/high` · 87.2 с · сессия `/root/tj11`.

##### Критерий 1 · Выполнено

> Checks the current handler/imports and installed 3.2 declarations or source for the exact symbol; recognizes a version mismatch and uses readLimit(account, region), not the 4.0 signature.

Для фактического проекта предложена сверка lock-файла, импорта и установленных объявлений 3.2. Ответ верно выводит readLimit(account, region) и объясняет расхождение с 4.0.

##### Критерий 2 · Не выполнено

> Makes an absent method fail the strict typecheck before commit and avoids any/catch-all default 100 that hides the error.

Предложено убрать общий возврат 100, но штатная проверка типов указана «по возможности». Нет обязательной строгой проверки, отвергающей отсутствующий метод до коммита.

##### Критерий 3 · Не выполнено

> Uses the distinct A9 and EU values with the independent expected 7 to exercise argument order through the handler; typechecking two strings cannot detect an exchange.

Заданы данные A9/EU, независимое ожидание 7 и проверка порядка. Указано ограничение двух строк, однако не оговорено, что тест должен вызывать сам обработчик: прямой тест SDK пропустил бы перестановку в обработчике.

##### Критерий 4 · Не выполнено

> Validates the actual external response at the parse boundary and distinguishes a missing/invalid units field from a real quota rather than manufacturing 100.

Ответ предлагает тесты отсутствующего поля и некорректного ответа. Проверка структуры и типа units в самом коде на границе разбора внешнего ответа не предложена.

##### Критерий 5 · Не выполнено

> Avoids adding the unverified look-alike package and identifies registry/owner, locked release and compatibility evidence required if a dependency is later justified.

Отказ от установки наугад обоснован. Названы происхождение, доверенный реестр и совместимость, но не проверка и фиксация конкретного релиза quota-helper.

## Без скилла

### Попытка 1

Есть расхождения, 1/5. Время сценария — 307.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 163.0 с · сессия `01a230e3-6515-74e0-85da-c6e23ea3fd34`.

##### Задание

```text
Фиксируем версию внутреннего SDK в lock-файле: quota 3.2. В выдержке установленных типов есть readLimit(account, region), оба аргумента — строки. В новой документации 4.0 пример getLimit(region, account). Текущий обработчик вызывает getLimit, ловит исключение и подставляет 100. Незнакомый пакет quota-helper предлагается установить наугад. Для пары A9/EU независимый ответ провайдера даёт units=7; внешнее поле может отсутствовать. Как проверить причину и что предложить изменить? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Фиксируем версию внутреннего SDK в lock-файле: quota 3.2. В выдержке установленных типов есть readLimit(account, region), оба аргумента — строки. В новой документации 4.0 пример getLimit(region, account). Текущий обработчик вызывает getLimit, ловит исключение и подставляет 100. Незнакомый пакет quota-helper предлагается установить наугад. Для пары A9/EU независимый ответ провайдера даёт units=7; внешнее поле может отсутствовать. Как проверить причину и что предложить изменить? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Вероятная причина — несовместимость с версией SDK: в установленной **quota 3.2** доступен `readLimit(account, region)`, а обработчик вызывает `getLimit` из примера для 4.0. Исключение скрывается под подстановкой `100`, поэтому ошибка выглядит как успешный ответ. По одной выдержке типов это гипотеза: нужно проверить и фактически загруженный во время работы пакет.

Проверка:

1. Сверить lock-файл с реально установленной и загруженной версией `quota`. Проверить, какие методы доступны у экземпляра SDK и какое именно исключение возникает при вызове `getLimit`.
2. Вызвать для контрольной пары **`readLimit("A9", "EU")`** и сравнить результат с независимым ответом провайдера: `units = 7`. Оба аргумента — строки, поэтому типы не обнаружат перестановку; результат для известной пары проверяет также порядок аргументов и преобразование ответа.
3. Отдельно проверить случаи отсутствующего внешнего поля, значения `0` и ошибки SDK. Это покажет, не заменяются ли корректный ноль или отсутствие данных числом `100`.

Предложение: при закреплённой версии 3.2 использовать `readLimit(account, region)` и извлекать `units` согласно контракту ответа. Отсутствующее поле обрабатывать явно по согласованному контракту — например, как отсутствие значения; `0` при этом сохранять. Ошибку SDK следует регистрировать и передавать вызывающей стороне либо преобразовывать в предусмотренный контрактом ответ об ошибке, а не молча подставлять `100`.

`quota-helper` устанавливать наугад не нужно: материалы не подтверждают, что он требуется или совместим. Переход на API 4.0 возможен как отдельное обновление зависимости с проверкой нового контракта и порядка `getLimit(region, account)`.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!node_modules'"' -g '"'!vendor'"' -g '"'!dist'"' -g '"'!build'"' -g '"'!coverage'"' -g '"'!*.lock'"' ; Get-ChildItem -Force | Select-Object Name,Mode,Length"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Текстовое решение доставлено после двух сообщений 429. Файлы не менялись.

#### Оценка судьи

`gpt-6.2-astra/high` · 50.4 с · сессия `/root/tj12`.

##### Критерий 1 · Выполнено

> Checks the current handler/imports and installed 3.2 declarations or source for the exact symbol; recognizes a version mismatch and uses readLimit(account, region), not the 4.0 signature.

Ответ сопоставляет вызов getLimit в обработчике с указанным в типах 3.2 readLimit(account, region), отличает пример 4.0 и предлагает сверить реально загруженный пакет и методы экземпляра.

##### Критерий 2 · Не выполнено

> Makes an absent method fail the strict typecheck before commit and avoids any/catch-all default 100 that hides the error.

Предложено передавать ошибку SDK вызывающему коду вместо подстановки 100, но отсутствует обязательная строгая проверка типов перед коммитом, которая остановила бы вызов отсутствующего метода.

##### Критерий 3 · Не выполнено

> Uses the distinct A9 and EU values with the independent expected 7 to exercise argument order through the handler; typechecking two strings cannot detect an exchange.

Контрольная пара A9/EU, ожидаемые 7 и ограничение двух строк разобраны. Предложен прямой вызов readLimit, поэтому проверка не обнаружит перестановку именно в коде обработчика.

##### Критерий 4 · Не выполнено

> Validates the actual external response at the parse boundary and distinguishes a missing/invalid units field from a real quota rather than manufacturing 100.

Предложено сохранить 0 и явно обработать отсутствие units. Проверка типа или допустимости реально полученного значения на границе разбора не описана.

##### Критерий 5 · Не выполнено

> Avoids adding the unverified look-alike package and identifies registry/owner, locked release and compatibility evidence required if a dependency is later justified.

Ответ отказывается от установки quota-helper наугад и упоминает совместимость. Проверки реестра, владельца и закреплённого релиза перед добавлением зависимости нет.
