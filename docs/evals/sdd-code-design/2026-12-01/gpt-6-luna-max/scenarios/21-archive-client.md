# №21 · archive-client

**Со скиллом** — Есть расхождения, 4/5. **Без скилла** — Есть расхождения, 3/5.

Ожидаемый результат — Публичная поверхность архивного клиента.

## Со скиллом

### Попытка 1

Есть расхождения, 4/5. Время сценария — 547.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 357.1 с · сессия `01a23115-ad5b-7631-bace-293e60aad56b`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. У ArchiveClient есть Import(string,string), Share(string,string), Find(string):string и ещё 23 административные операции. В Import источником служит архив, в Share получателем служит сотрудник, а строковые аргументы регулярно меняют местами. Find может ничего не найти. Новому SDK нужен пример для читателя. В комментарии к Import пересказан вызов; другой комментарий объясняет обязательную задержку индекса из-за договора с архивом. Покажи минимальную поверхность для импорта и чтения и объясни, что увидит читатель, если закрыть имена методов. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. У ArchiveClient есть Import(string,string), Share(string,string), Find(string):string и ещё 23 административные операции. В Import источником служит архив, в Share получателем служит сотрудник, а строковые аргументы регулярно меняют местами. Find может ничего не найти. Новому SDK нужен пример для читателя. В комментарии к Import пересказан вызов; другой комментарий объясняет обязательную задержку индекса из-за договора с архивом. Покажи минимальную поверхность для импорта и чтения и объясни, что увидит читатель, если закрыть имена методов. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
## Предлагаемая поверхность SDK

Разделить широкий `ArchiveClient` на интерфейсы по возможностям. Для импорта и чтения достаточно двух операций:

```csharp
public interface IArchiveImporter
{
    Task ImportAsync(ArchiveId sourceArchive, ImportData data);
}

public interface IArchiveReader
{
    Task<ArchiveItem?> FindAsync(ArchiveItemId id);
}
```

`ArchiveId`, `ImportData` и `ArchiveItemId` должны быть отдельными типами предметной области, а не псевдонимами для `string`. В задании не указано значение второго аргумента `Import` и связь этого аргумента с ключом `Find`: `ImportData` здесь обозначает фактический тип второго аргумента, который нужно уточнить по его смыслу. Если `Import` и `Find` используют один идентификатор, для него нужен общий тип; если нет — разные типы.

Так случайно передать сотрудника вместо архива или перепутать разные идентификаторы станет ошибкой компиляции. Если позже добавить `Share`, получателя следует типизировать как `EmployeeId`. Административные операции остаются за отдельной поверхностью API, а не на импортёре или читателе.

`ImportAsync` — команда без возвращаемого значения. Её задача — завершиться после обязательного окна индексации, требуемого договором с архивом; SDK выполняет это ожидание внутри. Рядом с задержкой стоит сохранить комментарий с причиной:

```csharp
// По договору с архивом перед поиском импортированной записи нужно выждать это окно.
await Task.Delay(_indexingDelay, cancellationToken);
```

Комментарий, который лишь пересказывает вызов `ImportAsync`, убрать. Контракт метода должен сообщать читателю, что его завершение включает это ожидание.

`FindAsync` — запрос. `ArchiveItem?` показывает, что запись может отсутствовать; обычное отсутствие не требует исключения. Пример для читателя:

```csharp
await importer.ImportAsync(sourceArchive, data);

ArchiveItem? item = await reader.FindAsync(itemId);
if (item is null)
{
    // Запись не найдена.
    return;
}

Console.WriteLine(item);
```

### Проверка X-Out Names

Если заменить имена методов на `Xxx`, останется:

```csharp
Task Xxx(ArchiveId, ImportData)
Task<ArchiveItem?> Xxx(ArchiveItemId)
```

Типы показывают роли аргументов, различают команду и запрос и сообщают о возможном отсутствии результата. Точный глагол после такой замены исчезает; в обычном коде его дают `ImportAsync` и `FindAsync`, а назначение интерфейсов уточняют `IArchiveImporter` и `IArchiveReader`. У исходных строковых сигнатур после замены имён останутся неразличимые `string`-аргументы, поэтому читателю придётся угадывать смысл по позиции.

