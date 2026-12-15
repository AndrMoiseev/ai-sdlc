import test from 'node:test';
import assert from 'node:assert/strict';
import schema from '../cli/internal/herdr/mods/sdd-presentation/presentation.schema.json' with {type:'json'};
import { questionContext, readPresentation, savedSelection, selectedRefs, selection, slideAction }
  from '../cli/internal/herdr/mods/sdd-presentation/presentation.js';
import { codeRows } from '../cli/internal/herdr/mods/sdd-presentation/code.js';
import { revealFrame } from '../cli/internal/herdr/mods/sdd-presentation/reveal.js';

function read(body, reveal) {
  const files = {
    'presentation.json':{title:'Пример',slides:['example'],sources:'sources.json'},
    'example.json':{title:'Проверка', body, reveal, refs:['base']},
    'sources.json':['base','rule','selected'].map(id => ({id,title:id,text:id}))
  };
  return readPresentation(schema, name => JSON.stringify(files[name]));
}

const card = id => ({id, label:'Элемент ' + id, text:'Описание ' + id});
const decisionTable = {
  kind:'decisionTable',
  conditions:[{id:'size',label:'Заказ',values:['Ниже','Ровно','Выше']},{id:'online',label:'Сайт',values:['Да','Нет']}],
  rules:[{...card('below'),when:{size:'Ниже'}},{...card('above'),when:{size:'Выше'}},
    {...card('sale'),when:{size:'Ровно',online:'Да'},refs:['rule']},{...card('store'),when:{size:'Ровно',online:'Нет'}}]
};
test('таблица решений выбирает одну строку и сохраняет значения несущественных условий', async () => {
  const deck = await read(decisionTable), [slide] = deck.slides;
  const site = slideAction(slide, undefined, 'value-size-2');
  assert.equal(selection(slide,site).item.id,'sale');
  assert.deepEqual(selectedRefs(slide,site),['rule']);
  const offline = slideAction(slide,site,'value-online-2');
  assert.equal(selection(slide,offline).item.id,'store');
  const above = slideAction(slide,offline,'select-above');
  assert.deepEqual(above.values,{size:'Выше',online:'Нет'});
  assert.match(questionContext(deck,0,savedSelection(slide,above)),/Сайт — Нет.*\n.*above/);
  assert.equal(slideAction(slide,above,'value-size-4'),undefined);
  assert.equal(selection(slide,{values:{size:'устарело'}}).item.id,'below');
});

test('таблица отклоняет неполное покрытие, пересечения, недостижимые строки и неизвестные значения', async () => {
  const rules = decisionTable.rules;
  const withFirst = when => read({...decisionTable,rules:[{...rules[0],when},...rules.slice(1)]});
  await assert.rejects(read({...decisionTable,rules:rules.slice(1)}), /нет результата.*2/);
  await assert.rejects(withFirst({}),/недостижимое правило/);
  await assert.rejects(withFirst({online:'Нет'}),/пересечение правил/);
  await assert.rejects(withFirst({size:'Другое'}),/when.size/);
  await assert.rejects(withFirst({other:'Да'}),/нет условия/);
  await assert.rejects(withFirst({size:5}),/when.size/);
  await assert.rejects(read({...decisionTable,rules:[...rules,{...card('other'),when:{},refs:['unknown']}]}),/нет источника/);
  // Число комбинаций существенно больше Number.MAX_SAFE_INTEGER.
  const conditions = Array.from({length:64},(_,i) => ({id:'c'+i,label:'C'+i,values:['0','1']}));
  const many = {kind:'decisionTable',conditions,rules:[{...card('zero'),when:{c0:'0'}},{...card('one'),when:{c0:'1'}}]};
  await read(many);
  await assert.rejects(read({...many,rules:many.rules.slice(1)}),/9223372036854775808/);
});

const comparisonMatrix = {
  kind:'comparisonMatrix',
  alternatives:[{id:'request',label:'Запрос'},{id:'stream',label:'Подписка'}],
  criteria:['cost','latency'].map(id => ({id,label:id,cells:{
    request:{value:'ниже',text:'время'},stream:{value:'выше',text:'ресурсы',refs:['selected']}
  }}))
};

test('в матрице у каждой пары свой выбор, обоснование и источник', async () => {
  const deck = await read(comparisonMatrix), [slide] = deck.slides;
  const first = slideAction(slide,undefined,'alternative-stream');
  const next = slideAction(slide,first,'select-latency');
  assert.deepEqual(selectedRefs(slide,next),['selected']);
  assert.equal(selection(slide,next).cell.text,'ресурсы');
  assert.match(questionContext(deck,0,savedSelection(slide,next)),/latency · Подписка · выше/);
  assert.equal(selection(slide,{id:'stale',alternative:'gone'}).alternative.id,'request');
  const row = comparisonMatrix.criteria[0];
  const changed = cells => read({...comparisonMatrix,criteria:[{...row,cells}]});
  await assert.rejects(changed({request:row.cells.request}),/нет оценки варианта stream/);
  await assert.rejects(changed({...row.cells,extra:row.cells.request}),/нет варианта extra/);
  await assert.rejects(changed({...row.cells,request:{value:'дорого'}}),/cells.request.text/);
  await assert.rejects(changed({...row.cells,stream:{...row.cells.stream,refs:['missing']}}),/нет источника/);
  await assert.rejects(read({...comparisonMatrix,criteria:[row,row]}),/повтор cost/);
});

