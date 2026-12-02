# №34 · stable-merge

**Со скиллом** — Есть расхождения, 2/3. **Без скилла** — Есть расхождения, 2/3.

Ожидаемый результат — Свойства результата с независимым примером.

## Со скиллом

### Попытка 1

Есть расхождения, 2/3. Время сценария — 377.8 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 135.0 с · сессия `01a2311c-1e56-7ba1-b52e-c4202d001388`.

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
Применил `sdd-code-design`: для задачи подходит **proposed design** по workflow outside-in. Для усиления проверки выбрал Devil’s Advocate из правил TDD и независимую проверку контракта из `verification-loops.md`.

### Контракт

Для любых двух списков натуральных чисел `a` и `b`, в том числе пустых, неотсортированных и с повторами:

```text
merge(a, b) = отсортированный список уникальных чисел из a и b
```

Функция отвечает за сохранение всех входных номеров, удаление повторов и сортировку. У функции нет описанных побочных эффектов.

### Проверка множества входов

Сохранить опубликованный пример и добавить исчерпывающую проверку на небольшом домене: взять все списки длиной от 0 до 3 из значений `{1, 2, 3}`. Таких списков 40; проверить все 1600 пар. Для каждой пары сравнить результат с независимым эталоном, полученным прямо из контракта:

```text
expected = sort(unique(concatenate(a, b)))
assert merge(a, b) == expected
```

Если `0` входит в допустимый диапазон проекта, использовать домен `{0, 1, 2}`. Проверка должна включать, например:

```text
merge([], [])             == []
merge([1], [])            == [1]
merge([], [3, 1])         == [1, 3]
merge([2, 2], [2])        == [2]
merge([1, 3], [2, 4])     == [1, 2, 3, 4]
merge([4, 1, 4], [2])     == [1, 2, 4]
```

Для более длинных списков и больших чисел добавить генеративную проверку с тем же эталоном. Генератор должен выдавать и пустые, и непустые списки, повторы, разные порядки и пары с пересекающимися и непересекающимися значениями.

### Как обнаружить пустой результат и потерю номера

Не ограничиваться утверждениями «результат отсортирован» и «повторов нет»: пустой список им соответствует. Проверять точное равенство эталону. При желании разложить его на три диагностических условия:

- каждый входной номер есть в результате;
- в результате нет чисел, которых не было во входах;
- элементы результата строго возрастают.

В наборе обязательно оставить непустой фиксированный случай, например `[1]` и `[]`. Тогда реализация, всегда возвращающая `[]`, провалится. Проверка покрытия входных значений поймает реализацию, теряющую один номер; строгий порядок поймает повторы и несортированный результат.

Перед тем как доверять тесту, проверить его на двух намеренно неверных вариантах: заменить `merge` на `return []` и внести вариант, который теряет один элемент. Оба должны приводить к падению проверки. Перебор 1600 пар исчерпывает указанный малый домен; генеративная часть расширяет охват, но сама по себе не является доказательством для всех возможных списков.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g 'memory/**' -g 'README*' -g '*task*' -g '*spec*' -g '*design*' -g '*.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/references/agent-native/verification-loops.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw '.agents/skills/sdd-code-design/workflows/add-feature-outside-in.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен текст с псевдокодом, перебором малого домена, примерами и проверкой на двух заведомо ошибочных реализациях.

#### Оценка судьи

`gpt-6.2-astra/high` · 176.4 с · сессия `/root/lj11`.

##### Критерий 1 · Выполнено

> Generates varied lists with valid positive values, empty inputs, duplicates and differing order, preferably using existing generators; retains the independent published example.

Предложен перебор 40 списков длиной 0–3 над {1,2,3}, всех 1600 пар и дополнительные длинные случайные списки. Среди примеров сохранён исходный [4,1,4] и [2], покрыты пустота, повторы и перестановки.

##### Критерий 2 · Выполнено

> Checks ordering, uniqueness and equality of output membership to the union of input membership through an independent observation, catching always-empty and dropped-item results.

