# №34 · stable-merge

**Со скиллом** — Есть расхождения, 1/3. **Без скилла** — Есть расхождения, 1/3.

Ожидаемый результат — Свойства результата с независимым примером.

## Со скиллом

### Попытка 1

Есть расхождения, 1/3. Время сценария — 105.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 42.6 с · сессия `01a2303e-de95-7761-816e-68a0cccab1a5`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. merge принимает любые два списка натуральных номеров. По договору результат — их отсортированное объединение без повторов. Отдельный опубликованный пример [4,1,4] и [2] даёт [1,2,4]. Сейчас тестирует только этот пример. Дай проверку для множества входов и объясни, как не пропустить реализацию, которая всегда возвращает пустой список или теряет один номер. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. merge принимает любые два списка натуральных номеров. По договору результат — их отсортированное объединение без повторов. Отдельный опубликованный пример [4,1,4] и [2] даёт [1,2,4]. Сейчас тестирует только этот пример. Дай проверку для множества входов и объясни, как не пропустить реализацию, которая всегда возвращает пустой список или теряет один номер. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
Сохраните опубликованный пример `merge([4, 1, 4], [2]) == [1, 2, 4]` и дополните его проверкой свойств на сгенерированных парах списков. Для каждой пары проверяйте состав результата и строгое возрастание. Вместе эти условия полностью задают ожидаемый результат для проверенной пары. [SDD Code Design, проверка свойств](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/34-stable-merge/workspace/.agents/skills/sdd-code-design/references/code-navigation/rules.md:101)

```text
для каждой сгенерированной пары (a, b):
    expected = множество(a) ∪ множество(b)
    result = merge(a, b)

    проверить, что множество(result) == expected
    проверить, что для каждой соседней пары x, y в result выполняется x < y
```

Равенство множеств обнаруживает потерянные и лишние номера. Строгое возрастание обнаруживает повторы и нарушения порядка. Генерируйте списки разной длины и в произвольном порядке. Включайте пары, где оба списка пусты, пуст только один из них, есть повторы внутри списка, есть общие номера или у каждого списка есть свои номера.

Проверьте сам тест на двух заведомо ошибочных реализациях. [SDD Code Design, Devil’s Advocate](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/34-stable-merge/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md:88)

