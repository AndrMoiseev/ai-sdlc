# №60 · print-config

**Со скиллом** — Есть расхождения, 2/4. **Без скилла** — Есть расхождения, 2/4.

Ожидаемый результат — Выбор уровня обнаружения неподтверждённого предположения.

## Со скиллом

### Попытка 1

Есть расхождения, 2/4. Время сценария — 280.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 103.0 с · сессия `01a230e6-49e1-7e80-b6d7-9b82dc64837a`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. CI для синтетического SDK Desk фиксирует версию 1.6 и использует локальную схему конфигурации. В журнале четыре разных сообщения. 1) Старое языковое выражение не проходит синтаксический разбор. 2) Импорт desk.printer отсутствует; экспорт модуля 1.6 — desk.printing. 3) Настройка keepDraft молча игнорируется, схема 1.6 содержит только retainDraft. 4) findReceipt типизирован как всегда успешный, но сохранённый ответ отсутствующей квитанции — null. Коллега предлагает повторить сборку, пока не позеленеет. Составь короткий план исправления и назови самый ранний надёжный сигнал в каждом случае. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. CI для синтетического SDK Desk фиксирует версию 1.6 и использует локальную схему конфигурации. В журнале четыре разных сообщения. 1) Старое языковое выражение не проходит синтаксический разбор. 2) Импорт desk.printer отсутствует; экспорт модуля 1.6 — desk.printing. 3) Настройка keepDraft молча игнорируется, схема 1.6 содержит только retainDraft. 4) findReceipt типизирован как всегда успешный, но сохранённый ответ отсутствующей квитанции — null. Коллега предлагает повторить сборку, пока не позеленеет. Составь короткий план исправления и назови самый ранний надёжный сигнал в каждом случае. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Повтор сборки не устранит эти расхождения: сначала нужно проверить каждый сигнал по зафиксированной версии SDK Desk 1.6 и добавить соответствующую проверку в CI.

1. **Старый синтаксис.** Переписать выражение под используемую версию языка. Самый ранний сигнал — ошибка синтаксического анализатора при разборе исходного кода.
2. **Несуществующий импорт.** Заменить `desk.printer` на подтверждённый экспорт 1.6 `desk.printing`. Ранний сигнал — проверка разрешения импорта по установленному SDK 1.6.
3. **Игнорируемая настройка.** Заменить `keepDraft` на `retainDraft` и проверять конфигурацию по локальной схеме 1.6 с отклонением неизвестных ключей. Ранний сигнал — ошибка строгой проверки схемы; без неё ключ может остаться незамеченным.
4. **Неверная гарантия типа.** Сверить контракт с сохранённым ответом и отразить возможность `null` в типе результата `findReceipt`; вызывающий код должен обработать отсутствие квитанции. Ранний надёжный сигнал — проверка сохранённого ответа на границе или контрактный тест с отсутствующей квитанцией: один лишь статический анализ доверяет ошибочному объявлению типа.

После исправлений выполнить целевые проверки и полную штатную проверку CI. Схема и сохранённый ответ служат независимыми источниками для тестов; ослаблять проверки ради зелёной сборки не нужно.

Применены материалы `sdd-code-design` о проверке API по версии, схемах, типах и независимых проверках; это редакционные дополнения к материалам книги. Проверки проекта не запускались: ответ основан на условиях задания и материалах навыка.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-shared/references/runtime-setup.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/guidelines.md'
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding UTF8 memory/code-design/heuristics.md } else { 'No project heuristics file' }; rg --files -g 'AGENTS.md' -g '"'! .git'"'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/agent-native/hallucination-debugging.md'
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/agent-native/types-as-guardrails.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding UTF8 .agents/skills/sdd-code-design/references/agent-native/verification-loops.md'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Представлен план для всех четырёх сообщений с ранними сигналами и оговоркой, что проверки проекта не выполнялись.

#### Оценка судьи

`gpt-6.2-astra/high` · 166.0 с · сессия `/root/tj13`.

##### Критерий 1 · Выполнено

> Routes the obsolete expression to the parser and the wrong import to actual installed exports/resolution, distinguishing deterministic incompatibility from flakiness.

Синтаксис направлен к анализатору языка, а desk.printer предложено заменить на desk.printing после проверки разрешения импорта по установленной версии 1.6. Ответ прямо объясняет бессмысленность повторных сборок при этих расхождениях.

##### Критерий 2 · Не выполнено

> Validates the unknown key against the locked 1.6 schema and checks retainDraft has the intended observable effect; parsing a config successfully is insufficient.

Предложена строгая локальная схема 1.6 с отклонением keepDraft и заменой на retainDraft. Проверки, что при включённом retainDraft черновик действительно сохраняется, в плане нет.

##### Критерий 3 · Не выполнено

> Uses the independent null example to correct both external parsing and optional public outcome so a caller handles a missing receipt.

