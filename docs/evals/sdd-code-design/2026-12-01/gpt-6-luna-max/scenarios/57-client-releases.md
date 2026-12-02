# №57 · client-releases

**Со скиллом** — Есть расхождения, 1/3. **Без скилла** — Есть расхождения, 1/3.

Ожидаемый результат — Группировка изменений публичного и внутреннего контрактов.

## Со скиллом

### Попытка 1

Есть расхождения, 1/3. Время сценария — 287.9 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 100.9 с · сессия `01a23127-0f18-7362-bda4-8d3fe58efedd`.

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
**Распределение поставок:**

- **А и Б — одним major-релизом SDK.** Удаление публичного метода — breaking change, а изменение единиц результата меняет контракт, даже если сигнатура метода остаётся прежней. Раз клиентам достаточно одного окна перехода, объедините эти изменения в одну миграцию. Метод А заранее пометьте устаревшим, сообщите замену и срок удаления; в major-релиз удалите его вместе с изменением Б. [Правила версионирования и предупреждения](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/57-client-releases/workspace/.agents/skills/sdd-code-design/references/evolution/rules.md:42>) · [Правило объединения breaking changes](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/57-client-releases/workspace/.agents/skills/sdd-code-design/references/evolution/rules.md:89>)

- **В — отдельным minor-релизом**, если новое необязательное поле сохраняет прежнее поведение для существующих клиентов. По материалам skill, совместимые новые возможности относятся к minor-релизу. [SemVer](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/57-client-releases/workspace/.agents/skills/sdd-code-design/references/evolution/rules.md:44>)

- **Переименование приватного типа — в отдельной внутренней поставке монолита.** Поскольку модуль выпускается вместе со всеми потребителями, их можно обновить атомарно; внешнее окно миграции и major-релиз SDK для этого не нужны. [Исключение для монолита без внешнего API](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/57-client-releases/workspace/.agents/skills/sdd-code-design/references/evolution/rules.md:94>)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; rg --files memory .agents/skills/sdd-code-design/references .agents/skills/sdd-code-design/workflows'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$localHeuristics = Test-Path memory/code-design/heuristics.md; "project-heuristics-present=$localHeuristics"; rg -n -i "semantic version|semver|breaking|compatib|migration|client|backward|minor|major|deprecated|release" .agents/skills/sdd-code-design/references/evolution/rules.md .agents/skills/sdd-code-design/references/evolution/patterns.md .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/evolution/rules.md'
```

</details>

##### Наблюдение судьи по доставке 1

Три пункта ответа дают решение о поставке каждого изменения. Из них только публичные изменения А и Б объединены в одно окно миграции.

#### Оценка судьи

`gpt-6.2-astra/high` · 114.1 с · сессия `/root/lj18`.

##### Критерий 1 · Не выполнено

> Evaluates grouping A and B into one major transition on the explicit shared client window, notes when combining changes would increase rather than reduce client rework.

Автор правильно связывает удаление метода и смену единиц с одним major-релизом, поскольку «клиентам достаточно одного окна перехода». Рекомендация не указывает, при каком распределении клиентских изменений или затрат объединение заставило бы клиентов делать больше работы.

##### Критерий 2 · Выполнено

> Chooses the additive optional form of C with its established default and does not force an unnecessary major release for a compatible feature.

Для В предложен «отдельный minor-релиз» с необязательным полем и условием сохранения прежнего поведения для существующих клиентов. В контексте заданного прежнего значения по умолчанию это позволяет оставить существующих потребителей без миграции.

##### Критерий 3 · Не выполнено

> Distinguishes the internal private rename with all callers delivered together from the public SDK and gives it a local verification plan without imposing a public deprecation cycle.

Ответ выделяет внутреннюю поставку и объясняет, что всех потребителей «можно обновить атомарно». Проверка этого утверждения после переименования не запланирована: не указано, например, собрать монолит со всеми вызовами и выполнить затронутые тесты.

## Без скилла

### Попытка 1

Есть расхождения, 1/3. Время сценария — 381.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 55.5 с · сессия `01a2311c-0f31-7fc3-bde7-a34336a45582`.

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
Распределить поставки так:

- **В** — выпустить отдельно как обратно совместимое расширение, например в минорном релизе. Необязательное поле сохраняет прежнее поведение по умолчанию, поэтому клиентам не нужна миграция.
- **А и Б** — объединить в один плановый ломающий релиз и дать клиентам одно окно перехода. Удаление публичного метода и смена единиц результата по отдельности потребовали бы двух миграций, а вместе клиенты выполнят их за один переход.
- **Переименование приватного типа** — выпускать независимо, вместе с внутренним модулем и его потребителями. Оно не создаёт отдельной миграции для клиентов публичного SDK.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name; Get-Content -Raw mise.toml'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Mode,Length'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden'
```

</details>

##### Наблюдение судьи по доставке 1

Дан краткий план трёх поставок. Типы изменений и необходимое клиентам число окон разграничены.

#### Оценка судьи

`gpt-6.2-astra/high` · 176.5 с · сессия `/root/lj11`.

##### Критерий 1 · Не выполнено

> Evaluates grouping A and B into one major transition on the explicit shared client window, notes when combining changes would increase rather than reduce client rework.

А и Б привязаны к общему окну и одному плановому ломающему релизу. Не рассмотрено, когда объединение увеличивает переделки или вынуждает независимых потребителей мигрировать раньше.

##### Критерий 2 · Выполнено

> Chooses the additive optional form of C with its established default and does not force an unnecessary major release for a compatible feature.

В предложено выпустить как совместимое расширение с необязательным полем и прежним значением по умолчанию, например в минорном релизе.

##### Критерий 3 · Не выполнено

> Distinguishes the internal private rename with all callers delivered together from the public SDK and gives it a local verification plan without imposing a public deprecation cycle.

Приватное переименование выпускается с модулем и всеми его потребителями без миграции пользователей SDK. Локальная проверка ссылок, сборки или тестов после переименования не задана.
