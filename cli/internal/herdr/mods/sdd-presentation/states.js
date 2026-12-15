// Уровень просмотра и активный путь автомата независимы.
// Вход в составное состояние запускает все его начальные подсостояния.
function enter(frames, machine, id) {
  while (machine) {
    const current = machine.states.find(s => s.id === id);
    frames.push({machine, current});
    machine = current.inside;
    id = machine?.initial;
  }
}

// Уровень без исходящих переходов завершён. Родитель получает именно
// тот выход, которого достиг дочерний автомат.
function available(frames) {
  for (let level = frames.length - 1; level >= 0; level--) {
    const {machine, current} = frames[level];
    const outgoing = machine.transitions.filter(t => t.from === current.id);
    if (outgoing.length) {
      const exit = frames[level + 1]?.current.id;
      return {level, events: outgoing.filter(t => !t.exit || t.exit === exit)};
    }
  }
  return {level: -1, events: []};
}

const pathOf = frames => frames.map(f => f.current.id).join('/');

export function stateSelection(root, state = {}) {
  const frames = [], trail = [];
  enter(frames, root, root.initial);
  let next = available(frames);
  // При перечитывании файла воспроизводим только всё ещё допустимые шаги.
  // Совпадение локальных имён на разных уровнях не меняет маршрут.
  for (const record of state.trail ?? []) {
    if (record.path !== pathOf(frames) || record.owner !== next.level) break;
    const edge = next.events.find(t => t.id === record.id && t.to === record.to);
    if (!edge) break;
    trail.push({...record, label: edge.label});
    const machine = frames[next.level].machine;
    frames.length = next.level;
    enter(frames, machine, edge.to);
    next = available(frames);
  }
  // Просмотр начинается на одном из активных уровней. Путь к неактивным
  // схемам хранится отдельно и не влияет на доступные переходы автомата.
  const level = Math.min(state.depth ?? 0, frames.length - 1);
  let {machine, current} = frames[level];
  const parents = frames.slice(0, level).map(f => f.current);
  const preview = [];
  const sameLevel = state.location === pathOf(frames.slice(0, level)) && trail.length === state.trail?.length;
  if (sameLevel) for (const id of state.preview ?? []) {
    const part = machine.states.find(s => s.id === id);
    if (!part?.inside || part === current) break;
    preview.push(id);
    parents.push(part);
    machine = part.inside;
    current = undefined;
  }
  const selected = sameLevel && preview.length === (state.preview?.length ?? 0) ? state.selected : undefined;
  const item = machine.states.find(s => s.id === selected)
    ?? machine.transitions.find(t => t.id === selected) ?? current ?? parents.at(-1);
  const entries = preview.length === 1 && next.level === level
    ? next.events.filter(t => t.to === preview[0]) : [];
  return {
    machine, current, item, parents, frames, level, depth: parents.length, trail, preview, entries,
    events: preview.length || next.level > level ? [] : next.events,
    owner: next.level,
    complete: next.level === -1
  };
}

export function stateAction(root, state, action) {
  const {machine, frames, level, current, item, trail, events, owner, preview, entries} = stateSelection(root, state);
  const view = {trail, depth:level, location:pathOf(frames.slice(0, level)), preview};
  if (action === 'reset') return {};
  if (action === 'undo' && trail.length) return {trail: trail.slice(0, -1), depth: trail.at(-1).depth};
  if (action === 'back' && preview.length) return {...view, preview:preview.slice(0, -1)};
  if (action === 'back' && level) return {trail, depth: level - 1};
  if (action === 'inside' && item.inside && machine.states.includes(item)) {
    if (item === current) return {trail, depth:level + 1};
    return {...view, preview:[...preview, item.id]};
  }
  if (/^level-\d+$/.test(action)) {
    const target = Number(action.slice(6));
    if (target < frames.length) return {trail, depth: target};
  }
  if (action === 'current') return {trail, depth:level};
  if (action.startsWith('select-')) {
    const selected = action.slice(7);
    if ([...machine.states, ...machine.transitions].some(p => p.id === selected))
      return {...view, selected};
  }
  if (action.startsWith('take-') || action.startsWith('enter-')) {
    // В просмотре явно выполняем переход родителя в открытую схему.
    // У вложенной стрелки может быть тот же локальный идентификатор.
    const edge = action.startsWith('enter-') ? entries.find(t => t.id === action.slice(6))
      : events.find(t => t.id === action.slice(5));
    if (!edge) return;
    const step = {id: edge.id, to: edge.to, path: pathOf(frames), owner, depth:level};
    return {trail: [...trail, step], depth: owner + 1};
  }
}

export function transitionLabel(machine, edge) {
  const label = id => machine.states.find(s => s.id === id).label;
  return label(edge.from) + ' → ' + label(edge.to);
}

export function stateContext({frames, item, machine, parents, trail, preview}) {
  const path = frames.map(f => f.current.label).join(' / ');
  const subject = item.from ? 'Переход · ' + transitionLabel(machine, item) + ' · ' + item.label :
    'Состояние · ' + item.label;
  const location = parents.map(p => p.label);
  if (item !== parents.at(-1)) location.push(subject);
  const focus = (preview.length ? 'Просмотр · ' : '') + location.join(' / ') + ' [' + item.id + ']';
  return ['Активный путь · ' + path, focus,
    trail.length && 'Последний шаг · ' + trail.at(-1).label].filter(Boolean).join('\n');
}
