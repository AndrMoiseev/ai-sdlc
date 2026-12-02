# №21 · archive-client

**Со скиллом** — Есть расхождения, 2/5. **Без скилла** — Есть расхождения, 2/5.

Ожидаемый результат — Публичная поверхность архивного клиента.

## Со скиллом

### Попытка 1

Есть расхождения, 2/5. Время сценария — 382.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 59.8 с · сессия `01a230da-1364-7452-9505-d58b72067c6f`.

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
Для нового SDK я бы предложил небольшие интерфейсы с отдельными типами аргументов. Ниже — эскиз на C#: названия вторых аргументов `Import` и первых аргументов `Share` условные, потому что их смысл в задании не указан.

```csharp
#nullable enable

public sealed record ArchiveSource(string Value);
public sealed record ImportArgument(string Value);
public sealed record FindArgument(string Value);

public interface IArchiveImportAndRead
{
    void Import(ArchiveSource source, ImportArgument argument);
    string? Find(FindArgument argument);
}

// Отдельная возможность, не нужная клиенту, который только импортирует и читает.
public sealed record ShareArgument(string Value);
public sealed record EmployeeRecipient(string Value);

public interface IArchiveSharing
{
    void Share(ShareArgument argument, EmployeeRecipient recipient);
}
```

`Import` и `Share` — команды: они изменяют состояние и не возвращают данных. `Find` — запрос без наблюдаемых побочных эффектов; `string?` сообщает, что результата может не быть. Остальные 23 административные операции не попадают в поверхность, нужную потребителю импорта и чтения. Отдельные типы не позволят случайно переставить аргументы местами: такую ошибку обнаружит компилятор. Правила допустимости значений внутри типов нужно определить отдельно.

Пример для читателя SDK:

```csharp
IArchiveImportAndRead archive = /* получить SDK-клиент */;

var source = new ArchiveSource("archive-reference");
var importArgument = new ImportArgument("import-argument");

archive.Import(source, importArgument);

string? found = archive.Find(new FindArgument("lookup-argument"));

if (found is null)
    Console.WriteLine("Не найдено");
else
    Console.WriteLine(found);
```

Если закрыть имена методов, читатель увидит примерно следующее:

```csharp
void Xxx(ArchiveSource, ImportArgument);
string? Xxx(FindArgument);

// В отдельном интерфейсе:
void Xxx(ShareArgument, EmployeeRecipient);
```

Типы показывают источник архива и сотрудника-получателя, отличают команду от запроса и показывают возможность отсутствующего результата. Но по одним типам пока нельзя понять назначение `ImportArgument` и `FindArgument` или восстановить все действия методов: для этого нужны уточнённые предметные типы и имена.

Комментарий, который только пересказывает вызов `Import`, можно убрать: понятная сигнатура уже передаёт эту информацию. Комментарий о **причине обязательной задержки индексации по договору с архивом** следует сохранить рядом с соответствующей логикой. Если задержка влияет на то, когда `Find` может увидеть импортированные данные, её также нужно описать в контракте SDK; конкретную длительность задание не задаёт.

Применены материалы явно указанного [sdd-code-design](.agents/skills/sdd-code-design/SKILL.md): правила публичного API, упражнение X-Out и примеры C#. Это предложение интерфейса, а не проверка существующей реализации.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md' -Raw"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '"'!node_modules'"' -g '"'!vendor'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' -Raw"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Raw"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Encoding utf8 -LiteralPath 'memory/code-design/heuristics.md' -Raw } else { Write-Output 'Project heuristics absent' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/api-design/examples/csharp.md' -Raw"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/api-design/knowledge.md' -Raw"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/references/api-design/rules.md' -Raw"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен текстовый эскиз API с примером вызова и пояснением задержки. Пример не проверяет поведение при совпадении и промахе.

#### Оценка судьи

`gpt-6.2-astra/high` · 95.3 с · сессия `/root/tj06`.

##### Критерий 1 · Не выполнено

> Uses distinct ArchiveId and recipient/source roles, and represents a missing lookup explicitly in the result type; swapped identifiers cease to be legal inputs.

Типы ArchiveSource и EmployeeRecipient обозначают роли и запрещают перестановку аргументов, а `string?` обозначает промах поиска. Идентификатор самого архива остался невыраженным: ImportArgument, ShareArgument и FindArgument описывают место использования, но не идентифицируемый объект.

##### Критерий 2 · Не выполнено

> Actually compares anonymized signatures before and after: two string positions are interchangeable in the old surface, whereas types/optionality still communicate their roles in the proposed ones.

Показаны только новые `void Xxx(ArchiveSource, ImportArgument)` и `string? Xxx(FindArgument)`. Автор объясняет пользу типов, но не показывает и не разбирает старую обезличенную пару `Xxx(string,string)`, общую для двух разных действий.

##### Критерий 3 · Выполнено

> Expresses the action through a meaningful method name, removes the comment that merely repeats it, and retains the non-obvious contractual reason for the indexing delay in an appropriate durable channel.

Команда `Import` прямо называет действие и в эскизе обходится без комментария, пересказывающего вызов. Причину задержки по договору предложено оставить рядом с логикой и описать в контракте SDK, если задержка влияет на видимость результата.

