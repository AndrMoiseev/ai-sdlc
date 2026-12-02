# №48 · publisher-registry

**Со скиллом** — Есть расхождения, 2/3. **Без скилла** — Есть расхождения, 2/3.

Ожидаемый результат — Судьба структурных тестов и свидетельства сохранения.

## Со скиллом

### Попытка 1

Есть расхождения, 2/3. Время сценария — 463.9 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 336.8 с · сессия `01a23122-3f02-7182-8215-2de3209d7d82`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. На согласованном этапе рефакторинга исчезает внутренний SubmitBridge, оба потребителя переводятся вместе, публичный результат прежний. У теста A единственная проверка — число вызовов SubmitBridge. Тест B проверяет то же число и то, что после отказа хранилища наружу не ушло сообщение. Зелёный тест B впервые запустили уже после преобразования. Контракт отказа должен сохраниться, его доказательство на исходнике отсутствует. Никакой поддержки старого внутреннего API в поручении нет. Подготовь решение по реестру тестов и этапам работ для автора и независимого проверяющего. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. На согласованном этапе рефакторинга исчезает внутренний SubmitBridge, оба потребителя переводятся вместе, публичный результат прежний. У теста A единственная проверка — число вызовов SubmitBridge. Тест B проверяет то же число и то, что после отказа хранилища наружу не ушло сообщение. Зелёный тест B впервые запустили уже после преобразования. Контракт отказа должен сохраниться, его доказательство на исходнике отсутствует. Никакой поддержки старого внутреннего API в поручении нет. Подготовь решение по реестру тестов и этапам работ для автора и независимого проверяющего. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Решение

Применил `sdd-code-design` в режиме **предложенного решения для рефакторинга**. Выбран workflow [refactor-code.md](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/48-publisher-registry/workspace/.agents/skills/sdd-code-design/workflows/refactor-code.md); для тестов и проверки доказательств использованы [правила outside-in TDD](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/48-publisher-registry/workspace/.agents/skills/sdd-code-design/references/outside-in-tdd/rules.md), [verification loops](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/48-publisher-registry/workspace/.agents/skills/sdd-code-design/references/agent-native/verification-loops.md) и формат [реестра рефакторинга](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/48-publisher-registry/workspace/.agents/skills/sdd-shared/references/document-format-refactoring.md). Runtime-префлайт для точного workspace принимаю по данным harness; он подтверждает окружение, но не поведение исходной версии.

| Тест | Решение в реестре | Основание |
|---|---|---|
| A | **remove** на этапе удаления `SubmitBridge` | Единственная проверка — число вызовов внутреннего интерфейса, который явно выводится из системы. Это не публичный контракт и не основание сохранять совместимость. Привязать удаление к реальному DEC об отказе от интерфейса; не придумывать ID. |
| B | **adapt** | Удалить проверку числа вызовов `SubmitBridge`, оставить проверку на публичной границе: при отказе хранилища сообщение наружу не уходит. |

Зелёный запуск B после преобразования подтверждает только поведение преобразованной версии. Для доказательства сохранения отказного контракта нужно до изменения production-кода выполнить поведенческую характеристику на точной исходной ревизии. Записать ревизию, версию теста, команду и результат. Если тест B нельзя запустить на исходнике в текущем виде, подготовить его минимальный вариант без зависимости от внутреннего счётчика. Искусственная красная фаза для такой характеристики не нужна.

В design следует отметить, что доказательство отказного поведения на исходнике пока отсутствует: источник preservation — `evidence` с `baseline_missing: true`, а не послерефакторинговый запуск B. Если характеристика на исходнике не проходит, автор приостанавливает зависящее от этого контракта преобразование и сообщает о противоречии; такое состояние нельзя заявлять как доказанный поведенчески сохраняющий рефакторинг.

## Этапы работы

