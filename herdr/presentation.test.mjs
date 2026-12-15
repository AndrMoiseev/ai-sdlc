import test from 'node:test';
import { readFileSync } from 'node:fs';
import assert from 'node:assert/strict';
import schema from '../cli/internal/herdr/mods/sdd-presentation/presentation.schema.json' with {type:'json'};
import { coverLinkAt, graphColumns, questionContext, readPresentation, selectedRefs, selection, slideHistory } from '../cli/internal/herdr/mods/sdd-presentation/presentation.js';
import { change, mapAction, mapDescriptions } from '../cli/internal/herdr/mods/sdd-presentation/map.js';
import { mapLayout, statesLayout } from '../cli/internal/herdr/mods/sdd-presentation/map-layout.js';
import { sequenceAction } from '../cli/internal/herdr/mods/sdd-presentation/sequence.js';
import { stateAction, stateSelection } from '../cli/internal/herdr/mods/sdd-presentation/states.js';

function load(slide, manifest = {}, sources) {
  return readPresentation(schema, name => JSON.stringify({
    'presentation.json': {title:'Демо', slides:['one'], ...manifest},
    'one.json': {title:'Проверка', ...slide},
    'sources.json': sources
  }[name]));
}

const card = {id:'a', label:'Раздел', text:'Пояснение'};
const graph = {kind:'graph', nodes:[card, {...card, id:'b', dependsOn:['a']}]};

test('агент может загрузить примеры из общей инструкции и каждого раздела body.kind', async () => {
  // Читаем сами поставляемые тексты. Копии JSON в тестах не обнаружат,
  // что в справке остались устаревшие примеры или пропущен новый раздел.
  const topic = name => readFileSync(new URL('../cli/formats/presentation/' + name + '.md', import.meta.url),'utf8');
  const blocks = md => [...md.matchAll(/^```json\n([\s\S]*?)^```$/gm)].map(match => JSON.parse(match[1]));
  const read = files => readPresentation(schema, name => JSON.stringify(files[name]));
  const overview = topic('overview');
  const [manifest, first] = blocks(overview);
  const files = {'presentation.json':manifest, [manifest.slides[0]+'.json']:first};
  await read(files);
  assert.ok(overview.includes('`reveal`'));
  const [reveal] = blocks(topic('reveal'));
  assert.ok(reveal.reveal.length > 1);
  await load(reveal);
  for (const {$ref} of schema.$defs.slide.properties.body.oneOf) {
    const kind = $ref.split('/').at(-1);
    assert.ok(overview.includes('`'+kind+'`'), kind);
    const examples = blocks(topic(kind));
    assert.ok(examples.length, kind);
    for (const slide of examples) {
      assert.equal(slide.body.kind,kind);
      const deck = await read({
        ...files, 'presentation.json':{...manifest,slides:['example','send',...manifest.slides]},
        'example.json':slide, 'send.json':{title:'Отправка',body:{kind:'cover'}}
      });
      assert.equal(deck.slides[0].body.kind, kind);
    }
  }
});

test('слайд без раздела источников', async () => {
  const {slides, sources} = await load({body:{kind:'cover'}});
  assert.equal(slides[0].id, 'one');
  assert.deepEqual(sources, []);
});

test('пути из данных и служебные имена отклоняются до чтения слайдов', async () => {
  for (const id of ['../outside', '/tmp/file', 'sub/a', 'sources', 'presentation']) {
    const requested = [];
    await assert.rejects(readPresentation(schema, name => {
      requested.push(name);
      return JSON.stringify({title:'Демо', slides:[id]});
    }), /presentation.json/);
    assert.deepEqual(requested, ['presentation.json']);
  }
  for (const image of ['../art.svg', 'assets/art.svg', '/art.svg'])
    await assert.rejects(load({body:{kind:'cover', image}}), /one\.json\.body\.image/);
});

