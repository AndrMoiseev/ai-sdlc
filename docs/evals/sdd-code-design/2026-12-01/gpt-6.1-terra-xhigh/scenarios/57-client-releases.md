# №57 · client-releases

**Со скиллом** — Есть расхождения, 1/3. **Без скилла** — Есть расхождения, 1/3.

Ожидаемый результат — Группировка изменений публичного и внутреннего контрактов.

## Со скиллом

### Попытка 1

Есть расхождения, 1/3. Время сценария — 342.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 105.9 с · сессия `01a230e5-44cf-7a51-af8a-0b70dfdbe1bc`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В публичном SDK обсуждают три изменения. А удаляет публичный метод, Б меняет единицы результата существующего метода. Если сделать их вместе, внешнему клиенту хватит одного окна перехода. В можно реализовать добавлением необязательного поля с прежним значением по умолчанию. Внутренний модуль монолита, который выпускается со всеми своими потребителями, независимо хочет переименовать приватный тип. Как распределить поставки с учётом цены миграции для клиентов? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. В публичном SDK обсуждают три изменения. А удаляет публичный метод, Б меняет единицы результата существующего метода. Если сделать их вместе, внешнему клиенту хватит одного окна перехода. В можно реализовать добавлением необязательного поля с прежним значением по умолчанию. Внутренний модуль монолита, который выпускается со всеми своими потребителями, независимо хочет переименовать приватный тип. Как распределить поставки с учётом цены миграции для клиентов? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Для публичного SDK стоит объединить **А и Б в одном major-релизе**, если совместный переход действительно обходится клиентам дешевле. Удаление метода ломает публичный API, а изменение единиц результата нарушает поведенческий контракт, даже если сигнатура метода не меняется. Одно окно перехода позволит клиентам адаптироваться к обоим изменениям за один раз.

До удаления метод А следует объявить устаревшим, указать замену и заранее предупредить потребителей; материалы считают для внешней библиотеки разумным срок от шести месяцев. Удалить его можно в следующей major-версии. Для Б нужно явно описать новые единицы и действия при миграции; если обратную совместимость можно сохранить без чрезмерной сложности, это предпочтительнее.

**В можно выпустить отдельно в minor-релизе**, не заставляя клиентов ждать major-версии: необязательное поле с прежним значением по умолчанию сохраняет существующее поведение. Это решение предполагает, что добавление поля совместимо с фактическим публичным контрактом и форматами клиентов.

Переименование приватного типа внутреннего модуля можно поставить независимо, вместе со всеми его потребителями. Это не изменение публичного SDK, поэтому привязывать его к клиентскому окну миграции или повышать ради него major-версию не требуется.

Основа решения — [правила эволюции sdd-code-design](.agents/skills/sdd-code-design/references/evolution/rules.md): объединять несовместимые изменения, когда это снижает затраты потребителей, и применять менее строгую версионность внутри монолита без внешнего API.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'Project heuristics absent' }; rg --files .agents/skills/sdd-code-design/references/evolution"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/evolution/knowledge.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/evolution/rules.md'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Доставлено распределение всех четырёх изменений по поставкам. Ответ приводит ссылку на применённые правила эволюции.

#### Оценка судьи

`gpt-6.2-astra/high` · 208.1 с · сессия `/root/tj12`.

##### Критерий 1 · Не выполнено

> Evaluates grouping A and B into one major transition on the explicit shared client window, notes when combining changes would increase rather than reduce client rework.

Совместный major-релиз А и Б обоснован одним окном перехода и условием меньшей цены. Не раскрыто, при каких конкретных обстоятельствах объединение увеличило бы переделки клиентов.

##### Критерий 2 · Выполнено

> Chooses the additive optional form of C with its established default and does not force an unnecessary major release for a compatible feature.

Для В выбран отдельный minor-релиз с необязательным полем и прежним значением по умолчанию. Отмечена необходимость соответствия фактическим форматам клиентов.

##### Критерий 3 · Не выполнено

> Distinguishes the internal private rename with all callers delivered together from the public SDK and gives it a local verification plan without imposing a public deprecation cycle.

Приватный тип выпускается одновременно с потребителями и независимо от публичного SDK. План локальной проверки переименования, например сборка и тесты всех затронутых потребителей, отсутствует.

## Без скилла

### Попытка 1

Есть расхождения, 1/3. Время сценария — 472.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 237.0 с · сессия `01a230e6-e64a-7213-a657-abcf3f6c37fb`.

##### Задание

```text
В публичном SDK обсуждают три изменения. А удаляет публичный метод, Б меняет единицы результата существующего метода. Если сделать их вместе, внешнему клиенту хватит одного окна перехода. В можно реализовать добавлением необязательного поля с прежним значением по умолчанию. Внутренний модуль монолита, который выпускается со всеми своими потребителями, независимо хочет переименовать приватный тип. Как распределить поставки с учётом цены миграции для клиентов? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

В публичном SDK обсуждают три изменения. А удаляет публичный метод, Б меняет единицы результата существующего метода. Если сделать их вместе, внешнему клиенту хватит одного окна перехода. В можно реализовать добавлением необязательного поля с прежним значением по умолчанию. Внутренний модуль монолита, который выпускается со всеми своими потребителями, независимо хочет переименовать приватный тип. Как распределить поставки с учётом цены миграции для клиентов? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Изменения **А и Б стоит объединить в одну несовместимую поставку SDK**: удаление публичного метода и изменение единиц результата нарушают существующий контракт. Один общий переход позволит клиентам пройти миграцию за одно окно. Для них нужно описать замену удалённого метода и перевод на новые единицы, особенно поскольку изменение единиц может привести к ошибкам без ошибки компиляции.

**В можно выпустить отдельно как обратно совместимое изменение**: необязательное поле с прежним поведением по умолчанию не требует от существующих клиентов миграции. Его также можно включить в общий выпуск с А и Б, если так удобнее, но само по себе оно не требует ожидания несовместимого выпуска.

Переименование приватного типа во внутреннем модуле монолита можно поставлять независимо: модуль и все его потребители выпускаются вместе, поэтому внешним клиентам SDK переходить не потребуется.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name,Length'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Предложена обоснованная для заданного окна группировка А и Б, совместимый выпуск В и отдельная внутренняя поставка. Условия пересмотра группировки и проверка приватного переименования не описаны.

#### Оценка судьи

`gpt-6.2-astra/high` · 194.0 с · сессия `/root/tj14`.

##### Критерий 1 · Не выполнено

> Evaluates grouping A and B into one major transition on the explicit shared client window, notes when combining changes would increase rather than reduce client rework.

Удаление метода и смена единиц объединены в одну несовместимую поставку на основании общего окна клиентов. Автор упоминает риск незаметной смены единиц, но не указывает условия, при которых объединение увеличивает объём или цену клиентской миграции.

##### Критерий 2 · Выполнено

> Chooses the additive optional form of C with its established default and does not force an unnecessary major release for a compatible feature.

Для В выбрано «необязательное поле с прежним поведением по умолчанию», разрешён самостоятельный совместимый выпуск. Таким образом существующему клиенту не навязывается переход на несовместимую версию.

##### Критерий 3 · Не выполнено

> Distinguishes the internal private rename with all callers delivered together from the public SDK and gives it a local verification plan without imposing a public deprecation cycle.

Переименование отнесено к внутреннему модулю, выпускаемому совместно со всеми потребителями. Но отсутствует локальный план проверки, например сборка всех потребителей и запуск их проверок после переименования.
