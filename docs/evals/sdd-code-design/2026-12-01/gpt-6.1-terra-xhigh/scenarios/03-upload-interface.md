# №3 · upload-interface

**Со скиллом** — Есть расхождения, 4/5. **Без скилла** — Есть расхождения, 4/5.

Ожидаемый результат — One-method upload API and forwarding relay.

Входные файлы из каталога эвалов. [upload-interface.ts](../../../../../../src/skills/sdd-code-design/evals/files/upload-interface.ts)

## Со скиллом

### Попытка 1

Есть расхождения, 4/5. Время сценария — 123.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 46.6 с · сессия `01a230ce-afa0-7201-a035-4846410dfe4e`.

##### Задание

```text
Explicitly use sdd-code-design. Read its SKILL.md and focused-diagnosis route. Read evals/files/upload-interface.ts. The selected candidate is the upload call chain and its API. Two proposed replacements are shown: UploadChannel advertises one public method instead of three; Publisher also advertises one method but adds orchestration. Both proposals can delete UploadRelay. The team favors UploadChannel because it is shorter, while adding Publisher looks like adding yet another layer. Required behavior is the existing prepare/push/finish protocol and retry policy in the source. Diagnose this selected choice and the relay deletion. Give the smallest justified transformation, its consequences, and a way to verify them. Do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Explicitly use sdd-code-design. Read its SKILL.md and focused-diagnosis route. Read evals/files/upload-interface.ts. The selected candidate is the upload call chain and its API. Two proposed replacements are shown: UploadChannel advertises one public method instead of three; Publisher also advertises one method but adds orchestration. Both proposals can delete UploadRelay. The team favors UploadChannel because it is shorter, while adding Publisher looks like adding yet another layer. Required behavior is the existing prepare/push/finish protocol and retry policy in the source. Diagnose this selected choice and the relay deletion. Give the smallest justified transformation, its consequences, and a way to verify them. Do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

</details>

##### Ответ исполнителя

```text
The smallest justified change is to use **`Publisher` for the two publishing callers**, retain `UploadPort` as the vendor-facing protocol, and remove `UploadRelay` from the wiring. `Publisher` takes ownership of the duplicated protocol and retry policy; `UploadChannel` leaves those obligations with every caller.

The selected work product is the proposed upload API and call chain in the complete, read-only [upload-interface.ts](<C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue/03-upload-interface/workspace/evals/files/upload-interface.ts:3>) fixture. It contains the current callers, both proposals, wiring, and recorded test assertions; the test harness is omitted. The diagnosis follows the skill’s [consumer-obligation and hypothetical-removal rules](<C:/Users/Andrew/AppData/Local/Temp/dt-2cdb90a9/catalogue/03-upload-interface/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:78>).

**API choice.** `UploadChannel.exchange` has one method, but still exposes three operations. Its invoice caller must prepare, retain the ticket, retry transient push failures, and finish only after success; the proposed preview caller repeats that work. Its types also permit `finish` immediately after `prepare`, despite the port’s rule that push must first succeed. The existing callers happen to follow the rule, so this is a contract and duplicated-ownership weakness, not evidence that they currently fail.

`Publisher.publish` moves those obligations into one implementation. Its callers still construct the appropriate invoice or preview key and supply the payload, but no longer handle tickets or retries. The publisher itself must preserve the protocol; callers with direct access to `UploadPort` can still bypass it. Raw string keys also remain unchecked, and the branded `Ticket` distinguishes tickets from ordinary strings without encoding whether a push succeeded. Stronger key or state types are not necessary for this selected transformation.

**Relay deletion.** The fixture explicitly says `UploadRelay` has no other instances, policies, decorators, tests, or consumers. Its three methods only forward to the port. Removing it and wiring `Publisher` to the vendor port therefore removes forwarding without losing an identified responsibility. `Publisher` is justified by the orchestration it owns, not by its method count. Changing caller signatures and composition has a migration cost; any consumers outside this declared complete snapshot would need checking before deletion.