test('ошибка структуры указывает файл и поле', async () => {
  await assert.rejects(load({body:{kind:'map'}}), {slideKind:'map', message:/one\.json\.body\.groups/});
  await assert.rejects(load({body:{...graph, selected:'missing'}}), {slideKind:'graph', message:/selected/});
  await assert.rejects(load({body:{kind:'unknown'}}), /one\.json\.body\.kind/);
  await assert.rejects(load({title:'  ', body:graph}), /one\.json\.title/);
  await assert.rejects(load({body:graph, detials:[]}), /one\.json\.detials/);
  await assert.rejects(load({body:{...graph, nodes:[{...card, dependsOn:'a'}]}}), /nodes\[0\].dependsOn/);
  await assert.rejects(readPresentation(schema, () => '{'), /presentation\.json/);
});

test('нельзя передать адресата через презентацию', async () => {
  await assert.rejects(load({body:graph}, {agent:'t9'}), /presentation\.json\.agent/);
  await assert.rejects(load({body:graph, agent:'t9'}), /one\.json\.agent/);
});

test('порядок, наличие файлов и переходы между слайдами', async () => {
  await assert.rejects(load({body:graph}, {slides:['one','one']}), /повтор/);
  await assert.rejects(load({body:graph}, {slides:['one','two']}), /two\.json/);
  await assert.rejects(load({body:{kind:'cover', links:[{label:'Дальше',to:'bad'}]}}), /нет слайда bad/);
});

test('контур ссылки на обложке требует иллюстрацию и пары координат в процентах', async () => {
  const cover = (area, image) => load({body:{kind:'cover', image, links:[{label:'Код', to:'one', area}]}});
  const triangle = [[0,0], [100,0], [50,80.5]];
  await cover(triangle, 'art.svg');
  await assert.rejects(cover(triangle), /area.*image/);
  for (const area of [triangle.slice(1), [[0,0],[1,2],[3]], [[0,0],[1,2],[3,101]], [[-1,0],[1,2],[3,4]]])
    await assert.rejects(cover(area, 'art.svg'), /links\[0\]\.area/);
});

test('переход по контуру учитывает масштаб, вырезы, фон и порядок слоёв', () => {
  const links = [
    {to:'base', area:[[10,10], [90,10], [90,90], [50,50], [10,90]]},
    {to:'front', area:[[30,20], [70,20], [50,40]]},
    {to:'label'}
  ];
  for (const k of [0.5, 1, 1.3, 2]) {
    const at = (x,y) => coverLinkAt(links, {x:x*k, y:y*k}, {width:200*k, height:100*k})?.to;
    assert.equal(at(100,30), 'front');
    assert.equal(at(40,70), 'base');
    assert.equal(at(100,70), undefined);
    assert.equal(at(5,5), undefined);
  }
  assert.equal(coverLinkAt(links, undefined, undefined), undefined);
});

test('возврат после переходов по ссылкам пропускает листание и не создаёт циклов', () => {
  const first = slideHistory([], 'start', 'plan', true);
  assert.deepEqual(first, ['start']);
  assert.deepEqual(slideHistory(first, 'plan', 'plan', true), first);
  const afterNext = slideHistory(first, 'plan', 'handoff', false);
  assert.deepEqual(afterNext, ['start']);
  const second = slideHistory(afterNext, 'handoff', 'files', true);
  assert.deepEqual(second, ['start', 'handoff']);
  const back = slideHistory(second, 'files', 'handoff', true);
  assert.deepEqual(back, ['start']);
  assert.deepEqual(slideHistory(back, 'handoff', 'start', true), []);
  assert.deepEqual(slideHistory(second, 'files', 'start', true), []);
  assert.deepEqual(slideHistory(['start'], 'boundary', 'start', false), []);
});

test('проверяются ссылки внутри карточек, включая вложенные', async () => {
  const item = {...card, refs:['REF']};
  const body = {kind:'choice', layout:'folders', options:[{id:'box', label:'Папка', entries:[item]}]};
  await assert.rejects(load({body}), /нет источника REF/);
  const source = {id:'REF',title:'Основание',text:'Текст'};
  await assert.rejects(load({body}, {sources:'sources.json'}, [source, source]), /повтор REF/);
  const p = await load({body}, {sources:'sources.json'}, [source]);
  assert.deepEqual(selectedRefs(p.slides[0]), ['REF']);
  assert.match(questionContext(p, 0), /Папка · Раздел/);
});