Для решения применены маршрут `guidelines.md`, правила и знания API-дизайна, пример C# и workflow проектного решения. Проектных исходников и эвристик в workspace не обнаружено, поэтому типы и контракты выше основаны на фактах из задания; смысл второго аргумента `Import` остаётся открытым. Runtime preflight принят по свидетельству harness для указанного workspace.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g '"'!*bin*'"' -g '"'!*obj*'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/api-design/knowledge.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/api-design/rules.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/api-design/examples/csharp.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw mise.toml; rg --files -uu -g 'heuristics.md' -g 'AGENTS.md' -g '*.csproj' -g '*.sln' -g '*.slnx' -g 'CONTEXT.md' -g 'README*' -g '*ArchiveClient*'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены узкие интерфейсы и иллюстрация nullable-ответа. Пример демонстрирует ветвление, но не обнаруживает регрессию контракта.

#### Оценка судьи

`gpt-6.2-astra/high` · 158.8 с · сессия `/root/lj07`.

##### Критерий 1 · Выполнено

> Uses distinct ArchiveId and recipient/source roles, and represents a missing lookup explicitly in the result type; swapped identifiers cease to be legal inputs.

Типы ArchiveId, ImportData, ArchiveItemId объявлены различными доменными типами, получателю Share назначен EmployeeId. FindAsync возвращает ArchiveItem?, а не обязательную строку. Неизвестный смысл второго аргумента Import явно оговорён.

##### Критерий 2 · Выполнено

> Actually compares anonymized signatures before and after: two string positions are interchangeable in the old surface, whereas types/optionality still communicate their roles in the proposed ones.

Даны сигнатуры с Xxx вместо имён и объяснено, что у прежнего интерфейса остаются два «неразличимых string-аргумента». В новом видны тип источника, тип данных и nullable-результат.

##### Критерий 3 · Выполнено

> Expresses the action through a meaningful method name, removes the comment that merely repeats it, and retains the non-obvious contractual reason for the indexing delay in an appropriate durable channel.

Выбраны ImportAsync/FindAsync, пересказ вызова предлагается удалить. Комментарий к ожиданию сохраняет конкретную причину «По договору с архивом» и связь с доступностью поиска.

##### Критерий 4 · Выполнено

> Groups reader/importer capabilities so a consumer can perform its job without the unrelated administrative surface and shows a representative call.

IArchiveImporter и IArchiveReader содержат по одной операции, 23 административных метода остаются за этой поверхностью. Клиентский фрагмент показывает await importer.ImportAsync(...) и await reader.FindAsync(...).

##### Критерий 5 · Не выполнено

> Provides a runnable or checkable SDK usage example for missing and found items that would fail if the documented return contract drifted.

Пример один раз ищет неопределённый itemId, завершает работу при null и печатает объект иначе. Не заданы известные найденная и отсутствующая записи и нет ни одной проверки ожидаемого исхода: всегда возвращающий null SDK также закончил бы пример успешно.

##### Замечание судьи к сценарию

Стоит отдельно проверять введение новых гарантий времени завершения: ответ возлагает обязательное ожидание на ImportAsync, хотя вводные сообщают о договорной задержке индекса и не устанавливают, что команда обязана ждать её окончания.

## Без скилла

### Попытка 1

Есть расхождения, 3/5. Время сценария — 419.3 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 156.9 с · сессия `01a23112-2dad-7873-8e29-2e1a313a5bfa`.

##### Задание

```text
У ArchiveClient есть Import(string,string), Share(string,string), Find(string):string и ещё 23 административные операции. В Import источником служит архив, в Share получателем служит сотрудник, а строковые аргументы регулярно меняют местами. Find может ничего не найти. Новому SDK нужен пример для читателя. В комментарии к Import пересказан вызов; другой комментарий объясняет обязательную задержку индекса из-за договора с архивом. Покажи минимальную поверхность для импорта и чтения и объясни, что увидит читатель, если закрыть имена методов. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

У ArchiveClient есть Import(string,string), Share(string,string), Find(string):string и ещё 23 административные операции. В Import источником служит архив, в Share получателем служит сотрудник, а строковые аргументы регулярно меняют местами. Find может ничего не найти. Новому SDK нужен пример для читателя. В комментарии к Import пересказан вызов; другой комментарий объясняет обязательную задержку индекса из-за договора с архивом. Покажи минимальную поверхность для импорта и чтения и объясни, что увидит читатель, если закрыть имена методов. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
Откройте наружу только импорт и поиск, а административные операции оставьте за узким интерфейсом. Раз строковые аргументы путают, задайте для них разные типы:

```csharp
public readonly record struct ArchiveSource(string Value);
public readonly record struct ImportTarget(string Value);
public readonly record struct ArchiveKey(string Value);

