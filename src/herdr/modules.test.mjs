import test from 'node:test';
import assert from 'node:assert/strict';
import {diagramQuestion} from './mods/sdd-modules/agent.js';
import {ModuleDiagram, MOD_NAME, moduleExports} from './mods/sdd-modules/diagram.js';
import {layout, linkAt} from './mods/sdd-modules/layout.js';
import mod from './mods/sdd-modules/mod.json' with {type: 'json'};

const grant = (target, declaredBy) => ({target, declaredBy});
function example() {
  return {basePackage: 'shop', modules: [
    {id: 'sales', parent: '', kind: 'regular', flavor: 'domainComponent', dependencies: [grant('catalog', 'sales')]},
    {id: 'orders', parent: 'sales', kind: 'regular', dependencies: [grant('catalog', 'sales'), grant('pay', 'orders')]},
    {id: 'db.sql', parent: 'orders', kind: 'regular', flavor: 'persistence',
      dependencies: [grant('catalog', 'sales'), grant('pay', 'orders'), grant('log', 'db.sql')]},
    {id: 'pay', parent: 'sales', kind: 'regular', dependencies: [grant('bank','pay')]},
    {id: 'wiring', parent: 'sales', kind: 'regular', compositionRoot: true},
    {id: 'catalog', parent: '', kind: 'regular'},
    {id: 'log', parent: '', kind: 'service', flavor: 'technicalComponent'},
    {id: 'money', parent: '', kind: 'shared'},
    {id: 'currency', parent: 'money', kind: 'shared'},
    {id: 'bank', parent: '', kind: 'service', external: true},
    {id: 'unused', parent: '', kind: 'service', external: true},
    {id: 'bootstrap', parent: '', kind: 'regular', compositionRoot: true}
  ]};
}

const edges = diagram => diagram.links.map(({from,to,type}) => [from.id, to.id, type]);

function questionDiagram(data = example()) {
  const names = new Map();
  data.modules.forEach((node, i) => {
    node.name = node.id;
    node.fullName = node.parent ? names.get(node.parent) + '.' + node.name : node.name;
    names.set(node.id, node.fullName);
    node.package = node.external ? node.fullName : 'shop.' + node.fullName;
    node.line = 5 + i;
  });
  return new ModuleDiagram(data);
}

test('a question about a level distinguishes its cards from outside targets and excludes hidden branches', () => {
  const diagram = questionDiagram(), file = '/shop/modules.yaml';
  const root = diagramQuestion(file, diagram);
  assert.equal(root.topic, 'shop');
  assert.equal(root.title, 'Верхний уровень');
  assert.match(root.details.join(' '), /bank \(библиотека\)/);
  assert.doesNotMatch(root.prompt('Почему?'), /wiring|bootstrap|orders/);
  diagram.show('orders');
  const nested = diagramQuestion(file, diagram);
  assert.equal(nested.topic, 'shop  ›  sales  ›  orders');
  assert.equal(nested.title, 'Подмодули sales.orders');
  assert.deepEqual(nested.details, ['На уровне · db.sql', 'За пределами уровня · catalog, sales.pay, log, money']);
  assert.doesNotMatch(nested.prompt('Почему?'), /bank|unused|wiring|bootstrap/);
});

test('the preview and prompt keep the module and level from before a save or navigation', () => {
  const diagram = questionDiagram();
  diagram.show('orders', 'db.sql');
  diagram.selected.purpose = 'Хранит\n данные "заказа".';
  const question = diagramQuestion('/shop/modules.yaml', diagram);
  diagram.selected.purpose = 'Другое назначение';
  diagram.show('', 'bank');
  const prompt = question.prompt('  Зачем?  ');
  assert.equal(question.title, 'Модуль sales.orders.db.sql');
  assert.deepEqual(question.details, ['regular · persistence · shop.sales.orders.db.sql · строка 7', 'Хранит данные "заказа".']);
  for (const part of [question.file, question.topic, question.title, ...question.details])
    assert.ok(prompt.includes(JSON.stringify(part)));
  assert.match(prompt, /\nЗачем\?\n/);
  assert.match(prompt, /без изменения файлов/);
  assert.doesNotMatch(prompt, /Другое|bank/);
  const library = diagramQuestion('/shop/modules.yaml', diagram, true);
  assert.match(library.title, /Внешний модуль bank/);
  assert.match(library.prompt('Зачем?'), /последняя успешно прочитанная версия/);
});