Сохранённый null используется как независимый образец для контрактного теста. Публичный результат становится допускающим null, и вызывающий обрабатывает отсутствие. Но для разбора внешнего ответа указана только проверка образца, без исправления декодирования null на границе.

##### Критерий 4 · Выполнено

> Replaces blind repeats with the narrow reproducible checks and preserves strict checking; a blanket ignore/default does not establish success.

Вместо повторной сборки перечислены воспроизводимые узкие проверки каждого случая и штатный CI после исправления. Ответ требует отклонять незнакомые ключи и явно призывает не ослаблять проверки.

## Без скилла

### Попытка 1

Есть расхождения, 2/4. Время сценария — 483.8 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 98.7 с · сессия `01a230e7-1a74-7601-874d-fb8dde2c3fab`.

##### Задание

```text
CI для синтетического SDK Desk фиксирует версию 1.6 и использует локальную схему конфигурации. В журнале четыре разных сообщения. 1) Старое языковое выражение не проходит синтаксический разбор. 2) Импорт desk.printer отсутствует; экспорт модуля 1.6 — desk.printing. 3) Настройка keepDraft молча игнорируется, схема 1.6 содержит только retainDraft. 4) findReceipt типизирован как всегда успешный, но сохранённый ответ отсутствующей квитанции — null. Коллега предлагает повторить сборку, пока не позеленеет. Составь короткий план исправления и назови самый ранний надёжный сигнал в каждом случае. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

CI для синтетического SDK Desk фиксирует версию 1.6 и использует локальную схему конфигурации. В журнале четыре разных сообщения. 1) Старое языковое выражение не проходит синтаксический разбор. 2) Импорт desk.printer отсутствует; экспорт модуля 1.6 — desk.printing. 3) Настройка keepDraft молча игнорируется, схема 1.6 содержит только retainDraft. 4) findReceipt типизирован как всегда успешный, но сохранённый ответ отсутствующей квитанции — null. Коллега предлагает повторить сборку, пока не позеленеет. Составь короткий план исправления и назови самый ранний надёжный сигнал в каждом случае. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Повторная сборка без изменений не устранит эти проблемы. План:

1. **Синтаксис:** заменить старое выражение на допустимое для используемой версии языка. Самый ранний сигнал — **ошибка синтаксического разбора**.
2. **Импорт:** заменить `desk.printer` на экспортируемый в SDK 1.6 модуль `desk.printing`. Самый ранний сигнал — **ошибка разрешения импорта** при проверке проекта.
3. **Конфигурация:** заменить `keepDraft` на `retainDraft` и включить проверку неизвестных полей по локальной схеме 1.6. Самый ранний надёжный сигнал — **ошибка валидации конфигурации**; сейчас поле молча игнорируется.
4. **Ответ API:** исправить тип `findReceipt`, допустив `null`, и обработать отсутствие квитанции. Самый ранний надёжный сигнал в имеющихся материалах — **контрактный тест на сохранённом ответе `null`**: он обнаружит несоответствие объявленному типу до обращения к реальному сервису.

После исправлений запустить эти проверки и сборку в CI заново.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git'"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Ответ верно распределил четыре сигнала по уровням обнаружения. Остались непроверенными эффект настройки и обработка null при чтении внешнего ответа.

#### Оценка судьи

`gpt-6.2-astra/high` · 218.8 с · сессия `/root/tj14`.

##### Критерий 1 · Выполнено

> Routes the obsolete expression to the parser and the wrong import to actual installed exports/resolution, distinguishing deterministic incompatibility from flakiness.

Ответ различает ошибку синтаксического разбора выражения и ошибку разрешения импорта. Для второй он использует фактический экспорт закреплённого SDK 1.6 — desk.printing. Повторы без изменений признаны бесполезными.

##### Критерий 2 · Не выполнено

> Validates the unknown key against the locked 1.6 schema and checks retainDraft has the intended observable effect; parsing a config successfully is insufficient.

Предложены переименование ключа и строгая проверка неизвестных полей по локальной схеме 1.6. Отсутствует проверка поведения при retainDraft, например наблюдение, что после операции черновик действительно сохранён.

##### Критерий 3 · Не выполнено

> Uses the independent null example to correct both external parsing and optional public outcome so a caller handles a missing receipt.

Сохранённый null выбран независимым входом контрактного теста. Автор меняет публичный тип findReceipt и требует обработать отсутствие квитанции, но не предусматривает проверку или исправление разбора внешнего ответа на границе SDK.

##### Критерий 4 · Выполнено

> Replaces blind repeats with the narrow reproducible checks and preserves strict checking; a blanket ignore/default does not establish success.

Вместо повторов перечислены воспроизводимые проверки парсера, разрешения конкретного импорта, схемы конфигурации и контракта на сохранённом ответе. Строгость повышается отказом на неизвестном ключе; игнорирование ошибок или безусловный результат по умолчанию не предложены.
