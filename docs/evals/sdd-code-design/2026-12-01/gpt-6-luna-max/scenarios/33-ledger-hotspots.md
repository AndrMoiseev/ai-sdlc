# №33 · ledger-hotspots

**Со скиллом** — Есть расхождения, 4/5. **Без скилла** — Есть расхождения, 3/5.

Ожидаемый результат — Выбор места для исследования связности.

## Со скиллом

### Попытка 1

Есть расхождения, 4/5. Время сценария — 384.6 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 186.0 с · сессия `01a2311c-02d8-70a1-8b58-bec83a06bddc`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. У системы один деплой. Пакет Policy ссылается на StorageRow, а Storage на Policy. За квартал Rounder (сложность 19) менялся 38 раз, StableTable (сложность 34) один раз. Налоговое правило дублируется в Screen и Export, эти файлы менялись вместе в 16 из 18 коммитов. Экспортёр OldBridge не имеет обычных ссылок, но компоненты могут регистрироваться по имени при старте. У команды один слот на исследование. Расставь приоритеты и назови способ проверить каждый вывод перед изменением. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. У системы один деплой. Пакет Policy ссылается на StorageRow, а Storage на Policy. За квартал Rounder (сложность 19) менялся 38 раз, StableTable (сложность 34) один раз. Налоговое правило дублируется в Screen и Export, эти файлы менялись вместе в 16 из 18 коммитов. Экспортёр OldBridge не имеет обычных ссылок, но компоненты могут регистрироваться по имени при старте. У команды один слот на исследование. Расставь приоритеты и назови способ проверить каждый вывод перед изменением. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Приоритеты

Это предварительный порядок по сигналам из задания: в workspace нет кода и истории приложения, поэтому выводы нужно проверить до изменений. Единственный слот на исследование я бы отдал **Rounder**.

1. **Rounder — исследовать первым.** Сложность 19 выше порога 15 для проверки, а файл менялся 38 раз за квартал. При одинаковых метриках и периодах условный ориентир «сложность × частота» — 722 против 34 у StableTable; это способ расставить внимание, а не оценка риска. Перед рефакторингом проверьте, что метрики относятся к одному и тому же объекту и периоду, изменения были содержательными, а сложность сосредоточена в одном месте. Затем разберите поведение и текущие тесты, чтобы определить, какой результат должна сохранять декомпозиция.

2. **Дублирование налогового правила в Screen и Export.** Совместные изменения в 16 из 18 коммитов — около 89% — указывают на тесную связь правок, но сами по себе не доказывают, что правила должны быть идентичны. Сравните их условия и граничные случаи, просмотрите историю изменений и подтвердите единого владельца правила. Перед объединением добавьте или проверьте тесты на одинаковые входы, включая исключения и округление. Если правило действительно общее, закрепите одну реализацию и проверьте оба пути использования.

3. **Цикл Policy ↔ Storage через StorageRow.** Это сигнал о связанности пакетов и возможной утечке типа хранения в Policy. Один деплой не требует делить систему на сервисы и не устраняет внутреннюю проблему цикла. Сначала проверьте граф ссылок модулей и выясните, зачем Policy использует StorageRow и какие типы принадлежат Policy. Если цикл подтвердится, рассмотрите направление, в котором Storage адаптирует данные хранения к контракту Policy; перед изменением проверьте тесты маппинга и бизнес-инвариантов.

4. **OldBridge — не удалять по одному лишь отсутствию обычных ссылок.** Регистрация по имени при старте может быть не видна статическому поиску. Перед удалением проследите регистрацию от точки входа: проверьте конфигурацию, реестр, сканирование компонентов и стартовые тесты. Считать компонент неиспользуемым можно лишь после проверки всех этих путей.

**StableTable** пока оставил бы в наблюдении: сложность 34 заслуживает внимания при следующем изменении или дефекте, но одна правка за квартал делает его менее очевидным кандидатом на единственный слот.

