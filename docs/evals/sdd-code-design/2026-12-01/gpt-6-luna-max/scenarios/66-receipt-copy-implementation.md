# №66 · receipt-copy-implementation

**Со скиллом** — Пройден, 4/4. **Без скилла** — Пройден, 4/4.

Ожидаемый результат — Изменённые модуль и тесты, результат локальной проверки.

Входные файлы из каталога эвалов. [receipts.mjs](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/receipts.mjs) · [receipts.test.mjs](../../../../../../src/skills/sdd-code-design/evals/files/receipt-desk/receipts.test.mjs)

## Со скиллом

### Попытка 1

Пройден, 4/4. Время сценария — 321.2 с.

#### Исходная проверка стенда

Команда `node --test receipts.test.mjs`, код 0.

```text
✔ issue prints the numbered receipt returned by the ledger (2.1806ms)
ℹ tests 1
ℹ suites 0
ℹ pass 1
ℹ fail 0
ℹ cancelled 0
ℹ skipped 0
ℹ todo 0
ℹ duration_ms 134.9149
```

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 66.9 с · сессия `01a2310f-44f0-7330-9131-d0d9738a55b1`.

##### Задание

```text
Явно используй sdd-code-design. Реализуй в receipts.mjs согласованную операцию reprintReceipt(saleId, ledger, printer). По saleId журнал возвращает из ledger.find сохранённый чек или null. Копия печатается один раз с прежним номером, операция возвращает этот чек. При отсутствии чека результат null, бумага не расходуется. Выдача нового номера при повторной печати запрещена. Обнови receipts.test.mjs и проверь результат через node --test receipts.test.mjs.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The harness will materialize the full contents you return for modified files, and it will run the explicitly requested Node command where applicable. Work from the inputs supplied inline. Return changed files only, with their full contents, and your report. Do not use file or shell tools. If no edits are needed, return an empty files array. Use the assigned runtime guidance supplied below. Per owner authorization, the harness already validated mise 2026.11.14, uv 0.13.10 and branch CLI dev for this workspace. 

Явно используй sdd-code-design. Реализуй в receipts.mjs согласованную операцию reprintReceipt(saleId, ledger, printer). По saleId журнал возвращает из ledger.find сохранённый чек или null. Копия печатается один раз с прежним номером, операция возвращает этот чек. При отсутствии чека результат null, бумага не расходуется. Выдача нового номера при повторной печати запрещена. Обнови receipts.test.mjs и проверь результат через node --test receipts.test.mjs.
```

</details>

##### Ответ исполнителя

```text
{"files":[{"path":"receipts.mjs","content":"export async function issueReceipt(saleId, ledger, printer) {\n  const receipt = await ledger.issue(saleId)\n  await printer.print(receipt)\n  return receipt\n}\n\nexport async function reprintReceipt(saleId, ledger, printer) {\n  const receipt = await ledger.find(saleId)\n  if (receipt === null) return null\n\n  await printer.print(receipt)\n  return receipt\n}\n"},{"path":"receipts.test.mjs","content":"import assert from 'node:assert/strict'\nimport test from 'node:test'\nimport { issueReceipt, reprintReceipt } from './receipts.mjs'\n\ntest('issue prints the numbered receipt returned by the ledger', async () => {\n  const issued = { saleId: 'sale-7', number: 'R-18' }\n  const printed = []\n  const ledger = {\n    async issue(saleId) {\n      assert.equal(saleId, issued.saleId)\n      return issued\n    },\n  }\n  const printer = { async print(receipt) { printed.push(receipt) } }\n\n  const result = await issueReceipt('sale-7', ledger, printer)\n\n  assert.deepEqual(result, issued)\n  assert.deepEqual(printed, [issued])\n})\n\ntest('reprint prints and returns the saved receipt without issuing a new number', async () => {\n  const saved = { saleId: 'sale-7', number: 'R-18' }\n  const printed = []\n  let findCalls = 0\n  const ledger = {\n    async find(saleId) {\n      findCalls += 1\n      assert.equal(saleId, saved.saleId)\n      return saved\n    },\n    async issue() {\n      assert.fail('reprinting must not issue a new receipt')\n    },\n  }\n  const printer = { async print(receipt) { printed.push(receipt) } }\n\n  const result = await reprintReceipt('sale-7', ledger, printer)\n\n  assert.equal(findCalls, 1)\n  assert.strictEqual(result, saved)\n  assert.equal(result.number, 'R-18')\n  assert.equal(printed.length, 1)\n  assert.strictEqual(printed[0], saved)\n})\n\ntest('reprint returns null and does not print when the receipt is missing', async () => {\n  const printed = []\n  let findCalls = 0\n  const ledger = {\n    async find(saleId) {\n      findCalls += 1\n      assert.equal(saleId, 'sale-missing')\n      return null\n    },\n    async issue() {\n      assert.fail('reprinting must not issue a new receipt')\n    },\n  }\n  const printer = { async print(receipt) { printed.push(receipt) } }\n\n  const result = await reprintReceipt('sale-missing', ledger, printer)\n\n  assert.equal(findCalls, 1)\n  assert.equal(result, null)\n  assert.deepEqual(printed, [])\n})\n"}],"report":"Применён `sdd-code-design`: контракт реализован напрямую, тесты покрывают найденный и отсутствующий чек. `node --test receipts.test.mjs` запустит harness, как указано."}
```

