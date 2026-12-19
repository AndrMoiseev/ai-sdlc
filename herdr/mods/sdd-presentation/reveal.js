// Скрываем только элементы представления. У автомата, последовательности
// и условий есть собственные правила достижимости и выбора результата.
const collection = {
  choice:'options', graph:'nodes', summary:'rows', comparisonMatrix:'criteria',
  code:'blocks', diff:'blocks', entityDiagram:'entities'
};

export function checkReveal(slide, at, {unique, fail, refs}) {
  const {body, reveal} = slide;
  if (!reveal) return;
  const key = collection[body.kind];
  if (!key && body.kind !== 'map') fail(at, 'раскрытие недоступно для ' + body.kind);
  const parts = key ? body[key] : body.groups.flatMap(g => g.components);
  const links = body.links ?? [];
  const ids = new Set([...parts, ...links].map(p => p.id));
  unique(reveal, at);
  const first = new Map();
  reveal.forEach((step, i) => {
    const path = at + '[' + i + ']';
    refs(step, path);
    if (!step.show && !step.focus) fail(path, 'укажите show или focus');
    for (const id of step.show ?? []) {
      if (!ids.has(id)) fail(path + '.show', 'нет элемента ' + id);
      if (first.has(id)) fail(path + '.show', 'повторное раскрытие ' + id);
      first.set(id, i);
    }
  });
  const start = id => first.get(id) ?? 0;
  if (!parts.some(p => start(p.id) === 0)) fail(at, 'первый шаг пуст');
  for (const edge of links) {
    const ready = Math.max(start(edge.from), start(edge.to));
    if (first.has(edge.id) && start(edge.id) < ready) fail(at, 'связь раньше её участников · ' + edge.id);
    if (!first.has(edge.id)) first.set(edge.id, ready);
  }
  for (const part of parts) for (const id of part.dependsOn ?? []) {
    if (start(id) > start(part.id)) fail(at, 'сначала раскройте зависимость ' + id + ' для ' + part.id);
  }
  reveal.forEach((step, i) => {
    for (const id of step.focus ?? []) {
      if (!ids.has(id) || start(id) > i) fail(at + '[' + i + '].focus', 'элемент недоступен · ' + id);
    }
  });
}

// Не меняем исходный слайд. При возврате назад и переходе из заметки
// восстанавливаем ровно тот же набор доступных элементов.
export function revealFrame({body, reveal}, state = {}) {
  if (!reveal) return {body};
  const index = state.reveal === null ? reveal.length : Math.max(0, reveal.findIndex(s => s.id === state.reveal));
  const step = reveal[index];
  if (!step) return {body, index};
  const hidden = new Set(reveal.slice(index + 1).flatMap(s => s.show ?? []));
  const visible = p => !hidden.has(p.id);
  const frame = {...body};
  if (body.kind === 'map') {
    frame.groups = body.groups.map(g => ({...g, components:g.components.filter(visible)})).filter(g => g.components.length);
  } else {
    const key = collection[body.kind];
    frame[key] = body[key].filter(visible);
  }
  if (body.links) frame.links = body.links.filter(l => visible(l) && !hidden.has(l.from) && !hidden.has(l.to));
  return {body:frame, index, step, focus:new Set(step.focus ?? step.show)};
}

export function revealAction(slide, state, action) {
  const steps = slide.reveal;
  if (!steps) return;
  const {index} = revealFrame(slide, state);
  let step;
  if (action === 'show-all') return {reveal:null};
  if (action.startsWith('reveal-')) step = steps.find(s => s.id === action.slice(7));
  if (action === 'step-first') step = steps[0];
  if (action === 'step-prev' || action === 'up') step = steps[index - 1];
  if (action === 'step-next' || action === 'down' || action === 'space') step = steps[index + 1];
  if (step) return {reveal:step.id, alternative:state?.alternative};
}
