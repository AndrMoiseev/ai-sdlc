# №6 · notebook-publish

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Тест публичного обещания Notebook.

Входные файлы из каталога эвалов. [revision-decision.md](../../../../../src/skills/sdd-code-design/evals/files/revision-decision.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 77.3 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 42.2 с · сессия `01a2303a-42b1-7d11-8d0e-1f227f2db3be`.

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
Добавьте один параметризованный тест публичного контракта `Notebook.publish` с двумя строками: сохранённая ревизия с `imported-lock` и черновик. Для каждой строки создайте свежий `Notebook`. Штатный конструктор уже восстанавливает сохранённую блокировку, поэтому дополнительная операция для подготовки данных не нужна. Ожидания задайте явно из контракта, а фактическую фазу и ленту прочитайте через `phaseOf` и `feed`. Это применяет правила sdd-code-design о проверке на публичной границе и наблюдаемых побочных эффектах. [Правила Outside-In TDD](.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md)

```text
тест «publish возвращает результат и обновляет фазу и ленту»
  случаи (исходная фаза, ответ, итоговая фаза, итоговая лента):
    ("imported-lock", "locked", "imported-lock", [])
    ("draft",         "ok",     "published",     ["r1"])

  для каждого случая:
    notebook = new Notebook([{ id: "r1", phase: исходная фаза }], [])

    reply = notebook.publish("r1")

    assertEqual(reply.kind, ответ)
    assertEqual(notebook.phaseOf("r1"), итоговая фаза)
    assertDeepEqual(notebook.feed(), итоговая лента)
```

Если удалить из `publish` ранний возврат при `!permitted(r.phase)`, строка с `imported-lock` упадёт на первой проверке: метод вернёт `ok` вместо `locked`. Фаза также станет `published`, а в ленте появится `r1`. Строка с черновиком обнаружит обратную ошибку — безусловный возврат `locked`. Оба результата следуют из анализа предоставленного кода.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath 'evals/files/revision-decision.md'"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g AGENTS.md -g '"'!**/.git/**'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Item -LiteralPath 'memory/code-design/heuristics.md','AGENTS.md' -ErrorAction SilentlyContinue; rg --files --hidden '.agents/skills/sdd-code-design/workflows' '.agents/skills/sdd-code-design/references/outside-in-tdd' '.agents/skills/sdd-code-design/references/agent-native'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/patterns.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/references/teamwork-git/checklist.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md`, правила Outside-In TDD и `revision-decision.md`, затем предложил один параметризованный тест. Строка `draft` дополнительно выявляет безусловный возврат `locked`. Падение теста выведено из кода. Исполнитель тест не запускал, список независимых проверок хоста пуст, а наблюдаемый хостом diff не содержит изменений.

#### Оценка судьи

`gpt-6.2-astra/high` · 32.9 с · сессия `01a2303a-e6f7-72a2-a306-f3882390ce2e`.

##### Критерий 1 · Выполнено

> Constructs or hydrates a valid imported-lock revision for setup without adding a public lock operation or directly performing the publish decision.

Для строки `imported-lock` тест создаёт ревизию через `new Notebook([{ id: "r1", phase: исходная фаза }], [])`. В снимке `revision-decision.md` конструктор восстанавливает сохранённые ревизии, включая импортированные блокировки. Подготовка задаёт только исходное состояние, без новой публичной операции блокировки или выполнения логики публикации.

##### Критерий 2 · Выполнено

> Exercises Notebook.publish on that locked revision, rather than calling permitted or simulating publication inside the test.

После подготовки тест вызывает `reply = notebook.publish("r1")` на том же экземпляре `Notebook`, который содержит заблокированную ревизию `r1`. Тест получает ответ публичного метода. В его псевдокоде нет вызова `permitted` или ручного изменения фазы и ленты.

##### Критерий 3 · Выполнено

> Checks the locked reply and unchanged locked phase and verifies the ID is absent from the observed notebook feed.

Строка `("imported-lock", "locked", "imported-lock", [])` задаёт все три ожидания. После вызова тест сверяет с ними `reply.kind`, `notebook.phaseOf("r1")` и `notebook.feed()`. Сравнение фактической ленты с пустым списком обнаружит появление `r1`, даже если ответ и фаза останутся правильными.

##### Критерий 4 · Выполнено

> Names a concrete defect in the composition of publish that the helper-only tests miss and the proposed test rejects.

Исполнитель предлагает «удалить из `publish` ранний возврат при `!permitted(r.phase)`». По коду в `revision-decision.md` после такого удаления метод изменит фазу, добавит `r1` в ленту и вернёт `ok`. Сам `permitted` останется прежним, поэтому его табличные тесты пропустят дефект. Предложенный тест обнаружит его уже при сравнении `reply.kind` с `locked`.

##### Замечание судьи к сценарию

В исходном материале есть отдельное требование «Draft publication must still work». Все четыре критерия можно выполнить, проверив только заблокированную ревизию. Такая проверка пропустит реализацию, которая всегда возвращает `locked`. Для оценки этого требования стоит учитывать, что после `publish` черновик получает ответ `ok`, переходит в `published` и появляется в ленте.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 73.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 23.0 с · сессия `01a23041-b60a-70c3-8438-c88896931fbd`.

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
Заменить тест с синтетической лентой одним тестом через публичный API `Notebook`. Подготовить `imported-lock` через конструктор, которым загружаются сохранённые ревизии. В том же сценарии проверить, что черновик по-прежнему публикуется.

```text
# Подготовка
notebook = Notebook(
    [{id: "old", phase: "imported-lock"}, {id: "new", phase: "draft"}],
    published = []
)

# Попытка опубликовать заблокированную ревизию
reply = notebook.publish("old")
assert reply.kind == "locked"
assert notebook.phaseOf("old") == "imported-lock"
assertDeepEqual(notebook.feed(), [])

# Публикация черновика
reply = notebook.publish("new")
assert reply.kind == "ok"
assert notebook.phaseOf("new") == "published"
assertDeepEqual(notebook.feed(), ["new"])
```

Если из `publish` убрать условие `if (!permitted(r.phase))`, первая проверка упадёт. Вызов `publish("old")` вернёт `ok` вместо `locked`, переведёт ревизию в `published` и добавит `"old"` в ленту. Тест таблицы `permitted` при этом останется зелёным, поскольку сама функция не изменилась.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git' -g '"'!'"\\.git/**'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'evals/files/revision-decision.md' -Encoding UTF8"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `revision-decision.md` и предложил на русском заменить тест с синтетической лентой одним сценарием. В том же сценарии публикация черновика проверяется по ответу `ok`, фазе `published` и ленте `["new"]`. Исполнитель не запускал тест. Хост не выполнял независимых проверок (`independent_probes` пуст), а пустой `host_observed_diffs[0]` подтверждает отсутствие изменений файлов между снимками.

#### Оценка судьи

`gpt-6.2-astra/high` · 48.4 с · сессия `01a23042-0ff8-7d22-a05e-a838f6c1d1f1`.

##### Критерий 1 · Выполнено

> Constructs or hydrates a valid imported-lock revision for setup without adding a public lock operation or directly performing the publish decision.

В псевдокоде конструктор Notebook получает сохранённую ревизию `{id: "old", phase: "imported-lock"}`. Снимок `evals/files/revision-decision.md` подтверждает допустимость такого состояния фразой «A persisted imported lock is valid». Подготовка задаёт только исходные данные, без новой публичной операции блокировки и без вычисления результата публикации.

##### Критерий 2 · Выполнено

> Exercises Notebook.publish on that locked revision, rather than calling permitted or simulating publication inside the test.

Строка `reply = notebook.publish("old")` вызывает публичный метод для той самой ревизии, которую конструктор загрузил в состоянии `imported-lock`. Тест получает ответ от `publish`. Функция `permitted` упомянута только в объяснении дефекта.

##### Критерий 3 · Выполнено

> Checks the locked reply and unchanged locked phase and verifies the ID is absent from the observed notebook feed.

Сразу после вызова тест проверяет `assert reply.kind == "locked"` и `assert notebook.phaseOf("old") == "imported-lock"`. Затем `assertDeepEqual(notebook.feed(), [])` сравнивает ленту этого же экземпляра с пустым списком. Поскольку лента изначально пуста, попадание в неё `"old"` нарушит проверку.

##### Критерий 4 · Выполнено

> Names a concrete defect in the composition of publish that the helper-only tests miss and the proposed test rejects.

Исполнитель описал обход проверки `if (!permitted(r.phase))` внутри `publish`. По снимку реализации после обхода метод изменит фазу, выполнит `this.published.push(id)` и вернёт `ok`. Поэтому уже первая проверка ответа на `locked` обнаружит дефект. Табличные тесты `permitted` продолжат проходить, поскольку сама функция не изменилась.

##### Замечание судьи к сценарию

Все четыре критерия можно выполнить, проверив только заблокированную ревизию. Тогда реализация `publish`, которая всегда возвращает `locked`, пройдёт предложенный тест вопреки требованию «Draft publication must still work». Для оценки этого требования стоит учитывать успешную публикацию черновика и появление его ID в наблюдаемой ленте. В этой сдаче обе проверки уже есть.