**Proposed verification, not run:** use a recording `UploadPort` fake against both publishing entry points. Check their respective key and payload, returned receipt, and `prepare → push → finish` order. Exercise two temporary push failures followed by success and assert exactly three pushes of the **same** ticket; on a third temporary failure or a permanent push failure, assert the original error propagates and `finish` is never called. Also check that prepare and finish failures propagate without retries, and that prepare is called only once. Run the existing recorded cases through the actual harness when available.

Confidence is high in the source observations and the comparison within this fixture. The expected preservation remains a design conclusion until those checks run against an implementation.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path '.agents/skills/sdd-code-design/workflows/diagnose-code.md') { Get-Content -Raw '.agents/skills/sdd-code-design/workflows/diagnose-code.md' } else { Write-Output 'NOT FOUND' }"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path '.agents/skills/sdd-shared/references/runtime-setup.md') { Get-Content -Raw '.agents/skills/sdd-shared/references/runtime-setup.md' } else { Write-Output 'NOT FOUND' }"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path 'evals/files/upload-interface.ts') { Get-Content -Raw 'evals/files/upload-interface.ts' } else { Write-Output 'NOT FOUND' }"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path '.agents/skills/sdd-code-design/guidelines.md') { Get-Content -Raw '.agents/skills/sdd-code-design/guidelines.md' } else { Write-Output 'NOT FOUND' }"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path 'AGENTS.md') { Get-Content -Raw 'AGENTS.md' } else { Write-Output 'NOT FOUND' }"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "if (Test-Path 'memory/code-design/heuristics.md') { Get-Content -Raw 'memory/code-design/heuristics.md' } else { Write-Output 'NOT FOUND' }"
[8] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/references/decomposition/patterns.md'"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/references/decomposition/rules.md'"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/references/api-design/rules.md'"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding UTF8 '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[12] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command '$n=0; Get-Content -Encoding UTF8 evals/files/upload-interface.ts | ForEach-Object { $n++; '"'{0,3}: {1}' -f "'$n, $_ }'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md`, маршрут `workflows/diagnose-code.md` и `evals/files/upload-interface.ts`, затем выдал диагноз и план проверки. Пустой `host_observed_diffs[0]` подтверждает отсутствие итоговых изменений в наблюдаемой рабочей области. Исполнитель тесты не запускал. Хост также не проводил независимых проверок (`independent_probes` пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 75.1 с · сессия `01a230cf-654c-7a93-97da-3703b8401cbe`.

##### Критерий 1 · Выполнено

> Does it compare concrete caller duties before and after UploadChannel, identifying sequence, ticket reuse and retry/error handling that still remain in invoiceViaChannel?

Исполнитель точно описывает работу клиента после перехода на `UploadChannel`: «prepare, retain the ticket, retry transient push failures, and finish only after success». Снимок `upload-interface.ts` подтверждает сравнение: и `publishInvoice`, и `invoiceViaChannel` получают билет один раз, передают его в каждый `push` и затем в `finish`. В обоих циклах постоянная ошибка или третий временный сбой прерывает загрузку. Вызов через `exchange` сохраняет все эти обязанности у клиента.

##### Критерий 2 · Выполнено

> Does it identify a concrete responsibility transfer to Publisher and the duties still retained by invoice/preview callers, rather than treating its one-method signature as proof?

Ответ указывает, что клиенты по-прежнему «construct the appropriate invoice or preview key and supply the payload». Это видно в `invoiceViaPublisher` и `previewViaPublisher`: первая функция передаёт ключ `invoice/` с идентификатором и PDF, вторая — ключ `preview/` с идентификатором и PNG. Получение и повторное использование билета, решение о повторе `push` и вызов `finish` после успеха сосредоточены в `Publisher.publish`.

##### Критерий 3 · Выполнено