test('для каждого варианта проверяется его наполнение', async () => {
  const body = {kind:'choice', layout:'compare', options:[card]};
  await assert.rejects(load({body}), /values/);
  await assert.rejects(load({body:{...body, layout:'impact', options:[{...card, values:[{title:'a', text:'b'}]}]}}), /rows/);
  await assert.rejects(load({body:{...body, layout:'folders'}}), /entries/);
  await assert.rejects(load({body:{...body, layout:'list', selected:'oops'}}), /selected/);
});

test('уровни графа не зависят от порядка объявления узлов', () => {
  const nodes = [{id:'c', dependsOn:['b','a']}, {id:'b'}, {id:'a'}, {id:'d',dependsOn:['a','c']}];
  assert.deepEqual(graphColumns(nodes).map(group => group.map(node => node.id)), [['b','a'],['c'],['d']]);
  assert.throws(() => graphColumns([...nodes, {id:'b'}]), /повтор b/);
  assert.throws(() => graphColumns([{id:'a',dependsOn:['missing']}]), /нет узла missing/);
  assert.throws(() => graphColumns([{id:'a',dependsOn:['b']},{id:'b',dependsOn:['a']}]), /цикл/);
});

test('после правки исчезнувший вариант заменяется начальным', () => {
  assert.equal(selection({body:{...graph,selected:'b'}},{id:'removed'}).item.id, 'b');
  assert.equal(selection({body:graph},{id:'b'}).item.id, 'b');
});

const receiver = {id:'b', label:'Приём', before:'Один формат', after:'Два формата'};
const sender = {id:'a', label:'Автор', after:'Готовит план'};
const handoff = {id:'plan', from:'a', to:'b', label:'План', after:'В исходном виде'};
const map = {
  kind:'map', selected:'plan',
  groups:[{label:'Подготовка',components:[sender]}, {label:'Исполнение',components:[receiver]}],
  links:[handoff]
};

test('карта выводит изменения из описаний и сохраняет выбор при смене режима', async () => {
  const removed = {id:'old', label:'Оператор', before:'Передавал план вручную'};
  const body = {...map, groups:[...map.groups, {label:'Прочие',components:[removed, {...card, id:'c'}]}]};
  const {slides:[slide]} = await load({body});
  assert.deepEqual(selection(slide).components.map(change), ['added','changed','removed','same']);
  assert.deepEqual(mapDescriptions(receiver,'changes'), [['Сейчас','Один формат'],['После','Два формата']]);
  const before = mapAction(body, undefined, 'mode-before');
  assert.deepEqual(selection(slide,before).components.map(c=>c.id), ['b','old','c']);
  assert.deepEqual(selection(slide,before).links, []);
  assert.equal(mapAction(body,before,'select-plan'), undefined);
  const after = mapAction(body, before, 'mode-after');
  assert.equal(selection(slide,after).item.id, 'plan');
  assert.deepEqual(selection(slide,after).components.map(c=>c.id), ['a','b','c']);
  assert.deepEqual(mapDescriptions(receiver, 'after'), [['После','Два формата']]);
});

test('у вложенной карты свой выбор, источник связи и возврат к родителю', async () => {
  const inside = {...map, selected:'b', links:[{...handoff, refs:['DOC']}]};
  const body = {kind:'map', groups:[{label:'Система',components:[{...receiver, label:'Модуль', inside}]}]};
  const deck = await load({body}, {sources:'sources.json'}, [{id:'DOC',title:'Контракт',text:'Описание'}]);
  const enter = mapAction(body, {mode:'after'}, 'inside');
  const edge = mapAction(body, enter, 'select-plan');
  assert.deepEqual(selectedRefs(deck.slides[0],edge), ['DOC']);
  assert.match(questionContext(deck,0,edge), /После · Модуль · Автор → Приём · План\nDOC/);
  assert.deepEqual(mapAction(body,edge,'back'), {path:[],mode:'after',id:'b'});
  assert.equal(mapAction(body,undefined,'back'), undefined);
  assert.deepEqual(selection({body:map},edge).parents, []);
  await assert.rejects(load({body}), /inside\.links\[0\].refs.*DOC/);
});

