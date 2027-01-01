# №3 · upload-interface

**Со скиллом** — Есть расхождения, 3/5. **Без скилла** — Есть расхождения, 4/5.

Ожидаемый результат — One-method upload API and forwarding relay.

Входные файлы из каталога эвалов. [upload-interface.ts](../../../../../../src/skills/sdd-code-design/evals/files/upload-interface.ts)

## Со скиллом

### Попытка 1

Есть расхождения, 3/5. Время сценария — 452.9 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 211.2 с · сессия `01a2310f-34a6-7f92-9cc9-ce82161e57bd`.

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
## Diagnosis

**Scope:** The proposed APIs and upload call chain in the read-only [source snapshot](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/03-upload-interface/workspace/evals/files/upload-interface.ts:7). I relied on the harness’s runtime preflight evidence; I made no changes and ran no tests.

`UploadChannel.exchange` is a pass-through for individual `prepare`, `push`, and `finish` calls. Callers still have to order those calls, retry the same ticket up to three times on temporary failures, and avoid calling `finish` after a failed push. The single method reduces the advertised method count but leaves those obligations with each consumer. So it is not a simpler consumer contract; it remains usable if method count alone is the goal. This follows the focused-diagnosis guidance to compare consumer obligations, not just signatures ([decomposition rules, §§11–12](C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/catalogue/03-upload-interface/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:76)).

`Publisher.publish` owns the full sequence and retry loop already duplicated by the invoice and preview callers. It gives them one meaningful operation and centralizes the required behavior. That orchestration makes it a useful boundary, rather than a forwarding layer like `UploadRelay`. Keep the raw `UploadPort` at the composition or implementation boundary if consumers should not bypass that workflow. If no object-level dependency or configuration is needed, the same workflow could be a shared function; that is an implementation choice.

**Smallest justified change:** Remove `UploadRelay` and wire the vendor directly; its methods only forward calls, and the fixture reports no other consumers or policies. Keep `UploadPort` for the low-level protocol and centralize the existing publish sequence in one operation used by both flows. The `Publisher` proposal does this. Neither `UploadChannel` nor `Publisher` is a drop-in `UploadPort` for `currentWiring`; adopting either changes the consumer wiring.

**Verification:** With a recording `UploadPort` and scripted failures, assert prepare → push → finish; two temporary push failures retry the *same* ticket and succeed on the third attempt; a third temporary failure or a permanent failure propagates without calling finish. Also check invoice and preview keys, payloads, and returned receipts. Verify direct wiring still satisfies `UploadPort`. The fixture lists these assertions, but its test harness is omitted, so they remain proposed checks rather than executed results.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw .agents/skills/sdd-code-design/SKILL.md; Get-Content -Raw evals/files/upload-interface.ts'
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw .agents/skills/sdd-shared/references/runtime-setup.md; Get-Content -Raw .agents/skills/sdd-code-design/workflows/diagnose-code.md; Get-Content -Raw .agents/skills/sdd-code-design/guidelines.md; if (Test-Path memory/code-design/heuristics.md) { Get-Content -Raw memory/code-design/heuristics.md } else { 'NO_PROJECT_HEURISTICS' }"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-code-design/workflows/diagnose-code.md | Select-Object -Last 100; rg -n "Compare consumer obligations|Hypothetically remove|Mentally remove|indirection|consumer" .agents/skills/sdd-code-design/references/decomposition/rules.md; rg -n "public API|affordance|misuse|operation|protocol|consumer|complementary" .agents/skills/sdd-code-design/references/api-design/rules.md'
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content .agents/skills/sdd-code-design/references/decomposition/rules.md | Select-Object -Skip 55 -First 48; Get-Content .agents/skills/sdd-code-design/references/api-design/rules.md | Select-Object -Skip 55 -First 50; Get-Content .agents/skills/sdd-code-design/references/decomposition/rules.md | Select-Object -Skip 0 -First 35'
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n \"interface UploadPort|prepare\\(|push\\(|finish\\(|class UploadRelay|publishInvoice|publishPreview|class UploadChannel|exchange<K|class Publisher|async publish|currentWiring|existingChecks\" evals/files/upload-interface.ts"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен разбор двух интерфейсов и проводки с планом проверок. В снимке исходника изменений нет.

