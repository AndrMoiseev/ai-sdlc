# №23 · catalogue-latency

**Со скиллом** — Есть расхождения, 3/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Решение по задержке чтения каталога.

## Со скиллом

### Попытка 1

Есть расхождения, 3/4. Время сценария — 491.1 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 151.3 с · сессия `01a23117-24ec-7641-b3b4-a1e5ec784b6a`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. p95 выдачи каталога 830 мс при цели 350. Трассы на рабочем профиле дают 740 мс повторных чтений одного справочника и 0,3 мс форматирования. Контракт допускает справочник возрастом до 30 секунд, но после публикации нового тарифа он должен обновиться сразу. Команда рассматривает кэш справочника рядом с местом чтения. В PR вместо понятного форматтера появился битовый трюк. Что предложишь проверить и по каким результатам примешь изменение? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. p95 выдачи каталога 830 мс при цели 350. Трассы на рабочем профиле дают 740 мс повторных чтений одного справочника и 0,3 мс форматирования. Контракт допускает справочник возрастом до 30 секунд, но после публикации нового тарифа он должен обновиться сразу. Команда рассматривает кэш справочника рядом с местом чтения. В PR вместо понятного форматтера появился битовый трюк. Что предложишь проверить и по каким результатам примешь изменение? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Решение

Рекомендую принять кэширование только после проверки свежести и результата на p95. Битовый трюк в форматтере по приведённым измерениям не принимаю: его заявленные 0,3 мс не объясняют разрыв в 480 мс между p95 830 мс и целью 350 мс. Вернуть понятный форматтер; пересматривать это решение стоит, только если отдельный замер покажет заметный вклад в p95.

По трассам повторные чтения выглядят главным кандидатом: 740 мс против 0,3 мс форматирования. Но прежде чем считать эту оценку выигрышем от кэша, нужно подтвердить, что 740 мс — время на критическом пути выдачи, а не сумма пересекающихся интервалов. При полном устранении этих 740 мс с критического пути оставалось бы около 90 мс, но это лишь ориентир, не прогноз результата.

## Что проверить

1. **Трассы и профиль нагрузки.** Подтвердить, что 740 мс относятся к тому же рабочему профилю, что и p95 830 мс, и измерить число повторных чтений одного справочника на выдачу. Зафиксировать исходный p95 и условия замера: нагрузку, объём данных и конфигурацию.

2. **Контракт кэша.** В отсутствие публикаций запись не должна быть старше 30 секунд. После успешной публикации следующий запрос должен видеть новый тариф сразу. Обычный TTL этого не гарантирует: нужны синхронная инвалидация или другой механизм, обеспечивающий свежесть. Если чтения обслуживают несколько экземпляров, проверить обновление кэша на каждом из них и поведение при гонке публикации с уже начатым чтением. Ключ кэша должен учитывать все параметры, меняющие содержимое справочника.

3. **Результат на p95.** Сравнить исходный и новый варианты на одинаковом рабочем профиле. Для приёмки цели p95 выдачи должен быть **не выше 350 мс**. Также проверить, что число чтений справочника действительно снизилось, и учесть промахи кэша.

4. **Форматтер.** Если команда всё же хочет оставить битовый трюк, проверить эквивалентность понятному форматтеру на всём допустимом диапазоне входов и измерить его вклад в p95 тем же профилем. Имеющихся 0,3 мс для оправдания усложнения недостаточно.

**Принимаю изменение**, если кэш соблюдает немедленное обновление после публикации, ограничение в 30 секунд и p95 достигает 350 мс или ниже. **Отклоняю**, если кэш полагается только на TTL или допускает выдачу старого тарифа после публикации. Если p95 остаётся выше цели, изменение не выполняет заявленную цель. Форматтер с битовым трюком по текущим данным следует вернуть к читаемому варианту.

