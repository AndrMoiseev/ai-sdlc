import test from 'node:test';
import assert from 'node:assert/strict';
import {diagramQuestion} from './mods/sdd-modules/agent.js';
import {ModuleDiagram, MOD_NAME, moduleExports, moduleReadArgs, moduleStacks} from './mods/sdd-modules/diagram.js';
import {layout, linkAt} from './mods/sdd-modules/layout.js';
import mod from './mods/sdd-modules/mod.json' with {type: 'json'};

const grant = (target, declaredBy) => ({target, declaredBy});
function example() {
  return {stack: 'kotlin', basePackage: 'shop', modules: [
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

test('the selected stack controls the reader, search and question context with no base package', () => {
  const file = '/shop/modules.yaml';
  for (const stack of ['java', 'kotlin', 'go', 'python']) {
    assert.deepEqual(moduleReadArgs(stack, file), ['modules', stack, 'read', '--file', file]);
  }
  assert.throws(() => moduleReadArgs(undefined, file), /стек/);
  assert.throws(() => moduleReadArgs('toString', file), /стек/);
  assert.equal(moduleStacks.python.packageLabel, 'Имя импорта Python');
  const data = {stack: 'python', sourceRoot: 'src', basePackage: '', modules: [
    {id: 'a', kind: 'regular', parent: '', name: 'orders', fullName: 'orders', package: 'orders'},
    {id: 'b', kind: 'regular', parent: 'a', name: 'pay', fullName: 'orders.pay', package: 'orders.internal.pay'}
  ]};
  const diagram = new ModuleDiagram(data);
  assert.equal(diagram.find('orders.internal.pay')[0].id, 'b');
  diagram.show('a');
  const question = diagramQuestion(file, diagram);
  assert.equal(question.topic, 'src  ›  orders');
  assert.match(question.prompt('Почему?'), /Стек · python/);
  assert.equal(new ModuleDiagram({...data, sourceRoot: '.'}).rootLabel, 'Корень проекта');
  assert.equal(new ModuleDiagram({...data, basePackage: 'shop'}).rootLabel, 'shop');
});

test('Java and Kotlin use JVM packages and keep their own stack in the question', () => {
  for (const [stack, title] of [['java', 'Java'], ['kotlin', 'Kotlin/JVM']]) {
    const diagram = questionDiagram({...example(), stack});
    assert.equal(moduleStacks[stack].title, title);
    assert.equal(moduleStacks[stack].packageLabel, 'JVM-пакет');
    assert.equal(diagram.find('shop.sales.orders')[0].id, 'orders');
    const question = diagramQuestion('/shop/modules.yaml', diagram);
    assert.ok(question.prompt('Почему?').includes('Стек · ' + stack));
  }
});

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

test('the detail window follows links independently of the highlighted card and the question follows the window', () => {
  const diagram = questionDiagram(), file = '/shop/modules.yaml';
  diagram.show('', 'money');
  const selected = diagram.selected;
  assert.equal(diagram.details, undefined);
  assert.equal(diagramQuestion(file, diagram).title, 'Модуль money');
  const sales = diagram.cards.get('sales');
  diagram.inspect(sales);
  assert.equal(diagramQuestion(file, diagram).title, 'Модуль sales');
  const link = diagram.links.find(l => l.from === sales && l.to.id === 'catalog');
  diagram.inspect(link);
  diagram.inspect(link.to);
  assert.equal(diagramQuestion(file, diagram).title, 'Модуль catalog');
  assert.equal(diagram.selected, selected);
  diagram.detailHistory.pop();
  assert.equal(diagramQuestion(file, diagram).title, 'Зависимость sales → catalog');
  diagram.closeDetails();
  assert.equal(diagram.details, undefined);
  assert.equal(diagram.selected, selected);
  assert.equal(diagramQuestion(file, diagram).title, 'Модуль money');
});

test('reload updates the open module and history without selecting it or keeping removed cards', () => {
  const data = example(), diagram = questionDiagram(data);
  const sales = diagram.cards.get('sales');
  diagram.inspect(sales);
  diagram.inspect(diagram.cards.get('unused'));
  data.modules.find(node => node.id === 'unused').purpose = 'Новое описание';
  const refreshed = new ModuleDiagram(data, diagram);
  assert.equal(refreshed.selected, undefined);
  assert.equal(refreshed.details.purpose, 'Новое описание');
  assert.equal(refreshed.detailHistory[0], refreshed.cards.get('sales'));
  assert.notEqual(refreshed.detailHistory[0], sales);
  data.modules = data.modules.filter(node => node.id !== 'unused');
  assert.equal(new ModuleDiagram(data, refreshed).details, undefined);
  assert.ok(refreshed.inside(refreshed.cards.get('sales')));
  assert.equal(refreshed.details, undefined);
});

test('declaration warnings and implementation questions stay separate from the module purpose', () => {
  const data = example();
  data.warnings = [{location: {line: 12, pointer: '/modules/sales/note'}, message: 'Поле пропущено.'}];
  const sales = data.modules.find(n => n.id === 'sales');
  sales.purpose = 'Оформляет заказ.';
  sales.questions = ['Почему ставка налога зависит от региона?'];
  const diagram = questionDiagram(data);
  assert.deepEqual(diagram.warnings, ['modules.yaml:12 /modules/sales/note · Поле пропущено.']);
  diagram.inspect(diagram.cards.get('sales'));
  const question = diagramQuestion('/shop/modules.yaml', diagram);
  assert.deepEqual(question.details.slice(1), [sales.purpose, 'Вопрос к реализации · ' + sales.questions[0]]);
  assert.ok(question.prompt('Где проверить?').includes(sales.questions[0]));
  diagram.show('sales', 'orders');
  assert.doesNotMatch(diagramQuestion('/shop/modules.yaml', diagram).prompt('Что здесь?'), /ставка налога/);
});

test('a dependency question identifies both endpoints, inherited grants and individual nested consumers', () => {
  const diagram = questionDiagram(), file = '/shop/modules.yaml';
  diagram.show('sales');
  diagram.inspect(diagram.links[0]);
  const inherited = diagramQuestion(file, diagram);
  assert.equal(inherited.title, 'Зависимость sales.orders → catalog');
  assert.match(inherited.prompt('Почему?'), /Унаследовано от sales \(строка 5\)/);
  diagram.nodes.get('sales').dependencies.push(grant('bank', 'sales'));
  diagram.show('');
  diagram.inspect(diagram.links.find(link => link.to.id === 'bank'));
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
  return {stack: 'kotlin', basePackage: 'shop', modules: [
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
  diagram.inspect(diagram.links.find(link => link.to === node));
  const question = diagramQuestion(file, diagram);
  assert.equal(question.title, 'Зависимость orders → bankSdk');
  assert.match(question.prompt('Зачем?'), /vendor\.sdk/);
  diagram.show('orders');
  assert.ok(diagram.blocks.get(node).members.includes(node));
  diagram.inspect(diagram.badges.get(diagram.nodes.get('place')));
  assert.match(diagramQuestion(file, diagram).details.join(' '), /bankSdk \(библиотека vendor\.sdk\)/);
  diagram.show('orders', node.id);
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
  assert.equal(diagram.arrows.length, 0);
  assert.equal(diagram.badges.size, 3);
  assert.equal(diagram.blocks.has(diagram.nodes.get('money')), false);
  for (const width of [350, 1000]) {
    const graph = layout(diagram, width);
    assert.equal(graph.blocks.length, 1);
    assert.equal(graph.boxes.size, diagram.cards.size);
    assert.equal(graph.regions.filter(r => r.outside).reduce((n, r) => n + r.count, 0), 5);
    const [block] = graph.blocks;
    let bottom = block.y + graph.blockHeader;
    for (const node of block.node.members) {
      const row = graph.boxes.get(node);
      assert.ok(row.y >= bottom && row.x > block.x && row.x + row.w < block.x + block.w);
      bottom = row.y + row.h;
      assert.ok(bottom < block.y + block.h);
      diagram.inspect(node);
      assert.equal(diagram.details, node);
      assert.equal(diagram.selected, undefined);
      diagram.closeDetails();
    }
    assert.equal(graph.routes.length, 0);
    for (const [from, badge] of diagram.badges) {
      assert.equal(graph.boxes.get(from).badge, badge);
      assert.deepEqual(badge.links.map(link => link.to), block.node.members);
      assert.deepEqual(badge.links, diagram.links.filter(edge => edge.from === from));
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
  const targets = from => diagram.badges.get(diagram.nodes.get(from)).links.map(link => link.to.id);
  assert.deepEqual(targets('confirm'), ['log', 'vendor.sdk']);
  assert.deepEqual(targets('cancel'), ['inventory', 'payments', 'log', 'vendor.sdk']);
  assert.equal(layout(diagram, 900).blocks.length, 2);
  confirm.dependencies = [grant('log', 'confirm'), grant('vendor.sdk', 'orders')];
  data.modules.push({id: 'submit', parent: 'place', kind: 'regular', dependencies: [grant('vendor.sdk', 'submit')]});
  const mixed = questionDiagram(data);
  mixed.show('orders');
  assert.deepEqual([...mixed.blocks.keys()].map(node => node.id), ['inventory', 'payments']);
  assert.ok(mixed.arrows.some(link => link.to.id === 'log' && link.type === 'direct'));
  const place = mixed.nodes.get('place');
  const nested = mixed.arrows.find(link => link.to.id === 'vendor.sdk');
  assert.equal(nested.type, 'nested');
  assert.deepEqual(nested.grants.map(g => g.source.id), ['submit']);
  const inherited = mixed.badges.get(place).links.find(link => link.to === nested.to);
  assert.deepEqual(inherited.grants.map(g => g.by.id), ['orders']);
  mixed.inspect(inherited);
  assert.equal(new ModuleDiagram(data, mixed).details.type, 'inherited');
  mixed.inspect(nested);
  assert.equal(new ModuleDiagram(data, mixed).details.type, 'nested');
});

test('an inheritance badge retains each grant and its question independently of the selection after reload', () => {
  const data = example();
  const diagram = questionDiagram(data);
  diagram.show('orders', 'money');
  diagram.inspect(diagram.badges.get(diagram.nodes.get('db.sql')));
  assert.equal(diagram.selected.id, 'money');
  const question = diagramQuestion('/shop/modules.yaml', diagram);
  assert.equal(question.title, 'Унаследованные зависимости sales.orders.db.sql');
  assert.match(question.details.join(' '), /catalog · Унаследовано от sales \(строка 5\)/);
  assert.match(question.details.join(' '), /sales.pay · Унаследовано от sales.orders \(строка 6\)/);
  assert.doesNotMatch(question.details.join(' '), /\blog\b|money/);
  const reloaded = new ModuleDiagram(data, diagram);
  assert.equal(reloaded.badges.get(reloaded.cards.get('db.sql')), reloaded.details);
  reloaded.inspect(reloaded.details.links[0]);
  assert.equal(reloaded.selected.id, 'money');
  assert.equal(reloaded.details.to.id, 'catalog');
  assert.equal(reloaded.details.grants[0].by.id, 'sales');
  data.modules.find(node => node.id === 'db.sql').dependencies.shift();
  const changed = new ModuleDiagram(data, diagram);
  assert.equal(changed.selected.id, 'money');
  assert.deepEqual(changed.details.links.map(link => link.to.id), ['pay']);
  const graph = layout(changed, 900);
  const payment = changed.cards.get('pay');
  assert.equal(graph.blocks.length, 1);
  assert.deepEqual(graph.blocks[0].node.members, [payment]);
  assert.equal(graph.boxes.get(payment).block, graph.blocks[0]);
  checkLayout(changed, graph);
  data.modules.find(node => node.id === 'db.sql').dependencies.shift();
  const removed = new ModuleDiagram(data, changed);
  assert.equal(removed.details, undefined);
  assert.equal(removed.selected.id, 'money');
  assert.equal(layout(removed, 900).blocks.length, 0);
});

test('search across levels prefers exact local names and includes flavor and JVM package', () => {
  const diagram = new ModuleDiagram({stack: 'kotlin', basePackage: 'shop', modules: [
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
  const empty = new ModuleDiagram({stack: 'kotlin', basePackage: 'shop', modules: []}, removed);
  assert.equal(empty.parent, undefined);
  assert.equal(empty.cards.size, 0);
});

test('an arrow shows both endpoints and the exact consumer while the grant exists', () => {
  const data = example();
  const catalog = data.modules.find(m => m.id === 'catalog');
  catalog.dependencies = [grant('log', 'catalog')];
  const diagram = new ModuleDiagram(data);
  const nested = diagram.links.find(l => l.from.id === 'sales' && l.to.id === 'log');
  diagram.inspect(nested);
  assert.equal(diagram.selected, undefined);
  assert.equal(diagram.details.grants[0].source.id, 'db.sql');
  const reloaded = new ModuleDiagram(data, diagram);
  assert.ok(reloaded.links.includes(reloaded.details));
  assert.equal(reloaded.details.from.id, 'sales');
  assert.equal(reloaded.details.to, reloaded.cards.get('log'));
  data.modules.find(m => m.id === 'db.sql').dependencies = [];
  const removed = new ModuleDiagram(data, reloaded);
  assert.equal(removed.selected, undefined);
  assert.equal(removed.details, undefined);
  removed.inspect(removed.links[0]);
  removed.show('sales');
  assert.equal(removed.details, undefined);
  assert.equal(removed.selected, undefined);
});

test('export badges distinguish all owned packages, no exports and an explicit API', () => {
  assert.deepEqual(moduleExports(null), {mode: 'all', label: 'Всё', full: 'Весь собственный код'});
  assert.deepEqual(moduleExports([]), {mode: 'none', label: 'Нет', full: 'Экспорт закрыт'});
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
  const data = example();
  data.modules.find(n => n.id === 'log').kind = 'shared';
  data.modules.find(n => n.id === 'bank').kind = 'shared';
  const diagram = new ModuleDiagram(data);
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
    const nested = graph.routes.find(r => r.link.type === 'nested');
    assert.ok(nested.path.length > 2);
    diagram.inspect(nested.link);
    assert.equal(diagram.details.grants[0].by.id, 'db.sql');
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

function checkLayout(diagram, graph) {
  const boxes = [...graph.boxes.values()].filter(b => !b.block).concat(graph.blocks);
  assert.equal(graph.boxes.size, diagram.cards.size);
  assert.equal(graph.regions.reduce((n, r) => n + r.count, 0), diagram.cards.size);
  assert.equal(graph.routes.length, diagram.arrows.length);
  for (const box of boxes) {
    assert.ok(box.x >= 0 && box.y >= 0 && box.x + box.w <= graph.width && box.y + box.h <= graph.height);
    assert.ok(!boxes.some(b => b !== box && b.x < box.x + box.w && box.x < b.x + b.w &&
      b.y < box.y + box.h && box.y < b.y + b.h));
    assert.ok(graph.regions.some(area => area.outside === box.outside &&
      area.x <= box.x && box.x + box.w <= area.x + area.w &&
      area.y + (area.footer ? 0 : graph.header) <= box.y &&
      box.y + box.h <= area.y + area.h - (area.footer ? graph.header : 0)));
  }
  for (const [node, box] of graph.boxes) assert.equal(box.outside, !diagram.isLocal(node));
  for (const {link, points} of graph.routes) {
    assert.equal(linkAt(graph, ...points.at(-1), 3), link);
    assert.ok(diagram.arrows.includes(link));
    // Check straight spans too: a detour can cross a card between two bends.
    for (const [i, [x, y]] of points.entries()) {
      const [px, py] = points[i - 1] ?? [x, y];
      for (const b of boxes) {
        if (x === px || y === py) {
          assert.ok(Math.max(px, x) <= b.x || Math.min(px, x) >= b.x + b.w ||
            Math.max(py, y) <= b.y || Math.min(py, y) >= b.y + b.h, b.node.id);
        } else assert.ok(x <= b.x || x >= b.x + b.w || y <= b.y || y >= b.y + b.h, b.node.id);
      }
    }
  }
}

test('regions keep ownership and separate shared APIs on this level and above', () => {
  const data = example();
  data.modules.push({id: 'taxes', parent: 'sales', kind: 'shared'});
  const diagram = new ModuleDiagram(data);
  for (const level of ['', 'sales', 'orders']) {
    diagram.show(level);
    for (const width of [300, 1000, 1800]) {
      const graph = layout(diagram, width);
      checkLayout(diagram, graph);
      const box = id => graph.boxes.get(diagram.nodes.get(id));
      const main = box(level === '' ? 'sales' : level === 'sales' ? 'orders' : 'db.sql');
      assert.ok(box('money').x + box('money').w < main.x);
      if (level === 'sales') {
        assert.equal(box('money').x, box('taxes').x);
        assert.ok(box('taxes').y < box('money').y);
      }
    }
  }
});

test('isolated cards wrap without empty regions when only one kind is shown', () => {
  for (const kind of ['regular', 'shared']) {
    const diagram = new ModuleDiagram({modules: ['a', 'b', 'c'].map(id => ({id, parent: '', kind}))});
    const graph = layout(diagram, 330);
    checkLayout(diagram, graph);
    assert.equal(graph.regions.length, 1);
    assert.ok(graph.width <= 330);
    assert.deepEqual(graph.bands.map(b => b.kind), [kind]);
  }
});

test('internal services share a row, including ancestor services, with libraries below', () => {
  const diagram = new ModuleDiagram({modules: [
    {id: 'orders', parent: '', kind: 'regular'},
    {id: 'http', parent: 'orders', kind: 'regular', dependencies: ['store', 'sdk', 'audit'].map(t => grant(t, 'http'))},
    {id: 'worker', parent: 'orders', kind: 'regular', dependencies: [grant('store', 'worker')]},
    {id: 'store', parent: 'orders', kind: 'regular', dependencies: [grant('bank', 'store')]},
    {id: 'audit', parent: 'orders', kind: 'service', dependencies: [grant('bank', 'audit'), grant('clock', 'audit')]},
    {id: 'bank', parent: '', kind: 'service'},
    {id: 'sdk', parent: '', kind: 'service', external: true},
    {id: 'clock', parent: '', kind: 'service', external: true}
  ]});
  diagram.show('orders');
  for (const width of [340, 920, 2100]) {
    const graph = layout(diagram, width);
    checkLayout(diagram, graph);
    const box = id => graph.boxes.get(diagram.nodes.get(id));
    assert.equal(box('audit').y, box('bank').y);
    assert.equal(box('sdk').y, box('clock').y);
    assert.ok(box('worker').y + box('worker').h < box('audit').y);
    assert.ok(box('bank').y + box('bank').h < box('sdk').y);
    const bypass = graph.routes.find(r => r.link.to.id === 'sdk');
    assert.ok(bypass.points.some(([x]) => x < box('audit').x || x > box('bank').x + box('bank').w));
    const under = graph.routes.find(r => r.link.from.id === 'audit' && r.link.to.id === 'bank');
    const [x, y] = under.points.at(-1);
    assert.ok(y > box('bank').y + box('bank').h);
    assert.equal(linkAt(graph, x, y - 2, 5), undefined);
  }
});

test('libraries follow their service consumers even when declared in reverse order', () => {
  const diagram = new ModuleDiagram({modules: [
    {id: 'orders', parent: '', kind: 'regular', dependencies: [grant('a', 'orders'), grant('b', 'orders')]},
    {id: 'a', parent: '', kind: 'service', dependencies: [grant('first', 'a')]},
    {id: 'b', parent: '', kind: 'service', dependencies: [grant('second', 'b')]},
    {id: 'second', parent: '', kind: 'service', external: true},
    {id: 'first', parent: '', kind: 'service', external: true}
  ]});
  const graph = layout(diagram, 920);
  checkLayout(diagram, graph);
  const x = id => graph.boxes.get(diagram.nodes.get(id)).x;
  assert.equal(x('a'), x('first'));
  assert.equal(x('b'), x('second'));
});

test('service-only levels keep the two rows and the direction of a grant to a shared target', () => {
  const data = {modules: [
    {id: 'gateway', parent: '', kind: 'service', dependencies: [grant('sdk','gateway')]},
    {id: 'metrics', parent: '', kind: 'service', dependencies: [grant('gateway','metrics')]},
    {id: 'sdk', parent: '', kind: 'service', external: true}
  ]};
  const diagram = new ModuleDiagram(data);
  const graph = layout(diagram, 320);
  checkLayout(diagram, graph);
  assert.equal(graph.regions.length, 2);
  assert.ok(graph.regions[1].y > graph.regions[0].y + graph.regions[0].h);
  data.modules.push({id: 'money', parent: '', kind: 'shared'});
  data.modules[0].dependencies.push(grant('money', 'gateway'));
  const mixed = new ModuleDiagram(data);
  const withShared = layout(mixed, 1000);
  checkLayout(mixed, withShared);
  const money = withShared.boxes.get(mixed.nodes.get('money'));
  const arrow = withShared.routes.find(r => r.link.to.id === 'money');
  assert.equal(arrow.points.at(-1)[1], money.y + money.h + 1);
});

test('a mixed inherited block keeps its rows together above unrelated services', () => {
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
    checkLayout(diagram, graph);
    assert.equal(graph.blocks.length, 1);
    const [block] = graph.blocks;
    const order = ['inventory', 'payments', 'log', 'vendor.sdk', 'money'];
    assert.deepEqual(block.node.members.map(node => node.id), order);
    assert.ok(graph.boxes.get(diagram.nodes.get('audit')).y > block.y + block.h);
    assert.equal(graph.routes.length, 1);
    assert.equal(graph.routes[0].link.to.id, 'audit');
    for (const badge of diagram.badges.values()) {
      assert.equal(badge.links.length, 5);
      assert.ok(badge.links.every(link => block.node.members.includes(link.to)));
    }
  }
});

test('long arrows bypass intermediate cards and every card fits within the diagram', () => {
  const data = example();
  data.modules.find(m => m.id === 'catalog').dependencies = [grant('log', 'catalog')];
  data.modules.find(m => m.id === 'log').kind = 'shared';
  data.modules.find(m => m.id === 'bank').kind = 'shared';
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