test('an arrow question identifies both endpoints, inherited grants and individual nested consumers', () => {
  const diagram = questionDiagram(), file = '/shop/modules.yaml';
  diagram.show('sales');
  diagram.select(diagram.links[0]);
  const inherited = diagramQuestion(file, diagram);
  assert.equal(inherited.title, 'Зависимость sales.orders → catalog');
  assert.match(inherited.prompt('Почему?'), /Унаследовано от sales \(строка 5\)/);
  diagram.nodes.get('sales').dependencies.push(grant('bank', 'sales'));
  diagram.show('');
  diagram.select(diagram.links.find(link => link.to.id === 'bank'));
  const projected = diagramQuestion(file, diagram);
  assert.equal(projected.title, 'Зависимость sales → bank');
  assert.match(projected.prompt('Почему?'), /Прямое разрешение .*Из подмодуля sales.pay/);
  assert.match(projected.prompt('Почему?'), /Библиотека/);
  assert.doesNotMatch(projected.prompt('Почему?'), /catalog|sales.orders/);
});

test('the palette opens the top-level diagram with all branches and external packages', () => {
  assert.ok(mod.palette.some(p => p.command === 'tab.new' && p.args.mod === MOD_NAME));
  const diagram = new ModuleDiagram(example());
  assert.deepEqual([...diagram.cards.keys()], ['sales','catalog','log','money','bank','unused']);
  assert.deepEqual(edges(diagram), [
    ['sales','catalog','direct'], ['sales','log','nested'], ['sales','bank','nested']
  ]);
  assert.equal(diagram.links[1].grants[0].source.flavor, 'persistence');
  assert.equal(diagram.selected, undefined);
  assert.equal(diagram.up(), false);
});

test('drill down keeps granted targets and shared APIs, without leaking unrelated branches', () => {
  const diagram = new ModuleDiagram(example());
  assert.equal(diagram.inside(diagram.cards.get('catalog')), false);
  diagram.inside(diagram.cards.get('sales'));
  assert.deepEqual([...diagram.cards.keys()], ['orders','pay','catalog','log','bank','money']);
  assert.deepEqual(edges(diagram), [
    ['orders','catalog','inherited'], ['orders','pay','direct'], ['orders','log','nested'], ['pay','bank','direct']
  ]);
  assert.equal(diagram.cards.get('orders').flavor, undefined);
  assert.equal(diagram.parent.children.length, 2);
  diagram.inside(diagram.cards.get('orders'));
  assert.deepEqual(diagram.path().map(n => n.id), ['sales', 'orders']);
  assert.deepEqual(edges(diagram), [
    ['db.sql','catalog','inherited'], ['db.sql','pay','inherited'], ['db.sql','log','direct']
  ]);
  assert.equal(diagram.links[0].grants[0].by.id, 'sales');
  assert.ok(diagram.up());
  assert.equal(diagram.selected.id, 'orders');
  assert.ok(diagram.up());
  assert.equal(diagram.selected.id, 'sales');
  diagram.inside(diagram.cards.get('money'));
  assert.deepEqual([...diagram.cards.keys()], ['currency']);
});

test('nested shared APIs and service grants only appear inside their declaring parent', () => {
  const diagram = new ModuleDiagram({modules: [
    {id: 'sales', parent: '', kind: 'regular'},
    {id: 'log', parent: '', kind: 'service'},
    {id: 'sales.log', parent: 'sales', kind: 'service'},
    {id: 'money', parent: 'sales', kind: 'shared'},
    {id: 'orders', parent: 'sales', kind: 'shared'},
    {id: 'submit', parent: 'orders', kind: 'regular',
      dependencies: [grant('sales.log', 'submit'), grant('log', 'submit')]},
    {id: 'catalog', parent: '', kind: 'regular'},
    {id: 'search', parent: 'catalog', kind: 'regular'}
  ]});
  assert.deepEqual(edges(diagram), [['sales', 'log', 'nested']]);
  assert.deepEqual([...diagram.cards.keys()], ['sales', 'log', 'catalog']);
  diagram.show('sales');
  assert.deepEqual(edges(diagram), [['orders', 'sales.log', 'nested'], ['orders', 'log', 'nested']]);
  diagram.show('orders');
  assert.deepEqual(edges(diagram), [['submit', 'sales.log', 'direct'], ['submit', 'log', 'direct']]);
  assert.deepEqual([...diagram.cards.keys()], ['submit', 'sales.log', 'log', 'money']);
  diagram.show('catalog');
  assert.deepEqual([...diagram.cards.keys()], ['search']);
});

