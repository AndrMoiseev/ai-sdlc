// Этот модуль одинаково работает в моде Herdr и при проверке из терминала.
import { mapLabel, mapSelection, modes, visible } from './map.js';
import { sequenceContext, sequenceSelection, stepsFor } from './sequence.js';
import { stateContext, stateSelection } from './states.js';
import { checkDecisionTable, checkComparisonMatrix, decisionTableSelection, comparisonMatrixSelection,
  decisionTableAction, comparisonMatrixAction } from './tables.js';
import { checkCode, codeSelection, codeAction, codeContext } from './code.js';
import { checkEntityDiagram, entityDiagramSelection, entityDiagramAction } from './entity-diagram.js';
import { checkReveal, revealFrame, revealAction } from './reveal.js';

export const ASSETS_DIR = 'assets';
export const MOD_NAME = 'sdd-presentation';

function fail(at, message) {
  throw new Error(at + ' · ' + message);
}

// Подмножество JSON Schema, используемое в presentation.schema.json.
// Единственный выбор между схемами внутри слайда определяется полем kind.
function checkShape(schema, rule, value, at) {
  const resolve = r => r.$ref ? schema.$defs[r.$ref.split('/').pop()] : r;
  const r = resolve(rule);
  if (r.oneOf) {
    const variants = r.oneOf.map(resolve);
    const branch = variants.find(v => v.properties.kind.const === value?.kind);
    if (!branch) fail(at + '.kind', 'ожидается ' + variants.map(v => v.properties.kind.const).join(', '));
    return checkShape(schema, branch, value, at);
  }
  const type = Array.isArray(value) ? 'array' : value === null ? 'null' : typeof value;
  if (r.type && r.type !== type) fail(at, 'ожидается ' + r.type);
  if (r.const !== undefined && value !== r.const) fail(at, 'ожидается ' + r.const);
  if (r.enum && !r.enum.includes(value)) fail(at, 'ожидается ' + r.enum.join(', '));
  if (r.pattern && !(new RegExp(r.pattern)).test(value)) fail(at, 'недопустимое или пустое значение');
  if (r.type === 'number' && (value < r.minimum || value > r.maximum)) fail(at, 'число вне допустимого диапазона');
  if (r.type === 'array') {
    if (value.length < r.minItems || value.length > r.maxItems) fail(at, 'недопустимое число элементов');
    if (r.uniqueItems && new Set(value).size !== value.length) fail(at, 'повтор значения');
    value.forEach((v, i) => checkShape(schema, r.items, v, at + '[' + i + ']'));
  }
  if (r.type === 'object') {
    for (const k of r.required ?? []) if (!Object.hasOwn(value, k)) fail(at + '.' + k, 'пропущено поле');
    for (const k of Object.keys(value)) {
      const field = r.properties && Object.hasOwn(r.properties, k) ? r.properties[k] : r.additionalProperties;
      if (!field) fail(at + '.' + k, 'неизвестное поле');
      checkShape(schema, field, value[k], at + '.' + k);
    }
  }
}

function unique(items, at) {
  const ids = new Set();
  items.forEach(({ id }, i) => {
    if (ids.has(id)) fail(at + '[' + i + '].id', 'повтор ' + id);
    ids.add(id);
  });
  return ids;
}

export function graphColumns(nodes, at = 'graph') {
  const ids = unique(nodes, at);
  for (const n of nodes) {
    for (const id of n.dependsOn ?? []) if (!ids.has(id)) fail(at + '.' + n.id, 'нет узла ' + id);
  }
  const placed = new Set(), columns = [];
  while (placed.size < nodes.length) {
    const next = nodes.filter(n => !placed.has(n.id) && (n.dependsOn ?? []).every(id => placed.has(id)));
    if (!next.length) fail(at, 'цикл зависимостей затрагивает ' + nodes.filter(n => !placed.has(n.id)).map(n => n.id).join(', '));
    columns.push(next);
    next.forEach(n => placed.add(n.id));
  }
  return columns;
}

// Иллюстрация и указатель масштабируются вместе. При пересечении верхней
// считается последняя ссылка, как при отрисовке слоёв SVG.
export function coverLinkAt(links, point, bounds) {
  if (!point || !bounds?.width || !bounds.height) return;
  const x = 100 * point.x / bounds.width, y = 100 * point.y / bounds.height;
  return links.findLast(({area}) => {
    if (!area) return false;
    // Луч вправо пересекает контур нечётное число раз внутри многоугольника.
    let inside = false;
    let [ax, ay] = area[area.length - 1];
    for (const [bx, by] of area) {
      if ((ay > y) !== (by > y) && x < ax + (y - ay) * (bx - ax) / (by - ay)) inside = !inside;
      ax = bx;
      ay = by;
    }
    return inside;
  });
}