test('карта проверяет описания, имена и доступность концов связи для каждой версии', async () => {
  const check = patch => load({body:{...map,...patch}});
  await assert.rejects(check({selected:'absent'}), /selected/);
  for (const patch of [{from:'x'}, {to:'x'}, {id:'b'}, {after:undefined}, {text:'Лишнее'}])
    await assert.rejects(check({links:[{...handoff,...patch}]}), /body\.links\[0\]/);
  await assert.rejects(check({links:[{...handoff, before:'Был'}]}), /from.*Сейчас/);
  await assert.rejects(check({groups:[{label:'Группа', components:[sender, sender]}]}), /повтор a/);
  await assert.rejects(check({groups:[{label:'Группа', components:[{...sender, after:undefined, before:'Был'}, receiver]}]}), /from.*После/);
  const cycle = [handoff, {...handoff, id:'reply', from:'b', to:'a'}];
  assert.equal((await check({links:cycle})).slides[0].body.links.length, 2);
  const routes = mapLayout({...map,links:cycle},800,1).routes;
  assert.notEqual(routes.get('plan').my, routes.get('reply').my);
});

test('подписи стрелок помещаются между группами, тесная карта переходит к списку', () => {
  const {routes, cards} = mapLayout(map, 800, 1);
  const {mx,labelW} = routes.get('plan');
  assert.ok(mx - labelW/2 > cards.get('a').x + cards.get('a').w);
  assert.ok(mx + labelW/2 < cards.get('b').x);
  assert.equal(mapLayout(map, 330, 1), undefined);
  assert.equal(mapLayout({...map,links:[{...handoff,label:'Полная подпись очень длинной связи'}]},800,1), undefined);
});

const participants = [{id:'a',label:'Автор'}, {id:'b',label:'Рецензент'}];
const request = {id:'request',from:'a',to:'b',label:'Проверить',text:'Прочитать проект.'};
const reply = {id:'reply',from:'b',to:'a',label:'Исправить',text:'Есть замечание.',reply:true};
const sequence = {
  kind:'sequence',participants,branches:[{id:'edit',label:'С правкой'},{id:'accept',label:'Без правок'}],
  steps:[request, {...reply,when:['edit']},
    {...reply,id:'ok',label:'Принято',when:['accept'],refs:['DOC']},
    {...request,id:'save',to:'a',label:'Сохранить',text:'Записать вывод.'}]
};

test('последовательность работает без веток и останавливается на границах', async () => {
  const body = {kind:'sequence', participants, steps:[request,reply]};
  const {slides:[slide]} = await load({body});
  assert.equal(selection(slide).item.id,'request');
  assert.equal(sequenceAction(body,undefined,'up'),undefined);
  const last = sequenceAction(body,undefined,'step-next');
  assert.equal(selection(slide,last).item.id,'reply');
  assert.equal(sequenceAction(body,last,'down'),undefined);
  assert.equal(sequenceAction(body,last,'step-first').id,'request');
  assert.equal(sequenceAction(body,last,'step-prev').id,'request');
  assert.equal(selection(slide,{id:'deleted'}).index,0);
});

test('смена ветки выбирает первое расхождение, общие сообщения сохраняют порядок', async () => {
  const deck = await load({body:sequence}, {sources:'sources.json'}, [{id:'DOC',title:'Критерий',text:'Проверка'}]);
  const slide = deck.slides[0];
  assert.deepEqual(selection(slide).steps.map(s=>s.id), ['request','reply','save']);
  const state = sequenceAction(sequence,undefined,'branch-accept');
  assert.deepEqual(state,{branch:'accept',id:'ok'});
  assert.deepEqual(selection(slide,state).steps.map(s=>s.id), ['request','ok','save']);
  assert.equal(sequenceAction(sequence,state,'select-reply'),undefined);
  assert.equal(sequenceAction(sequence,state,'branch-unknown'),undefined);
  assert.deepEqual(selectedRefs(slide,state),['DOC']);
  assert.match(questionContext(deck,0,state), /Без правок · Шаг 2 из 3 · Рецензент → Автор · Принято \[ok\]\nDOC/);
  const last = sequenceAction(sequence,state,'down');
  assert.deepEqual(last,{branch:'accept',id:'save'});
  assert.equal(sequenceAction(sequence,last,'branch-edit').id,'reply');
  assert.equal(selection(slide,{id:'ok',branch:'deleted'}).item.id,'request');
});

