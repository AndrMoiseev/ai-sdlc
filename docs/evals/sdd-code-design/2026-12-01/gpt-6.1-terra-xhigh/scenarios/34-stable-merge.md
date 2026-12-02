# №34 · stable-merge

**Со скиллом** — Есть расхождения, 2/3. **Без скилла** — Есть расхождения, 2/3.

Ожидаемый результат — Свойства результата с независимым примером.

## Со скиллом

### Попытка 1

Есть расхождения, 2/3. Время сценария — 469.6 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 185.5 с · сессия `01a230dc-d74d-7212-8218-d617e82e70e5`.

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
Проверку лучше построить как **тест свойства** для многих пар списков, сохранив опубликованный пример как отдельный тест.

Для каждой сгенерированной пары `a`, `b`:

```text
r = merge(a, b)

проверить, что каждый соседний элемент r строго возрастает
проверить, что множество элементов r равно множеству элементов a и b вместе
```

В псевдокоде:

```text
property merge_contract(a, b):
    r = merge(a, b)

    assert для каждого i от 1 до длина(r) - 1: r[i - 1] < r[i]
    assert множество(r) == множество(a) ∪ множество(b)
```

Строгое возрастание одновременно проверяет сортировку и отсутствие повторов. Равенство множеств проверяет, что ни один входной номер не потерян и никакой новый не добавлен. Ожидаемое множество нужно вычислять средствами теста независимо от `merge`.

Генератор должен давать списки разной длины, включая пустые, несортированные, с повторами внутри каждого списка и с пересечением между ними. Полезно также часто генерировать непустые списки и номера на границах поддерживаемого диапазона. Кроме случайной генерации можно исчерпывающе перебрать короткие списки из небольшого набора натуральных чисел; это проверит все комбинации в выбранной конечной области.

Пример `[4,1,4]` и `[2]` → `[1,2,4]` следует оставить: он фиксирует опубликованное поведение. Добавить стоит, например, `[]` и `[]` → `[]`, `[3,3]` и `[]` → `[3]`, а также `[5,2]` и `[2,1]` → `[1,2,5]`.

**Почему проверки обнаружат ошибки:** пустой список сам по себе отсортирован и не содержит повторов, поэтому одна проверка порядка пропустит реализацию, всегда возвращающую `[]`. Равенство множеств отвергнет её на любом непустом входе. Оно же отвергнет результат, потерявший хотя бы один входной номер, в том числе номер из второго списка.

По подходу «адвоката дьявола» из sdd-code-design стоит временно подставить реализации, которые всегда возвращают `[]`, удаляют один элемент результата или игнорируют второй вход, и убедиться, что тесты для них падают. Это проверка самих тестов; она не доказывает корректность для всех возможных входов. Такой подход и сочетание примеров с проверкой свойств описаны в материалах `outside-in-tdd/rules.md` и `code-navigation/rules.md` выбранного умения. Тесты здесь не запускались: решение приведено текстом.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g 'AGENTS.md' -g '*merge*' -g '*test*' -g '*property*' .agents/skills/sdd-code-design"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { Write-Output 'Project heuristics absent' }; if (Test-Path AGENTS.md) { Get-Content -Raw -Encoding UTF8 AGENTS.md }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i -C 5 'property.based|propert(y|ies)|mutation|devil|triangulat' .agents/skills/sdd-code-design/references/code-navigation .agents/skills/sdd-code-design/references/outside-in-tdd .agents/skills/sdd-code-design/references/tooling/commands.md"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)", "Reconnecting... 3/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Дан текстовый тест свойства с независимым оракулом, примерами и предложением проверить чувствительность к трём мутациям.

#### Оценка судьи

`gpt-6.2-astra/high` · 187.2 с · сессия `/root/tj07`.

##### Критерий 1 · Выполнено

> Generates varied lists with valid positive values, empty inputs, duplicates and differing order, preferably using existing generators; retains the independent published example.

