import test from 'node:test';
import assert from 'node:assert/strict';
import {diagramQuestion} from './mods/sdd-modules/agent.js';
import {ModuleDiagram, MOD_NAME} from './mods/sdd-modules/diagram.js';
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

function questionDiagram() {
  const data = example();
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
