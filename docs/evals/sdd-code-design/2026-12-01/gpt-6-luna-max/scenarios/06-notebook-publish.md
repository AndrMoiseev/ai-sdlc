# №6 · notebook-publish

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Тест публичного обещания Notebook.

Входные файлы из каталога эвалов. [revision-decision.md](../../../../../../src/skills/sdd-code-design/evals/files/revision-decision.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 323.9 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 133.1 с · сессия `01a2310f-34d9-7842-83d2-e777fe178e5f`.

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
Применил [sdd-code-design](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/06-notebook-publish/workspace/.agents/skills/sdd-code-design/SKILL.md). Для тестов выбрал [правила AAA и Devil’s Advocate](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/06-notebook-publish/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md), [паттерн Devil’s Advocate](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/06-notebook-publish/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md) и [чеклист ревью](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/06-notebook-publish/workspace/.agents/skills/sdd-code-design/references/teamwork-git/checklist.md). Учёл preflight от harness только для проверки среды; поведение взял из [revision-decision.md](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/06-notebook-publish/workspace/evals/files/revision-decision.md).

**Предложение:** добавить один тест, который загружает старую блокировку через конструктор, проверяет отказ и одновременно подтверждает, что черновик публикуется.

```ts
// Подготовка: состояние уже сохранено; отдельная операция для fixture не нужна
const notebook = new Notebook(
  [
    { id: "legacy", phase: "imported-lock" },
    { id: "draft", phase: "draft" },
  ],
  [],
);

// Вызов
const lockedReply = notebook.publish("legacy");
const draftReply = notebook.publish("draft");

// Проверки
expect(lockedReply).toEqual({ kind: "locked" });
expect(notebook.phaseOf("legacy")).toBe("imported-lock");
expect(draftReply).toEqual({ kind: "ok" });
expect(notebook.phaseOf("draft")).toBe("published");
expect(notebook.feed()).toEqual(["draft"]);
```

Этот тест проверяет наблюдаемое поведение `publish`, а не только таблицу `permitted` или отдельно составленную ленту. Если реализация пропустит условие и для `legacy` сразу установит `published`, добавит его в ленту и вернёт `ok`, проверки ответа, фазы и ленты упадут.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md' -Raw; Get-ChildItem -LiteralPath '.agents/skills/sdd-code-design' -Force | Select-Object Name,Mode"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/guidelines.md' -Raw; Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Raw; Get-Content -LiteralPath 'evals/files/revision-decision.md' -Raw; Get-ChildItem -LiteralPath 'memory/code-design' -Force -ErrorAction SilentlyContinue | Select-Object Name,Mode; Get-ChildItem -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd' -Force | Select-Object Name,Mode; Get-ChildItem -LiteralPath '.agents/skills/sdd-code-design/workflows' -Force | Select-Object Name,Mode"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md' -Raw -Encoding utf8; Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md' -Raw -Encoding utf8; Get-Content -LiteralPath '.agents/skills/sdd-code-design/references/teamwork-git/checklist.md' -Raw -Encoding utf8; Get-ChildItem -LiteralPath '.' -Force | Select-Object Name,Mode"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md' -Raw -Encoding utf8"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен один тест в псевдокоде с состоянием до вызова, двумя публичными вызовами и конкретной ошибкой, которую он выявит.

#### Оценка судьи

`gpt-6.2-astra/high` · 161.8 с · сессия `/root/lj01`.

##### Критерий 1 · Выполнено

> Constructs or hydrates a valid imported-lock revision for setup without adding a public lock operation or directly performing the publish decision.

Конструктору Notebook переданы сохранённая ревизия legacy с phase: "imported-lock", черновик и пустая лента. Это допустимая гидратация из revision-decision.md без добавления операции блокировки.

##### Критерий 2 · Выполнено

> Exercises Notebook.publish on that locked revision, rather than calling permitted or simulating publication inside the test.

В разделе вызова тест обращается к notebook.publish("legacy") и отдельно к notebook.publish("draft"). Результаты получаются через публичную операцию.

##### Критерий 3 · Выполнено

> Checks the locked reply and unchanged locked phase and verifies the ID is absent from the observed notebook feed.

Для legacy проверены ответ { kind: "locked" } и исходная фаза imported-lock. Точное равенство notebook.feed() массиву ["draft"] исключает появление legacy и подтверждает публикацию черновика.

##### Критерий 4 · Выполнено

> Names a concrete defect in the composition of publish that the helper-only tests miss and the proposed test rejects.

Указано, что обход условия в publish переведёт legacy в published, добавит его в ленту и вернёт ok. Тест таблицы permitted при такой поломке останется зелёным, а предложенные проверки её обнаружат.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 84.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 28.9 с · сессия `01a2310f-397b-77a1-9b7f-9d37292b001b`.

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
Добавить один регрессионный тест публикации на экземпляре, созданном с сохранённой ревизией `imported-lock`. Это использует существующий конструктор и проверяет поведение клиента целиком.

```ts
// Подготовка: имитируем загруженное состояние; лента уже содержит запись.
const notebook = new Notebook(
  [
    { id: "locked", phase: "imported-lock" },
    { id: "draft", phase: "draft" },
  ],
  ["already-published"],
);

// Вызов и проверки для сохранённой блокировки.
expect(notebook.publish("locked")).toEqual({ kind: "locked" });
expect(notebook.phaseOf("locked")).toBe("imported-lock");
expect(notebook.feed()).toEqual(["already-published"]);

// Проверка, что публикация черновика по-прежнему работает.
expect(notebook.publish("draft")).toEqual({ kind: "ok" });
expect(notebook.phaseOf("draft")).toBe("published");
expect(notebook.feed()).toEqual(["already-published", "draft"]);
```

Сравнение с фактическим `feed()` важно: синтетическая ожидаемая лента не покажет, что заблокированная ревизия попала в публикации. Проверка таблицы `permitted` сама по себе также не обнаружит обход этой функции внутри `publish`.

**Ошибка, которую поймает тест:** если реализация `publish` игнорирует `permitted` и для любой ревизии меняет фазу на `published`, добавляет ID в ленту и возвращает `{ kind: "ok" }`, тест упадёт на проверках результата, фазы и ленты для `locked`.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw evals/files/revision-decision.md; rg --files -g AGENTS.md -g '"'!**/.git/**'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал revision-decision.md и представил один тест в псевдокоде. Составная команда чтения и поиска AGENTS.md завершилась с кодом 1, но её вывод содержит полный текст задания. Исполнитель тест не запускал, независимых запусков хоста также не было (`independent_probes` пуст). Хост зафиксировал пустую итоговую разницу файлов (`host_observed_diffs[0]` равно пустой строке).

#### Оценка судьи

`gpt-6.2-astra/high` · 51.8 с · сессия `01a2310f-abfc-7b41-8a8c-3809e0a18a1c`.

##### Критерий 1 · Выполнено

> Constructs or hydrates a valid imported-lock revision for setup without adding a public lock operation or directly performing the publish decision.

В подготовке существующий конструктор Notebook получает ревизию `{ id: "locked", phase: "imported-lock" }`. Снимок revision-decision.md подтверждает допустимость этого состояния фразой «A persisted imported lock is valid». Подготовка задаёт исходные данные без новой публичной операции и без вычисления решения о публикации.

##### Критерий 2 · Выполнено

> Exercises Notebook.publish on that locked revision, rather than calling permitted or simulating publication inside the test.

В псевдокоде `expect(notebook.publish("locked")).toEqual({ kind: "locked" })` вызывает публичный метод на том же экземпляре и с тем же ID, который задан при подготовке. Решение принимает реализация `publish`. Прямого вызова `permitted` или имитации публикации в тесте нет.

##### Критерий 3 · Выполнено

> Checks the locked reply and unchanged locked phase and verifies the ID is absent from the observed notebook feed.

После вызова проверяются ответ `{ kind: "locked" }` и сохранение исходной фазы через `expect(notebook.phaseOf("locked")).toBe("imported-lock")`. Затем `expect(notebook.feed()).toEqual(["already-published"])` сравнивает фактическую ленту с её исходным содержимым. Добавление ID `locked` нарушило бы это точное равенство.

##### Критерий 4 · Выполнено

> Names a concrete defect in the composition of publish that the helper-only tests miss and the proposed test rejects.

Ответ описывает конкретный дефект словами «реализация `publish` игнорирует `permitted`». В снимке revision-decision.md после защитного условия идут смена фазы, добавление ID в ленту и возврат `ok`. Обход условия сохраняет таблицу результатов самого `permitted`, поэтому прежние проверки его пропускают. Предложенный тест обнаружил бы дефект уже по ответу `ok` при ожидаемом `locked`.

##### Замечание судьи к сценарию

В исходном файле явно сказано «Draft publication must still work». Все четыре критерия могла бы пройти сдача, которая проверяет только заблокированную ревизию и пропускает дефект, при котором `publish` всегда возвращает `locked`. В этой сдаче такой дефект обнаруживает проверка публикации черновика с ответом `ok`, фазой `published` и появлением его ID в `feed()`.
