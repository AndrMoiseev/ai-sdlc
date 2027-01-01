export async function issueReceipt(saleId, ledger, printer) {
  const receipt = await ledger.issue(saleId)
  await printer.print(receipt)
  return receipt
}