test('shared children see inherited grants and automatic APIs above the shared chain', () => {
  const diagram = new ModuleDiagram({modules: [
    {id: 'sales', parent: '', kind: 'regular'},
    {id: 'currency', parent: '', kind: 'shared', external: true},
    {id: 'money', parent: '', kind: 'shared'},
    {id: 'pricing', parent: 'sales', kind: 'shared', dependencies: [grant('tax', 'pricing')]},
    {id: 'tax', parent: 'sales', kind: 'shared'},
    {id: 'limits', parent: 'sales', kind: 'shared'},
    {id: 'rates', parent: 'pricing', kind: 'shared', dependencies: [grant('tax', 'pricing')]}
  ]});
  diagram.show('pricing');
  assert.deepEqual([...diagram.cards.keys()], ['rates', 'tax', 'currency', 'money']);
  assert.deepEqual(edges(diagram), [['rates', 'tax', 'inherited']]);
});

test('composition roots never create a search result, extra level or navigation target', () => {
  const root = {id: 'start', parent: '', compositionRoot: true};
  const leaf = {id: 'a', name: 'app', fullName: 'app', package: 'shop.app', parent: '', kind: 'regular'};
  const diagram = new ModuleDiagram({modules: [root, leaf, {id: 'wiring', parent: 'a', compositionRoot: true}]});
  assert.deepEqual([...diagram.nodes.keys()], ['a']);
  assert.equal(diagram.inside(diagram.cards.get('a')), false);
  assert.deepEqual(diagram.find('wiring'), []);
  assert.equal(new ModuleDiagram({modules: [root]}).cards.size, 0);
});

test('a single arrow keeps the distinct consumers that share a target', () => {
  const data = example();
  data.modules[0].dependencies.push(grant('bank', 'sales'));
  data.modules[1].dependencies.push(grant('bank', 'sales'));
  const diagram = new ModuleDiagram(data);
  const links = diagram.links.filter(l => l.to.id === 'bank');
  assert.equal(links.length, 1);
  assert.equal(links[0].type, 'direct');
  assert.deepEqual(links[0].grants.map(g => g.source.id), ['sales','pay']);
});

function inheritedExample() {
  const dependencies = ['inventory', 'payments', 'log', 'vendor.sdk'].map(id => grant(id, 'orders'));
  return {basePackage: 'shop', modules: [
    {id: 'orders', parent: '', kind: 'regular', dependencies},
    ...['place', 'cancel', 'confirm'].map(id => ({id, parent: 'orders', kind: 'regular',
      inheritParentDependencies: true, dependencies: [...dependencies]})),
    {id: 'inventory', parent: '', kind: 'regular'},
    {id: 'payments', parent: '', kind: 'regular'},
    {id: 'log', parent: '', kind: 'service'},
    {id: 'vendor.sdk', parent: '', kind: 'service', external: true},
    {id: 'money', parent: '', kind: 'shared'}
  ]};
}

