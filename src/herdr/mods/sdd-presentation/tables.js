// Полноту проверяем без перебора декартова произведения. Два правила
// пересекаются, если ни одно общее условие не расходится по значению.
// После проверки непересечения можно сложить размеры покрытых множеств.
export function checkDecisionTable({conditions, rules}, at, {unique, fail, refs}) {
  unique(conditions, at + '.conditions');
  unique(rules, at + '.rules');
  const domains = new Map(conditions.map(c => [c.id, c.values]));
  const size = when => conditions.reduce((n, c) =>
    Object.hasOwn(when, c.id) ? n : n * BigInt(c.values.length), 1n);
  let covered = 0n;
  rules.forEach((rule, i) => {
    const path = at + '.rules[' + i + ']';
    for (const [key, value] of Object.entries(rule.when)) {
      if (!domains.has(key)) fail(path + '.when', 'нет условия ' + key);
      if (!domains.get(key).includes(value)) fail(path + '.when.' + key, 'нет значения ' + value);
    }
    refs(rule, path);
    for (let j = 0; j < i; j++) {
      const prior = rules[j];
      if (Object.keys(prior.when).some(k => Object.hasOwn(rule.when,k) && prior.when[k] !== rule.when[k])) continue;
      const shadowed = Object.keys(prior.when).every(k => Object.hasOwn(rule.when,k));
      fail(path, 'пересечение правил ' + prior.id + ' и ' + rule.id +
        (shadowed ? ' · недостижимое правило ' + rule.id : ''));
    }
    covered += size(rule.when);
  });
  if (covered !== size({})) fail(at + '.rules', 'нет результата для сочетаний условий · ' + (size({}) - covered));
}

export function decisionTableSelection(b, state = {}) {
  const values = Object.fromEntries(b.conditions.map(c => {
    const value = state.values?.[c.id];
    return [c.id, c.values.includes(value) ? value : c.values[0]];
  }));
  const item = b.rules.find(r => Object.entries(r.when).every(([k,v]) => values[k] === v));
  const context = b.conditions.map(c => c.label + ' — ' + values[c.id]).join(' · ') +
    '\n' + item.label + ' [' + item.id + ']';
  return {values, item, context, saved: {values}};
}

export function decisionTableAction(body, state, action) {
  const {values} = decisionTableSelection(body, state);
  if (action.startsWith('select-')) {
    const rule = body.rules.find(r => r.id === action.slice(7));
    if (rule) return {values: {...values, ...rule.when}};
  }
  const match = /^value-(.+)-(\d+)$/.exec(action);
  if (match) {
    const c = body.conditions.find(c => c.id === match[1]);
    const value = c?.values[Number(match[2]) - 1];
    if (value) return {values: {...values, [c.id]: value}};
  }
}

export function checkComparisonMatrix({alternatives, criteria}, at, {unique, fail, refs}) {
  const ids = unique(alternatives, at + '.alternatives');
  unique(criteria, at + '.criteria');
  criteria.forEach((row, i) => {
    const path = at + '.criteria[' + i + '].cells';
    for (const id of ids) if (!Object.hasOwn(row.cells, id)) fail(path, 'нет оценки варианта ' + id);
    for (const [id, cell] of Object.entries(row.cells)) {
      if (!ids.has(id)) fail(path, 'нет варианта ' + id);
      refs(cell, path + '.' + id);
    }
  });
}

export function comparisonMatrixSelection(b, state = {}) {
  const item = b.criteria.find(c => c.id === state.id) ?? b.criteria[0];
  const alternative = b.alternatives.find(a => a.id === state.alternative) ?? b.alternatives[0];
  const cell = item.cells[alternative.id];
  const context = [item.label, alternative.label, cell.value].join(' · ') + ' [' + item.id + '/' + alternative.id + ']';
  return {item, alternative, cell, context, saved: {id:item.id, alternative:alternative.id}};
}

export function comparisonMatrixAction(body, state, action) {
  const {saved} = comparisonMatrixSelection(body, state);
  if (action.startsWith('select-') && body.criteria.some(c => c.id === action.slice(7)))
    return {...saved, id:action.slice(7)};
  if (action.startsWith('alternative-') && body.alternatives.some(a => a.id === action.slice(12)))
    return {...saved, alternative:action.slice(12)};
}