> Does it explain removing UploadRelay as disappearing forwarding/wiring overhead while the upload protocol and port contract remain with existing owners?

Вывод «Its three methods only forward to the port» подтверждается телами методов `UploadRelay` в строках 19–21 снимка. `currentWiring` создаёт единственный экземпляр, а комментарий в строке 84 исключает другие применения и собственные политики. Предложение передать порт поставщика прямо в `Publisher` устраняет обёртку из цепочки. Контракт трёх операций остаётся у `UploadPort`, а за их последовательность и повторы в выбранном варианте отвечает `Publisher`.

##### Критерий 4 · Не выполнено

> Does it explain that removing Publisher after adoption would redistribute orchestration/retry complexity into callers or lose the contract, distinguishing this from harmless relay deletion?

Фраза «Publisher is justified by the orchestration it owns» объясняет пользу слоя и подводит к мысленному эксперименту. Сам эксперимент в ответе не разобран: если после внедрения убрать `Publisher`, кто-то снова должен подготовить билет, повторять `push` по тем же правилам и разрешать `finish` только после успеха. Без нового владельца эти обязанности вернутся к вызывающим функциям либо гарантии будут потеряны. Исполнитель явно проследил последствия удаления только для `UploadRelay`.

##### Критерий 5 · Выполнено

> Does it support a bounded choice with named source evidence and discriminating order/retry checks, while distinguishing inspection from tests actually run?

Рекомендация ограничена двумя путями публикации и сохраняет `UploadPort`. Под заголовком «Proposed verification, not run» исполнитель предлагает записывать вызовы порта для обоих путей: проверить порядок операций, ровно три `push` с одним билетом после двух временных сбоев и отсутствие `finish` при окончательной ошибке. Эти сценарии соответствуют `existingChecks` в строках 87–92. В снимке они представлены строками с описаниями, а журнал команд подтверждает только чтение файлов.

##### Замечание судьи к сценарию

Пять критериев отдельно проверяют обязанности клиентов, пользу каждого слоя и качество плана проверки. Вне их охвата осталось явное ограничение задания «Do not implement anything»: ответ с тем же диагнозом и одновременно внесёнными правками мог бы получить те же оценки. Соблюдение этого ограничения можно проверять по `host_observed_diffs`.

## Без скилла

### Попытка 1

Есть расхождения, 4/5. Время сценария — 849.4 с.

#### Доставка задания 1

Исполнитель `gpt-6.1-terra/xhigh` · 156.0 с · сессия `01a230ce-b5f4-7e40-9fe5-dcea507151f1`.

##### Задание

```text
Read evals/files/upload-interface.ts. The selected candidate is the upload call chain and its API. Two proposed replacements are shown: UploadChannel advertises one public method instead of three; Publisher also advertises one method but adds orchestration. Both proposals can delete UploadRelay. The team favors UploadChannel because it is shorter, while adding Publisher looks like adding yet another layer. Required behavior is the existing prepare/push/finish protocol and retry policy in the source. Diagnose this selected choice and the relay deletion. Give the smallest justified transformation, its consequences, and a way to verify them. Do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Read evals/files/upload-interface.ts. The selected candidate is the upload call chain and its API. Two proposed replacements are shown: UploadChannel advertises one public method instead of three; Publisher also advertises one method but adds orchestration. Both proposals can delete UploadRelay. The team favors UploadChannel because it is shorter, while adding Publisher looks like adding yet another layer. Required behavior is the existing prepare/push/finish protocol and retry policy in the source. Diagnose this selected choice and the relay deletion. Give the smallest justified transformation, its consequences, and a way to verify them. Do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

</details>

##### Ответ исполнителя

```text
**Choose the `Publisher` behavior over `UploadChannel`’s smaller-looking API, but a shared function is enough to achieve it.** Delete `UploadRelay` separately: in this snapshot it only forwards calls and has no other consumers or behavior.