test('an external alias labels one library across search, arrows, inherited rows and reloads', () => {
  const data = inheritedExample();
  const library = data.modules.find(node => node.id === 'vendor.sdk');
  library.alias = 'bankSdk';
  const diagram = questionDiagram(data);
  const node = diagram.cards.get(library.id);
  assert.equal(node.label, 'bankSdk');
  for (const term of ['BANKSDK', 'bank', 'vendor.sdk', 'vendor']) {
    assert.deepEqual(diagram.find(term), [node]);
  }
  const file = '/shop/modules.yaml';
  diagram.select(diagram.links.find(link => link.to === node));
  const question = diagramQuestion(file, diagram);
  assert.equal(question.title, 'Зависимость orders → bankSdk');
  assert.match(question.prompt('Зачем?'), /vendor\.sdk/);
  diagram.show('orders');
  assert.ok(diagram.blocks.get(node).members.includes(node));
  diagram.select(diagram.arrows[0]);
  assert.match(diagramQuestion(file, diagram).details.join(' '), /bankSdk \(библиотека vendor\.sdk\)/);
  diagram.select(node);
  library.alias = 'paymentSdk';
  const reloaded = new ModuleDiagram(data, diagram);
  assert.equal(reloaded.selected.id, library.id);
  assert.equal(reloaded.selected.label, 'paymentSdk');
  assert.deepEqual(reloaded.find('bankSdk'), []);
  delete library.alias;
  assert.equal(new ModuleDiagram(data, reloaded).selected.label, 'vendor.sdk');
});

test('three consumers share one block of four inherited targets with separate clickable rows', () => {
  const diagram = questionDiagram(inheritedExample());
  assert.equal(diagram.arrows.length, 4); // Direct grants on the parent stay separate.
  diagram.show('orders');
  assert.equal(diagram.links.length, 12);
  assert.equal(diagram.arrows.length, 3);
  assert.equal(diagram.blocks.has(diagram.nodes.get('money')), false);
  for (const width of [350, 1000]) {
    const graph = layout(diagram, width);
    assert.equal(graph.blocks.length, 1);
    assert.equal(graph.boxes.size, diagram.cards.size);
    assert.equal(graph.regions[1].count, 5);
    const [block] = graph.blocks;
    let bottom = block.y + graph.blockHeader;
    for (const node of block.node.members) {
      const row = graph.boxes.get(node);
      assert.ok(row.y >= bottom && row.x > block.x && row.x + row.w < block.x + block.w);
      bottom = row.y + row.h;
      assert.ok(bottom < block.y + block.h);
      diagram.select(node);
      assert.equal(diagram.selected, node);
      assert.equal(diagram.selectedLink, undefined);
    }
    assert.equal(graph.routes.length, 3);
    for (const {link, endY} of graph.routes) {
      assert.equal(link.to, block.node);
      assert.equal(link.type, 'inherited');
      assert.equal(linkAt(graph, block.x - 1, endY, 5), link);
      assert.equal(linkAt(graph, block.x + 1, endY, 5), undefined);
      assert.deepEqual(link.links, diagram.links.filter(edge => edge.from === link.from));
    }
  }
});

test('unequal inheritance, direct grants and nested uses never create extra permissions', () => {
  const data = inheritedExample();
  const confirm = data.modules.find(node => node.id === 'confirm');
  confirm.kind = 'service';
  confirm.dependencies = confirm.dependencies.slice(2);
  const diagram = questionDiagram(data);
  diagram.show('orders');
  const targets = from => diagram.arrows.filter(arrow => arrow.from.id === from)
    .map(arrow => arrow.to.members.map(member => member.id));
  assert.deepEqual(targets('confirm'), [['log', 'vendor.sdk']]);
  assert.deepEqual(targets('cancel'), [['inventory', 'payments'], ['log', 'vendor.sdk']]);
  confirm.dependencies = [grant('log', 'confirm'), grant('vendor.sdk', 'orders')];
  data.modules.push({id: 'submit', parent: 'place', kind: 'regular', dependencies: [grant('vendor.sdk', 'submit')]});
  const mixed = questionDiagram(data);
  mixed.show('orders');
  assert.deepEqual([...mixed.blocks.keys()].map(node => node.id), ['inventory', 'payments']);
  assert.ok(mixed.arrows.some(link => link.to.id === 'log' && link.type === 'direct'));
  assert.ok(mixed.arrows.some(link => link.to.id === 'vendor.sdk' && link.grants.length === 2));
});

