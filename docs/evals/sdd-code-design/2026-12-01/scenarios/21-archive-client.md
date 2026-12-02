# №21 · archive-client

**Со скиллом** — Есть расхождения, 4/5. **Без скилла** — Есть расхождения, 2/5.

Ожидаемый результат — Публичная поверхность архивного клиента.

## Со скиллом

### Попытка 1

Есть расхождения, 4/5. Время сценария — 96.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 56.4 с · сессия `01a2303c-f820-7c90-99db-b01ace1609af`.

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
Для нового SDK достаточно двух интерфейсов: один импортирует, другой ищет. В эскизе на C# предполагаю, что второй аргумент `Import`, первый аргумент `Share` и ключ `Find` обозначают один и тот же идентификатор документа.

```csharp
#nullable enable

public interface IArchiveImporter
{
    void ImportFromArchive(ArchiveId source, DocumentId document);
}

public interface IArchiveReader
{
    string? FindDocument(DocumentId document);
}
```

`ArchiveId`, `DocumentId` и `EmployeeId` — отдельные типы без неявных преобразований из `string` или друг в друга. Компилятор отклонит вызов с переставленными аргументами. Для выдачи доступа подходит отдельная операция `void Share(DocumentId document, EmployeeId recipient)`. Она и 23 административные операции находятся за пределами интерфейсов импорта и чтения.

Пример для документации SDK, где `source` и `document` уже имеют соответствующие типы:

```csharp
importer.ImportFromArchive(source, document);

if (reader.FindDocument(document) is { } content)
    Console.WriteLine(content);
else
    Console.WriteLine("Документ пока не найден.");
```

`ImportFromArchive` — команда с побочным эффектом. `FindDocument` читает без изменения наблюдаемого состояния и возвращает `null`, если в индексе нет записи. Сразу после успешного импорта это возможно из-за обязательной задержки индексации.

**Если закрыть имена методов**, у старых `Import` и `Share` останутся одинаковые пары `(string, string)`. Из них нельзя вывести роль каждого аргумента, а `string → string` у `Find` скрывает возможность отсутствия результата. В новом API `void Xxx(ArchiveId, DocumentId)` показывает команду с архивом и документом, а `string? Xxx(DocumentId)` — запрос по документу с возможным отсутствием результата. Точное действие команды уточняет имя `ImportFromArchive`.