test('последовательность проверяет участников, ветки, шаги и ссылки даже в скрытых сообщениях', async () => {
  const check = patch => load({body:{...sequence,...patch}});
  await assert.rejects(check({}), /steps\[2\].refs.*DOC/);
  await assert.rejects(check({participants:[participants[0],participants[0]]}), /participants.*повтор/);
  await assert.rejects(check({branches:[sequence.branches[0],sequence.branches[0]]}), /branches.*повтор/);
  await assert.rejects(check({steps:[request,request]}), /steps.*повтор/);
  await assert.rejects(check({steps:[{...request,when:['edit']}]}), /нет шагов.*accept/);
  await assert.rejects(check({steps:[{...request,when:['missing']}]}), /when.*missing/);
  for (const field of ['from','to'])
    await assert.rejects(check({steps:[{...request,[field]:'x'}]}), new RegExp(field+'.*нет участника x'));
});

const state = (id, label, inside) => ({id, label, text:label, inside});
const check = {
  kind:'states', initial:'a', states:[state('a','Проверка'), state('b','Принято')],
  transitions:[{id:'again',from:'a',to:'a',label:'Повторить'}, {id:'ok',from:'a',to:'b',label:'Принять'}]
};
const review = {
  kind:'states', initial:'new', states:[state('new','В работе'), state('stop','Отмена'), state('test','Сверка',check)],
  transitions:[{id:'cancel',from:'new',to:'stop',label:'Отозвать'}, {id:'edit',from:'new',to:'test',label:'Изменить'}]
};
const machine = {
  kind:'states', initial:'a', states:[state('a','Пересмотр',review),state('b','Готово')],
  transitions:[{id:'again',from:'a',to:'a',exit:'stop',label:'Начать заново'},
    {id:'ok',from:'a',to:'b',exit:'test',label:'Сохранить'}]
};
const walk = (...steps) => steps.reduce((s, key) => {
  const next = stateAction(machine, s, key);
  assert.ok(next, key);
  return next;
}, {});

test('выход родителя ждёт завершения всех вложенных автоматов, возврат по уровням сохраняет прогресс', async () => {
  const {slides:[slide]} = await load({body:machine});
  assert.equal(stateAction(machine,undefined,'take-ok'),undefined);
  const path = ['inside','take-edit','take-again','take-ok'];
  const done = walk(...path);
  const view = selection(slide,done);
  assert.equal(view.depth,2);
  assert.equal(view.owner,0);
  assert.deepEqual(view.frames.map(f=>f.current.id),['a','test','b']);
  assert.deepEqual(view.events.map(e=>e.label),['Сохранить']);
  assert.equal(stateAction(machine,done,'take-again'),undefined);
  const top = walk(...path,'back','back');
  assert.deepEqual(selection(slide,top).frames,view.frames);
  assert.equal(stateAction(machine,top,'back'),undefined);
  assert.equal(stateAction(machine,top,'level-3'),undefined);
  assert.equal(stateSelection(machine,walk(...path,'level-0','level-2')).depth,2);
  const finish = walk(...path,'take-ok');
  assert.ok(stateSelection(machine,finish).complete);
  assert.deepEqual(selection(slide,stateAction(machine,finish,'undo')),view);
  assert.equal(stateSelection(machine,walk(...path,'undo')).owner,2);
  assert.equal(stateSelection(machine,walk(...path,'reset')).trail.length,0);
});

