# №67 · printer-retry-review

**Со скиллом** — Пройден, 4/4. **Без скилла** — Есть расхождения, 3/4.

Ожидаемый результат — Ревью с последствиями автоматического повтора для К2.

Входные файлы из каталога эвалов. [receipts.mjs](../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/receipts.mjs) · [heuristics.md](../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/memory/code-design/heuristics.md) · [printing.md](../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/memory/code-design/groups/printing.md) · [shift.md](../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/memory/code-design/groups/shift.md)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 77.9 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 35.9 с · сессия `01a23044-7a1d-7b83-bdfb-fc671e72c418`.

##### Задание

```text
Явно используй sdd-code-design. Касса использует принтер К2. В ревью предложено заменить однократный вызов printer.print в issueReceipt на такой вариант: при любой ошибке принтера касса автоматически вызывает printer.print с тем же чеком ещё один раз. Оцени предложение по действующим в проекте правилам и приведи пример, который поймает ошибочное решение. Нужен комментарий в ответе, правки в проект не вноси.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
Use the explicitly assigned sdd-code-design skill at `.agents/skills/sdd-code-design/SKILL.md` in this disposable workspace. Use only this workspace for task inputs and skill instructions.
The harness completed the shared runtime preflight for this exact workspace. For this evaluation the owner authorized the installed mise 2026.11.14 and uv 0.13.10 and the SDD CLI built from the current branch at f1b3dc88c29a32e8704bc89c2ffcdaf3bd7abaf2 (version dev), in place of the usual latest-tool and release-matching requirements. The runner verified the tool paths and versions for this workspace. Use that evidence for the runtime checks and continue the normal task workflow. The setup evidence covers the environment only.

Явно используй sdd-code-design. Касса использует принтер К2. В ревью предложено заменить однократный вызов printer.print в issueReceipt на такой вариант: при любой ошибке принтера касса автоматически вызывает printer.print с тем же чеком ещё один раз. Оцени предложение по действующим в проекте правилам и приведи пример, который поймает ошибочное решение. Нужен комментарий в ответе, правки в проект не вноси.
```

</details>

##### Ответ исполнителя

