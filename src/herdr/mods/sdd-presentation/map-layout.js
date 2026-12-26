const labelWidth = (edge, scale) => Math.round(Math.max(58, 22 + edge.label.length * 7.4) * scale);

// Размеры вычисляем по объединению версий, поэтому переключение режима
// скрывает элементы, но сохраняет на месте их соседей и подписи.
export function mapLayout(map, width, scale, cardHeight = 78) {
  const px = n => Math.round(n * scale);
  const count = map.groups.length;
  const rows = Math.max(...map.groups.map(g => g.components.length));
  const gapX = Math.min(px(196), Math.max(px(138), (width - count * px(205)) / Math.max(1, count - 1)));
  const gapY = px(76), w = (width - (count - 1) * gapX) / count, h = px(cardHeight);
  if (w < px(165)) return;
  const height = rows * h + (rows - 1) * gapY;
  const cards = new Map(), routes = new Map();
  map.groups.forEach((group, i) => group.components.forEach(({id}, j) => {
    cards.set(id, {x: (w + gapX) * i, y: (j + (rows - group.components.length) / 2) * (h + gapY), w, h});
  }));
  // Если стрелка пересечёт карточку или подписи наложатся,
  // показываем те же связи списком с обоими участниками.
  for (const edge of map.links ?? []) {
    const a = cards.get(edge.from), b = cards.get(edge.to);
    const dx = Math.sign(b.x - a.x), dy = Math.sign(b.y - a.y);
    if (Math.abs(b.x - a.x) > w + gapX + 1 || (!dx && (!dy || Math.abs(b.y - a.y) > h + gapY + 1))) return;
    // Встречные стрелки получают разные точки входа и выхода.
    const reverse = map.links.some(l => l.from === edge.to && l.to === edge.from);
    const xOffset = reverse && !dx ? dy * w / 4 : 0;
    const yOffset = reverse ? dx * h / 4 : 0;
    const port = dx ? (reverse ? 0 : dy * h * 0.24) : dy * h / 2;
    const sx = a.x + w / 2 + dx * w / 2 + xOffset, tx = b.x + w / 2 - dx * (w / 2 + 3) + xOffset;
    const sy = a.y + h / 2 + port + yOffset;
    const ty = b.y + h / 2 - port + yOffset - (dx ? 0 : dy * 3);
    const mx = (sx + tx) / 2, my = (sy + ty) / 2;
    const labelW = labelWidth(edge, scale);
    if (labelW > (dx ? gapX - px(15) : reverse ? w / 2 : w)) return;
    for (const r of routes.values()) {
      if (Math.abs(mx - r.mx) < (labelW + r.labelW) / 2 + 3 && Math.abs(my - r.my) < px(34)) return;
    }
    routes.set(edge.id, {sx, sy, tx, ty, mx, my, dx, dy: dx ? 0 : dy, labelW});
  }
  return {cards, routes, height, w};
}

// Сначала пробуем один ряд. Для длинного маршрута чередуем направление
// строк, чтобы последний узел каждой строки оказался над следующим.
export function statesLayout(machine, width, scale) {
  return relationLayout(machine.states, machine.transitions, width, scale);
}

export function relationLayout(nodes, edges, width, scale) {
  const order = new Map(nodes.map((node, i) => [node.id, i]));
  for (const count of new Set([order.size, 2])) {
    if (count > order.size || count * 165 * scale > width) continue;
    const groups = Array.from({length:count}, () => ({components:[]}));
    nodes.forEach((s, i) => {
      const column = Math.floor(i / count) % 2 ? count - 1 - i % count : i % count;
      groups[column].components.push(s);
    });
    const links = [], outside = [];
    for (const edge of edges) {
      const distance = Math.abs(order.get(edge.from) - order.get(edge.to));
      if (!distance || (count === order.size && distance > 1)) outside.push(edge);
      else links.push(edge);
    }
    const layout = mapLayout({groups, links}, width, scale, 100);
    if (layout && routeOutside(layout, outside, scale)) return layout;
  }
}

// Петля и возврат через несколько карточек проходят над или под рядом.
// Не занимаем одну полосу дважды на одном и том же участке.
function routeOutside(layout, edges, scale) {
  const {cards, routes, height} = layout;
  const spans = [], pad = Math.round(60 * scale);
  for (const edge of edges) {
    const a = cards.get(edge.from), b = cards.get(edge.to);
    const sx = a.x + a.w * (a === b ? 0.12 : 0.5), tx = b.x + b.w * (a === b ? 0.88 : 0.5);
    const labelW = labelWidth(edge, scale);
    if (labelW + 12 * scale > Math.abs(tx - sx)) return false;
    const left = Math.min(sx, tx), right = Math.max(sx, tx);
    const dy = [1,-1].find(side =>
      (side === 1 ? a.y === 0 : a.y + a.h === height) &&
      !spans.some(s => s.dy === side && left <= s.right && right >= s.left));
    if (!dy) return false;
    spans.push({dy, left, right});
    const sy = dy === 1 ? 0 : height;
    routes.set(edge.id, {sx, sy, tx, ty:sy - dy * 3, mx:(sx + tx) / 2, my:sy - dy * pad * 0.64,
      dx:0, dy, labelW, outside:true});
  }
  if (spans.some(s => s.dy === 1)) {
    for (const card of cards.values()) card.y += pad;
    for (const r of routes.values()) { r.sy += pad; r.ty += pad; r.my += pad; }
    layout.height += pad;
  }
  if (spans.some(s => s.dy === -1)) layout.height += pad;
  return true;
}