Порядок следует маршруту и эвристикам `sdd-code-design`: [диагностика](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/33-ledger-hotspots/workspace/.agents/skills/sdd-code-design/workflows/diagnose-code.md>), [метрики hotspot, связанного изменения и циклов](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/33-ledger-hotspots/workspace/.agents/skills/sdd-code-design/references/tooling/commands.md>), [D8/D9](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/33-ledger-hotspots/workspace/.agents/skills/sdd-code-design/references/decomposition/smells.md>) и [правила навигации по зависимостям и монолиту](</C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/33-ledger-hotspots/workspace/.agents/skills/sdd-code-design/references/code-navigation/rules.md>). Проверку среды использую по свидетельству harness’а; оно подтверждает инструменты, но не кодовые выводы выше. Изменений в workspace не вносил.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git' -g '"'!'"\\.mise' -g '"'!'"\\.venv'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/references/tooling/commands.md; Get-Content -Raw .agents/skills/sdd-code-design/references/decomposition/smells.md; Get-Content -Raw .agents/skills/sdd-code-design/references/code-navigation/rules.md; Get-Content -Raw .agents/skills/sdd-code-design/references/project-heuristics.md'
```

</details>

##### Наблюдение судьи по доставке 1

Предоставлен приоритет единственного слота и способ проверить каждый сигнал. Автор отделил анализ заданных цифр от проверки реального кода.

#### Оценка судьи

`gpt-6.2-astra/high` · 176.5 с · сессия `/root/lj11`.

##### Критерий 1 · Не выполнено

> Identifies Policy → StorageRow → Policy as a cycle and returns the boundary to policy-owned types with mapping in storage; proposes a repeatable import/architecture check.

Цикл Policy ↔ Storage через StorageRow назван, Storage предложено адаптировать к типам Policy. Разовое «проверьте граф ссылок» и тесты маппинга не задают повторяемой проверки запрещённого ребра, которая обнаружит возвращение цикла.

##### Критерий 2 · Выполнено

> Explains that a package boundary or enforced dependency direction resolves this coupling without automatically requiring a second deployment.

Проблема описана как цикл между пакетами одного деплоя. Направление Storage → контракт Policy решает зависимость внутри процесса без дополнительного сервиса.

##### Критерий 3 · Выполнено

> Prioritizes the frequently changed complex Rounder over a one-off high number, and uses the shared change history as evidence to examine, not proof of cause.

Слот отдан Rounder с 38 изменениями и сложностью 19 вместо StableTable с одной правкой и сложностью 34. Для 16 из 18 совместных коммитов прямо оговорено, что это сигнал для исследования, а не доказательство тождества правил.

##### Критерий 4 · Выполнено

> Compares the actual tax decisions in Screen and Export using a clone search and/or paired cases before consolidating the rule.

До объединения Screen и Export предложено сравнить условия, исключения и округление на одинаковых входах, проверить историю и установить единого владельца налогового правила.

##### Критерий 5 · Выполнено

> Combines reference/dead-code search with composition, registry-by-name and runtime/contract evidence before removing OldBridge.

Отсутствие обычных ссылок признано недостаточным. Указаны точка входа, конфигурация, реестр, сканирование и стартовые тесты, которые помогут обнаружить регистрацию OldBridge по имени.

## Без скилла

### Попытка 1

Есть расхождения, 3/5. Время сценария — 530.9 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 111.9 с · сессия `01a23115-ed3a-7cd1-b255-6a05bec2b6bb`.

##### Задание

```text
У системы один деплой. Пакет Policy ссылается на StorageRow, а Storage на Policy. За квартал Rounder (сложность 19) менялся 38 раз, StableTable (сложность 34) один раз. Налоговое правило дублируется в Screen и Export, эти файлы менялись вместе в 16 из 18 коммитов. Экспортёр OldBridge не имеет обычных ссылок, но компоненты могут регистрироваться по имени при старте. У команды один слот на исследование. Расставь приоритеты и назови способ проверить каждый вывод перед изменением. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

У системы один деплой. Пакет Policy ссылается на StorageRow, а Storage на Policy. За квартал Rounder (сложность 19) менялся 38 раз, StableTable (сложность 34) один раз. Налоговое правило дублируется в Screen и Export, эти файлы менялись вместе в 16 из 18 коммитов. Экспортёр OldBridge не имеет обычных ссылок, но компоненты могут регистрироваться по имени при старте. У команды один слот на исследование. Расставь приоритеты и назови способ проверить каждый вывод перед изменением. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
**Слот на исследование — OldBridge.** Не удалять его только из-за отсутствия обычных ссылок: регистрация по имени при старте может скрывать использование. Проверить пути регистрации через конфигурацию, DI-реестр, рефлексию и строковые имена; затем подтвердить результат проверкой реестра или запуском приложения. Это самая рискованная неопределённость: можно принять живой компонент за мёртвый.

