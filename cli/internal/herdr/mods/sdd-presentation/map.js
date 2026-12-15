// Один порядок групп и компонентов для всех трёх режимов.
export const modes = {before: 'Сейчас', after: 'После', changes: 'Изменения'};

export function change(part) {
  if (part.text) return 'same';
  if (!part.before) return 'added';
  return part.after ? 'changed' : 'removed';
}

export function visible(part, mode) {
  return mode === 'changes' || !!(part.text || part[mode]);
}

const componentsOf = map => map.groups.flatMap(g => g.components);

// Вопросы, панель источников и отрисовка получают один и тот же выбор.
// При правке презентации путь сокращается до последнего уцелевшего уровня.
export function mapSelection(root, state = {}) {
  const parents = [];
  let map = root;
  for (const id of state.path ?? []) {
    const component = componentsOf(map).find(c => c.id === id);
    if (!component?.inside) break;
    parents.push(component);
    map = component.inside;
  }
  const mode = Object.hasOwn(modes, state.mode) && parents.every(c => visible(c, state.mode)) ? state.mode : 'changes';
  const components = componentsOf(map).filter(c => visible(c, mode));
  const links = (map.links ?? []).filter(l => visible(l, mode));
  const parts = [...components, ...links];
  const item = parts.find(p => p.id === state.id) ?? parts.find(p => p.id === map.selected) ?? parts[0];
  return {map, parents, mode, components, links, item};
}

export function mapAction(root, state, action) {
  const {parents, mode, item, components, links} = mapSelection(root, state);
  const path = parents.map(p => p.id);
  if (action === 'back' && path.length) return {mode, path: path.slice(0, -1), id: path.at(-1)};
  if (action === 'inside' && item?.inside) return {mode, path: [...path, item.id]};
  if (action.startsWith('mode-')) {
    const next = action.slice(5);
    if (Object.hasOwn(modes, next) && parents.every(p => visible(p, next)))
      return {mode: next, path, id: state?.id ?? item?.id};
  }
  if (action.startsWith('select-')) {
    const id = action.slice(7);
    if ([...components, ...links].some(p => p.id === id)) return {mode, path, id};
  }
}

export function mapLabel({components, item}, includeLabel = true) {
  if (!item?.from) return item?.label;
  const name = id => components.find(c => c.id === id).label;
  return name(item.from) + ' → ' + name(item.to) + (includeLabel ? ' · ' + item.label : '');
}

export function mapDescriptions(part, mode) {
  if (part.text) return [['', part.text]];
  return ['before', 'after'].filter(key => part[key] && (mode === 'changes' || mode === key))
    .map(key => [modes[key], part[key]]);
}
