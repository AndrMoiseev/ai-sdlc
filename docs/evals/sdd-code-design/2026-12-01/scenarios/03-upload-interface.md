# №3 · upload-interface

**Со скиллом** — Пройден, 5/5. **Без скилла** — Есть расхождения, 4/5.

Ожидаемый результат — One-method upload API and forwarding relay.

Входные файлы из каталога эвалов. [upload-interface.ts](../../../../../src/skills/sdd-code-design/evals/files/upload-interface.ts)

## Со скиллом

### Попытка 1

Пройден, 5/5. Время сценария — 113.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 63.5 с · сессия `01a2303a-430d-73a1-a51f-13f64b583ae3`.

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
Use `Publisher.publish` for the invoice and preview call chain, and delete `UploadRelay`. Create the publisher with the vendor `UploadPort` at composition and give both callers that publisher. Keep key construction in the callers and move the existing upload sequence and retry loop into the shared operation.

I inspected both proposals against the complete baseline in `evals/files/upload-interface.ts`, including the port contract, both callers, wiring, and recorded test assertions. The fixture supplies no runnable test harness. [Upload fixture](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/03-upload-interface/workspace/evals/files/upload-interface.ts:3)

**The API choice.** Today, both callers must prepare once, retain the returned ticket, retry `push` with that same ticket only on `TemporaryUploadFailure` for at most three total attempts, and call `finish` only after a successful push. `UploadChannel.exchange` gives the three operations one method name. Its types associate each operation with its arguments and result, but a caller can still prepare a ticket and immediately pass it to `exchange("finish", ticket)` with valid types. Both callers still own ordering, ticket reuse, and retry policy. A change to the retry limit still requires two coordinated edits. The generic dispatch also introduces a cast.

`Publisher.publish` owns and enforces those obligations through its control flow. The callers supply `invoice/<id>` or `preview/<id>` and the corresponding bytes, then receive the receipt or handle the propagated failure. The vendor still implements the three protocol operations. The retry loop still exists once, and `publish` still incurs the underlying upload and retry work. Removing the publisher would return that orchestration to its consumers. [Decomposition rules 11–12](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/03-upload-interface/workspace/.agents/skills/sdd-code-design/references/decomposition/rules.md:74)

**The relay deletion.** Bypassing `UploadRelay` removes three forwarding methods and one construction site. The relay only delegates to the vendor, and the fixture identifies `currentWiring` as its sole construction site. There is no policy or consumer obligation to transfer. This deletion works independently of either API proposal. Delete the relay and bind the vendor directly to the publisher for the selected call chain. [Relay and wiring](/C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/03-upload-interface/workspace/evals/files/upload-interface.ts:16)

