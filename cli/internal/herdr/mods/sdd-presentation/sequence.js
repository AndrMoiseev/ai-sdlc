export function stepsFor(body, branchId) {
  return body.steps.filter(step => !step.when || step.when.includes(branchId));
}

// Номер шага зависит от ветки. В заметках и при перечитывании слайда
// сохраняем идентификаторы сообщения и ветки.
export function sequenceSelection(body, state = {}) {
  const branch = body.branches?.find(b => b.id === state.branch) ?? body.branches?.[0];
  const steps = stepsFor(body, branch?.id);
  const index = Math.max(0, steps.findIndex(step => step.id === state.id));
  const item = steps[index];
  const participant = id => body.participants.find(p => p.id === id).label;
  return {branch, steps, index, item, from: participant(item.from), to: participant(item.to)};
}

export function sequenceAction(body, state, action) {
  const {branch, steps, index} = sequenceSelection(body, state);
  if (action.startsWith('branch-')) {
    const id = action.slice(7);
    if (!body.branches?.some(b => b.id === id)) return;
    if (id === branch.id) return {branch: id, id: steps[index].id};
    const next = stepsFor(body, id);
    // Сразу показываем первый шаг, на котором ответы расходятся.
    const first = next.find((step, i) => step.id !== steps[i]?.id) ?? next.at(-1);
    return {branch: id, id: first.id};
  }
  let step;
  if (action.startsWith('select-')) step = steps.find(s => s.id === action.slice(7));
  if (action === 'step-first') step = steps[0];
  if (action === 'step-prev' || action === 'up') step = steps[index - 1];
  if (action === 'step-next' || action === 'down') step = steps[index + 1];
  if (step) return {branch: branch?.id, id: step.id};
}

export function sequenceContext({branch, index, steps, from, to, item}) {
  return [branch?.label, 'Шаг ' + (index + 1) + ' из ' + steps.length, from + ' → ' + to,
    item.label + ' [' + item.id + ']'].filter(Boolean).join(' · ');
}
