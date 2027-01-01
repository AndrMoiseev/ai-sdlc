// Rows run across the diagram below the dependency columns. A library is
// external only if declared in external, even when its consumer is nested.
const middle = box => box.x + box.w / 2;
const average = xs => xs.reduce((sum, x) => sum + x, 0) / xs.length;
const lane = 10;

function groupBy(items, key) {
  const groups = new Map();
  for (const item of items) {
    const id = key(item);
    if (!groups.has(id)) groups.set(id, []);
    groups.get(id).push(item);
  }
  return groups;
}

function measure(groups, available, clearance, {pad, space, gap, width}) {
  const cards = groups.flatMap(group => group.cards);
  const gaps = cards.length - groups.length;
  const base = groups.length * 2 * pad + (groups.length - 1) * space + cards.length * width;
  const spacing = Math.max(space, Math.min(gap, (available - base) / Math.max(1, gaps)));
  return {groups, spacing, clearance, w: base + gaps * spacing, h: Math.max(...cards.map(box => box.h))};
}

function placeRow(graph, row, center, incoming, across, {width, pad, margin, space, header}) {
  const {groups, spacing, clearance, w, h} = row;
  const gap = incoming.length ? 40 + incoming.length * lane : graph.regions.length ? space : 0;
  const frameHeight = pad + h + header + (across.length ? 26 + across.length * 14 : 0);
  row.y = graph.height - margin + gap;
  row.x = Math.max(margin + clearance, Math.min(center - w / 2, graph.width - margin - clearance - w));
  let x = row.x;
  const sources = groupBy(incoming, edge => edge.target);
  // Align libraries to their service consumers before considering longer
  // links from the upper columns that also reach the same library.
  const anchor = box => {
    const peers = sources.get(box);
    if (!peers) return Infinity;
    const adjacent = peers.filter(e => e.source.kind === 'service');
    return average((adjacent.length ? adjacent : peers).map(e => middle(e.source)));
  };
  for (const {title, cards} of groups) {
    cards.sort((a, b) => anchor(a) - anchor(b));
    const span = cards.length * width + (cards.length - 1) * spacing;
    graph.regions.push({title, outside: cards[0].outside, x, y: row.y, w: span + 2 * pad,
      h: frameHeight, count: cards.length, footer: true});
    graph.bands.push({kind: 'service', x: x + pad, y: row.y + pad, w: span, h});
    cards.forEach((box, i) => {
      box.x = x + pad + i * (width + spacing);
      box.y = row.y + pad;
      box.h = h;
    });
    x += span + 2 * pad + space;
  }
  graph.height = row.y + frameHeight + margin;
}

// Fan out the ports without leaving a card, including high-degree consumers.
function spread(items, span, step, assign) {
  const distance = Math.min(step, span / items.length);
  items.forEach((item, i) => assign(item, (i - (items.length - 1) / 2) * distance));
}

// Leave through the bottom edge if possible. When another card is in the
// way, use the gap alongside the entire column, including isolated cards.
function exits(edges, obstacles, left, {pad, gap}) {
  const detours = [];
  for (const [box, outgoing] of groupBy(edges, e => e.source)) {
    const bottom = box.y + box.h;
    outgoing.sort((a, b) => a.target.x - b.target.x);
    if (!obstacles.some(b => b.y >= bottom && b.x < box.x + box.w && box.x < b.x + b.w)) {
      spread(outgoing, box.w - 40, 24, (edge, offset) => {
        edge.x = middle(box) + offset;
        edge.points = [[edge.x, bottom + 1]];
      });
      continue;
    }
    const side = box.x === left + pad ? -1 : 1;
    const x = side < 0 ? box.x : box.x + box.w;
    spread(outgoing, box.h - 28, 16, (edge, offset) => {
      const y = box.y + box.h / 2 - side * offset;
      edge.points = [[x + side, y]];
      detours.push({edge, x, y, side});
    });
  }
  for (const column of groupBy(detours, d => d.x).values()) {
    column.sort((a, b) => b.y - a.y);
    // Isolated cards may be separated by just the region padding.
    const first = column[0];
    const next = obstacles.filter(b => b.x >= first.x && b !== first.edge.source);
    const room = first.side < 0 ? pad : Math.min(gap, ...next.map(b => b.x - first.x));
    column.forEach(({edge, x, y, side}, i) => {
      edge.x = x + side * (5 + i * Math.min(11, (room - 8) / column.length));
      edge.points.push([edge.x, y]);
    });
  }
}

// A dependency going straight to a library must pass around the internal row.
function bypass(edges, row) {
  for (const [right, group] of groupBy(edges, edge => edge.x > middle(row))) {
    group.sort((a, b) => a.x - b.x);
    group.forEach((edge, i) => {
      edge.end = right ? row.x + row.w + 17 + i * 12 : row.x - 17 - (group.length - 1 - i) * 12;
    });
  }
}