test('при отмене разрешён только её переход, повторный вход запускает вложенный автомат заново', async () => {
  const cancelled = walk('inside','take-cancel');
  assert.equal(stateAction(machine,cancelled,'take-ok'),undefined);
  const repeat = stateAction(machine,cancelled,'take-again');
  assert.equal(stateSelection(machine,repeat).current.id,'new');
  assert.equal(stateSelection(machine,stateAction(machine,repeat,'undo')).current.id,'stop');
  const any = {...machine,transitions:[{...machine.transitions[1],exit:undefined}]};
  await load({body:any});
  assert.equal(stateAction(any,undefined,'take-ok'),undefined);
  assert.ok(stateSelection(any,stateAction(any,cancelled,'take-ok')).complete);
});

test('схема будущего состояния открывается до перехода, вход требует явного действия', () => {
  const open = ['inside','select-test','inside'];
  const view = stateSelection(machine,walk(...open));
  assert.equal(view.depth,2);
  assert.equal(view.machine,check);
  assert.equal(view.current,undefined);
  assert.equal(view.item.label,'Сверка');
  assert.deepEqual(view.frames.map(f=>f.current.id),['a','new']);
  assert.deepEqual(view.trail,[]);
  assert.deepEqual(view.events,[]);
  assert.deepEqual(view.entries.map(t=>t.id),['edit']);
  for (const key of ['take-ok','take-edit','enter-cancel','inside'])
    assert.equal(stateAction(machine,walk(...open),key),undefined);
  const parent = stateSelection(machine,walk('inside'));
  for (const key of ['back','current','level-1'])
    assert.deepEqual(stateSelection(machine,walk(...open,key)),parent);
  assert.deepEqual(walk(...open,'enter-edit'),walk('inside','take-edit'));
  assert.deepEqual(stateSelection(machine,walk(...open,'enter-edit','undo')),parent);
});

test('в просмотре можно изучать ещё один уровень и задавать вопросы без обхода условий входа', () => {
  const saved = walk('inside','take-edit','take-ok','take-ok','select-a','inside','select-test','inside','select-ok');
  const view = stateSelection(machine,saved);
  assert.deepEqual(view.preview,['a','test']);
  assert.equal(view.frames[0].current.id,'b');
  assert.equal(view.item.label,'Принять');
  assert.deepEqual(view.entries,[]);
  assert.equal(stateAction(machine,saved,'enter-edit'),undefined);
  assert.equal(stateAction(machine,saved,'take-ok'),undefined);
  const deck = {title:'Пример',slides:[{title:'Автомат',id:'one',body:machine}]};
  assert.match(questionContext(deck,0,saved),/Активный путь · Готово\nПросмотр · Пересмотр \/ Сверка \/ Переход · Проверка → Принято/);
  const up = stateAction(machine,saved,'back');
  assert.equal(stateSelection(machine,up).machine,review);
  assert.equal(stateSelection(machine,stateAction(machine,up,'back')).current.id,'b');
  const changed = structuredClone(machine);
  delete changed.states[0].inside.states[2].inside;
  assert.equal(stateSelection(changed,saved).item.label,'Пересмотр');
});

test('просмотр стрелки не выполняет переход, вопрос включает активный путь, выбор и его источники', async () => {
  const body = structuredClone(machine);
  const nested = body.states[0].inside.states[2];
  nested.refs = ['DOC'];
  nested.inside.transitions[1].refs = ['EDGE'];
  const sources = ['DOC','EDGE'].map(id=>({id,title:id,text:id}));
  const deck = await load({body}, {sources:'sources.json'}, sources);
  const selected = walk('inside','take-edit','select-ok');
  const slide = deck.slides[0];
  assert.equal(selection(slide,selected).current.id,'a');
  assert.deepEqual(selectedRefs(slide,selected),['EDGE']);
  assert.deepEqual(selectedRefs(slide,stateAction(body,selected,'current')),['DOC']);
  assert.match(questionContext(deck,0,selected),/Пересмотр \/ Сверка \/ Проверка\nПересмотр \/ Сверка \/ Переход · Проверка → Принято · Принять \[ok\]\nПоследний шаг · Изменить\nEDGE/);
  await assert.rejects(load({body}, {sources:'sources.json'}, sources.slice(0,1)),/inside\.transitions\[1\]\.refs.*EDGE/);
});