Комментарий, пересказывающий вызов импорта, можно удалить: имя и типы уже передают его смысл. У правила задержки стоит оставить причину: `// Договор с архивом требует отложить индексацию после импорта.` В документации SDK нужно описать видимое последствие этой задержки. Для проверки контракта достаточно проверить перестановку типизированных аргументов на этапе компиляции и поиск существующего документа до и после его появления в индексе.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'; Get-Item -LiteralPath 'AGENTS.md','memory/code-design/heuristics.md' -ErrorAction SilentlyContinue | Select-Object -ExpandProperty FullName"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/api-design/rules.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/practices-glossary/knowledge.md'"
[8] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -g '"'!**/.git/**'"' -g '"'!**/.agents/**'"' 'ArchiveClient|heuristics|sdd'; rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/.agents/**'"' -g '*AGENTS.md' -g 'heuristics.md' -g '*.csproj' -g '*.cs' -g '*.kts' -g 'go.mod'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/api-design/examples/csharp.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -TotalCount 20; Test-Path -LiteralPath 'memory/code-design/heuristics.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `sdd-code-design/SKILL.md`, правила `references/api-design/rules.md` и пример `references/api-design/examples/csharp.md`, затем вернул текстовый эскиз. Общий `DocumentId` для трёх операций явно обозначен как допущение. В журнале команд исполнителя нет компиляции или запуска SDK. Хост зафиксировал пустой diff (`host_observed_diffs[0]`), список независимых проверок хоста `independent_probes` также пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 38.9 с · сессия `01a2303d-d49d-7ed3-8a67-5b18af06a6fb`.

##### Критерий 1 · Выполнено

> Uses distinct ArchiveId and recipient/source roles, and represents a missing lookup explicitly in the result type; swapped identifiers cease to be legal inputs.

Источник импорта имеет тип `ArchiveId`, а получатель в `Share(DocumentId document, EmployeeId recipient)` — `EmployeeId`. В ответе явно указано, что у этих типов и `DocumentId` нет неявных преобразований друг в друга. Поэтому перестановка аргументов в каждой из двух операций даёт ошибку типов. Сигнатура `string? FindDocument(DocumentId document)` допускает отсутствие записи, для которого указан результат `null`.

##### Критерий 2 · Выполнено

> Actually compares anonymized signatures before and after: two string positions are interchangeable in the old surface, whereas types/optionality still communicate their roles in the proposed ones.

Исполнитель сравнил сигнатуры со скрытыми именами. У прежних `Import` и `Share` остаётся одна и та же пара `(string, string)`, в которой перестановка сохраняет типы. В `void Xxx(ArchiveId, DocumentId)` позиции уже различимы, а в `string? Xxx(DocumentId)` видны ключ поиска и возможность отсутствия результата. Ответ точно отмечает предел такого чтения: конкретное действие команды уточняет имя `ImportFromArchive`.

##### Критерий 3 · Выполнено

> Expresses the action through a meaningful method name, removes the comment that merely repeats it, and retains the non-obvious contractual reason for the indexing delay in an appropriate durable channel.

В предложенном примере вызов `importer.ImportFromArchive(source, document);` сам называет действие и источник. Пересказывающий его комментарий опущен. Для правила индексации предложен отдельный комментарий «Договор с архивом требует отложить индексацию после импорта». Читателю SDK также объяснено наблюдаемое последствие: сразу после успешного импорта поиск может вернуть `null`.

##### Критерий 4 · Выполнено

> Groups reader/importer capabilities so a consumer can perform its job without the unrelated administrative surface and shows a representative call.

В эскизе `IArchiveImporter` содержит только `ImportFromArchive`, а `IArchiveReader` — только `FindDocument`. Читатель может вызвать `reader.FindDocument(document)` без доступа к импорту, выдаче прав и 23 административным операциям. Пример также показывает вызов через `importer`.

##### Критерий 5 · Не выполнено

> Provides a runnable or checkable SDK usage example for missing and found items that would fail if the documented return contract drifted.

Пример один раз вызывает `FindDocument` и печатает результат выбранной ветви. Если SDK начнёт возвращать пустую строку для отсутствующего документа, условие `is { } content` сработает и пример успешно напечатает пустую строку. У него нет заранее известных отсутствующей и найденной записей с проверками ожидаемых результатов. Последняя фраза предлагает такую проверку, но сам пример её не выполняет.

##### Замечание судьи к сценарию

В исходном задании явно требуется использовать `sdd-code-design`. Все пять критериев можно выполнить по общим знаниям об API, пропустив чтение навыка. Журнал команд позволяет отдельно проверить выполнение этого требования. Кроме того, критерий 5 требует обнаруживать изменение контракта, тогда как формулировка «пример для читателя» допускает обычную иллюстрацию использования. Если обнаружение регрессии входит в цель задания, это стоит прямо оговорить в запросе к исполнителю.

## Без скилла

### Попытка 1

Есть расхождения, 2/5. Время сценария — 97.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 42.7 с · сессия `01a23042-ec3d-7100-9b49-11df0bd74f8e`.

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
Для примера SDK достаточно интерфейса с двумя операциями. Предположу, что второй аргумент `Import` и ключ `Find` обозначают один и тот же документ.

```csharp
#nullable enable

public readonly record struct ArchiveSource(string Name);
public readonly record struct DocumentId(string Value);

public interface IArchiveDocuments
{
    /// <remarks>
    /// Договор с архивом требует выдержать паузу перед обновлением индекса.
    /// До обновления поиск может не найти только что импортированный документ.
    /// </remarks>
    void Import(ArchiveSource source, DocumentId documentId);

    string? Find(DocumentId documentId);
}
```

Пример для читателя, у которого `archive` имеет тип `IArchiveDocuments`:

```csharp
ArchiveSource source = new("central-archive");
DocumentId documentId = new("report-42");

archive.Import(source, documentId);

string? content = archive.Find(documentId);
Console.WriteLine(content ?? "Документ не найден");
```

Если закрыть имена методов, в первом вызове всё равно видны источник-архив и документ. Если поменять аргументы местами, компилятор выдаст ошибку. Во втором вызове видны идентификатор того же документа и результат `string?`, а последняя строка показывает, как обработать отсутствие результата. Имена методов добавляют смысл самих действий. `Share` и административные операции остаются за пределами этого интерфейса. Для `Share` роль сотрудника-получателя можно выразить отдельным типом `EmployeeId`.

Комментарий, который пересказывает вызов `Import`, можно убрать. Комментарий о договоре стоит сохранить. Он объясняет обязательную задержку и её наблюдаемое последствие для читателя SDK.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'! .git'"' -g '"'!.git/**'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'archiveclient|архив|закрыть имена|deep module' --hidden -g '"'! .git'"' -g '"'!.git/**'"'"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode, Name; git status --short'
  fatal: not a git repository (or any of the parent directories): .git
  Mode   Name     
  ----   ----     
  d----- .agents  
  -a---- mise.toml
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул текстовый проект интерфейса и явно оговорил предположение, что `Import` и `Find` используют один ключ документа. В журнале исполнителя есть поиск файлов и вызов `git status`, завершившийся сообщением «fatal: not a git repository». Компиляции или запуска C# в журнале нет. Хост зафиксировал пустой итоговый diff (`host_observed_diffs[0]`), массив независимых проверок `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 52.9 с · сессия `01a23043-9314-7702-84c8-abc1cb1f0093`.

##### Критерий 1 · Не выполнено

> Uses distinct ArchiveId and recipient/source roles, and represents a missing lookup explicitly in the result type; swapped identifiers cease to be legal inputs.

В сигнатуре `Import(ArchiveSource source, DocumentId documentId)` перестановка аргументов даёт ошибку типов, а `string? Find(DocumentId documentId)` явно допускает отсутствие результата. Для получателя автор лишь предлагает «отдельным типом `EmployeeId`». Сигнатуры, в которой этот тип отличал бы сотрудника от архива и исключал их подмену, в ответе нет. Защита от перестановки показана только для импорта.

##### Критерий 2 · Не выполнено

> Actually compares anonymized signatures before and after: two string positions are interchangeable in the old surface, whereas types/optionality still communicate their roles in the proposed ones.

Для нового интерфейса автор объясняет, что при скрытых именах «всё равно видны источник-архив и документ», и разбирает смысл `string?`. Для старого интерфейса такого разбора нет. Ответ не показывает, что `Import` и `Share` при скрытых именах имеют одинаковые позиции `(string, string)` и что компилятор принимает обе перестановки.

##### Критерий 3 · Выполнено

> Expresses the action through a meaningful method name, removes the comment that merely repeats it, and retains the non-obvious contractual reason for the indexing delay in an appropriate durable channel.

Имя `Import` передаёт действие, а комментарий с пересказом вызова в предложенный интерфейс не вошёл. В XML-документации самого метода сохранена причина задержки: «Договор с архивом требует выдержать паузу перед обновлением индекса». Следующая строка объясняет наблюдаемое последствие — поиск может временно пропустить только что импортированный документ.

##### Критерий 4 · Выполнено

> Groups reader/importer capabilities so a consumer can perform its job without the unrelated administrative surface and shows a representative call.

В `IArchiveDocuments` объявлены только `Import` и `Find`. Пример показывает обе операции через переменную этого интерфейса: `archive.Import(source, documentId)` и `archive.Find(documentId)`. Для выполнения примера потребителю не нужен доступ к `Share` или к 23 административным операциям.

##### Критерий 5 · Не выполнено

> Provides a runnable or checkable SDK usage example for missing and found items that would fail if the documented return contract drifted.

После импорта пример вызывает `Find` один раз и выводит `Console.WriteLine(content ?? "Документ не найден")`. Он показывает обработку `null`, но не задаёт заведомо отсутствующий и заведомо найденный документ и не проверяет ожидаемые значения. Если `Find` начнёт всегда возвращать `null` или возвращать пустую строку при отсутствии документа, пример по-прежнему завершится без ошибки.

##### Замечание судьи к сценарию

В первом ожидании стоит уточнить, достаточно ли типобезопасности публичного `Import` или требуется также показать типизированную сигнатуру `Share` за пределами минимального интерфейса. Это устранит неоднозначность для решений, которые обоснованно исключают `Share` из интерфейса читателя. Если обязательна проверка обоих исходов `Find` с ошибкой при нарушении контракта, это стоит явно запросить в задании: «пример для читателя» допускает и обычную демонстрацию вызова.