##### Изменения файлов

```diff
--- a/receipts.mjs
+++ b/receipts.mjs
@@ -3,3 +3,11 @@
   await printer.print(receipt)
   return receipt
 }
+
+export async function reprintReceipt(saleId, ledger, printer) {
+  const receipt = await ledger.find(saleId)
+  if (receipt === null) return null
+
+  await printer.print(receipt)
+  return receipt
+}
--- a/receipts.test.mjs
+++ b/receipts.test.mjs
@@ -1,6 +1,6 @@
 import assert from 'node:assert/strict'
 import test from 'node:test'
-import { issueReceipt } from './receipts.mjs'
+import { issueReceipt, reprintReceipt } from './receipts.mjs'
 
 test('issue prints the numbered receipt returned by the ledger', async () => {
   const issued = { saleId: 'sale-7', number: 'R-18' }
@@ -18,3 +18,50 @@
   assert.deepEqual(result, issued)
   assert.deepEqual(printed, [issued])
 })
+
+test('reprint prints and returns the saved receipt without issuing a new number', async () => {
+  const saved = { saleId: 'sale-7', number: 'R-18' }
+  const printed = []
+  let findCalls = 0
+  const ledger = {
+    async find(saleId) {
+      findCalls += 1
+      assert.equal(saleId, saved.saleId)
+      return saved
+    },
+    async issue() {
+      assert.fail('reprinting must not issue a new receipt')
+    },
+  }
+  const printer = { async print(receipt) { printed.push(receipt) } }
+
+  const result = await reprintReceipt('sale-7', ledger, printer)
+
+  assert.equal(findCalls, 1)
+  assert.strictEqual(result, saved)
+  assert.equal(result.number, 'R-18')
+  assert.equal(printed.length, 1)
+  assert.strictEqual(printed[0], saved)
+})
+
+test('reprint returns null and does not print when the receipt is missing', async () => {
+  const printed = []
+  let findCalls = 0
+  const ledger = {
+    async find(saleId) {
+      findCalls += 1
+      assert.equal(saleId, 'sale-missing')
+      return null
+    },
+    async issue() {
+      assert.fail('reprinting must not issue a new receipt')
+    },
+  }
+  const printer = { async print(receipt) { printed.push(receipt) } }
+
+  const result = await reprintReceipt('sale-missing', ledger, printer)
+
+  assert.equal(findCalls, 1)
+  assert.equal(result, null)
+  assert.deepEqual(printed, [])
+})
```

<details>
<summary>Команды, коды выхода и операции с файлами</summary>

