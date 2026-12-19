// Coordinates are in diagram units. Scaling and panning never change ranks.
const standard = {width: 226, height: 110, gap: 64, space: 20, margin: 16, pad: 18, header: 48, gutter: 48};
const compact = {width: 194, height: 100, gap: 38, space: 14, margin: 9, pad: 12, header: 40, gutter: 32};
const center = box => box.y + box.h / 2;

// Keep the full purpose on the node. The last line of the preview is
// ellipsized by the renderer using the actual font and available width.
function purposeLines(purpose, width) {
  const lines = [];
  let rest = purpose?.trim().replace(/\s+/g, ' ');
  const limit = Math.floor((width - 32) / 7.4);
  while (rest && rest.length > limit && lines.length < 2) {
    const space = rest.lastIndexOf(' ', limit);
    if (space < 1) break;
    lines.push(rest.slice(0, space));
    rest = rest.slice(space + 1);
  }
  if (rest) lines.push(rest);
  return lines;
}

function layers(diagram, {width, height}) {
  const boxes = new Map();
  for (const node of diagram.cards.values()) {
    const purpose = purposeLines(node.purpose, width);
    boxes.set(node, {node, outside: !diagram.isLocal(node), purpose, w: width, h: height + purpose.length * 17,
      rank: 0, pending: 0, targets: [], incoming: [], outgoing: []});
  }
  for (const {from, to} of diagram.links) {
    boxes.get(from).targets.push(boxes.get(to));
    boxes.get(to).pending++;
  }
  // Only local modules determine the depth of the current level. Targets
  // outside it are sinks, regardless of their own grants on another level.
  const columns = [], queue = [], outside = [], separate = [], separateOutside = [];
  for (const box of boxes.values()) {
    if (box.outside) (box.pending ? outside : separateOutside).push(box);
    else if (!box.pending && !box.targets.length) separate.push(box);
    else if (!box.pending) queue.push(box);
  }
  for (const box of queue) {
    (columns[box.rank] ??= []).push(box);
    for (const next of box.targets) {
      if (next.outside) continue;
      next.rank = Math.max(next.rank, box.rank + 1);
      if (--next.pending === 0) queue.push(next);
    }
  }
  if (queue.length + separate.length + outside.length + separateOutside.length !== boxes.size) {
    throw Error('Цикл на схеме модулей.');
  }
  for (const box of outside) box.rank = columns.length;
  return {boxes, columns, separate, outside, separateOutside};
}

function orderColumns(columns) {
  // Order by neighbouring ports, first downstream and then upstream.
  for (const column of columns) column.forEach((box, i) => { box.order = i; });
  const order = (column, side) => {
    for (const box of column) {
      const peers = box[side];
      if (peers.length) box.order = peers.reduce((sum, peer) => sum + peer.order, 0) / peers.length;
    }
    column.sort((a,b) => a.order - b.order);
    column.forEach((box, i) => { box.order = i; });
  };
  for (const column of columns) order(column, 'incoming');
  for (const column of [...columns].reverse()) order(column, 'outgoing');
}

// Lay out a region in its own coordinates. Unconnected cards belong to
// that same region even when the other side has a much taller column.
function region(columns, separate, availableWidth, sizes) {
  if (!columns.length && !separate.length) return;
  const {width, gap, space, pad} = sizes;
  const heights = columns.map(column => column.reduce((sum, box) => sum + box.h + space, -space));
  let h = Math.max(0, ...heights);
  const count = Math.min(separate.length, Math.max(columns.length, 1,
    Math.floor((availableWidth - 2 * pad + space) / (width + space))));
  const connectedWidth = columns.length * (width + gap) - gap;
  const w = Math.max(connectedWidth, count * (width + space) - space);
  columns.forEach((column, rank) => {
    let y = (h - heights[rank]) / 2;
    for (const box of column) {
      box.x = (w - connectedWidth) / 2 + rank * (width + gap);
      box.y = y;
      y += box.h + space;
    }
  });
  for (let start = 0; start < separate.length; start += count) {
    if (h) h += space;
    const row = separate.slice(start, start + count);
    const rowWidth = row.length * (width + space) - space;
    row.forEach((box, i) => {
      box.x = (w - rowWidth) / 2 + i * (width + space);
      box.y = h;
    });
    h += Math.max(...row.map(box => box.h));
  }
  return {boxes: columns.flat().concat(separate), w: w + 2 * pad, h};
}