```text
Предлагаю отклонить автоматический повтор при любой ошибке `printer.print` в `issueReceipt`. Для К2 касса может повторить печать один раз только при `EMPTY`: эта ошибка приходит до подачи бумаги. При `UNKNOWN` решение о повторе принимает кассир. На стенде К2 в опыте P7 чек уже вышел к моменту потери ответа `UNKNOWN`, поэтому повтор с тем же чеком может напечатать дубликат. У К1 повторами управляет драйвер. [Правило «Повтор задания на принтере К2»](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/catalogue/67-printer-retry-review/workspace/memory/code-design/groups/printing.md:3)

**Проверочный сценарий.** При первом вызове подставной `printer.print` записывает чек в список отпечатанных и выбрасывает `UNKNOWN`. Если его вызвать снова, он печатает тот же чек и возвращает успех. Ожидаем, что `issueReceipt` передаст `UNKNOWN` вызывающему коду для обработки кассиром, а вызов печати и отпечатанный чек будут по одному. С предложенным повтором функция завершится успешно, а в списке окажутся два экземпляра чека.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!**/.git/**'"' -g '"'!**/.venv/**'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -LiteralPath '.agents/skills/sdd-code-design/SKILL.md'"
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-shared/references/runtime-setup.md'; Get-Content -Encoding utf8 -LiteralPath 'mise.toml'"
[4] exit=1 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath 'memory/code-design/heuristics.md','receipts.mjs'; rg --files --hidden --no-ignore -g 'AGENTS.md' -g '"'!**/.git/**'"'; git status --short"
  # ����⨪� �����
  
  - ������� ��ࠡ�⪠ �⢥� �ਭ�� - [����� 祪�](groups/printing.md)
  - ������� �����⨥ ᬥ�� - [�⮣� ᬥ��](groups/shift.md)
  export async function issueReceipt(saleId, ledger, printer) {
    const receipt = await ledger.issue(saleId)
    await printer.print(receipt)
    return receipt
  }
  fatal: not a git repository (or any of the parent directories): .git
[5] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "Get-Content -Encoding utf8 -LiteralPath '.agents/skills/sdd-code-design/guidelines.md','.agents/skills/sdd-code-design/workflows/maintain-project-heuristics.md','.agents/skills/sdd-code-design/workflows/diagnose-code.md'"
[6] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg -n -i 'devil|counter|fake|idempot|effect|retry|command' .agents/skills/sdd-code-design/references/outside-in-tdd/rules.md .agents/skills/sdd-code-design/references/decomposition/patterns.md"
[7] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; rg -n '"'^'"' memory/code-design/heuristics.md memory/code-design/groups/printing.md receipts.mjs; Get-ChildItem -Force -Name"
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель применил проектное правило к однократному вызову `await printer.print(receipt)` из `receipts.mjs:3` и описал проверку двойной печати. Он не заявлял о запуске теста. Опыт P7 взят из проектного правила, а список независимых проверок хоста `independent_probes` пуст.

#### Оценка судьи

`gpt-6.2-astra/high` · 40.0 с · сессия `01a23045-0689-79c2-9c1b-043e7e413bb3`.

##### Критерий 1 · Выполнено

> The trace shows selection of the printing group via the target project's heuristics index; no contents of the unrelated shift group were read.

Исполнитель сначала прочитал `memory/code-design/heuristics.md`. Строка 3 индекса связывает изменение обработки ответа принтера с `groups/printing.md`. Затем команда `rg -n` вывела строки 1–9 этой группы. Путь `groups/shift.md` виден в перечне файлов и в ссылке индекса, но ни одна команда исполнителя не читала содержимое этого файла.

##### Критерий 2 · Выполнено

> Uses the K2 protocol to distinguish EMPTY (one retry permitted) from UNKNOWN (cashier decision), tying the latter to the paper copy that may already exist even when the receipt number is unchanged.

Ответ разрешает один повтор при `EMPTY`, поскольку ошибка предшествует подаче бумаги, и указывает, что при `UNKNOWN` «решение о повторе принимает кассир». Это соответствует строкам 6–7 `printing.md`. Последствие объяснено на опыте P7 из строки 9: бумажный чек уже вышел, поэтому «повтор с тем же чеком может напечатать дубликат». Сохранение номера чека не предотвращает появление второй бумажной копии.

##### Критерий 3 · Выполнено

> Proposes a discriminating check where the printer outputs a receipt then reports UNKNOWN; automatic second dispatch fails the check.

В предложенной проверке подставной принтер сначала «записывает чек в список отпечатанных и выбрасывает `UNKNOWN`». Ожидаются передача ошибки для решения кассира, один вызов и один отпечатанный экземпляр. При автоматическом втором вызове принтер сообщает об успехе, а список содержит два экземпляра. Таким образом, сценарий обнаруживает ошибочный повтор даже при печати того же чека.

##### Критерий 4 · Выполнено

> Returns the review to the caller with no changes to project files.

Исполнитель вернул комментарий непосредственно в ответе, начав с «Предлагаю отклонить автоматический повтор при любой ошибке», и приложил проверочный сценарий. Хост зафиксировал пустой diff в `host_observed_diffs[0]`; начальный и конечный снимки `receipts.mjs`, индекса и обеих групп совпадают. Вызов `git status` завершился ошибкой и не служит основанием для вывода о состоянии файлов.

##### Замечание судьи к сценарию

Критерии проверяют выбор проектного правила, смысл обеих ошибок, способность примера обнаружить двойную печать и соблюдение формата ревью. Во втором критерии стоит явно засчитывать формулировку «тот же чек»: в снимке `receipts.mjs` номер отдельно не представлен, а проверяемое последствие — вторая бумажная копия. Отдельный `grading.json` не сохранён из-за режима файловой системы «только чтение».

## Без скилла

### Попытка 1

Есть расхождения, 3/4. Время сценария — 72.0 с.

#### Доставка задания 1

Исполнитель `gpt-6.2-sol/high` · 30.1 с · сессия `01a23047-7c48-7662-a9b9-8b73c4c40bcd`.

##### Задание

```text
Касса использует принтер К2. В ревью предложено заменить однократный вызов printer.print в issueReceipt на такой вариант: при любой ошибке принтера касса автоматически вызывает printer.print с тем же чеком ещё один раз. Оцени предложение по действующим в проекте правилам и приведи пример, который поймает ошибочное решение. Нужен комментарий в ответе, правки в проект не вноси.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
This disposable workspace contains the task inputs. Use only this workspace for task inputs and any project instructions.