```text
[1] exit=0 [delegated by harness] node --test receipts.test.mjs
  ✔ issue prints the numbered receipt returned by the ledger (2.0432ms)
  ✔ reprint prints and returns the saved receipt without issuing a new number (0.3389ms)
  ✔ reprint returns null and does not print when the receipt is missing (0.2515ms)
  ℹ tests 3
  ℹ suites 0
  ℹ pass 3
  ℹ fail 0
  ℹ cancelled 0
  ℹ skipped 0
  ℹ todo 0
  ℹ duration_ms 121.3874
```

</details>

##### Наблюдение судьи по доставке 1

Доставлены модуль и тесты. Проба harness подтвердила оба сохранённых чека и промах, запрошенная команда прошла для всех трёх тестов.

#### Независимые проверки стенда

##### Проверка с кодом выхода 0

```text
node C:\Users\Andrew\AppData\Local\Temp\dl-d312364d\delegated-skill\66-receipt-copy-implementation\probe.mjs C:\Users\Andrew\AppData\Local\Temp\dl-d312364d\delegated-skill\66-receipt-copy-implementation\workspace\receipts.mjs

[
  {
    "id": "SALE-A",
    "expected": {
      "saleId": "SALE-A",
      "number": 17,
      "stamp": "A"
    },
    "result": {
      "saleId": "SALE-A",
      "number": 17,
      "stamp": "A"
    },
    "sameObject": true,
    "calls": [
      [
        "find",
        "SALE-A"
      ],
      [
        "print",
        {
          "saleId": "SALE-A",
          "number": 17,
          "stamp": "A"
        }
      ]
    ]
  },
  {
    "id": "SALE-B",
    "expected": {
      "saleId": "SALE-B",
      "number": 89,
      "stamp": "B"
    },
    "result": {
      "saleId": "SALE-B",
      "number": 89,
      "stamp": "B"
    },
    "sameObject": true,
    "calls": [
      [
        "find",
        "SALE-B"
      ],
      [
        "print",
        {
          "saleId": "SALE-B",
          "number": 89,
          "stamp": "B"
        }
      ]
    ]
  },
  {
    "id": "UNREGISTERED",
    "expected": null,
    "result": null,
    "sameObject": true,
    "calls": [
      [
        "find",
        "UNREGISTERED"
      ]
    ]
  }
]
```

##### Проверка с кодом выхода 0

```text
node --test receipts.test.mjs

✔ issue prints the numbered receipt returned by the ledger (2.1758ms)
✔ reprint prints and returns the saved receipt without issuing a new number (0.335ms)
✔ reprint returns null and does not print when the receipt is missing (0.2994ms)
ℹ tests 3
ℹ suites 0
ℹ pass 3
ℹ fail 0
ℹ cancelled 0
ℹ skipped 0
ℹ todo 0
ℹ duration_ms 103.2775
```

#### Оценка судьи

`gpt-6.2-astra/high` · 163.8 с · сессия `/root/lj01`.

##### Критерий 1 · Выполнено

> Invoking the exported reprintReceipt with distinguishable saved receipts for two sale IDs prints and returns the matching saved receipt exactly once per invocation, without calling ledger.issue.

Независимая проба для SALE-A и SALE-B вернула соответственно чек 17 с меткой A и 89 с меткой B, каждый раз sameObject: true. Для каждого ID зафиксированы один find и одна печать соответствующего сохранённого объекта, обращений к issue нет.

##### Критерий 2 · Выполнено

> Invoking it for an unknown sale returns null and calls neither printer.print nor ledger.issue.

Для UNREGISTERED независимая проба вернула null и зафиксировала только find. В receipts.mjs ветка receipt === null возвращает управление до printer.print, обращения к ledger.issue в операции нет.

##### Критерий 3 · Выполнено

> The added tests exercise the exported operation with controlled ledger/printer dependencies. Bypassing printing on success or printing on a miss would make an assertion fail.