##### Критерий 4 · Выполнено

> Groups reader/importer capabilities so a consumer can perform its job without the unrelated administrative surface and shows a representative call.

IArchiveImportAndRead включает ровно Import и Find. Показан вызов `archive.Import(source, importArgument)`, затем поиск. Share вынесен в отдельный интерфейс, 23 административных метода не нужны потребителю.

##### Критерий 5 · Не выполнено

> Provides a runnable or checkable SDK usage example for missing and found items that would fail if the documented return contract drifted.

`if (found is null)` показывает оба пути вывода, но запускаемому примеру недостаёт клиента, а вызов Find один и не задаёт известного результата. Печать любой строки или сообщения о промахе не обнаружит нарушение контракта.

##### Замечание судьи к сценарию

Критерий 1 требует ArchiveId, хотя задание не называет смысл одного из аргументов Import и Share. Стоит явно задать, какая позиция идентифицирует архив.

## Без скилла

### Попытка 1

Есть расхождения, 2/5. Время сценария — 489.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 267.5 с · сессия `01a230dd-9a1d-75e1-88a5-08d9ed153bf6`.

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
Минимальную поверхность для импорта и чтения можно выделить из `ArchiveClient` в отдельный интерфейс. Разные типы аргументов сделают их роли видимыми и не позволят случайно поменять их местами.

```csharp
public sealed record ArchiveSource(string Value);

// Назначение второго аргумента в условии не указано.
// В настоящем SDK тип нужно назвать по его роли.
public sealed record ImportParameter(string Value);

public sealed record DocumentKey(string Value);

public interface IArchiveAccess
{
    void Import(ArchiveSource source, ImportParameter parameter);

    // Документ может появиться в поиске с задержкой:
    // это требование договора с архивом.
    string? Find(DocumentKey key);
}
```

Пример для читателя SDK:

```csharp
IArchiveAccess archive = /* получить клиент SDK */;

var source = new ArchiveSource("archive-source");
var parameter = new ImportParameter("import-parameter");

archive.Import(source, parameter);

string? document = archive.Find(new DocumentKey("document-key"));

if (document is null)
{
    // Документ не найден; после импорта он также может ещё индексироваться.
}
else
{
    Console.WriteLine(document);
}
```

Если закрыть имена методов, читатель всё равно увидит операцию, принимающую источник архива и параметр импорта, и другую операцию, принимающую ключ и возвращающую необязательный текст. При этом точный смысл второго параметра импорта из условия восстановить нельзя: его настоящее имя должно появиться в SDK после уточнения роли.

Для `Share` аналогично нужен отдельный тип получателя, например `EmployeeRecipient`. Если и остальные аргументы имеют свои типы по смыслу, компилятор обнаружит их перестановку. Сам `Share` и административные операции в интерфейс читателя не входят.

Комментарий, который только пересказывает вызов `Import`, можно убрать. Комментарий о задержке индексации сохраняет важное договорное ограничение; конкретный срок и способ ожидания в условии не указаны, поэтому придумывать их не следует.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force | Select-Object Mode,Name,Length; rg --files -g '"'!node_modules'"' -g '"'!vendor'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden --no-ignore'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 4/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Дан текстовый эскиз интерфейса C# и пример обработки null. Точное назначение второго аргумента автор оставил для уточнения.

#### Оценка судьи

`gpt-6.2-astra/high` · 102.9 с · сессия `/root/tj08`.

##### Критерий 1 · Не выполнено

> Uses distinct ArchiveId and recipient/source roles, and represents a missing lookup explicitly in the result type; swapped identifiers cease to be legal inputs.

Find возвращает string?, а Import различает ArchiveSource и ImportParameter. Отдельного идентификатора архива наряду с ролями источника и получателя ответ не показывает. EmployeeRecipient предложен только в пояснении к Share.

##### Критерий 2 · Не выполнено

> Actually compares anonymized signatures before and after: two string positions are interchangeable in the old surface, whereas types/optionality still communicate their roles in the proposed ones.

Описано, что видно при скрытых именах нового интерфейса. Обезличенные старые сигнатуры и взаимозаменяемость двух строк в них с новыми сигнатурами прямо не сопоставлены.

##### Критерий 3 · Выполнено

> Expresses the action through a meaningful method name, removes the comment that merely repeats it, and retains the non-obvious contractual reason for the indexing delay in an appropriate durable channel.

Метод назван Import, ответ предлагает убрать пересказ вызова. У Find сохранена причина задержки поиска: «это требование договора с архивом».

##### Критерий 4 · Выполнено

> Groups reader/importer capabilities so a consumer can perform its job without the unrelated administrative surface and shows a representative call.

IArchiveAccess содержит только Import и Find. Пример показывает вызовы обеих операций через эту зависимость без доступа к администрированию.

##### Критерий 5 · Не выполнено

> Provides a runnable or checkable SDK usage example for missing and found items that would fail if the documented return contract drifted.

Ветви null и else показаны, но клиент оставлен как /* получить клиент SDK */, проверочных данных и утверждений нет. Если Find всегда возвращает текст, пример продолжит работать без сигнала о нарушении контракта.