test('a grouped arrow retains each grant, its question and its selection after reload', () => {
  const data = example();
  const diagram = questionDiagram(data);
  diagram.show('orders');
  const arrow = diagram.arrows.find(link => link.links);
  diagram.select(arrow);
  assert.equal(diagram.selected.id, 'db.sql');
  const question = diagramQuestion('/shop/modules.yaml', diagram);
  assert.equal(question.title, 'Унаследованные зависимости sales.orders.db.sql');
  assert.match(question.details.join(' '), /catalog · Унаследовано от sales \(строка 5\)/);
  assert.match(question.details.join(' '), /sales.pay · Унаследовано от sales.orders \(строка 6\)/);
  assert.doesNotMatch(question.details.join(' '), /\blog\b|money/);
  const reloaded = new ModuleDiagram(data, diagram);
  assert.ok(reloaded.arrows.includes(reloaded.selectedLink));
  reloaded.select(reloaded.selectedLink.links[0]);
  assert.equal(reloaded.selected.id, 'catalog');
  assert.equal(reloaded.selectedLink.grants[0].by.id, 'sales');
  data.modules.find(node => node.id === 'db.sql').dependencies.shift();
  const changed = new ModuleDiagram(data, diagram);
  assert.equal(changed.selected.id, 'db.sql');
  assert.equal(changed.selectedLink, undefined);
});

test('search across levels prefers exact local names and includes flavor and JVM package', () => {
  const diagram = new ModuleDiagram({basePackage: 'shop', modules: [
    {id: 'a', parent: '', name: 'orders', fullName: 'orders', package: 'shop.orders', purpose: 'Счёт'},
    {id: 'b', parent: 'a', name: 'order', fullName: 'orders.order', package: 'shop.orders.internal.order',
      flavor: 'domainModel', kind: 'regular'}
  ]});
  assert.deepEqual(diagram.find('  OrDeR ').map(n => n.id), ['b', 'a']);
  for (const term of ['domainmodel', 'internal.order', 'REGULAR']) {
    assert.equal(diagram.find(term)[0].parent, 'a');
  }
  assert.equal(diagram.find('счёт')[0].id, 'a');
  assert.deepEqual(diagram.find(' '), []);
});

test('reload preserves level and selection and retreats to a surviving ancestor', () => {
  const data = example();
  const diagram = new ModuleDiagram(data);
  diagram.show('orders', 'db.sql');
  data.modules.find(m => m.id === 'db.sql').flavor = 'adapter';
  const changed = new ModuleDiagram(data, diagram);
  assert.equal(changed.selected.flavor, 'adapter');
  assert.equal(changed.parent.id, 'orders');
  data.modules = data.modules.filter(m => m.id !== 'db.sql');
  const removed = new ModuleDiagram(data, changed);
  assert.equal(removed.selected, undefined);
  assert.equal(removed.parent.id, 'sales');
  const empty = new ModuleDiagram({basePackage: 'shop', modules: []}, removed);
  assert.equal(empty.parent, undefined);
  assert.equal(empty.cards.size, 0);
});

test('an arrow opens its target and keeps the exact consumer while the grant exists', () => {
  const data = example();
  const catalog = data.modules.find(m => m.id === 'catalog');
  catalog.dependencies = [grant('log', 'catalog')];
  const diagram = new ModuleDiagram(data);
  const nested = diagram.links.find(l => l.from.id === 'sales' && l.to.id === 'log');
  diagram.select(nested);
  assert.equal(diagram.selected.id, 'log');
  assert.equal(diagram.selectedLink.grants[0].source.id, 'db.sql');
  const reloaded = new ModuleDiagram(data, diagram);
  assert.ok(reloaded.links.includes(reloaded.selectedLink));
  assert.equal(reloaded.selectedLink.from.id, 'sales');
  assert.equal(reloaded.selectedLink.to, reloaded.selected);
  data.modules.find(m => m.id === 'db.sql').dependencies = [];
  const removed = new ModuleDiagram(data, reloaded);
  assert.equal(removed.selected.id, 'log');
  assert.equal(removed.selectedLink, undefined);
  removed.select(removed.links[0]);
  removed.select(removed.selected);
  assert.equal(removed.selectedLink, undefined);
  removed.select(removed.links[0]);
  removed.show('sales');
  assert.equal(removed.selectedLink, undefined);
  assert.equal(removed.selected, undefined);
});