const diff = {kind:'diff',file:'pricing.js',blocks:[
  {...card('head'),lines:['function price() {']},
  {...card('removed'),before:['  log()']},
  {...card('rate'),before:['  return 0'],after:['  const rate = 1','  return rate'],refs:['selected']},
  {...card('end'),lines:['}']},
  {...card('added'),after:['price()']}
]};

test('код и сравнение версий сохраняют отступы, номера обеих версий и выбор блока', async () => {
  const deck = await read(diff), [slide] = deck.slides;
  const rows = mode => codeRows(diff.blocks, mode).flatMap(b => b.rows);
  assert.deepEqual(rows('changes').map(r => [r.before,r.after]),[
    [1,1],[2,undefined],[3,undefined],[undefined,2],[undefined,3],[4,4],[undefined,5]
  ]);
  assert.deepEqual(rows('before').map(r => r.before),[1,2,3,4]);
  assert.equal(rows('after')[1].text,'  const rate = 1');
  const initial = savedSelection(slide);
  assert.equal(initial.id,'removed');
  const mode = slideAction(slide,initial,'mode-after');
  assert.equal(selection(slide,mode).item.id,'rate');
  assert.equal(selection(slide,slideAction(slide,mode,'mode-before')).item.id,'removed');
  assert.deepEqual(selectedRefs(slide,mode),['selected']);
  assert.match(questionContext(deck,0,savedSelection(slide,mode)),/pricing\.js · После · Элемент rate/);
  assert.match(questionContext(deck,0,mode),/2 +const rate = 1/);
  assert.doesNotMatch(questionContext(deck,0,mode),/return 0|log\(\)/);
  assert.match(questionContext(deck,0,{mode:'before',id:'end'}),/\n4 +\}/);
  assert.match(questionContext(deck,0,{id:'rate'}),/−3 +return 0\n\+2 +const rate/);
  assert.equal(slideAction(slide,mode,'select-removed'),undefined);
  const code = (await read({kind:'code',blocks:[diff.blocks[0],diff.blocks[3]]})).slides[0];
  assert.equal(slideAction(code,undefined,'up'),undefined);
  assert.equal(slideAction(code,undefined,'down').id,'end');
  assert.equal(slideAction(code,{id:'end'},'down'),undefined);
});

test('проверяются все блоки, включая удалённые, пустые и недоступные в выбранной версии', async () => {
  const changed = fields => read({kind:'diff',blocks:[{...card('one'),...fields}]});
  await assert.rejects(changed({}),/укажите lines/);
  await assert.rejects(changed({lines:['a'],after:['b']}),/укажите lines/);
  await assert.rejects(changed({lines:['a']}),/нет изменений/);
  await assert.rejects(changed({before:['a'],after:['a']}),/совпадающие/);
  await assert.rejects(changed({before:[]}),/число элементов/);
  await assert.rejects(changed({before:['a\nb']}),/before\[0\]/);
  await assert.rejects(changed({before:['a'],refs:['unknown']}),/нет источника/);
  await assert.rejects(read({kind:'code',blocks:[diff.blocks[1]]}),/пропущено поле/);
  const [slide] = (await changed({before:['a']})).slides;
  assert.equal(selection(slide,{mode:'after'}).item,undefined);
  assert.equal(selection(slide,{mode:'invalid'}).mode,'changes');
});

