export const versions = {changes:'Изменения', before:'До', after:'После'};

export function checkCode(body, at, {unique, fail, refs}) {
  unique(body.blocks, at + '.blocks');
  body.blocks.forEach((block, i) => {
    const path = at + '.blocks[' + i + ']';
    if (!!block.lines === !!(block.before || block.after))
      fail(path, 'укажите lines либо before и/или after');
    if (block.before && block.after && block.before.join('\n') === block.after.join('\n'))
      fail(path, 'совпадающие строки укажите в lines');
    refs(block, path);
  });
  if (body.kind === 'diff' && body.blocks.every(b => b.lines)) fail(at + '.blocks', 'нет изменений');
}

// Нумерация относится к исходным версиям даже при пошаговом раскрытии.
export function codeRows(blocks, mode) {
  let before = 0, after = 0;
  return blocks.map(block => {
    const rows = [];
    for (const field of ['lines','before','after']) {
      for (const text of block[field] ?? []) {
        const oldNumber = field === 'after' ? undefined : ++before;
        const newNumber = field === 'before' ? undefined : ++after;
        if (field === 'lines' || mode === 'changes' || mode === field)
          rows.push({text, field, before:oldNumber, after:newNumber});
      }
    }
    return {block, rows};
  });
}

export function codeSelection(b, state = {}) {
  const diff = b.kind === 'diff';
  const mode = !diff ? 'code' : Object.hasOwn(versions,state.mode) ? state.mode : 'changes';
  const blocks = b.blocks.filter(part => part.lines || mode === 'changes' || part[mode]);
  const item = blocks.find(part => part.id === state.id) ??
    (diff ? blocks.find(part => !part.lines) : undefined) ?? blocks[0];
  const index = blocks.indexOf(item);
  return {blocks, item, index, mode, saved:{mode, id:item?.id}};
}

export function codeContext(body, {mode, item}) {
  const label = item ? item.label + ' [' + item.id + ']' : 'Нет строк';
  const title = [body.file, versions[mode], label].filter(Boolean).join(' · ');
  if (!item) return title;
  const {rows} = codeRows(body.blocks, mode).find(group => group.block === item);
  const excerpt = rows.map(r => {
    const mark = mode !== 'changes' || r.field === 'lines' ? '' : r.field === 'before' ? '−' : '+';
    const n = mode === 'before' || r.field === 'before' ? r.before : r.after;
    return mark + n + '  ' + r.text;
  }).join('\n');
  return title + '\n' + (excerpt.length > 1000 ? excerpt.slice(0,1000) + '…' : excerpt);
}

export function codeAction(body, state, action) {
  const {blocks, item, index, mode} = codeSelection(body, state);
  if (body.kind === 'diff' && action.startsWith('mode-') && Object.hasOwn(versions, action.slice(5)))
    return {mode:action.slice(5), id:state?.id ?? item?.id};
  let part;
  if (action.startsWith('select-')) part = blocks.find(b => b.id === action.slice(7));
  if (action === 'step-first') part = blocks[0];
  if (action === 'step-prev' || action === 'up') part = blocks[index - 1];
  if (action === 'step-next' || action === 'down') part = blocks[index + 1];
  if (part) return {mode, id:part.id};
}