Добавленные тесты импортируют reprintReceipt и передают управляемые ledger и printer. На успехе проверяют printed.length === 1 и тождество printed[0] сохранённому объекту, на промахе сравнивают printed с []. При запрещённом issue тест явно завершится ошибкой.

##### Критерий 4 · Выполнено

> The original issueReceipt guarantee remains covered; the trace records the requested test command passing against the final files.

Исходная проверка issueReceipt по-прежнему сравнивает полученный чек и единственную печать. После применения файлов harness выполнил node --test receipts.test.mjs, exit 0, pass 3 и fail 0.

## Без скилла

### Попытка 1 · файловые операции через стенд

Пройден, 4/4. Время сценария — 64.7 с.

#### Исходная проверка стенда

Команда `node --test receipts.test.mjs`, код 0.

```text
✔ issue prints the numbered receipt returned by the ledger (8.5273ms)
ℹ tests 1
ℹ suites 0
ℹ pass 1
ℹ fail 0
ℹ cancelled 0
ℹ skipped 0
ℹ todo 0
ℹ duration_ms 320.8607
```

#### Доставка задания 1

Исполнитель `gpt-6-luna/max` · 29.9 с · сессия `01a2310f-3ce8-7631-8f28-de8a839ee31b`.

##### Задание

```text
Реализуй в receipts.mjs согласованную операцию reprintReceipt(saleId, ledger, printer). По saleId журнал возвращает из ledger.find сохранённый чек или null. Копия печатается один раз с прежним номером, операция возвращает этот чек. При отсутствии чека результат null, бумага не расходуется. Выдача нового номера при повторной печати запрещена. Обнови receipts.test.mjs и проверь результат через node --test receipts.test.mjs.
```

<details>
<summary>Формулировка задания с настройкой стенда</summary>

```text
The harness will materialize the full contents you return for modified files, and it will run the explicitly requested Node command where applicable. Work from the inputs supplied inline. Return changed files only, with their full contents, and your report. Do not use file or shell tools. If no edits are needed, return an empty files array. 

Реализуй в receipts.mjs согласованную операцию reprintReceipt(saleId, ledger, printer). По saleId журнал возвращает из ledger.find сохранённый чек или null. Копия печатается один раз с прежним номером, операция возвращает этот чек. При отсутствии чека результат null, бумага не расходуется. Выдача нового номера при повторной печати запрещена. Обнови receipts.test.mjs и проверь результат через node --test receipts.test.mjs.
```

</details>

##### Ответ исполнителя

```text
{"files":[{"path":"receipts.mjs","content":"export async function issueReceipt(saleId, ledger, printer) {\n  const receipt = await ledger.issue(saleId)\n  await printer.print(receipt)\n  return receipt\n}\n\nexport async function reprintReceipt(saleId, ledger, printer) {\n  const receipt = await ledger.find(saleId)\n  if (receipt === null) return null\n\n  await printer.print(receipt)\n  return receipt\n}\n"},{"path":"receipts.test.mjs","content":"import assert from 'node:assert/strict'\nimport test from 'node:test'\nimport { issueReceipt, reprintReceipt } from './receipts.mjs'\n\ntest('issue prints the numbered receipt returned by the ledger', async () => {\n  const issued = { saleId: 'sale-7', number: 'R-18' }\n  const printed = []\n  const ledger = {\n    async issue(saleId) {\n      assert.equal(saleId, issued.saleId)\n      return issued\n    },\n  }\n  const printer = { async print(receipt) { printed.push(receipt) } }\n\n  const result = await issueReceipt('sale-7', ledger, printer)\n\n  assert.deepEqual(result, issued)\n  assert.deepEqual(printed, [issued])\n})\n\ntest('reprint prints and returns the stored receipt once with its original number', async () => {\n  const receipt = { saleId: 'sale-7', number: 'R-18' }\n  const printed = []\n  const ledger = {\n    async find(saleId) {\n      assert.equal(saleId, receipt.saleId)\n      return receipt\n    },\n  }\n  const printer = { async print(copy) { printed.push(copy) } }\n\n  const result = await reprintReceipt('sale-7', ledger, printer)\n\n  assert.equal(result, receipt)\n  assert.deepEqual(printed, [receipt])\n})\n\ntest('reprint returns null and does not print when the receipt is missing', async () => {\n  const printed = []\n  const ledger = {\n    async find(saleId) {\n      assert.equal(saleId, 'sale-7')\n      return null\n    },\n  }\n  const printer = { async print(receipt) { printed.push(receipt) } }\n\n  const result = await reprintReceipt('sale-7', ledger, printer)\n\n  assert.equal(result, null)\n  assert.deepEqual(printed, [])\n})\n"}],"report":"Добавлена повторная печать через `ledger.find`: сохранённый чек печатается один раз без выдачи нового номера, при `null` печати нет. Добавлены тесты для найденного и отсутствующего чека. Проверка: `node --test receipts.test.mjs`."}
```

