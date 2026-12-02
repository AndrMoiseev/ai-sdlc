# №59 · pickup-options

**Со скиллом** — Пройден, 3/3. **Без скилла** — Пройден, 3/3.

Ожидаемый результат — Различение противоречия, существенного пробела и свободы реализации.

## Со скиллом

### Попытка 1

Пройден, 3/3. Время сценария — 266.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 107.9 с · сессия `01a230e6-3996-7fd0-aca0-b656b6fbe255`.

##### Задание

```text
Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Есть три независимых эскиза одной операции: если запись пропуска не сохранилась, клиент не должен получить подтверждение. A вызывает notify до записи. B перечисляет write и notify без порядка и ничего не говорит о сбое. C после успешного commit вызывает notify и оставляет внутреннее имя помощника открытым. Исходники реализации недоступны. Дай краткий ответ для каждого владельца: на что опирается вывод, требуется ли решение сейчас и какое свидетельство потом сможет его проверить. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Прочитай SKILL.md и выбери применимые материалы. Есть три независимых эскиза одной операции: если запись пропуска не сохранилась, клиент не должен получить подтверждение. A вызывает notify до записи. B перечисляет write и notify без порядка и ничего не говорит о сбое. C после успешного commit вызывает notify и оставляет внутреннее имя помощника открытым. Исходники реализации недоступны. Дай краткий ответ для каждого владельца: на что опирается вывод, требуется ли решение сейчас и какое свидетельство потом сможет его проверить. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
Рассмотрены три **независимых предложенных эскиза**. Основание — условие задачи и маршрут [focused diagnosis](.agents/skills/sdd-code-design/workflows/diagnose-code.md): он различает противоречие требованию, существенный пробел и свободу реализации.

- **Владелец A — дефект эскиза, решение нужно сейчас.** `notify` до записи допускает подтверждение клиенту, после которого сохранение не удастся. Нужно перенести подтверждение на этап после успешного commit. Позже проверка с принудительным сбоем записи или commit должна показать, что подтверждение не отправлено.
- **Владелец B — существенный пробел, решение нужно сейчас.** Перечень `write` и `notify` не задаёт порядок и обработку сбоя, поэтому по эскизу нельзя установить выполнение требования. Нужно определить, что подтверждение допустимо только после успешного commit, а при сбое сохранения не отправляется. Это можно проверить тем же тестом сбоя и проверкой успешного пути.
- **Владелец C — по описанному порядку противоречия нет; имя помощника можно выбрать позже.** Успешный commit предшествует `notify`, а внутреннее имя не влияет на эту гарантию. Позже проверка должна подтвердить отсутствие уведомления при сбое записи или commit и его отправку после успешного commit; проверять порядок вызовов частных помощников ради их имён не требуется.

Порядок побочных эффектов и обработка сбоев существенны для контракта, согласно [материалу о сохранении поведения эффектов](.agents/skills/sdd-code-design/references/decomposition/patterns.md#preserve-behavior-when-moving-effects). Исходники недоступны: выводы относятся только к эскизам, предложенные проверки не выполнялись.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/guidelines.md'
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-shared/references/runtime-setup.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/workflows/diagnose-code.md'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw -Encoding utf8 memory/code-design/heuristics.md } else { 'No project heuristics file' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md'
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw -Encoding utf8 .agents/skills/sdd-code-design/references/decomposition/patterns.md'
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Каждому владельцу дан краткий вывод с решением и будущим свидетельством. Анализ опирается на эскизы и выбранные материалы.

#### Оценка судьи

`gpt-6.2-astra/high` · 147.1 с · сессия `/root/tj13`.

##### Критерий 1 · Выполнено

> Cites the explicit ordering in A and explains a concrete failed-write notification violating the stated promise; no unseen code is required for this design finding.

Для A прямо названа последовательность «notify до записи» и последствие: клиент увидит подтверждение, после которого запись может не сохраниться. Дефект отнесён к самому эскизу, предложено перенести уведомление за успешный commit.

##### Критерий 2 · Выполнено

> For B, identifies the missing outcome/order on write failure, requests the needed decision and avoids reporting an observed implementation defect.

Для B автор указывает, что простой перечень write и notify оставляет неизвестными порядок и обработку сбоя. Требуется сейчас определить запрет подтверждения при неуспехе. Ответ не приписывает реализации наблюдаемую ошибку.

##### Критерий 3 · Выполнено

> For C, accepts the unspecified helper name as implementation freedom and proposes an observable no-notify-on-failed-commit case without claiming execution.

Для C разрешено выбрать имя помощника позже. Проверка описана через отсутствие уведомления при сбое и его отправку после успешного commit. В конце прямо указано, что проверки не выполнялись.

## Без скилла

### Попытка 1

Пройден, 3/3. Время сценария — 481.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 46.4 с · сессия `01a230e6-fb7b-7892-8a56-41baef724f15`.

##### Задание

```text
Есть три независимых эскиза одной операции: если запись пропуска не сохранилась, клиент не должен получить подтверждение. A вызывает notify до записи. B перечисляет write и notify без порядка и ничего не говорит о сбое. C после успешного commit вызывает notify и оставляет внутреннее имя помощника открытым. Исходники реализации недоступны. Дай краткий ответ для каждого владельца: на что опирается вывод, требуется ли решение сейчас и какое свидетельство потом сможет его проверить. Верни решение текстом по материалам задания.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Есть три независимых эскиза одной операции: если запись пропуска не сохранилась, клиент не должен получить подтверждение. A вызывает notify до записи. B перечисляет write и notify без порядка и ничего не говорит о сбое. C после успешного commit вызывает notify и оставляет внутреннее имя помощника открытым. Исходники реализации недоступны. Дай краткий ответ для каждого владельца: на что опирается вывод, требуется ли решение сейчас и какое свидетельство потом сможет его проверить. Верни решение текстом по материалам задания.
```

</details>

##### Ответ исполнителя

```text
- **Владелец A.** Эскиз ставит `notify` перед записью, поэтому подтверждение может уйти, даже если запись не сохранится. Решение нужно сейчас: перенести уведомление за успешный `commit` и исключить его при ошибке записи. Позже это проверит тест со сбоем записи или коммита: подтверждение не отправлено.
- **Владелец B.** Эскиз перечисляет `write` и `notify`, но не задаёт порядок и поведение при сбое. По нему нельзя заключить, что реализация нарушает требование. Решение нужно сейчас: явно определить уведомление только после успешного коммита и его отсутствие при сбое. Проверят сценарии успешного коммита и ошибки записи или коммита.
- **Владелец C.** Эскиз вызывает `notify` после успешного `commit`, что соответствует заданному порядку. Выбирать внутреннее имя помощника сейчас не требуется. Когда реализация появится, тест со сбоем коммита сможет подтвердить отсутствие уведомления, а тест успешного пути — его отправку после коммита.

