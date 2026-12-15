export function checkEntityDiagram({entities, links}, at, {unique, fail, refs}) {
  const ids = unique(entities, at + '.entities');
  unique(links, at + '.links');
  entities.forEach((entity, i) => {
    const path = at + '.entities[' + i + ']';
    refs(entity, path);
    unique(entity.attributes, path + '.attributes');
    entity.attributes.forEach((attribute,j) => refs(attribute, path + '.attributes[' + j + ']'));
  });
  links.forEach((edge, i) => {
    const path = at + '.links[' + i + ']';
    if (ids.has(edge.id)) fail(path + '.id', 'имя занято сущностью ' + edge.id);
    for (const end of ['from','to']) {
      if (!ids.has(edge[end])) fail(path + '.' + end, 'нет сущности ' + edge[end]);
    }
    refs(edge, path);
  });
}

export function relationLabel(entities, edge) {
  const name = id => entities.find(e => e.id === id).label;
  return name(edge.from) + '  ' + edge.fromCount + ' — ' + edge.toCount + '  ' + name(edge.to);
}

export function entityDiagramSelection({entities, links}, state = {}) {
  const item = entities.find(e => e.id === state.id) ?? links.find(l => l.id === state.id) ?? entities[0];
  const entry = item.attributes?.find(a => a.id === state.attribute);
  const related = links.filter(l => l === item || l.from === item.id || l.to === item.id);
  const neighbors = new Set(related.flatMap(l => [l.from,l.to]));
  const context = item.from ? item.label + ' · ' + relationLabel(entities, item) :
    [item.label, entry?.label, entry?.type, entry?.constraint].filter(Boolean).join(' · ');
  return {item, entry, related, neighbors, context, saved:{id:item.id, attribute:entry?.id}};
}

export function entityDiagramAction(body, state, action) {
  if (action.startsWith('select-')) {
    const id = action.slice(7);
    if ([...body.entities,...body.links].some(e => e.id === id)) return {id};
  }
  if (action.startsWith('attribute-')) {
    const {item} = entityDiagramSelection(body, state);
    const attribute = action.slice(10);
    if (item.attributes?.some(a => a.id === attribute)) return {id:item.id, attribute};
  }
}