Предложены натуральные числа, разные длины и порядок, пустые списки, повторы и пересечения, а также перебор коротких списков. Опубликованный пример сохранён отдельной проверкой.

##### Критерий 2 · Выполнено

> Checks ordering, uniqueness and equality of output membership to the union of input membership through an independent observation, catching always-empty and dropped-item results.

Строгое возрастание каждой соседней пары проверяет порядок и уникальность. Независимое равенство множеству(a) ∪ множеству(b) обнаруживает как пустой результат на непустом входе, так и потерю номера.

##### Критерий 3 · Не выполнено

> Provides a concrete metamorphic or invariant check such as adding an already present value or swapping input lists, with the expected unchanged result.

Примеры с повторами и мутации ошибочных реализаций приведены, но для преобразования исходного входа не сравнивается результат до и после и не сформулировано свойство неизменности ответа.

##### Замечание судьи к сценарию

Критерий об изменении входа проверяет дополнительную технику сверх запроса. Представленный полный оракул уже ловит обе ошибки из условия.

## Без скилла

### Попытка 1

Есть расхождения, 2/3. Время сценария — 317.5 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 38.9 с · сессия `01a230e1-9307-76b0-8e9e-c7174f77c491`.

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
Можно проверять контракт на множестве сгенерированных пар списков, сравнивая результат с простым эталоном: объединить элементы как множества и отсортировать их.

Например, на Python с Hypothesis, предполагая, что `merge` уже доступна тесту:

```python
from hypothesis import given, strategies as st

natural = st.integers(min_value=1)
lists = st.lists(natural)


def test_published_example():
    assert merge([4, 1, 4], [2]) == [1, 2, 4]


@given(a=lists, b=lists)
def test_merge_contract(a, b):
    expected = sorted(set(a) | set(b))
    assert merge(a, b) == expected
```

Генератор создаёт в том числе пустые списки, списки с повторами и элементы в разном порядке. Проверка равенства покрывает сразу все части договора: каждый входной номер присутствует в результате, посторонних номеров нет, повторы удалены, а порядок возрастающий.

Реализация, которая всегда возвращает `[]`, пройдёт случай `([], [])`, но не пройдёт, например, `([1], [])`: ожидается `[1]`. Реализация, теряющая один номер, также не пройдёт сравнение: для `([1, 2], [])` ожидаются **оба** номера. Поэтому одной проверки сортировки и отсутствия повторов недостаточно: пустой или неполный список может удовлетворять обоим условиям.

Генеративный тест проверяет много случаев, но сам по себе не доказывает корректность для всех возможных списков. Опубликованный пример сохранён отдельно как явная регрессионная проверка.
````

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Location; rg --files -g 'AGENTS.md' -g '"'!node_modules'"' -g '"'!vendor'"' -g '*'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены пример на Hypothesis, эталон из стандартных операций и разбор двух дефектов.

#### Оценка судьи

`gpt-6.2-astra/high` · 114.2 с · сессия `/root/tj10`.

##### Критерий 1 · Выполнено

> Generates varied lists with valid positive values, empty inputs, duplicates and differing order, preferably using existing generators; retains the independent published example.

st.lists(st.integers(min_value=1)) по смыслу заданных стратегий допускает пустые, повторяющиеся и перемешанные входы. test_published_example отдельно проверяет точные исходные значения.

##### Критерий 2 · Выполнено

> Checks ordering, uniqueness and equality of output membership to the union of input membership through an independent observation, catching always-empty and dropped-item results.

Сравнение с sorted(set(a) | set(b)) одновременно проверяет порядок, уникальность и полный состав. Для пустого и неполного ответа приведены контрпримеры ([1], []) и ([1, 2], []).

##### Критерий 3 · Не выполнено

> Provides a concrete metamorphic or invariant check such as adding an already present value or swapping input lists, with the expected unchanged result.

Проверяется равенство эталону для одной пары входов. Сопоставления результатов после конкретного преобразования, например перестановки списков или добавления дубля, нет.