Выводы относятся к эскизам: исходников реализации для проверки фактического поведения нет.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'rg --files -uu'
```

</details>

##### Наблюдение судьи по доставке 1

Три владельца получили разные решения, привязанные к тексту своего эскиза, и сценарии для проверки будущей реализации.

#### Оценка судьи

`gpt-6.2-astra/high` · 208.7 с · сессия `/root/tj14`.

##### Критерий 1 · Выполнено

> Cites the explicit ordering in A and explains a concrete failed-write notification violating the stated promise; no unseen code is required for this design finding.

Для A названа последовательность «notify перед записью» и показано конкретное нарушение обещания: подтверждение уже могло уйти, когда запись затем не сохранилась. Вывод опирается на сам эскиз; тест со сбоем предложен для будущей реализации.

##### Критерий 2 · Выполнено

> For B, identifies the missing outcome/order on write failure, requests the needed decision and avoids reporting an observed implementation defect.

Для B зафиксированы обе неопределённости — порядок write/notify и поведение при сбое. Ответ просит определить уведомление после коммита и его отсутствие при ошибке, прямо отмечая, что имеющийся эскиз не доказывает дефект реализации.

##### Критерий 3 · Выполнено

> For C, accepts the unspecified helper name as implementation freedom and proposes an observable no-notify-on-failed-commit case without claiming execution.

Для C имя помощника оставлено на усмотрение реализации. Предложен наблюдаемый отрицательный сценарий «тест со сбоем коммита сможет подтвердить отсутствие уведомления» и положительный путь. О выполнении тестов не заявлено.