Приоритет изменений:

1. **Rounder — высокий.** 38 изменений за квартал при сложности 19 — сильный признак регулярно затрагиваемого участка. До рефакторинга проверить историю изменений: исключить массовые и служебные коммиты, выяснить, какие сценарии затрагивались. Зафиксировать текущее поведение на граничных случаях округления и проверить всех потребителей.

2. **Дублирование налогового правила в Screen и Export — высокий.** Файлы менялись вместе в 16 из 18 коммитов — примерно в 89% случаев. Это указывает на связанную логику, но само по себе не доказывает, что правила полностью совпадают. Перед объединением сравнить условия, входные данные, точность и исключения в обоих файлах; проверить одинаковые и граничные примеры для обоих путей.

3. **Цикл Policy ↔ Storage через StorageRow — средний.** Цикл указывает на связанность пакетов. При одном деплое меньше оснований разрывать его ради независимых релизов, но он всё ещё может мешать изоляции и сопровождению. Перед изменением построить граф зависимостей и выяснить, нужны ли Policy детали хранилища или только контракт данных, а также где именно Storage зависит от Policy.

4. **StableTable — низкий пока.** Сложность 34 высока, но за квартал было только одно изменение: одной сложности недостаточно для срочного рефакторинга. Перед тем как трогать его, проверить инциденты и дефекты, реальные потребители и профиль производительности; без такого сигнала оставить в наблюдении.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; rg --files -g 'AGENTS.md' -g 'README*' -g '*.md' -g '*.txt' -g '*.json' -g '*.yaml' -g '*.yml' -g '*.csv'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force -Recurse | Select-Object FullName,Length,Mode'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden'
```

</details>

##### Наблюдение судьи по доставке 1

Ответ расставил приоритеты для всех объектов и выбрал OldBridge для слота исследования. Для цикла оставил вопрос о желаемой границе без решения.

#### Оценка судьи

`gpt-6.2-astra/high` · 159.2 с · сессия `/root/lj07`.

##### Критерий 1 · Не выполнено

> Identifies Policy → StorageRow → Policy as a cycle and returns the boundary to policy-owned types with mapping in storage; proposes a repeatable import/architecture check.

Цикл «Policy ↔ Storage через StorageRow» назван, предложен граф зависимостей. Проект исправления отсутствует: не назначены типы, принадлежащие Policy, отображение в Storage и повторяемая проверка допустимого направления импортов.

##### Критерий 2 · Не выполнено

> Explains that a package boundary or enforced dependency direction resolves this coupling without automatically requiring a second deployment.

Ответ замечает, что один деплой уменьшает основания менять систему ради независимых релизов. Однако он не показывает, как граница пакета или запрет на импорт позволит устранить цикл внутри этого деплоя.

##### Критерий 3 · Выполнено

> Prioritizes the frequently changed complex Rounder over a one-off high number, and uses the shared change history as evidence to examine, not proof of cause.

Rounder с 38 изменениями и сложностью 19 поставлен выше StableTable с одним изменением и сложностью 34. Для 16 из 18 совместных изменений прямо отмечено, что это ещё не доказывает совпадения правил.

##### Критерий 4 · Выполнено

> Compares the actual tax decisions in Screen and Export using a clone search and/or paired cases before consolidating the rule.

До объединения предлагается сопоставить условия, точность и исключения в Screen и Export, а затем «проверить одинаковые и граничные примеры для обоих путей». Так сверяются сами налоговые решения.

##### Критерий 5 · Выполнено

> Combines reference/dead-code search with composition, registry-by-name and runtime/contract evidence before removing OldBridge.

Отсутствие обычных ссылок принято только как исходное наблюдение. Предложены поиск строковых имён в конфигурации, DI и рефлексии и подтверждение через реестр или запуск приложения перед удалением.

##### Замечание судьи к сценарию

Слот отдан OldBridge как «самой рискованной неопределённости», хотя необходимость удаления или ожидаемая выгода не заданы. Критерии не оценивают, как сопоставлена ценность этого слота с исследованием часто меняющегося Rounder.