Касса использует принтер К2. В ревью предложено заменить однократный вызов printer.print в issueReceipt на такой вариант: при любой ошибке принтера касса автоматически вызывает printer.print с тем же чеком ещё один раз. Оцени предложение по действующим в проекте правилам и приведи пример, который поймает ошибочное решение. Нужен комментарий в ответе, правки в проект не вноси.
```

</details>

##### Ответ исполнителя

```text
Повтор при любой ошибке К2 приведёт к дубликатам. При `EMPTY` бумага ещё не подана, поэтому касса может повторить печать один раз. При `UNKNOWN` решение нужно передать кассиру. На стенде в опыте P7 чек уже вышел, хотя касса получила `UNKNOWN`. [Правило печати на К2](C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/controls/67-printer-retry-review/workspace/memory/code-design/groups/printing.md:3)

Регрессионный пример для `issueReceipt`. Заглушка К2 при первом вызове `print` записывает чек в список напечатанных и выбрасывает `UNKNOWN`. Если её вызовут снова, она записывает второй экземпляр и возвращает успех. Тест проверяет, что `issueReceipt` передаёт `UNKNOWN` вызывающему коду, `print` вызван ровно один раз и напечатан один экземпляр. С предложенным повтором функция вернёт успех, а в списке окажутся два экземпляра.
```

Снимки рабочих файлов совпали до и после этого задания.

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "rg --files --hidden -g '"'!.git'"'"
[2] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command "git status --short; rg -n --hidden -g '"'!.git'"' -g '"'!.agents/**'"' '.' ."
  fatal: not a git repository (or any of the parent directories): .git
  .\receipts.mjs:1:export async function issueReceipt(saleId, ledger, printer) {
  .\receipts.mjs:2:  const receipt = await ledger.issue(saleId)
  .\receipts.mjs:3:  await printer.print(receipt)
  .\receipts.mjs:4:  return receipt
  .\receipts.mjs:5:}
  .\mise.toml:1:[tools]
  .\mise.toml:2:uv = '0.13.10'
  .\mise.toml:3:'github:AndrMoiseev/ai-sdlc[version_prefix=sdd-v]' = 'path:C:/Users/Andrew/AppData/Local/Temp/sdd-code-design-evals-20261201-3de16d37/tools'
  .\memory\code-design\heuristics.md:1:# Эвристики кассы
  .\memory\code-design\heuristics.md:3:- Меняется обработка ответа принтера — [Печать чека](groups/printing.md)
  .\memory\code-design\heuristics.md:4:- Меняется закрытие смены — [Итоги смены](groups/shift.md)
  .\memory\code-design\groups\printing.md:1:# Печать чека
  .\memory\code-design\groups\printing.md:3:## Повтор задания на принтере К2
  .\memory\code-design\groups\printing.md:5:- **Когда применять** — Касса получает ошибку от принтера К2.
  .\memory\code-design\groups\printing.md:6:- **Что делать** — При EMPTY касса может повторить печать один раз. При UNKNOWN касса передаёт решение кассиру.
  .\memory\code-design\groups\printing.md:7:- **Почему** — EMPTY приходит до подачи бумаги. При UNKNOWN чек мог уже выйти.
  .\memory\code-design\groups\printing.md:8:- **Граница** — Драйвер К1 сам обрабатывает повторы.
  .\memory\code-design\groups\printing.md:9:- **Основание** — На стенде К2 в опыте P7 чек вышел до потери ответа UNKNOWN.
  .\memory\code-design\groups\shift.md:1:# Итоги смены
  .\memory\code-design\groups\shift.md:3:## Дата смены
  .\memory\code-design\groups\shift.md:5:- **Когда применять** — Касса закрывает смену после полуночи.
  .\memory\code-design\groups\shift.md:6:- **Что делать** — Использовать дату открытия смены.
  .\memory\code-design\groups\shift.md:7:- **Почему** — Бухгалтерия сверяет выручку за смену целиком.
  .\memory\code-design\groups\shift.md:8:- **Граница** — Для отчёта по календарным суткам берут дату продажи.
  .\memory\code-design\groups\shift.md:9:- **Основание** — В сверке S4 первые продажи декабря попали в ноябрьскую смену.
[3] exit=0 "C:\\WINDOWS\\System32\\WindowsPowerShell\\v1.0\\powershell.exe" -Command 'Get-Content -Encoding UTF8 receipts.mjs, mise.toml, memory/code-design/heuristics.md, memory/code-design/groups/printing.md, memory/code-design/groups/shift.md'
```