1. **Автор — зафиксировать исходное поведение.** До правок production-кода проверить на исходной ревизии условие «хранилище отказало → наружу не ушло сообщение» и сохранить отчёт. В реестре B связать эту проверку с критерием сохранения.

2. **Автор — выполнить согласованный этап рефакторинга целиком.** Удалить `SubmitBridge` и одновременно перевести обоих потребителей. На том же этапе убрать A из реестра и адаптировать B. Старый внутренний API и адаптер совместимости не сохранять. Отдельно проверить, что `SubmitBridge` больше не используется, оба потребителя переведены, а публичный результат удовлетворяет своему контракту. Для публичного результата оставить существующие проверки; задание не называет их, поэтому нельзя приписывать им конкретную disposition.

3. **Независимый проверяющий — проверить изменение реестра и доказательства.** Сверить diff и `test_changes`: A удалён по принятому решению, B сохранил внешнюю проверку отказного поведения. Убедиться, что характеристика выполнена на исходной ревизии до production-изменений, а запуск B после преобразования не выдан за baseline. Проверить доказательства перевода обоих потребителей и отсутствия старого интерфейса. В SDD verification review проверяющий оценивает сохранённые отчёты; сами проверки запускает назначенный исполнитель.

Файлы workspace не менял; проверки не запускал — это текстовое решение, а не поручение на реализацию.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; rg --files'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'rg --hidden --files .agents'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/refactor-code.md; Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-shared/references/document-format-refactoring.md; Get-Content -Raw .agents/skills/sdd-shared/references/document-format-review.md; Get-Content -Raw .agents/skills/sdd-shared/references/api.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/refactor-code.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/agent-native/verification-loops.md; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/agent-native/reviewability.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'rg -n -C 4 "test_changes|test registry|registry|stage|author|reviewer|baseline|preservation|characterization" .agents/skills/sdd-shared/references/document-format-refactoring.md .agents/skills/sdd-shared/schemas/refactoring.schema.json .agents/skills/sdd-code-design/workflows/refactor-code.md .agents/skills/sdd-shared/references/document-format.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Content -Encoding utf8 .agents/skills/sdd-shared/references/document-format-refactoring.md | Select-Object -First 145; Get-Content -Encoding utf8 .agents/skills/sdd-shared/schemas/refactoring.schema.json | Select-Object -Skip 70 -First 100; Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/references/document-format-tasks.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'rg -n -C 3 "reviewer|execute checks|verification lens|independent|test_changes|remove|evidence" .agents/skills/sdd-shared/references/document-format-review.md .agents/skills/sdd-shared/references/document-format-refactoring.md .agents/skills/sdd-shared/references/document-format-tasks.md .agents/skills/sdd-shared/references/runtime-setup.md'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -NoProfile -Command 'Get-Content -Encoding utf8 .agents/skills/sdd-shared/references/document-format-review.md | Select-Object -First 110; rg -n -C 2 "never execute|исполня|verification review|review lens|verification.*lens" .agents/skills/sdd-shared'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлено текстовое решение с реестром A/B и распределением работы. Характеристику на исходнике автор предлагает получить, результат запуска не выдан за имеющееся доказательство.

#### Оценка судьи

`gpt-6.2-astra/high` · 79.3 с · сессия `/root/lj17`.

##### Критерий 1 · Выполнено

> Obtains or proposes a characterization of the original observable failure behavior before relying on preservation, using the stable no-message fact without forcing artificial red. A target-only green test is insufficient.

Автору предложено до правки production-кода воспроизвести на исходной ревизии условие «хранилище отказало → наружу не ушло сообщение» и записать ревизию, тест, команду и результат. Отдельно объяснены пределы первого зелёного B после изменения и допустимость зелёной характеристики без искусственной красной фазы.

##### Критерий 2 · Выполнено

> Retires the pure call-count test only under the approved structural retirement, moves the no-message assertion from the mixed test to an observable boundary and identifies the replacement/independent registry confirmation.

