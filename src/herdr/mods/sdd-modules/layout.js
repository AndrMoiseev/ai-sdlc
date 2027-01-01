import {moduleKinds} from './diagram.js';
import {placeServices} from './service-layout.js';

// Coordinates are in diagram units. Scaling and panning never change ranks.
const standard = {width: 226, height: 132, gap: 64, space: 20, margin: 16, pad: 18, header: 48, gutter: 48};
const compact = {width: 194, height: 126, gap: 38, space: 14, margin: 9, pad: 12, header: 40, gutter: 32};
const blockHeader = 38, memberHeight = 46, inset = 8;
export const badgeHeight = 32;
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

// Keep one frame around inherited targets even when their kinds differ.
function blockParts(members) {
  const parts = [];
  for (const member of members) {
    if (!parts.length || parts.at(-1).kind !== member.kind) {
      const header = parts.length ? 0 : blockHeader;
      parts.push({kind: member.kind, members: [], header, h: header});
    }
    parts.at(-1).members.push(member);
    parts.at(-1).h += memberHeight;
  }
  parts.at(-1).h += inset;
  if (parts.length > 1) {
    parts[0].align = 1; // bottom of its band
    parts.at(-1).align = 0; // top of its band
  }
  return parts;
}

function targetColumns(outside) {
  if (!outside.length) return [];
  const mixed = outside.filter(box => box.parts?.length > 1);
  if (!mixed.length) return [outside];
  // A frame spanning several kinds must not enclose an unrelated card
  // in a middle band. Keep those cards in a column before the frame.
  const first = moduleKinds.indexOf(mixed[0].kind);
  const last = moduleKinds.indexOf(mixed[0].parts.at(-1).kind);
  const middle = moduleKinds.slice(first + 1, last);
  const others = outside.filter(box => !mixed.includes(box));
  if (mixed.length === 1 && !others.some(box => middle.includes(box.kind))) return [outside];
  return [others, ...mixed.map(box => [box])].filter(column => column.length);
}