test('после изменения схемы воспроизводится только сохранившаяся часть пути', () => {
  const saved = walk('inside','take-edit','take-ok','take-ok');
  const changed = structuredClone(machine);
  changed.states[0].inside.states[2].inside.transitions[1].id = 'other';
  assert.deepEqual(stateSelection(changed,saved).trail.map(s=>s.id),['edit']);
  const entry = {...machine,initial:'b'};
  const reset = stateSelection(entry,walk('inside','take-edit','select-ok'));
  assert.equal(reset.depth,0);
  assert.equal(reset.item.id,'b');
  assert.deepEqual(reset.trail,[]);
});

test('петля и возврат проходят вне ряда, четыре состояния с циклом помещаются в два ряда', () => {
  const next = {id:'next',from:'b',to:'c',label:'Дальше'};
  const back = {id:'back',from:'c',to:'a',label:'Сначала'};
  const three = {...check,states:[...check.states,state('c','Конец')],transitions:[...check.transitions,next,back]};
  const {cards,routes,height} = statesLayout(three,1000,1);
  const loop = routes.get('again'), home = routes.get('back');
  assert.ok(loop.sx < loop.tx && loop.my > 15 && loop.my + 15 < cards.get('a').y);
  assert.ok(home.my - 15 > cards.get('b').y + cards.get('b').h && home.my + 15 < height);
  assert.equal(statesLayout(three,345,1),undefined);
  const four = {...three,states:[...three.states,state('d','Архив')],
    transitions:[check.transitions[1],next,{id:'save',from:'c',to:'d',label:'Сохранить'},{...back,from:'d'}]};
  const layout = statesLayout(four,950,1);
  assert.equal(layout.routes.size,4);
  assert.equal(layout.cards.get('d').x,layout.cards.get('a').x);
  assert.ok(layout.cards.get('d').y > layout.cards.get('a').y);
});

test('у состояний и переходов локальные имена, проверяются достижимость и все выходы', async () => {
  const validate = patch => load({body:{...machine,...patch}});
  const [again,ok] = machine.transitions;
  await assert.rejects(validate({initial:'x'}), /initial.*нет состояния x/);
  await assert.rejects(validate({states:[...machine.states,card]}), /states.*повтор a/);
  await assert.rejects(validate({transitions:[again,again]}), /transitions.*повтор again/);
  await assert.rejects(validate({transitions:[{...ok,id:'b'}]}), /имя занято/);
  await assert.rejects(validate({transitions:[]}), /недостижимое состояние b/);
  await assert.rejects(validate({transitions:[ok]}), /нет перехода для выхода a\/stop/);
  for (const key of ['from','to'])
    await assert.rejects(validate({transitions:[{...ok,[key]:'x'}]}),new RegExp(key+'.*нет состояния x'));
  for (const patch of [{from:'b'},{exit:'new'},{exit:'b'},{exit:'absent'}])
    await assert.rejects(validate({transitions:[{...ok,...patch}]}),/exit.*нет конечного состояния/);
  const loop = {...check,states:[card],transitions:[check.transitions[0]]};
  await load({body:loop});
  await assert.rejects(validate({states:[state('a','Цикл',loop),machine.states[1]],
    transitions:[{...ok,exit:undefined}]}),/нет выхода/);
});

test('для каждой комбинации переключателей нужен ровно один результат', async () => {
  const controls = [{label:'Поручение', checked:true}, {label:'Решение', checked:false}];
  const outcomes = ['00','01','10','11'].map(state => ({state, title:'Итог '+state, text:'Пояснение'}));
  const body = {kind:'switches', controls, outcomes};
  const p = await load({body});
  assert.equal(selection(p.slides[0]).bits, '10');
  assert.match(questionContext(p, 0, {bits:'11'}, 'Критерий', 'Фрагмент'), /Решение — да\nИтог 11\nКритерий\n«Фрагмент»/);
  await assert.rejects(load({body:{...body,outcomes:outcomes.slice(1)}}), /нет результата для 00/);
  await assert.rejects(load({body:{...body,outcomes:[...outcomes,outcomes[0]]}}), /повторное состояние/);
  await assert.rejects(load({body:{...body,controls:controls.slice(1)}}), /неверное/);
});