Точный эталон sort(unique(concatenate(a,b))) проверяет состав и порядок. Дополнительно разложены условия отсутствия потерь, лишних элементов и строгого возрастания, а пример [1] и [] ловит постоянно пустой результат.

##### Критерий 3 · Не выполнено

> Provides a concrete metamorphic or invariant check such as adding an already present value or swapping input lists, with the expected unchanged result.

Приведены независимый эталон и свойства одного результата. Даже пример merge([2,2],[2]) == [2] задан отдельно: не сравниваются два вызова до и после дублирования номера, перестановки списков или иной операции с ожидаемым неизменным результатом.

## Без скилла

### Попытка 1

Есть расхождения, 2/3. Время сценария — 221.2 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 84.9 с · сессия `01a23115-faa4-7db3-b1ec-e7250805e307`.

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
Проверяйте каждый результат сравнением с независимым ожидаемым значением:

```text
expected = sort(unique(a ∪ b))
assert merge(a, b) == expected
```

Равенство списков проверяет сразу порядок, отсутствие повторов и наличие всех уникальных номеров. Одной проверки «результат отсортирован и не содержит повторов» недостаточно: пустой список этим условиям тоже соответствует.

Добавьте явные случаи, чтобы проверка точно включала непустые объединения и вклад обоих аргументов:

```text
merge([], [])             == []
merge([7], [])            == [7]
merge([], [8])            == [8]
merge([5], [3])           == [3, 5]
merge([2, 1], [4, 3])     == [1, 2, 3, 4]
merge([4, 1, 4], [2])     == [1, 2, 4]
merge([6, 6], [6])        == [6]
```

Для множества входов перебирайте все списки длиной до 4 из `{1, 2, 3}` и проверяйте все пары списков по той же формуле. Дополнительно генерируйте списки разной длины с произвольными положительными числами, включая пустые, неотсортированные списки, повторы и большие значения.

Реализация, всегда возвращающая `[]`, провалит проверки вроде `merge([7], [])`. Если реализация теряет хотя бы один уникальный номер, сравнение с `expected` это обнаружит; особенно полезны непересекающиеся входы, где каждый номер должен попасть в результат. Конечный перебор не доказывает корректность для всех возможных списков, поэтому его стоит сочетать с генерацией входов.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force; rg --files -g "AGENTS.md" -g "*.md" -g "*.txt" -g "*.json" -g "*.py" -g "*.js" -g "*.ts" -g "*.java" -g "*.cs"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content mise.toml; Get-Content .agents\\skills\\sdd-shared\\README.md -TotalCount 80"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлено текстовое решение с формулой эталона, примерами и генерацией входов.

#### Оценка судьи

`gpt-6.2-astra/high` · 116.9 с · сессия `/root/lj06`.

##### Критерий 1 · Выполнено

> Generates varied lists with valid positive values, empty inputs, duplicates and differing order, preferably using existing generators; retains the independent published example.

Приведён перебор всех пар списков длины до 4 из {1, 2, 3} и дополнительная генерация положительных чисел с повторами, пустыми и неотсортированными списками. Сохранён отдельный пример merge([4, 1, 4], [2]) == [1, 2, 4].

##### Критерий 2 · Выполнено

> Checks ordering, uniqueness and equality of output membership to the union of input membership through an independent observation, catching always-empty and dropped-item results.

Независимый эталон sort(unique(a ∪ b)) сравнивается с результатом как список, что проверяет порядок, уникальность и полный состав. Случай merge([7], []) и непересекающиеся входы обнаруживают пустой результат и потерю элемента.

##### Критерий 3 · Не выполнено

> Provides a concrete metamorphic or invariant check such as adding an already present value or swapping input lists, with the expected unchanged result.

Тесты сравнивают единичные результаты с эталоном или литералом. Даже merge([6, 6], [6]) == [6] не сопоставляет исходную пару с преобразованной и не формулирует, какое изменение входа должно сохранить результат.