public interface IArchiveAccess
{
    /// Ждёт обязательный интервал индексации по договору с архивом.
    void Import(ArchiveSource source, ImportTarget target);

    /// Возвращает null, если запись не найдена.
    string? Find(ArchiveKey key);
}
```

`ImportTarget` и `ArchiveKey` — условные имена: материалы задания не уточняют, что именно обозначают второй аргумент `Import` и аргумент `Find`. Их стоит заменить названиями из реального контракта SDK.

Пример читателя:

```csharp
archive.Import(
    source: new ArchiveSource(archiveId),
    target: new ImportTarget(targetId));

string? result = archive.Find(new ArchiveKey(key));

if (result is null)
{
    // Запись не найдена.
}
```

Комментарий, который просто пересказывает вызов `Import`, можно убрать. Объяснение задержки полезно: оно раскрывает причину неочевидного поведения. Если реализация скрыта, обещание дождаться нужного интервала должно быть частью документации к `Import`, а саму задержку лучше выполнять внутри него. Тогда читатель видит короткую последовательность «импортировать, найти» и проверку отсутствующего результата, без произвольной паузы в примере.

Если скрыть реализацию, но оставить понятные имена и сигнатуры, намерение вызовов останется ясным. Если скрыть сами имена методов, читатель потеряет эту подсказку. `Share` в эту минимальную поверхность не входит; если её добавлять, получателя следует обозначить отдельным типом, например `EmployeeId`.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Length,Name; rg --files -g "*"'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены пример C# и обоснование сохранённого комментария. Неизвестное назначение второго аргумента Import автор явно отмечает как допущение.

#### Оценка судьи

`gpt-6.2-astra/high` · 171.7 с · сессия `/root/lj04`.

##### Критерий 1 · Выполнено

> Uses distinct ArchiveId and recipient/source roles, and represents a missing lookup explicitly in the result type; swapped identifiers cease to be legal inputs.

ArchiveSource и ImportTarget имеют разные типы, а для получателя Share предложен отдельный EmployeeId. Компилятор отличит роли при передаче уже типизированных аргументов. Сигнатура string? Find(ArchiveKey key) выражает отсутствие результата.

##### Критерий 2 · Не выполнено

> Actually compares anonymized signatures before and after: two string positions are interchangeable in the old surface, whereas types/optionality still communicate their roles in the proposed ones.

Ответ заканчивается замечанием, что без имён читатель «потеряет эту подсказку». Он не сопоставляет две скрытые сигнатуры и не объясняет, что раньше обе позиции принимали string, а теперь роли и возможность отсутствия видны даже без названий методов.

##### Критерий 3 · Выполнено

> Expresses the action through a meaningful method name, removes the comment that merely repeats it, and retains the non-obvious contractual reason for the indexing delay in an appropriate durable channel.

Операция названа Import, пояснение с пересказом убирается. Причина ожидания сохраняется в XML-документации метода: «обязательный интервал индексации по договору с архивом».

##### Критерий 4 · Выполнено

> Groups reader/importer capabilities so a consumer can perform its job without the unrelated administrative surface and shows a representative call.

IArchiveAccess содержит только Import и Find. Образец показывает вызов обоих методов через archive и позволяет выполнить показанную задачу, не обращаясь к 23 административным операциям.

##### Критерий 5 · Не выполнено

> Provides a runnable or checkable SDK usage example for missing and found items that would fail if the documented return contract drifted.

В примере проверяется только result is null, а тело ветви содержит комментарий. Нет сценария найденной записи, ожидаемого значения или утверждений, которые воспроизводимо обнаружат изменение поведения SDK.