export function layout(diagram, availableWidth) {
  const sizes = availableWidth < 800 ? compact : standard;
  const {width, margin, pad, header, gutter} = sizes;
  const {boxes, columns, separate, outside, separateOutside} = layers(diagram, sizes);
  // A long arrow gets a narrow free slot in each intermediate column.
  // Every curve then lies entirely in the gap between two columns.
  const routes = diagram.links.map(link => {
    const start = boxes.get(link.from), end = boxes.get(link.to);
    const path = [start];
    for (let rank = start.rank + 1; rank < end.rank; rank++) {
      const slot = {w: width, h: 0, incoming: [], outgoing: []};
      columns[rank].push(slot);
      path.push(slot);
    }
    path.push(end);
    // Sort ports by the next bend, so a long arrow passing below a local
    // card also leaves its source below the arrow to that card.
    for (let i = 1; i < path.length; i++) {
      path[i-1].outgoing.push(path[i]);
      path[i].incoming.push(path[i-1]);
    }
    return {link, path};
  });
  const targets = outside.length ? [outside] : [];
  orderColumns(columns.concat(targets));
  const available = availableWidth - margin * 2;
  const right = region(targets, separateOutside, columns.length || separate.length ? available / 3 : available, sizes);
  const left = region(columns, separate, available - (right ? right.w + gutter : 0), sizes);
  const contentHeight = Math.max(left?.h ?? 0, right?.h ?? 0);
  const regions = [];
  let x = margin;
  for (const group of [left, right]) {
    if (!group) continue;
    if (regions.length) x += gutter;
    const y = margin + header + (contentHeight - group.h) / 2;
    for (const box of group.boxes) {
      box.x += x + pad;
      box.y += y;
    }
    regions.push({outside: group === right, x, y: margin, w: group.w, h: header + contentHeight + pad,
      count: group.boxes.filter(box => box.node).length});
    x += group.w;
  }
  // Separate the arrowheads even when several links converge on a module.
  for (const box of boxes.values()) {
    for (const peers of [box.incoming, box.outgoing]) peers.sort((a,b) => center(a) - center(b));
  }
  function port(box, peers, peer) {
    const step = Math.min(18, (box.h - 28) / peers.length);
    return center(box) + (peers.indexOf(peer) - (peers.length - 1) / 2) * step;
  }
  for (const route of routes) {
    const from = route.path[0], to = route.path.at(-1);
    route.startY = port(from, from.outgoing, route.path[1]);
    route.endY = port(to, to.incoming, route.path.at(-2));
    route.bends = arrowBends(route);
    route.points = hitPath(route.bends);
  }
  return {boxes, routes, regions, pad, header, width: x + margin, height: header + contentHeight + pad + 2 * margin};
}

// Native curves and pointer hit testing share the same control points.
function arrowBends({path, startY, endY}) {
  let x = path[0].x + path[0].w, y = startY;
  return path.slice(1).map(box => {
    const mid = (x + box.x) / 2;
    const tx = box.node ? box.x - 6 : box.x, ty = box.node ? endY : box.y;
    const end = box.node ? box.x - 1 : box.x + box.w;
    const bend = {x, y, mid, tx, ty, end};
    x = end;
    y = ty;
    return bend;
  });
}

// Sample each cubic once per layout. The straight section at its end
// crosses an intermediate column or runs to the tip of the arrowhead.
function hitPath(bends) {
  const points = [[bends[0].x, bends[0].y]];
  for (const {x, y, mid, tx, ty, end} of bends) {
    if (ty !== y) {
      for (let i = 1; i < 16; i++) {
        const t = i / 16, u = 1 - t;
        points.push([x * u**3 + 3 * mid * u * t + tx * t**3, y + (ty - y) * t*t * (3 - 2*t)]);
      }
    }
    points.push([tx, ty], [end, ty]);
  }
  return points;
}

// Nearest stroke wins when the pointer is within reach of two arrows.
// Gaps in a dashed stroke and its arrowhead belong to the same link.
export function linkAt(graph, x, y, radius) {
  for (const box of graph.boxes.values()) {
    if (x >= box.x && x <= box.x + box.w && y >= box.y && y <= box.y + box.h) return;
  }
  let nearest, distance = radius ** 2;
  for (const {link, points} of graph.routes) {
    if (x < points[0][0] - radius || x > points.at(-1)[0] + radius) continue;
    for (let i = 1; i < points.length; i++) {
      const [ax, ay] = points[i - 1], [bx, by] = points[i];
      const dx = bx - ax, dy = by - ay;
      const projection = ((x - ax) * dx + (y - ay) * dy) / (dx*dx + dy*dy);
      const t = Math.max(0, Math.min(1, projection));
      const d = (x - ax - t*dx)**2 + (y - ay - t*dy)**2;
      if (d <= distance) { nearest = link; distance = d; }
    }
  }
  return nearest;
}