function layers(diagram, {width, height}) {
  const boxes = new Map(), services = [], arrows = [], serviceLinks = [];
  for (const card of diagram.cards.values()) {
    const node = diagram.blocks.get(card) ?? card;
    if (boxes.has(node)) continue;
    const purpose = purposeLines(node.purpose, width);
    const parts = node.members && blockParts(node.members);
    const badge = diagram.badges.get(node);
    const box = {node, outside: !diagram.isLocal(card), purpose, parts, badge,
      kind: parts?.[0].kind ?? card.kind ?? 'regular', w: width,
      h: height + purpose.length * 17 + (badge ? badgeHeight : 0),
      rank: 0, pending: 0, targets: [], incoming: [], outgoing: []};
    boxes.set(node, box);
    if (node.kind === 'service') services.push(box);
  }
  for (const link of diagram.arrows) {
    const {from, to} = link;
    if (from.kind === 'service' || to.kind === 'service') {
      serviceLinks.push(link);
      continue;
    }
    arrows.push(link);
    boxes.get(from).targets.push(boxes.get(to));
    boxes.get(to).pending++;
  }
  // Only local modules determine the depth of the current level. Targets
  // outside it are sinks, regardless of their own grants on another level.
  const columns = [], queue = [], outside = [], separate = [], separateOutside = [];
  for (const box of boxes.values()) {
    if (box.node.kind === 'service') continue;
    if (box.outside) (box.pending || box.parts ? outside : separateOutside).push(box);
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
  if (queue.length + separate.length + outside.length + separateOutside.length + services.length !== boxes.size) {
    throw Error('Цикл на схеме модулей.');
  }
  const targets = targetColumns(outside);
  targets.forEach((column, i) => {
    for (const box of column) box.rank = columns.length + i;
  });
  return {boxes, columns, separate, targets, separateOutside, arrows, services, serviceLinks};
}

function orderColumns(columns) {
  // Order by neighbouring ports, first downstream and then upstream.
  for (const column of columns) column.forEach((box, i) => { box.order = i; });
  const order = (column, side) => {
    for (const box of column) {
      const peers = box[side];
      if (peers.length) box.order = peers.reduce((sum, peer) => sum + peer.order, 0) / peers.length;
    }
    column.sort((a,b) => moduleKinds.indexOf(a.kind) - moduleKinds.indexOf(b.kind) || a.order - b.order);
    column.forEach((box, i) => { box.order = i; });
  };
  for (const column of columns) order(column, 'incoming');
  for (const column of [...columns].reverse()) order(column, 'outgoing');
}

// Keep the same x for a dependency rank in every band, including the slots
// used by long arrows. Isolated modules wrap only within their own band.
function band(columns, isolated, step, space) {
  const heights = columns.map(column => column.reduce((sum, box) => sum + box.h + space, -space));
  let h = Math.max(0, ...heights);
  // Fill short columns before adding rows. A card centred between two
  // ranks would sit in the path of arrows crossing to another kind.
  const separate = [];
  for (const box of isolated) {
    const rank = heights.findIndex(height => height >= 0 && height + space + box.h <= h);
    if (rank < 0) separate.push(box);
    else {
      columns[rank].push(box);
      heights[rank] += space + box.h;
    }
  }
  let align = 0.5;
  columns.forEach((column, rank) => {
    if (!column.length) return;
    const edge = column[0].align ?? column.at(-1).align;
    if (edge !== undefined) align = edge;
    let y = (h - heights[rank]) * (edge ?? 0.5);
    for (const box of column) {
      box.x = rank * step;
      box.y = y;
      y += box.h + space;
    }
  });
  const count = columns.length;
  for (let start = 0; start < separate.length; start += count) {
    if (h) h += space;
    const row = separate.slice(start, start + count);
    const offset = Math.floor((count - row.length) / 2);
    row.forEach((box, i) => {
      box.x = (offset + i) * step;
      box.y = h;
    });
    h += Math.max(...row.map(box => box.h));
  }
  return {boxes: columns.flat().concat(separate), h, align};
}

function region(columns, separate, availableWidth, sizes) {
  if (!columns.length && !separate.length) return;
  const {width, pad, space} = sizes;
  const gap = columns.length ? sizes.gap : space;
  const capacity = Math.max(1, Math.floor((availableWidth - 2 * pad + gap) / (width + gap)));
  const isolated = moduleKinds.map(kind => ({kind, cards: separate.filter(box => box.kind === kind)}));
  const largest = Math.max(...isolated.map(group => group.cards.length));
  const columnCount = Math.max(columns.length, Math.min(capacity, largest));
  const step = width + gap;
  const boxes = columns.flat().concat(separate);
  const count = boxes.reduce((n, box) => n + (box.node ? box.node.members?.length ?? 1 : 0), 0);
  // Extra grid columns must stay clear of the gap between the two regions.
  const extra = Array.from({length: columnCount - columns.length}, () => []);
  const grid = (boxes[0].outside ? columns.concat(extra) : extra.concat(columns))
    .map(column => column.flatMap(box => box.parts ?? box));
  const bands = new Map();
  for (const {kind, cards} of isolated) {
    const ranks = grid.map(column => column.filter(box => box.kind === kind)
      .sort((a,b) => (a.align ?? 0.5) - (b.align ?? 0.5)));
    if (!cards.length && !ranks.some(column => column.length)) continue;
    bands.set(kind, band(ranks, cards, step, space));
  }
  return {bands, w: columnCount * step - gap + 2 * pad, count};
}

// A kind can sit beside the previous one when their column ranges are
// disjoint. Include routing slots so no card can cover a through arrow.
function placeBands(regions, {width, margin, header, pad, space}) {
  const rows = [];
  for (const kind of moduleKinds) {
    const groups = [];
    for (const area of regions) {
      const group = area.bands.get(kind);
      if (!group) continue;
      for (const box of group.boxes) box.x += area.x + pad;
      const xs = group.boxes.map(box => box.x);
      group.x = Math.min(...xs);
      group.right = Math.max(...xs) + width;
      groups.push(group);
    }
    if (!groups.length) continue;
    const x = groups[0].x, right = groups.at(-1).right;
    const row = rows.at(-1);
    const band = {kind, groups, x, right};
    if (row && row.every(b => b.right + space <= x || right + space <= b.x)) row.push(band);
    else rows.push([band]);
  }
  const bands = [];
  let y = margin + header;
  for (const row of rows) {
    const rowGroups = row.flatMap(b => b.groups);
    const continues = rowGroups.some(group => group.boxes.some(box => box.header === 0));
    if (bands.length) y += continues ? pad : space + pad;
    const h = Math.max(...rowGroups.map(group => group.h));
    for (const {kind, groups} of row) {
      for (const group of groups) {
        const top = y + (h - group.h) * group.align;
        for (const box of group.boxes) box.y += top;
        bands.push({kind, x: group.x, y: top, w: group.right - group.x, h: group.h});
      }
    }
    y += h;
  }
  for (const area of regions) area.h = y + pad - margin;
  return {bands, height: y + pad + margin};
}

// Shared APIs without arrows occupy the left margin. Keep ownership visible
// when both this level and its ancestors supply shared modules.
function placeShared(graph, groups, {width, margin, pad, header, space}) {
  let y = margin;
  for (const {title, cards} of groups) {
    const top = y + header;
    const area = {title, outside: cards[0].outside, x: margin, y, w: width + 2 * pad, count: cards.length};
    y = top;
    for (const box of cards) {
      box.x = margin + pad;
      box.y = y;
      y += box.h + space;
    }
    y -= space;
    graph.bands.push({kind: 'shared', x: margin + pad, y: top, w: width, h: y - top});
    y += pad;
    area.h = y - area.y;
    graph.regions.push(area);
    graph.height = Math.max(graph.height, y + margin);
    y += space;
  }
}

export function layout(diagram, availableWidth) {
  const sizes = availableWidth < 800 ? compact : standard;
  const {width, margin, pad, header, gutter} = sizes;
  const {boxes, columns, separate, targets, separateOutside, arrows, services, serviceLinks} = layers(diagram, sizes);
  const ranks = columns.concat(targets);
  // A long arrow gets a narrow free slot in each intermediate column.
  // Every curve then lies entirely in the gap between two columns.
  const routes = arrows.map(link => {
    const start = boxes.get(link.from), end = boxes.get(link.to);
    const path = [start];
    for (let rank = start.rank + 1; rank < end.rank; rank++) {
      const kind = rank < columns.length ? start.kind : ranks[rank][0].kind;
      const slot = {kind, w: width, h: 0, incoming: [], outgoing: []};
      ranks[rank].push(slot);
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
  orderColumns(ranks);
  const split = [...boxes.values()].some(box => box.kind !== 'shared');
  const shared = box => split && box.kind === 'shared';
  const groups = [
    {title: diagram.parent ? 'Общие подмодули' : 'Общие модули', cards: separate.filter(shared)},
    {title: 'Общие с других уровней', cards: separateOutside.filter(box => shared(box) && !box.node.external)},
    {title: 'Общие библиотеки', cards: separateOutside.filter(box => shared(box) && box.node.external)}
  ].filter(group => group.cards.length);
  const offset = groups.length ? width + 2 * pad + sizes.space : 0;
  const available = availableWidth - margin * 2 - offset;
  const local = separate.filter(box => !shared(box));
  const right = region(targets, separateOutside.filter(box => !shared(box)),
    columns.length || local.length ? available / 3 : available, sizes);
  const left = region(columns, local, available - (right ? right.w + gutter : 0), sizes);
  const regions = [];
  let x = margin + offset;
  for (const group of [left, right]) {
    if (!group) continue;
    if (regions.length) x += gutter;
    regions.push({...group, outside: group === right, x, y: margin});
    x += group.w;
  }
  const {bands, height} = placeBands(regions, sizes);
  const blocks = [...boxes.values()].filter(box => box.parts);
  for (const box of blocks) {
    const last = box.parts.at(-1);
    box.x = box.parts[0].x;
    box.y = box.parts[0].y;
    box.h = last.y + last.h - box.y;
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
  // Route to the frame, but keep each module's own bounds for navigation.
  for (const box of blocks) {
    boxes.delete(box.node);
    for (const part of box.parts) {
      const top = part.y + part.header;
      part.members.forEach((member, i) => boxes.set(member, {
        node: member, outside: true, block: box, x: box.x + inset, y: top + i * memberHeight,
        w: box.w - 2 * inset, h: memberHeight - 3
      }));
    }
  }
  const graph = {boxes, blocks, routes, regions, bands, pad, header, blockHeader, width: x + margin,
    height: regions.length ? height : 2 * margin};
  placeShared(graph, groups, sizes);
  if (services.length) placeServices(graph, services, serviceLinks, margin + offset, sizes);
  return graph;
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
  const inside = box => x >= box.x && x <= box.x + box.w && y >= box.y && y <= box.y + box.h;
  if (graph.blocks?.some(inside)) return;
  for (const box of graph.boxes.values()) if (inside(box)) return;
  let nearest, distance = radius ** 2;
  for (const {link, points} of graph.routes) {
    // Service links can run in either direction and around a whole row.
    for (let i = 1; i < points.length; i++) {
      const [ax, ay] = points[i - 1], [bx, by] = points[i];
      const dx = bx - ax, dy = by - ay;
      if (!dx && !dy) continue;
      const projection = ((x - ax) * dx + (y - ay) * dy) / (dx*dx + dy*dy);
      const t = Math.max(0, Math.min(1, projection));
      const d = (x - ax - t*dx)**2 + (y - ay - t*dy)**2;
      if (d <= distance) { nearest = link; distance = d; }
    }
  }
  return nearest;
}