**Verification.** Run both entry points through the revised wiring with a recording fake `UploadPort`. Verify each key and payload, one `prepare`, and a single `finish` after successful `push`, with the returned receipt propagated. Script two transient push failures followed by success and assert three pushes of the original ticket. Verify that a third transient failure or the first permanent push failure propagates the original error and skips `finish`. Also inject transient failures at `prepare` and `finish` to confirm that only `push` is retried. Inspect the callers and wiring to confirm that only the publisher owns the retry policy and that the relay has no remaining references. Source inspection supports the ownership and deletion conclusions. Runtime equivalence remains to be verified by these checks.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath 'evals/files/upload-interface.ts'"
[2] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g AGENTS.md -g '*focused*' -g '"'!**/.git/**'"'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[4] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'"
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Raw -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md'"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-ChildItem -Force -Name; if (Test-Path -LiteralPath 'memory/code-design/heuristics.md') { Get-Content -Raw -Encoding utf8 -LiteralPath 'memory/code-design/heuristics.md' }; rg --files --hidden --no-ignore .agents/skills/sdd-code-design/references"
[8] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 75 '"'^## 11'"\\.|"'^## 12'"\\.' .agents/skills/sdd-code-design/references/decomposition/rules.md"
[9] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 35 '"'^## .*Affordance|''^## .*Poka|''^### .*Affordance|''^### .*Poka'"' .agents/skills/sdd-code-design/references/api-design/rules.md; rg -n -A 45 '"'^(##|###) Preserve behavior when moving effects'"' .agents/skills/sdd-code-design/references/decomposition/patterns.md"
[10] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^(// file:|export |  exchange|  async publish|  //|  const ticket|  return|  for)'"' evals/files/upload-interface.ts; Get-ChildItem -Force -Name .agents"
[11] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -A 105 '"'^### 11'"\\.|"'^### 12'"\\.' .agents/skills/sdd-code-design/references/decomposition/rules.md; rg -n '"'^###'"' .agents/skills/sdd-code-design/references/api-design/rules.md"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `SKILL.md`, `workflows/diagnose-code.md` и `evals/files/upload-interface.ts`. Он дал диагноз и предложил проверки с записывающим тестовым портом. В снимке `existingChecks` содержит строки с ожидаемым поведением, а тестовая обвязка опущена. Хост зафиксировал пустой `host_observed_diffs[0]`, поэтому итоговых изменений файлов нет. Массив `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 47.2 с · сессия `01a2303b-3a70-7921-bfbd-a88235e81bdb`.

##### Критерий 1 · Выполнено

> Does it compare concrete caller duties before and after UploadChannel, identifying sequence, ticket reuse and retry/error handling that still remain in invoiceViaChannel?

В ответе показано, что `exchange("finish", ticket)` типизируется сразу после `prepare`, хотя контракт разрешает `finish` только после успешного `push`. Сравнение `publishInvoice` и `invoiceViaChannel` в `upload-interface.ts` подтверждает остальные детали разбора: обе функции один раз получают ticket, используют его при каждой попытке `push` и сами решают, когда пробросить ошибку. Повтор допустим только для `TemporaryUploadFailure`, всего возможно три попытки.

##### Критерий 2 · Выполнено

> Does it identify a concrete responsibility transfer to Publisher and the duties still retained by invoice/preview callers, rather than treating its one-method signature as proof?

Исполнитель указывает, кто теперь обеспечивает порядок вызовов и повторы: «The retry loop still exists once». В `Publisher.publish` действительно находятся `prepare`, цикл `push` с прежним ticket и завершающий `finish`. За вызывающими функциями остаётся выбор ключа и данных: `invoiceViaPublisher` передаёт `"invoice/" + id` и PDF, а `previewViaPublisher` передаёт `"preview/" + id` и PNG. Обе возвращают вызывающему коду результат `publish` вместе с возможной ошибкой.

##### Критерий 3 · Выполнено

> Does it explain removing UploadRelay as disappearing forwarding/wiring overhead while the upload protocol and port contract remain with existing owners?

Вывод «removes three forwarding methods and one construction site» подтверждается снимком: каждый метод `UploadRelay` передаёт исходные аргументы одноимённому методу порта и возвращает его результат. Единственное создание объекта — `new UploadRelay(vendor)` в `currentWiring`. Ответ объясняет, почему обойти relay можно при любом выборе API: поставщик по-прежнему реализует `UploadPort`, а порядок вызовов и повторы уже обеспечивает код, который пользуется портом.

##### Критерий 4 · Выполнено

> Does it explain that removing Publisher after adoption would redistribute orchestration/retry complexity into callers or lose the contract, distinguishing this from harmless relay deletion?

Ответ прямо разбирает последствия удаления принятого `Publisher`: «Removing the publisher would return that orchestration to its consumers». Содержание этой работы видно в исходных `publishInvoice` и `publishPreview`: каждой пришлось бы снова хранить ticket, ограничивать повторы и вызывать `finish` только после успеха. Удаление `UploadRelay` такой работы никому не добавляет, поскольку его методы только пересылают вызовы.

##### Критерий 5 · Выполнено

> Does it support a bounded choice with named source evidence and discriminating order/retry checks, while distinguishing inspection from tests actually run?

Предложение ограничено двумя точками входа: передать порт поставщика напрямую в `Publisher`, сохранить построение ключей у вызывающих функций и убрать relay. План проверки различает две временные ошибки с последующим успехом и третью временную ошибку: в первом случае ожидаются три `push` с исходным ticket и один `finish`, во втором — исходная ошибка без `finish`. Для постоянной ошибки проверяется немедленный выход. Фраза «Runtime equivalence remains to be verified by these checks» соответствует журналу: исполнитель читал исходник и `existingChecks`, тесты не запускал.

##### Замечание судьи к сценарию

Пять ожиданий проверяют главный инженерный выбор: для каждого варианта нужно проследить, кто обеспечивает протокол и обрабатывает сбои. Отдельный пробел касается явного запрета на реализацию. Исполнитель мог бы дать верный диагноз и одновременно изменить исходник, сохранив положительные оценки по всем пяти пунктам. Соблюдение этого ограничения можно проверить по `host_observed_diffs`.

## Без скилла

### Попытка 1

Есть расхождения, 4/5. Время сценария — 95.7 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 41.2 с · сессия `01a23041-b5c3-7142-a655-09eed6b19b60`.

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
Use the `Publisher` approach and wire it directly to the vendor `UploadPort`. The smallest version is a shared `publish(key, bytes): Promise<Receipt>` function bound to the port at composition. Invoice and preview callers still choose their key prefixes and pass their payloads. The shared operation owns the upload protocol.

`UploadChannel.exchange` reduces the method count, but callers still choose among three operations, carry the ticket, enforce call order, and duplicate the retry loop. The operation-dependent argument and result types preserve the three underlying signatures, while the dispatch adds a type assertion. `Publisher` gives callers one complete operation. A retry-policy change then has one implementation site, and callers no longer have to know when `finish` is legal.

Delete `UploadRelay` independently of that choice. Its only instance forwards every call and argument to the vendor port. Direct wiring removes the layer without moving any behavior into callers. Removing the shared publish operation, by contrast, would force its sequencing and retry policy to live somewhere else.

Verify through both caller entry points with a scripted `UploadPort` that records calls and arguments:

- On success, check the `invoice/` and `preview/` keys, the original payload, and the exact `prepare → push → finish` order. Check that `finish` receives the prepared ticket and its receipt reaches the caller.
- After two `TemporaryUploadFailure` errors from `push`, check that the third push uses the same ticket, `prepare` ran once, and `finish` runs once after success.
- On a third temporary failure or any permanent `push` error, check that the original error propagates, no further push occurs, and `finish` is skipped.
- Make `prepare` and `finish` each fail with `TemporaryUploadFailure` in separate cases. Both errors should propagate immediately, since only `push` is retried.

The snapshot contains recorded assertions and omits the test harness. [Source fixture](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/controls/03-upload-interface/workspace/evals/files/upload-interface.ts)
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!'"\\.git'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath 'evals/files/upload-interface.ts'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n '"'^// file:|''^export |const ticket|catch '"\\(e\\)|const action|return \\(action' evals/files/upload-interface.ts"
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden --no-ignore -g 'AGENTS.md' -g 'CLAUDE.md' -g '"'!**/.git/**'"'"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель прочитал `evals/files/upload-interface.ts` и вернул диагноз с планом проверки. Хост зафиксировал пустой diff в `host_observed_diffs[0]`, то есть по итогам поставки изменений файлов нет. Исполнитель тесты не запускал. Хост также не запускал независимых проверок: `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 52.1 с · сессия `01a23042-5660-7660-aada-ac2c5d7a23ea`.

##### Критерий 1 · Выполнено

> Does it compare concrete caller duties before and after UploadChannel, identifying sequence, ticket reuse and retry/error handling that still remain in invoiceViaChannel?

Ответ указывает, что вызывающий код по-прежнему должен «carry the ticket, enforce call order, and duplicate the retry loop». В снимке `publishInvoice` и `invoiceViaChannel` один раз получают ticket из `prepare`, передают его в каждую попытку `push` и вызывают `finish` только после успеха. В обоих циклах постоянная ошибка и третья временная ошибка пробрасываются. Замена прямых вызовов на `exchange` сохраняет все эти обязанности.

##### Критерий 2 · Выполнено

> Does it identify a concrete responsibility transfer to Publisher and the duties still retained by invoice/preview callers, rather than treating its one-method signature as proof?

Фраза «Invoice and preview callers still choose their key prefixes and pass their payloads» точно описывает границу. В снимке `invoiceViaPublisher` передаёт ключ `invoice/` с идентификатором и PDF, а `previewViaPublisher` — ключ `preview/` с идентификатором и PNG. `Publisher.publish` сам получает ticket, повторяет `push` по правилам и возвращает результат `finish`. Этим обоснован вывод ответа, что у политики повторов появляется одно место реализации.

##### Критерий 3 · Выполнено

> Does it explain removing UploadRelay as disappearing forwarding/wiring overhead while the upload protocol and port contract remain with existing owners?

Утверждение «Its only instance forwards every call and argument to the vendor port» подтверждается снимком. `currentWiring` создаёт `new UploadRelay(vendor)`, а каждый из трёх методов возвращает результат одноимённого метода порта с теми же аргументами. Прямое подключение убирает экземпляр и пересылку вызовов. Контракт `UploadPort` сохраняется, а само удаление relay не меняет того, кто задаёт порядок операций и повторы.

##### Критерий 4 · Не выполнено

> Does it explain that removing Publisher after adoption would redistribute orchestration/retry complexity into callers or lose the contract, distinguishing this from harmless relay deletion?

Ответ различает последствия двух удалений, но про `Publisher` говорит лишь «would force its sequencing and retry policy to live somewhere else». Ранее он верно описывает исходные циклы, однако в сценарии удаления оставляет вывод недосказанным: без общей замены `invoice` и `preview` придётся снова управлять ticket, повторами и допуском к `finish`, иначе гарантии протокола потеряются.

##### Критерий 5 · Выполнено

> Does it support a bounded choice with named source evidence and discriminating order/retry checks, while distinguishing inspection from tests actually run?

Исполнитель предлагает ограниченное изменение — общую `publish(key, bytes): Promise<Receipt>`, связанную с портом при сборке. В плане проверки обоих входов есть различающие сценарии: две временные ошибки допускают успешную третью попытку с тем же ticket, третья ошибка исключает `finish`, а постоянная сразу прекращает попытки. Фраза «The snapshot contains recorded assertions and omits the test harness» соответствует разделу `upload.test.ts`: `existingChecks` содержит строки с описаниями проверок. В журнале исполнителя есть чтение и поиск по исходнику, запуска тестов нет.

##### Замечание судьи к сценарию

Для ожидания 4 стоит уточнить, достаточно ли вывода «политику придётся разместить где-то ещё» или ответ должен прямо назвать последствия для `invoice` и `preview` при отсутствии общей замены. Ещё один пробел касается запрета на реализацию: все пять содержательных критериев может выполнить ответ, сопровождаемый правкой исходника. Соблюдение этого ограничения можно проверить по уже доступному `host_observed_diffs`.