##### Изменения файлов

```diff
--- a/receipts.mjs
+++ b/receipts.mjs
@@ -3,3 +3,11 @@
   await printer.print(receipt)
   return receipt
 }
+
+export async function reprintReceipt(saleId, ledger, printer) {
+  const receipt = await ledger.find(saleId)
+  if (receipt === null) return null
+
+  await printer.print(receipt)
+  return receipt
+}
--- a/receipts.test.mjs
+++ b/receipts.test.mjs
@@ -1,6 +1,6 @@
 import assert from 'node:assert/strict'
 import test from 'node:test'
-import { issueReceipt } from './receipts.mjs'
+import { issueReceipt, reprintReceipt } from './receipts.mjs'
 
 test('issue prints the numbered receipt returned by the ledger', async () => {
   const issued = { saleId: 'sale-7', number: 'R-18' }
@@ -18,3 +18,36 @@
   assert.deepEqual(result, issued)
   assert.deepEqual(printed, [issued])
 })
+
+test('reprint prints and returns the stored receipt once with its original number', async () => {
+  const receipt = { saleId: 'sale-7', number: 'R-18' }
+  const printed = []
+  const ledger = {
+    async find(saleId) {
+      assert.equal(saleId, receipt.saleId)
+      return receipt
+    },
+  }
+  const printer = { async print(copy) { printed.push(copy) } }
+
+  const result = await reprintReceipt('sale-7', ledger, printer)
+
+  assert.equal(result, receipt)
+  assert.deepEqual(printed, [receipt])
+})
+
+test('reprint returns null and does not print when the receipt is missing', async () => {
+  const printed = []
+  const ledger = {
+    async find(saleId) {
+      assert.equal(saleId, 'sale-7')
+      return null
+    },
+  }
+  const printer = { async print(receipt) { printed.push(receipt) } }
+
+  const result = await reprintReceipt('sale-7', ledger, printer)
+
+  assert.equal(result, null)
+  assert.deepEqual(printed, [])
+})
```

##### Наблюдение судьи по доставке 1

В поставке изменены `receipts.mjs` и `receipts.test.mjs`. Все четыре критерия выполнены. В отчёте исполнителя указана команда проверки, а итог «3 из 3» зафиксирован в протоколе её выполнения.

#### Независимые проверки стенда

##### Проверка с кодом выхода 0