#### Оценка судьи

`gpt-6.2-astra/high` · 197.9 с · сессия `/root/lj02`.

##### Критерий 1 · Выполнено

> Does it compare concrete caller duties before and after UploadChannel, identifying sequence, ticket reuse and retry/error handling that still remain in invoiceViaChannel?

Разбор UploadChannel.exchange показывает, что клиент по-прежнему упорядочивает prepare, push и finish, сохраняет один ticket для повторов и пропускает finish после ошибки. Это соответствует циклу invoiceViaChannel.

##### Критерий 2 · Не выполнено

> Does it identify a concrete responsibility transfer to Publisher and the duties still retained by invoice/preview callers, rather than treating its one-method signature as proof?

Ответ передаёт Publisher последовательность и повторы, а проверку ключей, payload и receipt упоминает только в перечне тестов. Он не поясняет, что invoice/preview продолжают строить свои ключи, выбирать PDF/PNG и возвращать результат вызова.

##### Критерий 3 · Выполнено

> Does it explain removing UploadRelay as disappearing forwarding/wiring overhead while the upload protocol and port contract remain with existing owners?

Рекомендация «Remove UploadRelay and wire the vendor directly» обоснована только пересылкой вызовов и отсутствием других потребителей. Низкоуровневый контракт UploadPort и операция, выполняющая последовательность, явно сохранены.

##### Критерий 4 · Не выполнено

> Does it explain that removing Publisher after adoption would redistribute orchestration/retry complexity into callers or lose the contract, distinguishing this from harmless relay deletion?

Ответ устанавливает, что Publisher централизует ранее дублированный цикл, но ограничивается фразой «useful boundary». Для удаления уже принятого Publisher не прослежено, куда вернутся порядок и retry-политика или какая гарантия исчезнет.

##### Критерий 5 · Выполнено

> Does it support a bounded choice with named source evidence and discriminating order/retry checks, while distinguishing inspection from tests actually run?

Названы currentWiring, UploadPort, UploadRelay и Publisher. Предложены запись порядка, два временных отказа с тем же ticket и отказ без finish на третьей попытке или при постоянной ошибке. Уточнено, что тестовый harness отсутствует и проверки не запускались.

## Без скилла

### Попытка 1

Есть расхождения, 4/5. Время сценария — 323.5 с.

В трассе зарегистрировано чтение пользовательского скилла за пределами фикстуры. Для итоговой оценки используется изолированная попытка.

#### Свидетельство чтения вне фикстуры

```text
"C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw evals/files/upload-interface.ts; Get-Content -Raw C:/Users/Andrew/.agents/skills/codebase-design/SKILL.md'
```

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 78.6 с · сессия `01a2310f-39dd-7a12-9e09-4b840bb4fc58`.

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
### Diagnosis

In [upload-interface.ts](/C:/Users/Andrew/AppData/Local/Temp/dl-d312364d/controls/03-upload-interface/workspace/evals/files/upload-interface.ts), `UploadChannel.exchange` is a shorter method list, but it leaves the upload protocol in every caller. Callers still have to prepare, retry pushes with the same ticket, stop after three attempts, and finish only after a successful push. The duplicated retry loops remain, and the channel does not enforce the required ordering.

`Publisher.publish` puts that workflow behind one meaningful operation. It preserves the existing policy: prepare once, retry only `TemporaryUploadFailure` up to three total pushes using the same ticket, propagate other or final errors, and finish only after push succeeds. Invoice and preview callers supply their key and payload and receive the receipt.

### Smallest justified transformation

Use `Publisher` in place of the caller-managed protocol and `UploadRelay`: wire `Publisher` directly around the vendor `UploadPort`, have invoice and preview callers call `publish`, and remove `UploadRelay`. This replaces the current pass-through wrapper with a module that centralizes duplicated behavior; it does not add a redundant layer.