test('export badges distinguish all owned packages, no exports and an explicit API', () => {
  assert.deepEqual(moduleExports(null), {mode: 'all', label: 'Всё', full: 'Все собственные пакеты'});
  assert.deepEqual(moduleExports([]), {mode: 'none', label: 'Нет', full: 'Нет экспортируемых пакетов'});
  assert.deepEqual(moduleExports(['api', 'events'], 11),
    {mode: 'some', label: 'api, events', extra: 0, full: 'api, events'});
});

test('short export previews leave the hidden count and full package names available', () => {
  const packages = ['events', 'metrics', 'diagnostics'];
  const full = 'events, metrics, diagnostics';
  assert.deepEqual(moduleExports(packages, 18), {mode: 'some', label: 'events, metrics', extra: 1, full});
  assert.deepEqual(moduleExports(packages, 7), {mode: 'some', label: 'events', extra: 2, full});
  const long = 'payments.bank.confirmation';
  assert.deepEqual(moduleExports([long, 'api'], 7),
    {mode: 'some', label: long, extra: 1, full: long + ', api'});
  assert.equal(moduleExports(packages).full, full);
});

test('purpose previews preserve the full description and reserve space in isolated rows', () => {
  const purpose = 'Проверяет заказ,\n  рассчитывает цену и запрашивает оплату. '.repeat(3);
  const diagram = new ModuleDiagram({modules: [
    {id: 'a', parent: '', purpose}, {id: 'b', parent: ''}, {id: 'c', parent: '', purpose: 'Каталог'},
    {id: 'vendor', parent: '', external: true, purpose: 'Клиент банка'}
  ]});
  for (const width of [300, 900]) {
    const graph = layout(diagram, width);
    const [a,b,c,vendor] = [...graph.boxes.values()];
    assert.equal(a.node.purpose, purpose);
    assert.equal(a.purpose.length, 3);
    assert.equal(a.purpose.join(' '), purpose.trim().replace(/\s+/g, ' '));
    assert.deepEqual(b.purpose, []);
    assert.deepEqual(vendor.purpose, ['Клиент банка']);
    assert.ok(a.h > c.h && c.h > b.h);
    assert.ok(c.y > a.y + a.h && c.y + c.h <= graph.height);
  }
});

test('hit testing follows curves, arrowheads and dashed lanes but excludes cards and whitespace', () => {
  const diagram = new ModuleDiagram(example());
  diagram.show('sales');
  for (const width of [500, 1000]) {
    const graph = layout(diagram, width);
    assert.equal(linkAt(graph, 0, 0, 8), undefined);
    for (const {link, bends, path, endY} of graph.routes) {
      const target = path.at(-1);
      assert.equal(linkAt(graph, target.x - 1, endY, 5), link);
      assert.equal(linkAt(graph, target.x + 1, endY, 8), undefined);
      const {x, y, tx, ty, mid} = bends[0];
      assert.equal(linkAt(graph, (x + 6*mid + tx) / 8, (y + ty) / 2, 2), link);
      for (const lane of path.slice(1, -1)) {
        assert.equal(linkAt(graph, lane.x + lane.w / 2, lane.y + 4, 8), link);
      }
    }
    const inherited = graph.routes.find(r => r.link.type === 'inherited');
    assert.ok(inherited.path.length > 2);
    diagram.select(inherited.link);
    assert.equal(diagram.selectedLink.grants[0].by.id, 'sales');
  }
});

test('a pointer within reach of two nearby arrows selects the nearer stroke', () => {
  const graph = {boxes: new Map(), routes: [
    {link: 'upper', points: [[10, 20], [110, 20]]},
    {link: 'lower', points: [[10, 30], [110, 30]]}
  ]};
  assert.equal(linkAt(graph, 40, 24, 8), 'upper');
  assert.equal(linkAt(graph, 40, 26, 8), 'lower');
  assert.equal(linkAt(graph, 40, 39, 8), undefined);
});