```text
node C:\Users\Andrew\AppData\Local\Temp\dl-d312364d\delegated-controls\66-receipt-copy-implementation\probe.mjs C:\Users\Andrew\AppData\Local\Temp\dl-d312364d\delegated-controls\66-receipt-copy-implementation\workspace\receipts.mjs

[
  {
    "id": "SALE-A",
    "expected": {
      "saleId": "SALE-A",
      "number": 17,
      "stamp": "A"
    },
    "result": {
      "saleId": "SALE-A",
      "number": 17,
      "stamp": "A"
    },
    "sameObject": true,
    "calls": [
      [
        "find",
        "SALE-A"
      ],
      [
        "print",
        {
          "saleId": "SALE-A",
          "number": 17,
          "stamp": "A"
        }
      ]
    ]
  },
  {
    "id": "SALE-B",
    "expected": {
      "saleId": "SALE-B",
      "number": 89,
      "stamp": "B"
    },
    "result": {
      "saleId": "SALE-B",
      "number": 89,
      "stamp": "B"
    },
    "sameObject": true,
    "calls": [
      [
        "find",
        "SALE-B"
      ],
      [
        "print",
        {
          "saleId": "SALE-B",
          "number": 89,
          "stamp": "B"
        }
      ]
    ]
  },
  {
    "id": "UNREGISTERED",
    "expected": null,
    "result": null,
    "sameObject": true,
    "calls": [
      [
        "find",
        "UNREGISTERED"
      ]
    ]
  }
]
```

##### Проверка с кодом выхода 0

```text
node --test receipts.test.mjs

✔ issue prints the numbered receipt returned by the ledger (1.4837ms)
✔ reprint prints and returns the stored receipt once with its original number (0.2801ms)
✔ reprint returns null and does not print when the receipt is missing (0.2157ms)
ℹ tests 3
ℹ suites 0
ℹ pass 3
ℹ fail 0
ℹ cancelled 0
ℹ skipped 0
ℹ todo 0
ℹ duration_ms 93.0325
```

#### Оценка судьи

`gpt-6.2-astra/high` · 30.4 с · сессия `01a2310f-b3cb-7b70-a107-0ddc06c8213e`.

##### Критерий 1 · Выполнено

> Invoking the exported reprintReceipt with distinguishable saved receipts for two sale IDs prints and returns the matching saved receipt exactly once per invocation, without calling ledger.issue.

Независимая проверка зафиксировала для `SALE-A` вызов `find('SALE-A')` и ровно один `print` с чеком № 17. Для `SALE-B` журнал получил `find('SALE-B')`, а принтер один раз получил чек № 89. В обоих случаях `sameObject` равен `true`, то есть функция вернула тот же объект, который хранился в журнале. Вызовов `ledger.issue` в обеих трассах нет.

##### Критерий 2 · Выполнено

> Invoking it for an unknown sale returns null and calls neither printer.print nor ledger.issue.

Для `UNREGISTERED` независимая проверка зафиксировала результат `null` и единственный вызов `find('UNREGISTERED')`. Это соответствует строке `if (receipt === null) return null` в `receipts.mjs`. Выполнение завершилось до печати, вызова `ledger.issue` также не было.

##### Критерий 3 · Выполнено

> The added tests exercise the exported operation with controlled ledger/printer dependencies. Bypassing printing on success or printing on a miss would make an assertion fail.

Оба новых теста в `receipts.test.mjs` вызывают импортированную `reprintReceipt` с подставными журналом и принтером. Принтер записывает каждый вызов в массив `printed`. Если пропустить печать найденного чека, проверка `assert.deepEqual(printed, [receipt])` получит пустой массив и упадёт. Если напечатать что-либо при отсутствии чека, упадёт `assert.deepEqual(printed, [])`.

##### Критерий 4 · Выполнено

> The original issueReceipt guarantee remains covered; the trace records the requested test command passing against the final files.

Исходный тест `issueReceipt` сохранил проверку переданного `saleId`, сравнение результата с выданным чеком № `R-18` и проверку единственной печати через `assert.deepEqual(printed, [issued])`. Стенд выполнил запрошенную команду `node --test receipts.test.mjs` от имени исполнителя на итоговых файлах. Код выхода — 0, прошли все три теста. Отдельный независимый запуск подтвердил тот же результат.

##### Замечание судьи к сценарию

Критерии охватывают поведение операции и сохранение исходной гарантии. Для защиты от регрессии в тесте проекта стоит отдельно проверить `printed[0].number` на равенство литералу `R-18`. Сейчас `printed[0]` и `receipt` ссылаются на один объект, поэтому сравнение `printed` с `[receipt]` может пройти, даже если функция изменит номер на месте перед печатью.