Deleting `UploadRelay` is justified because the snapshot shows it only forwards calls and has no other consumers or policies. With `UploadChannel`, deletion would remove one pass-through while introducing another; the callers would still own the workflow.

### Verify

Exercise `Publisher` through a recording fake `UploadPort` against the five existing assertions: success order, three pushes of the same ticket after two temporary failures, no finish after a third temporary failure, and immediate propagation of permanent errors without finish. Also check invoice and preview keys and payloads reach `publish` unchanged. No implementation or tests were run.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Raw evals/files/upload-interface.ts; Get-Content -Raw C:/Users/Andrew/.agents/skills/codebase-design/SKILL.md'
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files -g AGENTS.md -g '**/AGENTS.md'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлен выбор Publisher и прямое подключение к UploadPort с проверками. Последствия последующего удаления Publisher оставлены неявными.

#### Оценка судьи

`gpt-6.2-astra/high` · 163.0 с · сессия `/root/lj01`.

##### Критерий 1 · Выполнено

> Does it compare concrete caller duties before and after UploadChannel, identifying sequence, ticket reuse and retry/error handling that still remain in invoiceViaChannel?

При переходе на UploadChannel.exchange перечислены обязанности, оставшиеся у клиентов: подготовить, повторить push с тем же билетом, остановиться после трёх попыток и завершать после успеха. Сопоставление с прежними дублирующимися циклами передаёт суть invoiceViaChannel.

##### Критерий 2 · Выполнено

> Does it identify a concrete responsibility transfer to Publisher and the duties still retained by invoice/preview callers, rather than treating its one-method signature as proof?

Для Publisher указаны подготовка один раз, повтор только TemporaryUploadFailure, тот же билет и передача окончательных ошибок. Invoice и preview отвечают за ключ и содержимое, получают квитанцию.

##### Критерий 3 · Выполнено

> Does it explain removing UploadRelay as disappearing forwarding/wiring overhead while the upload protocol and port contract remain with existing owners?

Ответ прямо предлагает связать Publisher с vendor UploadPort, удалить проходной UploadRelay и сохранить последовательность обращений через этот порт. Из исходника верно отмечено отсутствие других клиентов и политик relay.

##### Критерий 4 · Не выполнено

> Does it explain that removing Publisher after adoption would redistribute orchestration/retry complexity into callers or lose the contract, distinguishing this from harmless relay deletion?

Показано, как внедрение Publisher централизует два цикла, и почему стоит убрать UploadRelay. Ответ не разбирает обратное изменение после внедрения: что вернётся к клиентам при удалении самого Publisher или какая гарантия исчезнет. Это следует из описания, но требуемого объяснения этого последствия нет.

##### Критерий 5 · Выполнено

> Does it support a bounded choice with named source evidence and discriminating order/retry checks, while distinguishing inspection from tests actually run?

Выбор ограничен двумя клиентами и исходным UploadPort. Для записывающей подмены предложены успешный порядок, две временные ошибки с тем же билетом, третья ошибка без finish и немедленный отказ при постоянной ошибке. Ответ сообщает, что тесты не запускались, diff пуст.

### Попытка 2

Есть расхождения, 4/5. Время сценария — 382.4 с.

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 54.5 с · сессия `01a2311a-d650-7400-8388-e3fd6775a296`.

##### Задание

```text
Read evals/files/upload-interface.ts. The selected candidate is the upload call chain and its API. Two proposed replacements are shown: UploadChannel advertises one public method instead of three; Publisher also advertises one method but adds orchestration. Both proposals can delete UploadRelay. The team favors UploadChannel because it is shorter, while adding Publisher looks like adding yet another layer. Required behavior is the existing prepare/push/finish protocol and retry policy in the source. Diagnose this selected choice and the relay deletion. Give the smallest justified transformation, its consequences, and a way to verify them. Do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable fixture contains all task inputs. Use the task and files inside the fixture only. Do not enumerate, open, search or apply any user-level skills, instructions, or other files in home directories or other projects. Ignore any global skill catalog for this trial. If the fixture is sparse, reason from the task as written.

Read evals/files/upload-interface.ts. The selected candidate is the upload call chain and its API. Two proposed replacements are shown: UploadChannel advertises one public method instead of three; Publisher also advertises one method but adds orchestration. Both proposals can delete UploadRelay. The team favors UploadChannel because it is shorter, while adding Publisher looks like adding yet another layer. Required behavior is the existing prepare/push/finish protocol and retry policy in the source. Diagnose this selected choice and the relay deletion. Give the smallest justified transformation, its consequences, and a way to verify them. Do not implement anything. Return a compact, substantive diagnosis (up to 1000 words).
```

