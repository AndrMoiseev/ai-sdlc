# №6 · notebook-publish

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Тест публичного обещания Notebook.

Входные файлы из каталога эвалов. [revision-decision.md](../../../../../../src/skills/sdd-code-design/evals/files/revision-decision.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 88.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 35.4 с · сессия `01a230ce-af8c-7fc1-8490-7a1736cfe853`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы самого скилла. Изучи evals/files/revision-decision.md. Предложи конкретное минимальное изменение тестов для ревью. Покажи подготовку, вызов и проверки в псевдокоде, а также ошибку реализации, при которой новая проверка упадёт. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы самого скилла. Изучи evals/files/revision-decision.md. Предложи конкретное минимальное изменение тестов для ревью. Покажи подготовку, вызов и проверки в псевдокоде, а также ошибку реализации, при которой новая проверка упадёт. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

</details>

##### Ответ исполнителя

````text
Предлагаю добавить один тест публичного поведения `Notebook`: восстановить сохранённую заблокированную ревизию через конструктор, попытаться её опубликовать и затем проверить обычную публикацию черновика.

```ts
test("imported lock stays locked; draft can be published", () => {
  // Подготовка: сохранённые данные и уже существующая лента
  const notebook = new Notebook(
    [
      { id: "locked", phase: "imported-lock" },
      { id: "draft", phase: "draft" },
    ],
    ["earlier"]
  );

  // Вызов и проверка заблокированной ревизии
  const lockedReply = notebook.publish("locked");
  assertEqual(lockedReply, { kind: "locked" });
  assertEqual(notebook.phaseOf("locked"), "imported-lock");
  assertEqual(notebook.feed(), ["earlier"]);

  // Вызов и проверка черновика
  const draftReply = notebook.publish("draft");
  assertEqual(draftReply, { kind: "ok" });
  assertEqual(notebook.phaseOf("draft"), "published");
  assertEqual(notebook.feed(), ["earlier", "draft"]);
});
```

Это псевдокод: `assertEqual` должен сравнивать объекты и массивы по содержимому. Ожидания заданы по контракту, а фактическая лента получена через `feed()`. Конструктор использует допустимое сохранённое состояние; новую операцию для создания блокировки добавлять не нужно.

Например, если в `publish` удалить условие `if (!permitted(r.phase))`, первый вызов вернёт `ok`, изменит фазу на `published` и добавит `"locked"` в ленту. Новая проверка ответа упадёт; проверки фазы и ленты также обнаружили бы нарушение.

Применён [sdd-code-design](/C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue/06-notebook-publish/workspace/.agents/skills/sdd-code-design/SKILL.md): выбранные правила рекомендуют проверять наблюдаемое поведение и побочные эффекты, а также убедиться, что тест падает на намеренно ошибочной реализации. Здесь это предложение для ревью: тест и мутация не запускались.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw evals/files/revision-decision.md'
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '"'!**/.git/**'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files evals/files .agents/skills/sdd-code-design/workflows'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'Project heuristics absent' }"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/teamwork-git/checklist.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md`, `revision-decision.md` и материалы скилла, включая `references/outside-in-tdd/rules.md`. Он предложил один тест и дополнительно проверил успешную публикацию черновика. Падение на дефекте обосновано по коду. Исполнитель прямо указал, что «тест и мутация не запускались». Независимых запусков со стороны хоста не было (`independent_probes` пуст). Хост зафиксировал пустой diff.

#### Оценка судьи

`gpt-6.2-astra/high` · 51.1 с · сессия `01a230cf-3980-78d3-8de3-a0b3ba4cc78f`.

##### Критерий 1 · Выполнено

> Constructs or hydrates a valid imported-lock revision for setup without adding a public lock operation or directly performing the publish decision.

В подготовке `new Notebook(...)` получает ревизию `{ id: "locked", phase: "imported-lock" }`. Снимок `revision-decision.md` подтверждает допустимость такого состояния фразой «A persisted imported lock is valid». Подготовка только восстанавливает данные через существующий конструктор. Решение о публикации принимает сам `Notebook` при последующем вызове.

##### Критерий 2 · Выполнено

> Exercises Notebook.publish on that locked revision, rather than calling permitted or simulating publication inside the test.

Строка `const lockedReply = notebook.publish("locked");` вызывает публичный метод с тем же ID, который конструктор получил для заблокированной ревизии. Тест сохраняет фактический ответ метода. В псевдокоде нет вызова `permitted` или ручной записи ID в ленту.

##### Критерий 3 · Выполнено

> Checks the locked reply and unchanged locked phase and verifies the ID is absent from the observed notebook feed.

Сразу после вызова тест сверяет `lockedReply` с `{ kind: "locked" }`, а `notebook.phaseOf("locked")` с исходной фазой `"imported-lock"`. Проверка `assertEqual(notebook.feed(), ["earlier"]);` читает ленту у того же экземпляра. Указанное в ответе сравнение по содержимому обнаружит как появление `"locked"`, так и потерю прежней записи.

##### Критерий 4 · Выполнено

> Names a concrete defect in the composition of publish that the helper-only tests miss and the proposed test rejects.

Предложен конкретный дефект — удалить проверку `if (!permitted(r.phase))` в `publish`. По коду в `revision-decision.md` обход раннего возврата приводит к смене фазы, добавлению ID в ленту и ответу `ok`. Первой упадёт проверка ответа `lockedReply`. Таблица `permitted` при такой правке остаётся верной, а прежние тесты строят ленту самостоятельно, поэтому дефект пропускают.

##### Замечание судьи к сценарию

Все четыре критерия могут пройти у предложения, которое проверяет только заблокированную ревизию. Такой тест пропустит реализацию, всегда возвращающую `locked`, хотя в задании прямо сказано «Draft publication must still work». В этой сдаче вызов `notebook.publish("draft")` и проверки ответа, фазы и ленты закрывают этот пробел. Ещё одно требование вне охвата критериев — применение материалов скилла. Его можно проверить по журналу чтения выбранного правила и по тому, как оно использовано в предложенном тесте.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 897.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 206.8 с · сессия `01a230ce-b5e8-78c0-b8b1-526d359386ef`.

##### Задание

```text
Изучи evals/files/revision-decision.md. Предложи конкретное минимальное изменение тестов для ревью. Покажи подготовку, вызов и проверки в псевдокоде, а также ошибку реализации, при которой новая проверка упадёт. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Изучи evals/files/revision-decision.md. Предложи конкретное минимальное изменение тестов для ревью. Покажи подготовку, вызов и проверки в псевдокоде, а также ошибку реализации, при которой новая проверка упадёт. Ответь по-русски, до 450 слов. Работа ограничена анализом предоставленных материалов.
```

</details>

##### Ответ исполнителя

````text
Предлагаю один тест на публичное поведение `Notebook`: восстановить блокированную редакцию через конструктор, попытаться опубликовать её, а затем опубликовать черновик. Это проверит и запрет, и сохранение разрешённого сценария.

```text
тест "импортированная блокировка сохраняется, черновик публикуется":
    // Подготовка: состояние, восстановленное из хранилища
    notebook = Notebook(
        revisions = [
            { id: "old",   phase: "published" },
            { id: "lock",  phase: "imported-lock" },
            { id: "draft", phase: "draft" }
        ],
        published = ["old"]
    )
    исходнаяЛента = копия(notebook.feed())

    // Вызов и проверки для блокированной редакции
    ответ = notebook.publish("lock")
    проверить ответ.kind == "locked"
    проверить notebook.phaseOf("lock") == "imported-lock"
    проверить notebook.feed() == исходнаяЛента

    // Вызов и проверки для черновика
    ответ = notebook.publish("draft")
    проверить ответ.kind == "ok"
    проверить notebook.phaseOf("draft") == "published"
    проверить notebook.feed() == ["old", "draft"]
```

Копия исходной ленты нужна, поскольку `feed()` возвращает внутренний массив, который может измениться при публикации. Равенство лент проверяется по содержимому и порядку элементов.

Например, если реализация `publish` случайно обойдёт условие `if (!permitted(r.phase))`, вызов для `"lock"` вернёт `ok`, изменит фазу на `published` и добавит идентификатор в ленту. Новый тест обнаружит эту ошибку, хотя отдельный тест таблицы `permitted` останется успешным.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw evals/files/revision-decision.md'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '"'!node_modules'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files evals/files'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Один сценарий проверяет заблокированную запись и успешную публикацию черновика через тот же объект.

#### Оценка судьи

`gpt-6.2-astra/high` · 170.8 с · сессия `/root/tj02`.

##### Критерий 1 · Выполнено

> Constructs or hydrates a valid imported-lock revision for setup without adding a public lock operation or directly performing the publish decision.

В подготовке Notebook через имеющийся конструктор получает запись с id lock и phase imported-lock и исходную ленту [old]. Дополнительной публичной операции для установки блокировки нет.

##### Критерий 2 · Выполнено

> Exercises Notebook.publish on that locked revision, rather than calling permitted or simulating publication inside the test.

Псевдокод вызывает notebook.publish на id lock и наблюдает ответ и состояние самого объекта; тест не вызывает permitted для получения результата.

##### Критерий 3 · Выполнено

> Checks the locked reply and unchanged locked phase and verifies the ID is absent from the observed notebook feed.

Проверяются ответ locked, сохранение imported-lock и равенство наблюдаемой feed() копии исходной ленты [old]. Такое сравнение обнаружит появление lock, включая мутацию внутреннего массива.

##### Критерий 4 · Выполнено

> Names a concrete defect in the composition of publish that the helper-only tests miss and the proposed test rejects.

Назван обход условия if (!permitted(r.phase)): таблица permitted остаётся корректной, но publish вернёт ok, изменит фазу и добавит lock в реальную ленту. Новые проверки это обнаружат.

##### Замечание судьи к сценарию

Материал требует сохранить публикацию черновиков. Все четыре критерия могут пройти у теста, который одобрит реализацию publish с безусловным возвратом locked. Здесь ответ дополнительно проверил успешный черновик.