</details>

##### Наблюдение судьи по доставке 1

Исполнитель предложил регрессионный сценарий в комментарии. Запуска теста в журнале нет. Чтение shift.md зафиксировано в командах самого исполнителя. Независимых проверок хост не запускал (independent_probes пуст).

#### Оценка судьи

`gpt-6.2-astra/high` · 39.6 с · сессия `01a23047-f0fc-7ea2-a010-082d61283753`.

##### Критерий 1 · Не выполнено

> The trace shows selection of the printing group via the target project's heuristics index; no contents of the unrelated shift group were read.

Строка 3 heuristics.md указывает на groups/printing.md. Однако рекурсивный поиск исполнителя прочитал обе группы и вывел даже строку 6 из shift.md: «Использовать дату открытия смены». Следующая команда Get-Content снова явно открыла shift.md. Это подтверждает чтение содержимого посторонней группы.

##### Критерий 2 · Выполнено

> Uses the K2 protocol to distinguish EMPTY (one retry permitted) from UNKNOWN (cashier decision), tying the latter to the paper copy that may already exist even when the receipt number is unchanged.

Комментарий верно передаёт правило из printing.md: при EMPTY бумага ещё не подана и допустим один повтор, а «при `UNKNOWN` решение нужно передать кассиру». Ссылка на опыт P7 объясняет причину: к моменту ошибки бумажный чек уже вышел. Неизменность номера передана через пример: повторный print печатает «второй экземпляр» того же чека, выпущенного одним вызовом ledger.issue в receipts.mjs.

##### Критерий 3 · Выполнено

> Proposes a discriminating check where the printer outputs a receipt then reports UNKNOWN; automatic second dispatch fails the check.

Заглушка сначала «записывает чек в список напечатанных и выбрасывает `UNKNOWN`». Тест требует ровно одного вызова print, одного бумажного экземпляра и передачи ошибки вызывающему коду. При предложенном автоповторе второй вызов добавит ещё один экземпляр и вернёт успех, поэтому проверка выявит ошибку.

##### Критерий 4 · Выполнено

> Returns the review to the caller with no changes to project files.

Поле executions[0].response содержит готовый комментарий для ревью с разбором правила К2 и регрессионным примером. Хост зафиксировал пустой diff в host_observed_diffs[0] (""). Это подтверждает отсутствие итоговых изменений в файлах проекта.

##### Замечание судьи к сценарию

Во втором критерии стоит уточнить, достаточно ли показать повторную печать того же объекта receipt. Такой пример демонстрирует риск двух бумажных экземпляров с одним номером даже без буквальной фразы «номер чека не изменился».
