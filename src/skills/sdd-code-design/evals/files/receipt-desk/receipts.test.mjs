import assert from 'node:assert/strict'
import test from 'node:test'
import { issueReceipt } from './receipts.mjs'

test('issue prints the numbered receipt returned by the ledger', async () => {
  const issued = { saleId: 'sale-7', number: 'R-18' }
  const printed = []
  const ledger = {
    async issue(saleId) {
      assert.equal(saleId, issued.saleId)
      return issued
    },
  }
  const printer = { async print(receipt) { printed.push(receipt) } }

  const result = await issueReceipt('sale-7', ledger, printer)

  assert.deepEqual(result, issued)
  assert.deepEqual(printed, [issued])
})