const entityDiagram = {
  kind:'entityDiagram',
  entities:['buyer','order','payment'].map(id => ({...card(id),attributes:[
    {id:'key',label:'Ключ',type:'UUID',constraint:'PK',refs:['selected']}
  ]})),
  links:[{...card('owns'),from:'buyer',to:'order',fromCount:'1',toCount:'0..*',refs:['rule']}]
};
test('у диаграммы сущностей локальные атрибуты, соседство и кратность на обоих концах', async () => {
  const deck = await read(entityDiagram), [slide] = deck.slides;
  const order = slideAction(slide,undefined,'select-order');
  const key = slideAction(slide,order,'attribute-key');
  assert.deepEqual(selectedRefs(slide,key),['selected']);
  assert.match(questionContext(deck,0,savedSelection(slide,key)),/order · Ключ · UUID · PK/);
  assert.deepEqual([...selection(slide,key).neighbors],['buyer','order']);
  const edge = slideAction(slide,key,'select-owns');
  assert.equal(selection(slide,edge).entry,undefined);
  assert.deepEqual(selectedRefs(slide,edge),['rule']);
  assert.match(questionContext(deck,0,edge),/buyer  1 — 0\.\.\*  Элемент order/);
  assert.equal(slideAction(slide,edge,'attribute-key'),undefined);
  const link = value => read({...entityDiagram,links:[{...entityDiagram.links[0],...value}]});
  await assert.rejects(link({from:'other'}),/нет сущности/);
  await assert.rejects(link({toCount:'любое'}),/toCount/);
  await assert.rejects(link({id:'order'}),/имя занято/);
  const buyer = entityDiagram.entities[0];
  await assert.rejects(read({...entityDiagram,entities:[{...buyer,attributes:[...buyer.attributes,...buyer.attributes]}]}),/повтор key/);
});
const graph = {kind:'graph',nodes:[card('a'),{...card('b'),dependsOn:['a']}, {...card('c'),dependsOn:['a']}]};
const reveal = [
  {id:'one',label:'Старт',show:['a'],refs:['rule']},
  {id:'pair',label:'Параллельно',show:['b','c']},
  {id:'review',label:'Обсудим',focus:['a','c']}
];
test('раскрытие управляет доступностью элементов, выбором и возвратом из заметки', async () => {
  const deck = await read(graph,reveal), [slide] = deck.slides;
  assert.deepEqual(selectedRefs(slide),['rule']);
  assert.equal(selection(slide).frame.body.nodes.length,1);
  assert.equal(slideAction(slide,undefined,'select-b'),undefined);
  const pair = slideAction(slide,undefined,'space');
  assert.equal(selection(slide,pair).item.id,'b');
  assert.deepEqual([...selection(slide,pair).frame.focus],['b','c']);
  const select = slideAction(slide,pair,'select-c');
  const saved = savedSelection(slide,select);
  assert.match(questionContext(deck,0,saved),/Шаг 2 · Параллельно.*\nЭлемент c/);
  assert.equal(slideAction(slide,saved,'up').reveal,'one');
  const review = slideAction(slide,saved,'down');
  assert.equal(selection(slide,review).frame.body.nodes.length,3);
  assert.deepEqual([...selection(slide,review).frame.focus],['a','c']);
  assert.equal(slideAction(slide,review,'down'),undefined);
  const all = savedSelection(slide,slideAction(slide,review,'show-all'));
  assert.equal(selection(slide,all).frame.focus,undefined);
  assert.equal(slideAction(slide,all,'step-prev').reveal,'review');
  assert.equal(selection(slide,{reveal:'deleted',id:'c'}).item.id,'a');
  assert.equal(selection(slide,saved).item.id,'c');
  assert.equal(slide.body.nodes.length,3);
});

test('шаги проверяют видимость фокуса, концы связей, порядок зависимостей и ссылки', async () => {
  const step = part => ({id:'one',label:'Старт',...part});
  await assert.rejects(read(graph,[step({})]),{slideKind:'reveal',message:/show или focus/});
  await assert.rejects(read(graph,[step({show:['z']})]),/нет элемента/);
  await assert.rejects(read(graph,[step({focus:['a'],refs:['bad']})]),/нет источника/);
  await assert.rejects(read(graph,[step({focus:['b']}),reveal[1]]),/недоступен/);
  await assert.rejects(read(graph,[step({show:['a']}),{...reveal[1],show:['a']}]),/повторное раскрытие/);
  await assert.rejects(read(graph,[step({show:['b','c']}),{...reveal[1],show:['a']}]),/зависимость/);
  await assert.rejects(read(decisionTable,reveal),/недоступно/);
  const edges = [step({show:['buyer']}),{...reveal[1],show:['order','payment']}];
  const [slide] = (await read(entityDiagram,edges)).slides;
  assert.equal(revealFrame(slide).body.links.length,0);
  assert.equal(revealFrame(slide,{reveal:'pair'}).body.links.length,1);
  await assert.rejects(read(entityDiagram,[step({show:['owns']}),edges[1]]),/связь раньше/);
});

test('раскрытие не открывает скрытые варианты, строки матрицы, карту и блоки сравнения', async () => {
  const first = (id, other) => [{...reveal[0],show:[id]},{...reveal[1],show:[other]}];
  const pair = {reveal:'pair'};
  const cases = [
    [{kind:'choice',layout:'list',options:graph.nodes.map(n=>card(n.id))},'a','b','options'],
    [comparisonMatrix,'cost','latency','criteria'],
    [diff,'rate','head','blocks'],
    [{kind:'summary',rows:['a','b'].map(id=>({id,title:id,text:id}))},'a','b','rows']
  ];
  for (const [body,id,other,key] of cases) {
    const [slide] = (await read(body,first(id,other))).slides;
    assert.ok(!revealFrame(slide).body[key].some(p=>p.id===other));
    assert.ok(revealFrame(slide,pair).body[key].some(p=>p.id===other));
    assert.equal(slideAction(slide,undefined,'select-'+other),undefined);
  }
  const map = {kind:'map',groups:[{label:'Группа',components:[card('a'),card('b')]}],
    links:[{...card('edge'),from:'a',to:'b'}]};
  const [slide] = (await read(map,first('a','b'))).slides;
  assert.equal(selection(slide).links.length,0);
  assert.equal(selection(slide,pair).links.length,1);
  assert.equal(slideAction(slide,{path:['removed']},'step-next').reveal,'pair');
});