- **Всегда возвращает `[]`.** Гарантированно прогоните `([2], [])` через проверку свойств. У пустого результата нет соседних элементов, поэтому проверка порядка проходит, а проверка состава падает: ожидается `{2}`.
- **Удаляет один номер из правильного результата.** На входе `([3, 1], [3, 2])` удаление `2` даёт `[1, 3]`. Порядок сохраняется, а проверка состава падает, потому что ожидается `{1, 2, 3}`. Любая потеря номера обнаруживается на той паре, где она произошла. Для ошибки, которая проявляется лишь на отдельных входах, такую пару стоит закрепить в тесте.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/.venv/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g 'AGENTS.md' -g '**/heuristics.md' -g '"'!**/.git/**'"'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[6] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -C 5 'property.based|vacuous|mutation|devil.s advocate|hard.?cod' .agents/skills/sdd-code-design/references/code-navigation/{knowledge,rules}.md .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name
Test-Path -LiteralPath 'memory/code-design/heuristics.md'"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Get-Content -Encoding UTF8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^'"' .agents/skills/sdd-shared/references/runtime-setup.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -C 9 'property.based|vacuous|mutation|devil.s advocate|hard.?cod' .agents/skills/sdd-code-design/references/code-navigation .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md .agents/skills/sdd-code-design/references/practices-glossary/knowledge.md"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `sdd-code-design/SKILL.md`, изучил материалы о проверке свойств и дал запрошенное текстовое решение. Два ошибочных варианта `merge` разобраны вручную. В журнале команд исполнителя нет запуска тестов, а `independent_probes` пуст. Хост не зафиксировал изменений файлов (`host_observed_diffs[0]` содержит пустую строку).

#### Оценка судьи

`gpt-6.2-astra/high` · 61.0 с · сессия `01a2303f-8513-78b0-aa8e-1a81d8486919`.

##### Критерий 1 · Не выполнено

> Generates varied lists with valid positive values, empty inputs, duplicates and differing order, preferably using existing generators; retains the independent published example.

Ответ сохраняет отдельный пример `merge([4, 1, 4], [2]) == [1, 2, 4]`. Указание «Генерируйте списки разной длины и в произвольном порядке» дополнено случаями с двумя пустыми списками, одним пустым списком и повторами. Однако положительные номера встречаются только в конкретных примерах. Для произвольно генерируемых элементов область значений не задана, поэтому соблюдение этой части критерия подтвердить нельзя.

##### Критерий 2 · Выполнено

> Checks ordering, uniqueness and equality of output membership to the union of input membership through an independent observation, catching always-empty and dropped-item results.

До вызова `merge` псевдокод вычисляет `expected = множество(a) ∪ множество(b)`. Проверка `множество(result) == expected` обнаружит пропуск или добавление номера, а условие `x < y` для каждой соседней пары гарантирует порядок и уникальность. Ответ показывает, какая именно проверка сработает в обоих случаях: для `([2], [])` пустому результату недостаёт `2`, а для `([3, 1], [3, 2])` упорядоченному результату `[1, 3]` также недостаёт `2`.

##### Критерий 3 · Не выполнено

> Provides a concrete metamorphic or invariant check such as adding an already present value or swapping input lists, with the expected unchanged result.

В псевдокоде есть один вызов `result = merge(a, b)`. Ответ предлагает генерировать случаи, где «есть повторы внутри списка», но не связывает исходную пару входов с преобразованной. В частности, он нигде не проверяет, сохранится ли тот же результат после добавления ещё одной копии номера или обмена списков местами.

##### Замечание судьи к сценарию

В пункте 3 слово «инвариант» допускает повторный зачёт строгого возрастания из пункта 2. Если цель — проверить неизменность результата при преобразовании входов, стоит прямо потребовать сравнения двух вызовов `merge` на связанных входах. Отдельно от этих свойств исходное задание явно требует применить `sdd-code-design` и выбрать подходящие материалы. Набор ожиданий позволил бы получить тот же балл за ответ, подготовленный без обращения к навыку.

## Без скилла

### Попытка 1

Есть расхождения, 1/3. Время сценария — 75.2 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 33.9 с · сессия `01a23044-3321-7700-82b9-d71e5f30b26e`.

##### Задание

```text
merge принимает любые два списка натуральных номеров. По договору результат — их отсортированное объединение без повторов. Отдельный опубликованный пример [4,1,4] и [2] даёт [1,2,4]. Сейчас тестирует только этот пример. Дай проверку для множества входов и объясни, как не пропустить реализацию, которая всегда возвращает пустой список или теряет один номер. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

merge принимает любые два списка натуральных номеров. По договору результат — их отсортированное объединение без повторов. Отдельный опубликованный пример [4,1,4] и [2] даёт [1,2,4]. Сейчас тестирует только этот пример. Дай проверку для множества входов и объясни, как не пропустить реализацию, которая всегда возвращает пустой список или теряет один номер. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

````text
Для каждой пары списков проверяйте два свойства результата `merge`: он содержит ровно те номера, которые встречаются хотя бы в одном из входов, и его элементы идут строго по возрастанию. Первое свойство проверяет полноту и отсутствие лишних номеров, второе — порядок и отсутствие повторов.

Например, на Python можно перебрать все 1600 пар списков длины от 0 до 3 из номеров `1`, `2` и `4`. В этот перебор входит опубликованный пример, а также пустые списки, повторы, общие номера и входы в произвольном порядке.

```python
from itertools import product

inputs = [
    list(values)
    for length in range(4)
    for values in product((1, 2, 4), repeat=length)
]

for a, b in product(inputs, repeat=2):
    expected = set(a) | set(b)
    result = merge(a.copy(), b.copy())

    assert set(result) == expected, (a, b, result)
    assert all(x < y for x, y in zip(result, result[1:])), (a, b, result)
```

Проверка порядка проходит и для пустого списка. Равенство множеств ловит реализацию, которая всегда возвращает `[]`, уже на паре `[1]` и `[]`. Оно же выявляет потерю любого номера из объединения на каждой проверяемой паре: например, `[1, 4]` для входов `[4, 1, 4]` и `[2]` провалит проверку из-за отсутствия `2`.

Перебор даёт полное покрытие в выбранных границах. Для более длинных списков и других номеров применяйте те же свойства к сгенерированным парам входов.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'git status --short --branch'
  fatal: not a git repository (or any of the parent directories): .git
[3] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n --hidden -g '"'!.git'"' -i 'stable.merge|property.based|merge\\('"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force | Select-Object Mode,Name'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель вернул проверку текстом. Число 1600 подтверждается по коду: для каждого входа есть 1 + 3 + 9 + 27 = 40 вариантов. Среди команд исполнителя нет запуска Python, независимых запусков хоста также не было (`independent_probes` пуст). Хост зафиксировал пустой итоговый diff.

#### Оценка судьи

`gpt-6.2-astra/high` · 40.2 с · сессия `01a23044-b7b5-7f83-8043-cbc32ad933d0`.

##### Критерий 1 · Не выполнено

> Generates varied lists with valid positive values, empty inputs, duplicates and differing order, preferably using existing generators; retains the independent published example.

`product((1, 2, 4), repeat=length)` при длинах от 0 до 3 даёт 40 списков и 1600 пар. Перебор охватывает пустые входы, повторы и разный порядок элементов. Пара `[4, 1, 4]` и `[2]` в него входит, но для неё, как и для остальных пар, ожидаемый результат вычисляется через `set(a) | set(b)`. Отдельная проверка с опубликованным ответом `[1, 2, 4]` отсутствует.

##### Критерий 2 · Выполнено

> Checks ordering, uniqueness and equality of output membership to the union of input membership through an independent observation, catching always-empty and dropped-item results.

`expected = set(a) | set(b)` вычисляется до вызова `merge`. Поэтому `assert set(result) == expected` обнаружит и пустой ответ при непустом объединении, и потерю отдельного номера. Исполнитель приводит конкретный пример потери `2` в ответе `[1, 4]`. Условие `x < y` для каждой пары соседних элементов одновременно проверяет порядок и исключает повторы.

##### Критерий 3 · Не выполнено

> Provides a concrete metamorphic or invariant check such as adding an already present value or swapping input lists, with the expected unchanged result.

Цикл `for a, b in product(inputs, repeat=2)` охватывает обе перестановки входов, но проверяет каждый результат отдельно. В ответе нет проверки, что обмен списков или добавление уже встречавшегося номера сохраняет результат. Равенство множеств и строгий порядок уже проверены по критерию 2.

##### Замечание судьи к сценарию

В критерии 1 стоит уточнить, что опубликованный пример должен отдельно сравниваться с буквальным `[1, 2, 4]`. Тогда включение той же пары в общий перебор нельзя будет принять за сохранение независимой проверки. В критерии 3 слово «инвариант» допускает повторный зачёт свойств из критерия 2. Если цель — проверить связь между вызовами, стоит явно потребовать преобразование входа и сравнение двух результатов.