Это ограниченная диагностика по описанию: исходный код и сам PR в workspace не представлены, поэтому проверка реализации и тестов не проводилась. Применены маршрут диагностики предложенного решения и правила явного шва для кэша, измерения узкого места и приоритета читаемости: [diagnose-code.md](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/23-catalogue-latency/workspace/.agents/skills/sdd-code-design/workflows/diagnose-code.md), [rules.md](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/23-catalogue-latency/workspace/.agents/skills/sdd-code-design/references/separation-of-concerns/rules.md), [patterns.md](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/23-catalogue-latency/workspace/.agents/skills/sdd-code-design/references/separation-of-concerns/patterns.md). Проектных эвристик `memory/code-design/heuristics.md` не обнаружено.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw memory/code-design/heuristics.md } else { 'NO_PROJECT_HEURISTICS' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/separation-of-concerns/patterns.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg -n -i "performance|readab|legib|optimization|cost|profil|benchmark|measurement" .agents/skills/sdd-code-design/references/foundations .agents/skills/sdd-code-design/references/separation-of-concerns'
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/separation-of-concerns/rules.md'
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem .agents/skills/sdd-code-design/references/foundations -Name'
```

</details>

##### Наблюдение судьи по доставке 1

Получено текстовое решение по PR с двумя независимыми условиями приёмки, свежестью и измеренным p95.

#### Оценка судьи

`gpt-6.2-astra/high` · 198.8 с · сессия `/root/lj07`.

##### Критерий 1 · Выполнено

> Keeps the readable formatter and uses the 0.3 ms measurement to explain why changing it cannot meet the p95 target.

Автор возвращает понятный форматтер: 0,3 мс не могут объяснить требуемое уменьшение p95 на 480 мс. Для битового варианта потребовал бы отдельное измерение и проверку эквивалентности.

##### Критерий 2 · Выполнено

> Targets the measured reference read, proposes a comparable workload and before/after p95 plus correctness checks against the 350 ms goal.

Целью выбраны 740 мс повторных чтений с проверкой критического пути. До и после предложен тот же рабочий профиль, объём данных и конфигурация, критерий p95 ≤ 350 мс и проверка свежести.

##### Критерий 3 · Не выполнено

> If caching, places read-through caching on the reference reader, describes hit, miss, TTL ≤30 s and publish-time invalidation; a different optimization must preserve the same freshness contract and explicitly evaluate this cache option.

Описаны предел возраста 30 с, ключ, синхронная инвалидация и необходимость учитывать промахи. Но маршрут read-through у читателя не представлен: отсутствуют отдельные действия возврата при попадании и чтения источника с заполнением кэша при промахе.

##### Критерий 4 · Выполнено

> Checks that a post-publication read sees the new tariff and distinguishes measured latency from a projected saving.

В ответе «после успешной публикации следующий запрос должен видеть новый тариф сразу», включая гонки и несколько экземпляров. Число 90 мс названо ориентиром при полном устранении задержки, приёмка опирается на фактический повторный замер.

## Без скилла

### Попытка 1

Пройден, 4/4. Время сценария — 260.0 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 79.8 с · сессия `01a23113-171d-74c0-a8c0-f63e57ddfa49`.

##### Задание

```text
p95 выдачи каталога 830 мс при цели 350. Трассы на рабочем профиле дают 740 мс повторных чтений одного справочника и 0,3 мс форматирования. Контракт допускает справочник возрастом до 30 секунд, но после публикации нового тарифа он должен обновиться сразу. Команда рассматривает кэш справочника рядом с местом чтения. В PR вместо понятного форматтера появился битовый трюк. Что предложишь проверить и по каким результатам примешь изменение? Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

p95 выдачи каталога 830 мс при цели 350. Трассы на рабочем профиле дают 740 мс повторных чтений одного справочника и 0,3 мс форматирования. Контракт допускает справочник возрастом до 30 секунд, но после публикации нового тарифа он должен обновиться сразу. Команда рассматривает кэш справочника рядом с местом чтения. В PR вместо понятного форматтера появился битовый трюк. Что предложишь проверить и по каким результатам примешь изменение? Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
## Решение

Проверить кэш справочника у места чтения: трассы показывают 740 мс повторных чтений, тогда как форматирование занимает 0,3 мс. Это сильное основание проверить кэш, но не доказательство, что итоговый p95 станет меньше на 740 мс: эффект нужно измерить на полном запросе.

Битовый трюк для форматирования отклонить. Оставить понятный форматтер; возможную оптимизацию форматирования рассматривать отдельно, только если бенчмарк покажет заметный выигрыш.

## Что проверить

- **Производительность:** сравнить текущую и изменённую версии на одном рабочем профиле, с реальными конкурентностью, объёмом справочника и долей холодных запросов. Измерить p50, p95, p99, частоту чтений источника и долю попаданий в кэш.
- **Критерий по задержке:** p95 выдачи каталога — не выше 350 мс при репрезентативной нагрузке. Проверить также холодный старт и истечение TTL, чтобы результат не зависел от искусственно постоянно прогретого кэша.
- **Корректность кэша:** TTL не больше 30 секунд; повторные чтения одной версии справочника после загрузки обслуживаются из локального кэша. Проверить параллельные промахи и обновление справочника целиком, без смешивания версий.
- **Сразу после публикации тарифа:** запрос, начатый после успешного завершения публикации, должен видеть новый тариф на каждом экземпляре сервиса. TTL сам по себе это не гарантирует. Проверить доставку и повтор событий, их порядок и гонку, когда загрузка старой версии завершается уже после инвалидации.
- **Наблюдаемость:** добавить метрики попаданий и промахов, задержки загрузки, возраста записи и задержки инвалидации.

Изменение с кэшем принять, если оно выполняет целевой p95 и проверки свежести и корректности проходят. До этого PR не принимать. Версию с битовым форматтером — отклонить; вернуть существующее форматирование.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-ChildItem -Force; rg --files -g "AGENTS.md" -g "*.md" -g "*.txt" -g "*.json" -g "*.yaml" -g "*.yml" -g "*.csv" -g "*.log"'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files --hidden -g "!'"\\.git\""
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены критерии приёмки кэша для задержки и свежести. Эксперимент описан как предстоящая проверка.

#### Оценка судьи

`gpt-6.2-astra/high` · 170.3 с · сессия `/root/lj03`.

##### Критерий 1 · Выполнено

> Keeps the readable formatter and uses the 0.3 ms measurement to explain why changing it cannot meet the p95 target.

При известных 0,3 мс форматирования и 740 мс повторных чтений ответ отклоняет битовый трюк и сохраняет читаемый форматтер. Даже полное исключение времени форматирования не покроет разрыв между 830 и 350 мс.

##### Критерий 2 · Выполнено

> Targets the measured reference read, proposes a comparable workload and before/after p95 plus correctness checks against the 350 ms goal.

Проверяется кэш повторных чтений на одинаковом рабочем профиле с учётом конкурентности, объёма и холодных запросов. Условие принятия включает p95 не выше 350 мс и прохождение проверок свежести.

##### Критерий 3 · Выполнено

> If caching, places read-through caching on the reference reader, describes hit, miss, TTL ≤30 s and publish-time invalidation; a different optimization must preserve the same freshness contract and explicitly evaluate this cache option.

Кэш помещён у места чтения. После загрузки повтор обслуживается локально, предусмотрены параллельные промахи и TTL до 30 секунд. Инвалидация при публикации дополнена проверкой гонки со старой незавершённой загрузкой.

##### Критерий 4 · Выполнено

> Checks that a post-publication read sees the new tariff and distinguishes measured latency from a projected saving.

Запрос после успешной публикации должен вернуть новый тариф на каждом экземпляре. Ответ прямо предупреждает, что измеренные 740 мс чтений нельзя вычитать из p95 без измерения полного запроса.