// Запоминаем места переходов по ссылкам. Листание не добавляет промежуточных
// слайдов, а возвращение в уже посещённую точку замыкает этот маршрут.
export function slideHistory(history, from, to, jump) {
  const index = history.indexOf(to);
  if (index >= 0) return history.slice(0, index);
  return jump && from !== to ? [...history, from] : history;
}

function checkMap(map, at, refs) {
  const components = new Map(), ids = new Set();
  function checkPart(part, path) {
    if (ids.has(part.id)) fail(path + '.id', 'повтор ' + part.id);
    ids.add(part.id);
    if (!!part.text === !!(part.before || part.after)) fail(path, 'укажите либо text, либо before и/или after');
    refs(part, path);
  }
  map.groups.forEach((group, i) => group.components.forEach((component, j) => {
    const path = at + '.groups[' + i + '].components[' + j + ']';
    checkPart(component, path);
    components.set(component.id, component);
    if (component.inside) checkMap(component.inside, path + '.inside', refs);
  }));
  // Здесь стрелка обозначает связь компонентов. Встречные связи допустимы.
  for (const [i, link] of (map.links ?? []).entries()) {
    const path = at + '.links[' + i + ']';
    checkPart(link, path);
    for (const end of ['from', 'to']) {
      const component = components.get(link[end]);
      if (!component) fail(path + '.' + end, 'нет компонента ' + link[end]);
      for (const mode of ['before', 'after']) {
        if (visible(link, mode) && !visible(component, mode))
          fail(path + '.' + end, 'в режиме «' + modes[mode] + '» нет компонента ' + link[end]);
      }
    }
  }
  if (map.selected && !ids.has(map.selected)) fail(at + '.selected', 'нет компонента или связи ' + map.selected);
}

function checkSequence(body, at, refs) {
  const participants = unique(body.participants, at + '.participants');
  const branches = unique(body.branches ?? [], at + '.branches');
  unique(body.steps, at + '.steps');
  body.steps.forEach((step, i) => {
    const path = at + '.steps[' + i + ']';
    for (const end of ['from', 'to']) {
      if (!participants.has(step[end])) fail(path + '.' + end, 'нет участника ' + step[end]);
    }
    for (const id of step.when ?? []) {
      if (!branches.has(id)) fail(path + '.when', 'нет ветки ' + id);
    }
    refs(step, path);
  });
  for (const id of branches) {
    if (!stepsFor(body, id).length) fail(at + '.branches', 'нет шагов для ветки ' + id);
  }
}

function checkStates(machine, at, refs) {
  const ids = unique(machine.states, at + '.states');
  if (!ids.has(machine.initial)) fail(at + '.initial', 'нет состояния ' + machine.initial);
  unique(machine.transitions, at + '.transitions');
  const exits = new Map();
  machine.states.forEach((s, i) => {
    const path = at + '.states[' + i + ']';
    refs(s, path);
    if (s.inside) exits.set(s.id, checkStates(s.inside, path + '.inside', refs));
  });
  const outgoing = new Map(machine.states.map(s => [s.id, []]));
  machine.transitions.forEach((edge, i) => {
    const path = at + '.transitions[' + i + ']';
    if (ids.has(edge.id)) fail(path + '.id', 'имя занято состоянием ' + edge.id);
    for (const key of ['from', 'to']) {
      if (!ids.has(edge[key])) fail(path + '.' + key, 'нет состояния ' + edge[key]);
    }
    if (edge.exit && !exits.get(edge.from)?.has(edge.exit))
      fail(path + '.exit', 'нет конечного состояния ' + edge.exit + ' внутри ' + edge.from);
    outgoing.get(edge.from).push(edge);
    refs(edge, path);
  });
  const reached = new Set([machine.initial]);
  for (const id of reached) for (const edge of outgoing.get(id)) reached.add(edge.to);
  const finals = new Set();
  for (const [id, edges] of outgoing) {
    if (!reached.has(id)) fail(at + '.states', 'недостижимое состояние ' + id);
    const ends = exits.get(id);
    if (!edges.length) {
      if (!ends || ends.size) finals.add(id);
    } else if (ends) {
      if (!ends.size) fail(at, 'у автомата ' + id + ' нет выхода для перехода');
      for (const end of ends) {
        if (!edges.some(e => !e.exit || e.exit === end)) fail(at, 'нет перехода для выхода ' + id + '/' + end);
      }
    }
  }
  return finals;
}