test('only arrows to other levels and libraries cross the right boundary', () => {
  const diagram = new ModuleDiagram(example());
  for (const [level, local] of [
    ['', ['sales', 'catalog', 'log', 'money']],
    ['sales', ['orders', 'pay']],
    ['orders', ['db.sql']]
  ]) {
    diagram.show(level);
    for (const width of [300, 1000, 1800]) {
      const graph = layout(diagram, width);
      const [inside, outside] = graph.regions;
      assert.deepEqual(graph.regions.map(r => [r.outside, r.count]),
        [[false, local.length], [true, diagram.cards.size - local.length]]);
      assert.ok(inside.x + inside.w < outside.x);
      for (const [node, box] of graph.boxes) {
        const area = local.includes(node.id) ? inside : outside;
        assert.ok(box.x >= area.x && box.x + box.w <= area.x + area.w);
        assert.ok(box.y >= area.y + graph.header && box.y + box.h <= area.y + area.h);
      }
      for (const {path, link} of graph.routes) {
        assert.ok(path.slice(0, -1).every(box => box.x + box.w < inside.x + inside.w));
        assert.equal(path.at(-1).x > outside.x, !local.includes(link.to.id));
      }
    }
  }
});

test('isolated modules use the available width without an empty region', () => {
  for (const external of [false, true]) {
    const modules = example().modules.filter(m => !m.parent && !!m.external === external)
      .map(m => ({...m, dependencies: []}));
    const diagram = new ModuleDiagram({modules});
    const graph = layout(diagram, 330);
    assert.equal(graph.boxes.size, diagram.cards.size);
    assert.deepEqual(graph.regions.map(r => r.outside), [external]);
    assert.ok(graph.width <= 330);
  }
});

function assertKindsSeparate(graph) {
  const byKind = new Map();
  for (const {node, x, y, w, h} of graph.boxes.values()) {
    const area = byKind.get(node.kind) ?? {left: x, right: x + w, top: y, bottom: y + h};
    area.left = Math.min(area.left, x);
    area.right = Math.max(area.right, x + w);
    area.top = Math.min(area.top, y);
    area.bottom = Math.max(area.bottom, y + h);
    byKind.set(node.kind, area);
    assert.ok(graph.bands.some(band => band.kind === node.kind && band.x <= x && band.y <= y &&
      x + w <= band.x + band.w && y + h <= band.y + band.h), node.id);
  }
  for (const [kind, a] of byKind) {
    for (const [other, b] of byKind) {
      if (kind === other) continue;
      assert.ok(a.right < b.left || b.right < a.left || a.bottom < b.top || b.bottom < a.top,
        kind + ' overlaps ' + other);
    }
  }
}

test('interleaved kinds stay together across columns, isolated rows and external modules', () => {
  const diagram = new ModuleDiagram({modules: [
    {id: 'checkout', parent: '', kind: 'regular', dependencies: [grant('orders', 'checkout'), grant('client', 'checkout')]},
    {id: 'log', parent: '', kind: 'service', dependencies: [grant('client', 'log')]},
    {id: 'money', parent: '', kind: 'shared'},
    {id: 'orders', parent: '', kind: 'regular', dependencies: [grant('bank', 'orders')]},
    {id: 'dates', parent: '', kind: 'shared', dependencies: [grant('money', 'dates')]},
    {id: 'bank', parent: '', kind: 'service', dependencies: [grant('client', 'bank')]},
    {id: 'catalog', parent: '', kind: 'regular'},
    {id: 'clock', parent: '', kind: 'service'},
    {id: 'currency', parent: '', kind: 'shared', external: true},
    {id: 'client', parent: '', kind: 'service', external: true},
    {id: 'unused', parent: '', kind: 'shared', external: true}
  ]});
  for (const width of [320, 1000, 2100]) {
    const graph = layout(diagram, width);
    assertKindsSeparate(graph);
    assert.equal(graph.boxes.size, diagram.cards.size);
    for (const {points} of graph.routes) {
      for (const {node, x, y, w, h} of graph.boxes.values()) {
        assert.ok(!points.some(([px, py]) => x < px && px < x + w && y < py && py < y + h), node.id);
      }
    }
  }
});