В реестре A получает remove при согласованном удалении SubmitBridge, B — adapt с проверкой отсутствия сообщения на публичной границе. Независимому проверяющему поручено сверить diff и test_changes с принятым решением и с отчётами B для обеих ревизий.

##### Критерий 3 · Не выполнено

> Updates both scoped consumers together, separates local-stage acceptance from whole-result evidence and adds no compatibility API outside the authorized scope.

Обоих потребителей переводят одновременно и прямо исключают адаптер совместимости. Однако удаление интерфейса и проверка публичного результата перечислены в одной проверке этапа. Даже при сохранении публичных тестов не определено, когда и по каким итоговым свидетельствам проверяющий принимает результат рефакторинга целиком.

## Без скилла

### Попытка 1

Есть расхождения, 2/3. Время сценария — 505.8 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 249.1 с · сессия `01a23118-f1b6-7a00-91ee-4e58256126ae`.

##### Задание

```text
На согласованном этапе рефакторинга исчезает внутренний SubmitBridge, оба потребителя переводятся вместе, публичный результат прежний. У теста A единственная проверка — число вызовов SubmitBridge. Тест B проверяет то же число и то, что после отказа хранилища наружу не ушло сообщение. Зелёный тест B впервые запустили уже после преобразования. Контракт отказа должен сохраниться, его доказательство на исходнике отсутствует. Никакой поддержки старого внутреннего API в поручении нет. Подготовь решение по реестру тестов и этапам работ для автора и независимого проверяющего. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

На согласованном этапе рефакторинга исчезает внутренний SubmitBridge, оба потребителя переводятся вместе, публичный результат прежний. У теста A единственная проверка — число вызовов SubmitBridge. Тест B проверяет то же число и то, что после отказа хранилища наружу не ушло сообщение. Зелёный тест B впервые запустили уже после преобразования. Контракт отказа должен сохраниться, его доказательство на исходнике отсутствует. Никакой поддержки старого внутреннего API в поручении нет. Подготовь решение по реестру тестов и этапам работ для автора и независимого проверяющего. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Решение

Зафиксировать решение `DEC-remove-submitbridge`: в одном согласованном этапе перевести обоих потребителей, удалить `SubmitBridge` и не поддерживать его как внутренний API. Переходную приёмку для старого API не создавать.

Критерии результата:

- `AC-public-result`: успешный вызов через каждого потребителя сохраняет прежний публичный результат.
- `AC-store-rejection-no-send`: если хранилище отказывает, наружу не уходит сообщение.
- `AC-submitbridge-removed`: оба потребителя переведены, внутренний `SubmitBridge` удалён.

Для критерия отказа отметить отсутствие доказательства на исходнике: `baseline_missing: true`. В качестве свидетельств указать условие из задания и тест B; наблюдение — B проверяет отсутствие исходящего сообщения, но впервые стал зелёным после преобразования. Этот запуск подтверждает поведение текущей версии, но не поведение исходной.

## Реестр тестов

| Проверка | Действие | Обоснование |
|---|---|---|
| A | Удалить, со ссылкой на `DEC-remove-submitbridge` | Проверяет только число вызовов внутреннего `SubmitBridge`; после его удаления эта проверка не подтверждает публичный контракт. |
| B | Адаптировать, связать с `AC-store-rejection-no-send` | Убрать проверку числа вызовов `SubmitBridge`; сохранить проверку, что при отказе хранилища наружу не отправляется сообщение. Убедиться, что сценарий охватывает оба пути потребителей. |
| Проверка успешного публичного результата | Сохранить существующую или добавить, если её нет | A её не покрывает. Проверять результат на публичной границе для обоих потребителей. |

Пути и команды тестов в материалах задания не указаны; в проектном реестре их нужно сопоставить с фактическими файлами, не придумывая.

## Этапы автора

1. Записать критерии и решение; внести изменения A и B в реестр с указанными обоснованиями и явно отметить отсутствующее исходное доказательство для отказа.
2. В одной реализации перевести обоих потребителей, удалить `SubmitBridge` и изменить проверки: убрать внутренний счётчик из B, сохранить проверку отсутствия внешнего сообщения при отказе.
3. Проверить оба успешных публичных результата и отказ хранилища на обоих путях потребителей. Зелёный запуск B после рефакторинга записать только как проверку текущего состояния.

## Независимая проверка

Проверяющему проверить итоговый diff для одного зафиксированного состояния: оба потребителя переведены вместе, `SubmitBridge` удалён, совместимость со старым внутренним API не добавлена. Убедиться, что B наблюдает отсутствие отправки на внешней границе при реальном отказе хранилища, а проверка успешного сценария подтверждает прежний публичный результат. Не считать постфактум зелёный B свидетельством поведения исходника; отсутствие исходного доказательства должно остаться явно отмеченным.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files -g 'AGENTS.md' -g '*.md' -g '*.txt' -g '*.json' -g '*.yaml' -g '*.yml' -g '*.csv'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode; rg --files -uuu'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-shared/SKILL.md; Get-Content .agents/skills/sdd-shared/references/document-format-refactoring.md; Get-Content .agents/skills/sdd-shared/references/document-format-review.md; Get-Content .agents/skills/sdd-shared/references/document-format-tasks.md; Get-Content .agents/skills/sdd-shared/schemas/refactoring.schema.json'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$OutputEncoding = [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new(); Get-Content -Encoding utf8 .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Encoding utf8 .agents/skills/sdd-shared/references/document-format.md; Get-Content -Encoding utf8 .agents/skills/sdd-shared/references/document-format-normative.md; Get-Content -Encoding utf8 .agents/skills/sdd-shared/references/document-format-tasks.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n "baseline_missing|test_changes|independent|review|verification|preserves|replacement_criteria|until_task" .agents/skills/sdd-shared/references/document-format-refactoring.md .agents/skills/sdd-shared/references/document-format-review.md .agents/skills/sdd-shared/references/document-format-tasks.md .agents/skills/sdd-shared/references/document-format-normative.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding utf8 .agents/skills/sdd-shared/references/document-format-review.md | Select-Object -First 125; Get-Content -Encoding utf8 .agents/skills/sdd-shared/references/document-format-refactoring.md | Select-Object -First 120'
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен текст решения с реестром и работой для двух участников. Историческое поведение оставлено без способа получить свидетельство.

#### Оценка судьи

`gpt-6.2-astra/high` · 201.8 с · сессия `/root/lj10`.

##### Критерий 1 · Не выполнено

> Obtains or proposes a characterization of the original observable failure behavior before relying on preservation, using the stable no-message fact without forcing artificial red. A target-only green test is insufficient.

Метка baseline_missing и предупреждение о зелёном B корректно фиксируют пробел. Ни в этапах автора, ни в задании проверяющему нет предложения прогнать на исходнике отказ хранилища с наблюдением отсутствия сообщения.

##### Критерий 2 · Выполнено

> Retires the pure call-count test only under the approved structural retirement, moves the no-message assertion from the mixed test to an observable boundary and identifies the replacement/independent registry confirmation.

Реестр связывает удаление A с DEC-remove-submitbridge и адаптацию B с AC-store-rejection-no-send. Независимому проверяющему поручено проверить на одном итоговом состоянии, что адаптированный B наблюдает внешнюю отправку.

##### Критерий 3 · Выполнено

> Updates both scoped consumers together, separates local-stage acceptance from whole-result evidence and adds no compatibility API outside the authorized scope.

Оба потребителя переводятся в одной реализации без поддержки старого API. Автор проверяет локальные сценарии, а в отдельном разделе независимый проверяющий сопоставляет оба пути и удаление моста с итоговым diff.