function tracks(edges, row) {
  // Order turns by destination to reduce crossings between parallel paths.
  edges.sort((a, b) => {
    const dir = Math.sign(a.end - a.x);
    return dir - Math.sign(b.end - b.x) || dir * (b.end - a.end) || dir * (b.x - a.x);
  });
  edges.forEach((edge, i) => {
    const y = row.y - 20 - (edges.length - 1 - i) * lane;
    if (edge.x !== edge.end) edge.points.push([edge.x, y], [edge.end, y]);
    edge.x = edge.end;
  });
}

function entrances(edges) {
  for (const [box, incoming] of groupBy(edges, edge => edge.target)) {
    incoming.sort((a, b) => a.x - b.x);
    spread(incoming, box.w - 32, 24, (edge, offset) => { edge.end = middle(box) + offset; });
  }
}

// Service-to-service links within a row go underneath the cards. Keep their
// ports separate from links continuing down to libraries.
function acrossRow(edges) {
  for (const [box, links] of groupBy(edges, e => e.source)) {
    spread(links, box.w / 4, 14, (edge, offset) => { edge.x = middle(box) + offset; });
  }
  for (const [box, links] of groupBy(edges, e => e.target)) {
    spread(links, box.w / 4, 14, (edge, offset) => { edge.end = middle(box) - box.w / 3 + offset; });
  }
  const distance = e => Math.abs(e.x - e.end);
  edges.sort((a, b) => distance(a) - distance(b));
  edges.forEach((edge, i) => {
    const y = edge.source.y + edge.source.h + 1, track = y + 24 + i * 14;
    edge.points = [[edge.x, y], [edge.x, track], [edge.end, track], [edge.end, y]];
  });
}

// Rendering and hit testing share this polyline with rounded corners.
function rounded(points) {
  const path = [points[0]];
  for (let i = 1; i < points.length - 1; i++) {
    const [x, y] = points[i], a = points[i - 1], b = points[i + 1];
    const r = Math.min(14, Math.hypot(x - a[0], y - a[1]) / 2, Math.hypot(b[0] - x, b[1] - y) / 2);
    for (let j = 0; j <= 6; j++) {
      const t = j / 6, u = 1 - t;
      path.push([x + r * (u*u * Math.sign(a[0] - x) + t*t * Math.sign(b[0] - x)),
        y + r * (u*u * Math.sign(a[1] - y) + t*t * Math.sign(b[1] - y))]);
    }
  }
  path.push(points.at(-1));
  return path;
}

export function placeServices(graph, services, links, left, sizes) {
  const {boxes} = graph;
  const obstacles = [...boxes.values()].filter(b => !b.block && b.kind !== 'service').concat(graph.blocks);
  const above = [], across = [], down = [];
  for (const link of links) {
    const from = boxes.get(link.from), to = boxes.get(link.to);
    // A service can also declare a grant to a shared API above it.
    if (to.kind !== 'service') above.push({link, source: to, target: from, reverse: true});
    else if (from.kind !== 'service') above.push({link, source: from, target: to});
    else (to.node.external ? down : across).push({link, source: from, target: to});
  }
  const internal = [
    {title: 'Служебные модули', cards: services.filter(b => !b.outside)},
    {title: 'Служебные с других уровней', cards: services.filter(b => b.outside && !b.node.external)}
  ].filter(group => group.cards.length);
  const libraries = services.filter(b => b.node.external);
  const direct = above.filter(edge => !edge.target.node.external);
  const through = above.filter(edge => edge.target.node.external);
  const available = graph.width - sizes.margin - left;
  const clearance = through.length ? 17 + through.length * 12 : 0;
  const first = internal.length && measure(internal, available, clearance, sizes);
  const last = libraries.length && measure([{title: 'Внешние библиотеки', cards: libraries}], available, 0, sizes);
  for (const row of [first, last]) {
    if (row) graph.width = Math.max(graph.width, row.w + 2 * (row.clearance + sizes.margin));
  }
  const center = (left + graph.width - sizes.margin) / 2;
  if (first) placeRow(graph, first, center, above, across, sizes);
  if (last) {
    const origin = down.length ? average(down.map(edge => middle(edge.source))) : center;
    placeRow(graph, last, origin, through.concat(down), [], sizes);
  }
  exits(above, obstacles, left, sizes);
  if (first) {
    bypass(through, first);
    entrances(direct);
    tracks(above, first);
  }
  if (last) {
    for (const [box, outgoing] of groupBy(down, e => e.source)) {
      spread(outgoing, box.w / 4, 16, (edge, offset) => {
        edge.x = middle(box) + (across.length ? box.w / 4 : 24) + offset;
        edge.points = [[edge.x, box.y + box.h + 1]];
      });
    }
    const incoming = through.concat(down);
    entrances(incoming);
    tracks(incoming, last);
  }
  for (const edge of above.concat(down)) edge.points.push([edge.end, edge.target.y - 1]);
  acrossRow(across);
  for (const {link, points, reverse} of above.concat(down, across)) {
    graph.routes.push({link, path: [boxes.get(link.from), boxes.get(link.to)],
      points: rounded(reverse ? points.reverse() : points)});
  }
}