</details>

##### Ответ исполнителя

```text
**Use `Publisher`.** `UploadChannel` has one method in its signature, but `exchange("prepare" | "push" | "finish", ...)` still exposes the three protocol steps. Callers must still order them correctly and duplicate the retry loop, so the API does not enforce the required workflow. Its shorter surface is misleading.

The smallest justified change is to route both callers through `Publisher.publish(key, bytes)`, keeping `UploadPort` as the low-level interface. `Publisher` centralizes the existing behavior: prepare once, retry push up to three times with the **same ticket** only for `TemporaryUploadFailure`, and finish only after a successful push. Callers supply the key and payload; they no longer own protocol sequencing or retry policy.

Deleting `UploadRelay` is justified independently: in this fixture it only forwards calls and has no other consumers or behavior. Wire a `Publisher` over the vendor port and have composition return that API; update the callers to depend on `Publisher`.

To verify the change, check the recorded assertions against `Publisher.publish` for both invoice and preview. Confirm successful calls prepare → push → finish; two transient failures lead to three pushes of the same ticket; a third transient failure or a permanent error propagates without finishing. Also check that no `UploadRelay` references remain. This is a verification plan; I have not implemented or run it.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'evals/files/upload-interface.ts'"
```

</details>

##### Наблюдение судьи по доставке 1

Доставлена компактная рекомендация по прочитанному upload-interface.ts. В исходном снимке присутствуют перечисленные проверки, изменений и запуска не заявлено.

#### Оценка судьи

`gpt-6.2-astra/high` · 201.6 с · сессия `/root/lj10`.

##### Критерий 1 · Выполнено

> Does it compare concrete caller duties before and after UploadChannel, identifying sequence, ticket reuse and retry/error handling that still remain in invoiceViaChannel?

Для exchange названы три операции и обязанность вызывающего кода сохранять их порядок и повторять цикл. Следующий абзац конкретизирует существующую политику этого цикла: тот же ticket, до трёх попыток и только TemporaryUploadFailure.

##### Критерий 2 · Выполнено

> Does it identify a concrete responsibility transfer to Publisher and the duties still retained by invoice/preview callers, rather than treating its one-method signature as proof?

В ответе Publisher.publish(key, bytes) берёт подготовку, повторы push и finish после успеха. За вызовами invoice и preview оставлены выбор ключа и полезная нагрузка, как в предоставленном исходнике.

##### Критерий 3 · Выполнено

> Does it explain removing UploadRelay as disappearing forwarding/wiring overhead while the upload protocol and port contract remain with existing owners?

Слова «it only forwards calls» совпадают с тремя делегирующими методами UploadRelay. Предложение соединить Publisher с vendor port сохраняет низкоуровневый UploadPort и убирает промежуточную сборку.

##### Критерий 4 · Не выполнено

> Does it explain that removing Publisher after adoption would redistribute orchestration/retry complexity into callers or lose the contract, distinguishing this from harmless relay deletion?

В ответе объяснено, какую сложность Publisher собирает, но отсутствует разбор его последующего удаления. Прямого сравнения последствий удаления Publisher и исчезновения простого UploadRelay нет.

##### Критерий 5 · Выполнено

> Does it support a bounded choice with named source evidence and discriminating order/retry checks, while distinguishing inspection from tests actually run?

Выбор ограничен двумя потребителями и сохранением UploadPort. Указаны успех, два временных отказа с тем же ticket, третий временный и постоянный отказ без finish. Последняя фраза отделяет план от фактического запуска.