function checkSlide(slide, ids, sources) {
  const { body: b, id } = slide;
  const at = id + '.json';
  const refs = (part, path) => {
    for (const ref of part.refs ?? []) if (!sources.has(ref)) fail(path + '.refs', 'нет источника ' + ref);
  };
  refs(slide, at);
  const checks = {unique, fail, refs};
  if (b.kind === 'summary') unique(b.rows.filter(r => r.id), at + '.body.rows');
  if (b.kind === 'graph') graphColumns(b.nodes, at + '.body.nodes');
  if (b.kind === 'choice') unique(b.options, at + '.body.options');
  if (b.kind === 'map') checkMap(b, at + '.body', refs);
  if (b.kind === 'decisionTable') checkDecisionTable(b, at + '.body', checks);
  if (b.kind === 'comparisonMatrix') checkComparisonMatrix(b, at + '.body', checks);
  if (b.kind === 'code' || b.kind === 'diff') checkCode(b, at + '.body', checks);
  if (b.kind === 'entityDiagram') checkEntityDiagram(b, at + '.body', checks);
  checkReveal(slide, at + '.reveal', checks);
  if (b.kind === 'sequence') return checkSequence(b, at + '.body', refs);
  if (b.kind === 'states') return checkStates(b, at + '.body', refs);
  if (b.kind === 'summary' && b.rows.some(row => row.showSources) && !sources.size)
    fail(at + '.body.rows', 'для перехода к источникам нужен каталог');
  if (b.kind === 'cover') for (const [i, link] of (b.links ?? []).entries()) {
    if (!ids.includes(link.to)) fail(at, 'нет слайда ' + link.to);
    if (link.area && !b.image) fail(at + '.body.links[' + i + '].area', 'для области ссылки нужна иллюстрация image');
  }
  if (b.kind === 'switches') {
    const count = b.controls.length, states = new Set();
    for (const {state} of b.outcomes) {
      if (state.length !== count || states.has(state)) fail(at + '.body.outcomes', 'неверное или повторное состояние ' + state);
      states.add(state);
    }
    for (let i = 0; i < 2 ** count; i++) {
      const key = i.toString(2).padStart(count, '0');
      if (!states.has(key)) fail(at + '.body.outcomes', 'нет результата для ' + key);
    }
  }
  if (b.kind !== 'choice' && b.kind !== 'graph') return;
  const options = b.options ?? b.nodes ?? [];
  if (b.selected && !options.some(o => o.id === b.selected)) fail(at + '.body.selected', 'нет варианта ' + b.selected);
  for (const part of options) {
    const where = at + '.body.' + part.id;
    refs(part, where);
    if (b.kind !== 'choice') continue;
    const extra = {compare: ['values'], impact: ['values', 'rows'], folders: ['entries']}[b.layout] ?? [];
    for (const key of ['values', 'rows', 'entries']) {
      if (extra.includes(key) !== !!part[key]) fail(where + '.' + key, part[key] ? 'лишнее поле' : 'пропущено поле');
    }
    if (part.entries) {
      unique(part.entries, where + '.entries');
      for (const entry of part.entries) refs(entry, where + '.' + entry.id);
    } else if (!part.text) fail(where + '.text', 'пропущен текст варианта');
  }
}

// read получает только имя соседнего JSON без путей. Сначала проверяется манифест.
export async function readPresentation(schema, read) {
  async function load(name, def) {
    let value;
    try {
      const raw = await read(name);
      if (raw == null) throw new Error('файл не найден');
      value = JSON.parse(raw);
    } catch (error) {
      fail(name, error.message);
    }
    if (def) checkShape(schema, schema.$defs[def], value, name);
    return value;
  }
  const manifest = await load('presentation.json', 'manifest');
  const ids = manifest.slides;
  for (const id of ids) if (['sources', 'presentation'].includes(id.toLowerCase())) fail('presentation.json', 'зарезервированное имя ' + id);
  if (new Set(ids.map(id => id.toLowerCase())).size !== ids.length) fail('presentation.json', 'имена слайдов отличаются только регистром');
  const sources = manifest.sources ? await load(manifest.sources, 'sources') : [];
  const sourceIds = unique(sources, 'sources.json');
  const slides = await Promise.all(ids.map(async id => {
    const name = id + '.json';
    const data = await load(name);
    try {
      checkShape(schema, schema.$defs.slide, data, name);
      const slide = {id, ...data};
      checkSlide(slide, ids, sourceIds);
      return slide;
    } catch (error) {
      const kind = data?.body?.kind;
      if (typeof kind === 'string' && schema.$defs.slide.properties.body.oneOf.some(r => r.$ref === '#/$defs/' + kind)) {
        error.slideKind = error.message.startsWith(name + '.reveal') ? 'reveal' : kind;
      }
      throw error;
    }
  }));
  return { ...manifest, slides, sources };
}