test('kinds with independent columns sit side by side and a single kind keeps one area', () => {
  const diagram = new ModuleDiagram({modules: [
    {id: 'orders', parent: '', kind: 'regular', dependencies: [grant('bank', 'orders')]},
    {id: 'catalog', parent: '', kind: 'regular', dependencies: [grant('log', 'catalog')]},
    {id: 'log', parent: '', kind: 'service'},
    {id: 'bank', parent: '', kind: 'service'},
    {id: 'money', parent: '', kind: 'shared'},
    {id: 'amount', parent: 'money', kind: 'shared'},
    {id: 'currency', parent: 'money', kind: 'shared'}
  ]});
  const graph = layout(diagram, 1000);
  assertKindsSeparate(graph);
  const [regular, service] = graph.bands;
  assert.equal(regular.y, service.y);
  assert.ok(regular.x + regular.w < service.x);
  diagram.show('money');
  const nested = layout(diagram, 1000);
  assertKindsSeparate(nested);
  assert.deepEqual(nested.bands.map(b => b.kind), ['shared']);
});

test('an isolated card stays clear of the gap used by arrows between kinds', () => {
  const diagram = new ModuleDiagram({modules: [
    {id: 'orders', parent: '', kind: 'regular', dependencies: [grant('bank', 'orders'), grant('money', 'orders')]},
    {id: 'bank', parent: '', kind: 'service'},
    {id: 'catalog', parent: '', kind: 'regular'},
    {id: 'money', parent: '', kind: 'shared'}
  ]});
  const graph = layout(diagram, 350);
  const card = graph.boxes.get(diagram.nodes.get('catalog'));
  for (const {path: [from, to]} of graph.routes) {
    assert.ok(card.x + card.w <= from.x + from.w || card.x >= to.x);
  }
});

test('a mixed inherited block follows the bands with one arrow even across an unrelated service', () => {
  const data = inheritedExample();
  const dependencies = ['money', 'log', 'inventory', 'vendor.sdk', 'payments'].map(id => grant(id, 'orders'));
  data.modules[0].dependencies = dependencies;
  for (const child of data.modules.filter(node => node.parent === 'orders')) child.dependencies = dependencies;
  data.modules.push({id: 'audit', parent: '', kind: 'service'});
  data.modules[1].dependencies = [...dependencies, grant('audit', 'place')];
  const diagram = questionDiagram(data);
  diagram.show('orders');
  for (const width of [350, 1400]) {
    const graph = layout(diagram, width);
    assertKindsSeparate(graph);
    assert.equal(graph.blocks.length, 1);
    const [block] = graph.blocks;
    const order = ['inventory', 'payments', 'log', 'vendor.sdk', 'money'];
    assert.deepEqual(block.node.members.map(node => node.id), order);
    const audit = graph.boxes.get(diagram.nodes.get('audit'));
    assert.ok(audit.x + audit.w < block.x);
    assert.equal(graph.routes.length, 4);
    for (const {link, endY} of graph.routes.filter(route => route.link.links)) {
      assert.deepEqual(link.links.map(edge => edge.to.id), order);
      assert.equal(linkAt(graph, block.x - 1, endY, 5), link);
    }
  }
});

test('long arrows bypass intermediate cards and every card fits within the diagram', () => {
  const data = example();
  data.modules.find(m => m.id === 'catalog').dependencies = [grant('log', 'catalog')];
  const diagram = new ModuleDiagram(data);
  for (const width of [295, 1000, 1900]) {
    const graph = layout(diagram, width);
    const boxes = [...graph.boxes.values()];
    assert.equal(boxes.length, diagram.cards.size);
    const overlaps = (a,b) => a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h;
    for (const box of boxes) {
      assert.ok(box.x >= 0 && box.y >= 0 && box.x + box.w <= graph.width && box.y + box.h <= graph.height);
      assert.ok(!boxes.some(other => other !== box && overlaps(box, other)));
    }
    const long = graph.routes.find(route => route.path.length === 3);
    assert.ok(long);
    assert.ok(!boxes.some(box => overlaps(box, long.path[1])));
    for (const {path, startY, endY} of graph.routes) {
      assert.ok(startY > path[0].y && startY < path[0].y + path[0].h);
      assert.ok(endY > path.at(-1).y && endY < path.at(-1).y + path.at(-1).h);
      for (let i = 1; i < path.length; i++) assert.ok(path[i-1].x + path[i-1].w < path[i].x);
    }
    const fan = graph.routes.filter(r => r.link.from.id === 'sales').sort((a,b) => a.startY - b.startY);
    const bends = fan.map(({path}) => path[1].y + path[1].h / 2);
    assert.deepEqual(bends, [...bends].sort((a,b) => a - b));
  }
});