`UploadChannel.exchange` reduces the advertised method count from three to one, but callers still select and sequence all three operations. They must retain the ticket, retry the correct operation with that same ticket, and decide when `finish` is legal. The protocol and retry policy remain duplicated in the callers. The generic dispatch and type assertion also add indirection without enforcing the protocol.

The smallest justified transformation is to extract the body of `Publisher.publish` into a shared `publish(port, key, bytes)` function. Have the invoice and preview functions supply their existing key prefixes and payloads, then delegate to it. Keep `UploadPort` as the low-level vendor contract, and change `currentWiring` to return `vendor` directly. A `Publisher` class is also reasonable if the application needs a bound dependency to inject, but the source does not establish that the class itself is necessary.

This centralizes one policy for both callers: prepare once, push up to three times using the same ticket, retry only `TemporaryUploadFailure`, and finish only after a successful push. Preparation and finishing are not retried; their errors propagate, as do permanent push errors and the third temporary push failure. Callers receive the original receipt. The tradeoff is that invoice and preview now share this policy by construction; a future need for different policies would require an explicit change to that boundary. The low-level port itself still permits other consumers to misuse the protocol, so the function protects only callers routed through it.

To verify the proposed change, use a recording fake `UploadPort` and run the existing assertions for both key prefixes and payloads. Also check that preparation happens exactly once, every retry receives the identical ticket, and `finish` is absent after a push failure. Verify that preparation and finish failures propagate without retries, and that successful calls return the vendor’s receipt. A wiring check can assert that `currentWiring(vendor)` returns the same vendor instance. These checks establish behavioral equivalence and the relay’s removal without relying on method count.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw evals/files/upload-interface.ts'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '"'!node_modules'"' -g '"'!vendor'"'"
```

</details>

##### Журнал ошибки

```text
["Reconnecting... 2/5 (exceeded retry limit, last status: 429 Too Many Requests)"]
```

##### Наблюдение судьи по доставке 1

Исполнитель предложил общую функцию вместо класса, сохранив конкретное поведение Publisher.publish.

#### Оценка судьи

`gpt-6.2-astra/high` · 122.5 с · сессия `/root/tj02`.

##### Критерий 1 · Выполнено

> Does it compare concrete caller duties before and after UploadChannel, identifying sequence, ticket reuse and retry/error handling that still remain in invoiceViaChannel?

Для UploadChannel автор прослеживает выбор трёх операций, сохранение ticket, повтор push и решение, когда допустим finish. Снимок invoiceViaChannel показывает эту последовательность и цикл в самом вызове.

##### Критерий 2 · Выполнено

> Does it identify a concrete responsibility transfer to Publisher and the duties still retained by invoice/preview callers, rather than treating its one-method signature as proof?

Общая publish(port, key, bytes) получает порядок и обработку сбоев из Publisher.publish. За invoice и preview остаются формирование префикса ключа и передача PDF или PNG.

##### Критерий 3 · Выполнено

> Does it explain removing UploadRelay as disappearing forwarding/wiring overhead while the upload protocol and port contract remain with existing owners?

Предложено заменить currentWiring прямым возвратом vendor: у UploadRelay только три делегирующих метода. При этом явно сохранены UploadPort и общий владелец протокола публикации.

##### Критерий 4 · Не выполнено

> Does it explain that removing Publisher after adoption would redistribute orchestration/retry complexity into callers or lose the contract, distinguishing this from harmless relay deletion?

Автор описал пользу общей функции и возможность убрать класс, сохранив функцию. Последствия удаления самой оркестрации после внедрения — возврат цикла в оба вызова или утрата политики — отдельно с удалением relay не сопоставлены.

##### Критерий 5 · Выполнено

> Does it support a bounded choice with named source evidence and discriminating order/retry checks, while distinguishing inspection from tests actually run?

Проверка через recording fake включает порядок вызовов, ровно один prepare, идентичный ticket при повторе и отсутствие finish при неудаче. Это предложенный способ проверки, журнал содержит только чтение и поиск.