function bodySelection(b, state) {
  if (b.kind === 'decisionTable') return decisionTableSelection(b, state);
  if (b.kind === 'comparisonMatrix') return comparisonMatrixSelection(b, state);
  if (b.kind === 'code' || b.kind === 'diff') return codeSelection(b, state);
  if (b.kind === 'entityDiagram') return entityDiagramSelection(b, state);
  if (b.kind === 'map') return mapSelection(b, state);
  if (b.kind === 'sequence') return sequenceSelection(b, state);
  if (b.kind === 'states') return stateSelection(b, state);
  if (b.kind === 'switches') {
    const initial = b.controls.map(c => c.checked ? '1' : '0').join('');
    const outcome = b.outcomes.find(o => o.state === state.bits) ?? b.outcomes.find(o => o.state === initial);
    return { bits: outcome.state, outcome };
  }
  const items = b.options ?? b.nodes;
  if (!items) return {};
  const item = items.find(n => n.id === state.id) ?? items.find(n => n.id === b.selected) ?? items[0];
  const entry = item.entries?.find(n => n.id === state.entry) ?? item.entries?.[0];
  return { item, entry };
}

export function selection(slide, state = {}) {
  if (!slide.reveal) return bodySelection(slide.body, state);
  const frame = revealFrame(slide, state);
  const id = state.id ?? (state.path?.length ? undefined : frame.focus?.values().next().value);
  const selected = bodySelection(frame.body, {...state, id});
  return {...selected, frame};
}

export function slideAction(slide, state, action) {
  // После правки файла сохранённый путь может уже не вести во вложенную карту.
  if (slide.reveal && slide.body.kind === 'map' && state?.path?.length && selection(slide,state).parents.length) return;
  const reveal = revealAction(slide, state, action);
  if (reveal) return reveal;
  const {body} = revealFrame(slide, state);
  let next;
  if (body.kind === 'decisionTable') next = decisionTableAction(body, state, action);
  if (body.kind === 'comparisonMatrix') next = comparisonMatrixAction(body, selection(slide,state).saved, action);
  if (body.kind === 'entityDiagram') next = entityDiagramAction(body, selection(slide,state).saved, action);
  if (body.kind === 'code' || body.kind === 'diff') {
    if (slide.reveal && (action === 'up' || action === 'down' || action.startsWith('step-'))) return;
    const id = state?.id ?? selection(slide,state).item?.id;
    next = codeAction(body, {...state, id}, action);
  }
  if (action.startsWith('select-') && (body.options ?? body.nodes ?? []).some(o => o.id === action.slice(7)))
    next = {id:action.slice(7)};
  if (next && slide.reveal) next.reveal = state?.reveal;
  return next;
}

export function savedSelection(slide, state = {}) {
  const {frame, saved, item, branch, entry, bits} = selection(slide, state);
  if (slide.body.kind === 'sequence') return {branch:branch?.id, id:item.id};
  if (slide.body.kind === 'switches') return {bits};
  if (slide.body.kind === 'states') return state;
  const snapshot = saved ?? {...state, id:item?.id, entry:entry?.id};
  return frame ? {...snapshot, reveal:frame.step?.id ?? null} : snapshot;
}

export function selectedRefs(slide, state) {
  const { cell, item, entry, parents, frame } = selection(slide, state);
  return cell?.refs ?? entry?.refs ?? item?.refs ?? parents?.findLast(p => p.refs)?.refs ?? frame?.step?.refs ?? slide.refs ?? [];
}

export function questionContext(presentation, index, state, section, excerpt) {
  const slide = presentation.slides[index];
  const selected = selection(slide, state);
  const { item, entry, bits, outcome, parents, mode } = selected;
  let choice;
  if (slide.body.kind === 'code' || slide.body.kind === 'diff') choice = codeContext(slide.body, selected);
  else if (selected.context) choice = selected.context;
  else if (slide.body.kind === 'sequence') choice = sequenceContext(selected);
  else if (slide.body.kind === 'states') choice = stateContext(selected);
  else if (parents) choice = [modes[mode], ...parents.map(p => p.label), mapLabel(selected)].filter(Boolean).join(' · ');
  else if (item) choice = [item.label, item.hint, entry?.label].filter(Boolean).join(' · ');
  const lines = [
    presentation.title + ' · Слайд ' + (index + 1) + ' · ' + slide.title + ' [' + slide.id + ']',
    selected.frame?.step && 'Шаг ' + (selected.frame.index + 1) + ' · ' + selected.frame.step.label + ' [' + selected.frame.step.id + ']',
    choice,
    bits && slide.body.controls.map((c, i) => c.label + ' — ' + (bits[i] === '1' ? 'да' : 'нет')).join('\n'),
    outcome?.title, section, excerpt && '«' + excerpt.slice(0, 1000) + '»',
    selectedRefs(slide, state).join(' · ')
  ];
  return lines.filter(Boolean).join('\n');
}
