import test from 'node:test';
import assert from 'node:assert/strict';
import {basisTitle, menu, MOD_NAME, Navigation, Spec} from './mods/sdd-spec/spec.js';
import {promptFor, requestContext, specQuestion, topic} from './mods/sdd-spec/agent.js';
import {follow, readResult, readView} from './mods/sdd-spec/watch.js';
import {accents, excerpt, ink, layoutProse, plainAccents} from './mods/sdd-spec/markdown.js';
import {CodeEditors} from './mods/sdd-spec/code.js';
import mod from './mods/sdd-spec/mod.json' with {type: 'json'};

function example() {
  return {
    sections: [
      {file: 'spec.md', level: 1, title: 'Заказы', parts: [{markdown: 'Текущий процесс'}]},
      {file: 'spec.md', level: 2, title: 'Что меняется'},
      {file: 'spec.md', level: 3, id: 'REQ-date-range', title: 'Выбор периода',
        basis: {events: ['J-2'], decisions: ['DEC-date']}, parts: [
        {markdown: 'Выгрузить файл.'},
        {acceptance: 'AC-date-range-3', markdown: 'Отказ при неверных датах.'},
        {acceptance: 'AC-date-range-1', markdown: 'Скачать отчёт.'},
        {markdown: 'Удалённые критерии — `AC-2`.'}
      ]},
      {file: 'spec.md', level: 3, id: 'REQ-mail', title: 'Убрать письмо',
        parts: [{acceptance: 'AC-mail-1', markdown: 'Письма нет.'}]},
      {file: 'design.md', level: 2, id: 'DEC-date', title: 'Одна выборка'},
      {file: 'tasks.md', level: 2, id: 'TASK-format', title: 'Обновить формат'},
      {file: 'tasks.md', level: 2, id: 'TASK-export', title: 'Изменить обработчик', task: {
        covers: ['AC-mail-1', 'AC-date-range-1', 'AC-date-range-3'], depends_on: ['TASK-format']
      }},
      {file: 'context.md', level: 1, title: 'Заказы', parts: [{markdown: 'Исходные данные'}]}
    ],
    event_count: 4, question_events: {'Q-1': 'J-4'},
    history: [
      {id: 'J-1', actor: 'user', type: 'decision', question_id: 'Q-1', decision: 'Согласовано', answer: 'Да.\n\nБез писем.'},
      {id: 'J-2', actor: 'user', type: 'revision', question_id: 'Q-1', supersedes: 'J-1', decision: 'Уточнение'},
      {id: 'J-3', actor: 'user', type: 'revision', question_id: 'Q-1', supersedes: 'J-1', decision: 'Дополнение'},
      {id: 'J-4', actor: 'user', type: 'cancellation', question_id: 'Q-1', supersedes: 'J-3', decision: 'Отмена'}
    ]
  };
}

test('an invariant is a requirement with its own page, coverage and searchable counterexamples', () => {
  const data = example();
  const id = 'INV-date-range';
  data.sections[2].basis.depends_on = [id];
  data.sections.splice(4, 0, {file: 'spec.md', level: 2, title: 'Инварианты'},
    {file: 'spec.md', level: 3, id, title: 'Даты в пределах периода', basis: {models: ['PeriodExport']},
      parts: [{markdown: 'Все даты внутри периода.\n\n**Контрпримеры**\n\n- В отчёте есть вчерашняя запись.'}]});
  data.sections.find(s => s.task).task.covers.push(id);
  const spec = new Spec(data);
  assert.equal(spec.match('Требования', id).page.id, id);
  assert.equal(spec.match('Требования', 'AC-1').acceptance, 'AC-date-range-1');
  assert.equal(spec.match('Требования', 'вчерашняя').page.id, id);
  assert.equal(spec.match('Требования', 'PeriodExport').page.id, id);
  assert.deepEqual(spec.target(id).page.ancestors, []);
  assert.ok(spec.target('requirements#overview').page.roots.some(page => page.id === id));
  assert.deepEqual(spec.dependents.get(id), ['REQ-date-range']);
  assert.deepEqual(spec.coverage.get(id), ['TASK-export']);
});

test('links keep their own color on plain text and code in both themes', () => {
  for (const [dark, strong, code, link] of [
    [true, '#FFBF62', '#76D6FF', '#CEAAFF'],
    [false, '#A04700', '#006596', '#7035B9']
  ]) {
    const t = {foreground: 'body', accent: 'navigation', ...accents({dark, font_family: 'Mono'})};
    assert.equal(t.mono, 'Mono');
    assert.equal(ink({}, t), 'body');
    assert.equal(ink({strong: true}, t), strong);
    assert.equal(ink({code: true}, t), code);
    assert.equal(ink({strong: true, code: true}, t), strong);
    assert.equal(ink({link: '#req'}, t), link);
    assert.equal(ink({link: 'event.go#L377-L412', code: true}, t), link);
    assert.equal(ink({link: '#req', strong: true, code: true}, t), link);
  }
});

test('colored text wraps with punctuation and selections cross runs, lines and table cells', () => {
  const blocks = [{runs: [{text: '🧭 Ответ '}, {text: 'два отзыва', strong: true}, {text: ', потом\n'},
    {text: 'verification', code: true}, {text: '.'}]},
    {marker: '•', runs: [{text: 'Проверить ссылку', link: '#target'}]},
    {rows: [[[ {text: 'Имя'} ], [{text: 'Значение'}]], [[{text: 'id', code: true}], null]]}];
  const {value, pieces} = layoutProse(blocks);
  const [first, second] = pieces[0].lines;
  assert.deepEqual(first.map(w => w.fragments.map(r => r.text).join('')), ['🧭', 'Ответ', 'два', 'отзыва,', 'потом']);
  assert.deepEqual(second[0].fragments, [{text: 'verification', code: true}, {text: '.'}]);
  assert.equal(pieces[1].lines[0][1].fragments[0].link, '#target');
  const phrase = excerpt(value, first[1], second[0]);
  assert.equal(phrase.text, 'Ответ два отзыва, потом\nverification.');
  assert.deepEqual(excerpt(value, second[0], first[1]), phrase);
  assert.equal(excerpt(value, pieces[1], pieces[2].rows[1][0]).text,
    'Проверить ссылку\n\nИмя\tЗначение\nid');
});

test('fenced code stays literal and searchable between formatted paragraphs', () => {
  const code = {language: 'json', text: '{\n  "status": "not_started",\n  "note": "![x](file) **x**"\n}'};
  const blocks = [{runs: [{text: 'Ответ', strong: true}]}, {code}, {runs: [{text: 'Дальше'}]}];
  const {pieces, value} = layoutProse(blocks);
  assert.equal(pieces[1].code, code);
  assert.equal(plainAccents({blocks}), 'Ответ\n\n' + code.text + '\n\nДальше');
  assert.equal(excerpt(value, pieces[0], pieces[2]).text, plainAccents({blocks}));
  assert.equal(excerpt(value, pieces[2], pieces[2]).text, 'Дальше');
  const data = example();
  data.sections[2].parts.push({example: 'Ответ сервера', markdown: '```json\n' + code.text + '\n```', blocks});
  assert.equal(new Spec(data).match('Требования', 'not_started').page.id, 'REQ-date-range');
});

test('read-only code keeps a live selection across theme changes and releases old editors', () => {
  const editors = new CodeEditors({new(options) {
    return {
      options,
      on(event, handler) { this[event] = handler; },
      selected_range() { assert.ok(!this.released); return this.range; },
      set_selected_range(range) { this.range = range; },
      release() { this.released = true; }
    };
  }});
  const dark = {...accents({dark: true, font_family: 'Mono'}), foreground: '#EEEEEF'};
  const light = {...accents({dark: false, font_family: 'Mono'}), foreground: '#222222'};
  const code = {language: 'JSON', text: '{"title":"🧭","status":"готово"}'};
  let selection;
  function focused(selected) {
    selection = {page: 'REQ-date-range', example: 'Ответ сервера', get text() { return selected(); }};
  }
  editors.mount('example', code, dark, focused);
  const original = editors.get('example', dark);
  assert.equal(original.options.language, 'json');
  assert.equal(original.options.readonly, true);
  assert.equal(original.options.value, code.text);
  const {string, number, boolean, punctuation} = original.options.syntax;
  assert.equal(new Set([string, number, boolean, punctuation]).size, 4);
  original.focus();
  const start = code.text.indexOf('готово');
  original.set_selected_range({start, end: start + 6});
  const nav = new Navigation(new Spec(example()));
  nav.select('REQ-date-range');
  assert.equal(requestContext('spec.md', nav, selection).quote, 'готово');
  assert.equal(editors.get('example', light), undefined);
  editors.mount('example', code, light, focused);
  assert.ok(original.released);
  assert.notEqual(editors.get('example', light).options.syntax.string, string);
  assert.equal(selection.text, 'готово');
  editors.mount('other', {language: 'python', text: 'return 1'}, light, focused);
  const other = editors.get('other', light);
  assert.equal(other.options.language, 'py');
  editors.clear();
  assert.ok(other.released);
  assert.equal(editors.get('example', light), undefined);
});

test('linked files use the resolved extension, preserve the exact excerpt and release it on return', () => {
  const t = {...accents({dark: true, font_family: 'Mono'}), foreground: '#EEEEEF'};
  const editors = new CodeEditors({new: options => ({options, release() { this.released = true; }})});
  const source = {
    url: '../../../src/cli/internal/legacy/apply/inputs.go#L129-L130', path: 'src/cli/internal/legacy/apply/inputs.go',
    first: 129, last: 130, text: 'func admitSource(basis mapping, head string) error {\n\tproject := str(basis["project_root"])'
  };
  editors.mount('source', source, t);
  const go = editors.get('source', t);
  assert.equal(go.options.language, 'go');
  assert.equal(go.options.value, source.text);
  assert.equal(go.options.readonly, true);
  assert.equal(go.options.soft_wrap, true);
  assert.equal(go.options.syntax.function, t.code);
  editors.release('source');
  assert.ok(go.released);
  assert.equal(editors.get('source', t), undefined);

  for (const [path, language] of [['src/app.MJS', 'js'], ['a.b/status.json', 'json'],
    ['docs/spec.md', 'md'], ['dir.go/LICENSE', 'text']]) {
    const text = '<a href="file">literal</a>\n```json\n{}\n```';
    editors.mount('source', {path, text}, t);
    const options = editors.get('source', t).options;
    assert.equal(options.language, language);
    assert.equal(options.value, text);
    editors.release('source');
  }
});

test('search and criterion previews read through accents without stripping literal code', () => {
  const marked = (markdown, word, kind) => {
    const start = markdown.indexOf(word);
    const before = markdown.slice(0, start).replace(/[*`]+$/, '');
    const after = markdown.slice(start + word.length).replace(/^[*`]+/, '');
    return {markdown, blocks: [{runs: [{text: before}, {text: word, [kind]: true}, {text: after}]}]};
  };
  const data = example(), parts = data.sections[2].parts;
  parts[0] = marked('Хранить **15 минут** после заказа.', '15 минут', 'strong');
  Object.assign(parts[1], marked('Ответ **`link_expired`** получен.', 'link_expired', 'strong'));
  Object.assign(parts[2], marked('Строка `**пример**` в файле.', '**пример**', 'code'));
  const spec = new Spec(data), nav = new Navigation(spec);
  nav.select('REQ-date-range');
  assert.equal(spec.match('Требования', 'хранить 15 минут после').page.id, nav.current);
  assert.equal(nav.outline('Ответ link_expired получен').at(-1).id, 'AC-date-range-3');
  assert.equal(spec.target('AC-date-range-3').preview, 'Ответ link_expired получен.');
  assert.equal(spec.target('AC-date-range-1').description, 'Строка **пример** в файле.');
  assert.equal(parts[1].markdown, 'Ответ **`link_expired`** получен.');
});

test('a task opens the right requirement and highlights only the active full ID', () => {
  assert.ok(mod.palette.some(p => p.command === 'tab.new' && p.args.mod === MOD_NAME));
  const spec = new Spec(example()), nav = new Navigation(spec);
  nav.select('TASK-export');
  const task = spec.targets.get(nav.current).page.task;
  for (const [ref, id] of [[task.covers[0], 'REQ-mail'], [task.covers[1], 'REQ-date-range'],
    [task.covers[2], 'REQ-date-range']]) {
    assert.ok(nav.open(ref));
    const {page, acceptance} = nav.popup;
    assert.equal(page.id, id);
    assert.equal(acceptance, ref);
    assert.equal(page.parts.filter(p => p.acceptance === acceptance).length, 1);
    assert.deepEqual(spec.coverage.get(ref), ['TASK-export']);
    assert.ok(nav.back());
    assert.equal(nav.current, 'TASK-export');
  }
  assert.ok(!nav.open('AC-1'));
  assert.ok(!nav.open('AC-date-range-2'));
  assert.deepEqual(spec.usedBy.get('TASK-format'), ['TASK-export']);
  assert.deepEqual(spec.usedBy.get('DEC-date'), ['REQ-date-range']);
});

test('conditions connect the brief, both trees and the relevant research without progress files', () => {
  const links = {constraints: ['CON-date'], assumptions: ['ASM-order']};
  const data = {sections: [
    {file: 'spec.md', level: 1, title: 'Отчёт'},
    {file: 'spec.md', level: 2, title: 'Ограничения'},
    {file: 'spec.md', level: 3, id: 'CON-date', title: 'Дата импорта',
      basis: {sources: ['import.conf', './context.md#формат-даты', 'https://example.org/context.md']}},
    {file: 'spec.md', level: 2, title: 'Допущения'},
    {file: 'spec.md', level: 3, id: 'ASM-order', title: 'Порядок',
      basis: {impact: 'Понадобится сортировка.', verification: 'Поменять строки местами.'}},
    {file: 'spec.md', level: 2, id: 'REQ-report', title: 'Записи', basis: {...links}},
    {file: 'design.md', level: 2, id: 'DEC-csv', title: 'CSV', basis: {...links}},
    {file: 'context.md', level: 1, title: 'Импорт'},
    {file: 'context.md', level: 2, title: 'Формат даты'}
  ]};
  const spec = new Spec(data), nav = new Navigation(spec);
  const brief = spec.target(spec.first).page;
  assert.deepEqual(brief.constraints, ['CON-date']);
  assert.deepEqual(brief.assumptions, ['ASM-order']);
  for (const ref of ['CON-date', 'ASM-order']) {
    assert.equal(spec.target(ref).page.group, 'Постановка');
    assert.deepEqual(spec.usedBy.get(ref), ['REQ-report', 'DEC-csv']);
    assert.ok(!spec.dependents.has(ref));
    assert.deepEqual(spec.find('Дизайн', ref).map(p => p.id), ['DEC-csv']);
  }
  for (const query of ['сортировка', 'местами']) assert.equal(spec.match('Постановка', query).page.id, 'ASM-order');
  nav.select('DEC-csv');
  nav.open('CON-date');
  assert.deepEqual(nav.popup.page.citations, ['import.conf', 'https://example.org/context.md']);
  const research = 'context.md#формат-даты';
  assert.deepEqual(nav.popup.page.research, [research]);
  assert.deepEqual(spec.usedBy.get(research), ['CON-date']);
  nav.open(research);
  assert.equal(topic(requestContext('spec.md', nav)), 'DEC-csv  →  CON-date  →  ' + research);
  assert.ok(nav.back());
  assert.equal(nav.popup.page.id, 'CON-date');
  nav.back();
  nav.open('ASM-order');
  data.sections = data.sections.filter(s => s.id !== 'ASM-order');
  for (const section of data.sections) if (section.basis) delete section.basis.assumptions;
  const reloaded = new Navigation(new Spec(data), nav);
  assert.equal(reloaded.popup, undefined);
  assert.equal(reloaded.current, 'DEC-csv');
  assert.ok(!reloaded.spec.usedBy.has('ASM-order'));
});

test('the brief, requirements, design and plan have independent lists and selections', () => {
  const data = example();
  assert.deepEqual(menu, ['Постановка', 'Требования', 'Дизайн', 'План']);
  for (const compact of [false, true]) {
    if (compact) {
      for (const section of data.sections) if (section.id) section.file = 'spec.md';
      data.sections.splice(4, 0, {file: 'spec.md', level: 2, title: 'Решения'});
      data.sections[5].level = 3;
    }
    const spec = new Spec(data), nav = new Navigation(spec);
    assert.equal(nav.group, 'Постановка');
    assert.equal(spec.match(nav.group, 'обзор').page.id, spec.first);
    assert.deepEqual(spec.find(nav.group, '').map(p => p.id),
      [spec.first, 'spec.md#что-меняется', 'context.md#заказы']);
    assert.ok(nav.select('spec.md#что-меняется'));
    assert.ok(nav.select(nav.preferred('Требования')));
    assert.equal(nav.group, 'Требования');
    assert.equal(nav.current, 'requirements#overview');
    assert.deepEqual(spec.find(nav.group, '').map(p => p.id), ['requirements#overview', 'REQ-date-range', 'REQ-mail']);
    assert.ok(nav.select('REQ-mail'));
    assert.ok(nav.select(nav.preferred('Дизайн')));
    assert.equal(nav.group, 'Дизайн');
    assert.equal(nav.current, 'DEC-date');
    assert.deepEqual(spec.find(nav.group, '').map(p => p.id), compact ? ['spec.md#решения', 'DEC-date'] : ['DEC-date']);
    assert.ok(nav.select(nav.preferred('План')));
    assert.deepEqual(spec.find(nav.group, '').map(p => p.id), ['TASK-format', 'TASK-export']);
    nav.select('TASK-export');
    nav.open('AC-date-range-3');
    assert.equal(nav.group, 'План');
    assert.equal(nav.popup.page.group, 'Требования');
    nav.select(nav.preferred('Постановка'));
    assert.equal(nav.current, 'spec.md#что-меняется');
    assert.equal(nav.popup, undefined);
    const restored = new Navigation(new Spec(data), nav);
    assert.equal(restored.preferred('Требования'), 'REQ-mail');
    assert.equal(restored.preferred('План'), 'TASK-export');
    assert.equal(restored.group, 'Постановка');
  }
});

test('the outline follows headings within a tab and file, including skipped levels and nested tasks', () => {
  const spec = new Spec({sections: [
    {file: 'spec.md', level: 1, title: 'Заказы'},
    {file: 'spec.md', level: 3, title: 'Сейчас'},
    {file: 'spec.md', level: 4, id: 'REQ-date', title: 'Период'},
    {file: 'spec.md', level: 2, title: 'План'},
    {file: 'spec.md', level: 3, id: 'TASK-export', title: 'Выгрузка'},
    {file: 'spec.md', level: 5, id: 'TASK-csv', title: 'Формат'},
    {file: 'spec.md', level: 3, id: 'TASK-mail', title: 'Письмо', task: {depends_on: ['TASK-csv']}},
    {file: 'context.md', level: 4, title: 'Код'}
  ]});
  const nav = new Navigation(spec);
  const path = (query = '') => nav.outline(query).map(row => [row.id, row.depth]);
  assert.deepEqual(path(), [[spec.first, 0], ['spec.md#сейчас', 1], ['context.md#код', 0]]);
  nav.select(nav.preferred('Требования'));
  assert.equal(nav.current, 'REQ-date');
  assert.deepEqual(path(), [['REQ-date', 0]]);
  nav.select('TASK-csv');
  assert.deepEqual(path(), [['spec.md#план', 0], ['TASK-export', 1], ['TASK-csv', 2], ['TASK-mail', 1]]);
  assert.deepEqual(path('формат'), [['spec.md#план', 0], ['TASK-export', 1], ['TASK-csv', 2]]);
  assert.equal(spec.match('План', 'формат').page.id, 'TASK-csv');
  assert.deepEqual(path('нет совпадений'), []);
  nav.toggle('TASK-export');
  assert.deepEqual(path(), [['spec.md#план', 0], ['TASK-export', 1], ['TASK-mail', 1]]);
  nav.toggle('spec.md#план');
  assert.deepEqual(path(), [['spec.md#план', 0]]);
  assert.equal(nav.outline('')[0].selected, true);
  assert.equal(nav.current, 'TASK-csv');
  nav.select('TASK-csv');
  assert.equal(nav.outline('').find(row => row.selected).id, 'TASK-csv');
});

test('requirements overview and navigation distinguish children, own criteria and cross-branch dependencies', () => {
  const data = example();
  data.sections.splice(2, 0, {file: 'spec.md', level: 3, id: 'REQ-report', title: 'Импорт',
    summary: 'Один файл без правок.', parts: [{markdown: 'Один файл без правок.'},
      {acceptance: 'AC-report-1', markdown: 'Импорт завершился без ошибок.'}]});
  data.sections[3].level = 5;
  data.sections.splice(4, 0, {file: 'spec.md', level: 4, title: 'Содержимое'},
    {file: 'spec.md', level: 5, id: 'REQ-format', title: 'Формат даты'});
  data.sections[6].summary = 'Письма больше нет.';
  data.sections[6].basis = {depends_on: ['REQ-report'], decisions: ['DEC-date']};
  const spec = new Spec(data), nav = new Navigation(spec);
  nav.select(nav.preferred('Требования'));
  const overview = spec.target(nav.current).page;
  assert.equal(overview.title, 'Основные требования');
  assert.deepEqual(overview.roots.map(p => [p.id, p.summary]), [
    ['REQ-report', 'Один файл без правок.'], ['REQ-mail', 'Письма больше нет.']
  ]);
  const quote = requestContext('/spec.md', nav, {page: 'REQ-report', text: 'Один файл'});
  assert.equal(quote.section, 'REQ-report');
  assert.equal(quote.quote, 'Один файл');
  assert.equal(quote.source, 'spec.md');
  assert.equal(topic(requestContext('/spec.md', nav)), overview.title);
  const ids = (query = '') => nav.outline(query).map(row => row.id);
  assert.deepEqual(ids(), [overview.id, 'REQ-report', 'REQ-mail']);
  assert.deepEqual(ids('AC-date-range-3'), ['REQ-report', 'REQ-date-range', 'AC-date-range-3']);
  assert.deepEqual(ids('формат даты'), ['REQ-report', 'spec.md#содержимое', 'REQ-format']);
  assert.deepEqual(spec.target('REQ-format').page.ancestors, ['REQ-report']);
  assert.deepEqual(spec.target('REQ-report').page.details, ['REQ-date-range', 'REQ-format']);
  assert.deepEqual(spec.dependents.get('REQ-report'), ['REQ-mail']);
  assert.deepEqual(spec.usedBy.get('DEC-date'), ['REQ-date-range', 'REQ-mail']);
  assert.equal(spec.usedBy.get('REQ-report'), undefined);
  nav.select('REQ-report');
  nav.open('REQ-mail');
  assert.equal(topic(requestContext('/spec.md', nav)), 'REQ-report  →  REQ-mail');
  assert.ok(nav.back());
  assert.equal(nav.current, 'REQ-report');
  assert.ok(nav.collapsed.has('REQ-report'));
  nav.select(spec.match(nav.group, 'AC-date-range-1').acceptance);
  assert.equal(nav.outline('').find(row => row.selected).id, 'AC-date-range-1');
  assert.equal(spec.target('AC-report-1').parent, 'REQ-report');
  assert.equal(spec.target('AC-date-range-1').parent, 'REQ-date-range');
  assert.ok(nav.collapsed.has('REQ-mail'));
  data.sections[6].basis = {depends_on: ['REQ-date-range']};
  const refreshed = new Navigation(new Spec(data), nav);
  assert.equal(refreshed.current, 'AC-date-range-1');
  assert.deepEqual(refreshed.outline(''), nav.outline(''));
  assert.equal(refreshed.spec.dependents.has('REQ-report'), false);
  assert.deepEqual(refreshed.spec.dependents.get('REQ-date-range'), ['REQ-mail']);
  assert.deepEqual(refreshed.spec.usedBy.get('DEC-date'), ['REQ-date-range']);
});

test('design starts with key decisions and keeps cross-branch references out of the tree', () => {
  for (const file of ['spec.md', 'design.md']) {
    const sections = [
      {file: 'spec.md', level: 1, title: 'Заказы'},
      {file: 'spec.md', level: 2, id: 'REQ-export', title: 'Скачать отчёт', basis: {decisions: ['DEC-retry']}},
      {file, level: 2, title: 'Устройство'},
      {file, level: 3, id: 'DEC-jobs', title: 'Задания', summary: 'Работа в фоне.'},
      {file, level: 5, id: 'DEC-retry', title: 'Повторы', summary: 'Есть повторы.'},
      {file, level: 3, id: 'DEC-store', title: 'Хранение', summary: 'Один файл.',
        parts: [{markdown: 'Один файл.\n\nБез почтовой копии.'}]},
      {file, level: 4, id: 'DEC-publish', title: 'Публикация',
        basis: {depends_on: ['DEC-retry', 'DEC-format']}},
      {file, level: 5, id: 'DEC-key', title: 'Уникальный ключ'},
      {file, level: 4, title: 'После публикации'},
      {file, level: 5, id: 'DEC-clean', title: 'Очистка'},
      {file, level: 3, id: 'DEC-format', title: 'Даты'}
    ];
    const spec = new Spec({sections}), nav = new Navigation(spec);
    nav.select(nav.preferred('Дизайн'));
    const overview = spec.targets.get(nav.current).page;
    assert.equal(overview.title, 'Ключевые решения');
    assert.deepEqual(overview.roots.map(p => [p.id, p.summary]), [
      ['DEC-jobs', 'Работа в фоне.'], ['DEC-store', 'Один файл.'], ['DEC-format', undefined]
    ]);
    const context = requestContext('/spec.md', nav, {page: 'DEC-store', text: 'Один файл.'});
    assert.equal(context.source, file);
    assert.equal(context.section, 'DEC-store');
    assert.equal(context.quote, 'Один файл.');
    const ids = query => nav.outline(query).map(row => row.id);
    const initial = [overview.id, file + '#устройство', 'DEC-jobs', 'DEC-store', 'DEC-format'];
    assert.deepEqual(ids(''), initial);
    assert.deepEqual(ids('уникальный'), [file + '#устройство', 'DEC-store', 'DEC-publish', 'DEC-key']);
    assert.deepEqual(ids(''), initial);
    assert.deepEqual(spec.usedBy.get('DEC-retry'), ['REQ-export']);
    assert.deepEqual(spec.dependents.get('DEC-retry'), ['DEC-publish']);
    assert.deepEqual(spec.dependents.get('DEC-format'), ['DEC-publish']);
    assert.deepEqual(spec.targets.get('DEC-key').page.ancestors, ['DEC-store', 'DEC-publish']);
    assert.deepEqual(spec.targets.get('DEC-clean').page.ancestors, ['DEC-store']);
    assert.deepEqual(spec.targets.get('DEC-store').page.details, ['DEC-publish', 'DEC-clean']);
    nav.select('DEC-publish');
    assert.ok(nav.collapsed.has('DEC-publish'));
    assert.ok(nav.open('DEC-retry'));
    assert.equal(topic(requestContext('/spec.md', nav)), 'DEC-publish  →  DEC-retry');
    assert.ok(nav.back());
    assert.equal(nav.current, 'DEC-publish');
    assert.ok(nav.collapsed.has('DEC-jobs'));
    nav.toggle('DEC-publish');
    const updated = new Navigation(new Spec({sections}), nav);
    assert.equal(updated.current, 'DEC-publish');
    assert.deepEqual([...updated.collapsed], ['DEC-jobs']);
  }
});

test('change overview counts objects once, links all choices and keeps the original tree on reload', () => {
  for (const file of ['spec.md', 'design.md']) {
    const data = {sections: [
      {file: 'spec.md', level: 1, title: 'Заказы'},
      {file, level: 2, id: 'DEC-orders', title: 'Выборка', basis: {changes: {modules: {modified: ['orders']}}}},
      {file, level: 3, id: 'DEC-file', title: 'Запись', basis: {changes: {
        modules: {added: ['reports'], modified: ['orders']}, tables: {added: ['reports']},
        api: {removed: ['GET /download']}, 'x-Интерфейс': {modified: ['Кнопка']}
      }}},
      {file, level: 2, id: 'DEC-draft', title: 'Черновик'}
    ], changes: {
      api: {'GET /download': {operation: 'removed', decisions: ['DEC-file']}},
      'x-Интерфейс': {'Кнопка': {operation: 'modified', decisions: ['DEC-file']}},
      modules: {reports: {operation: 'added', decisions: ['DEC-file']},
        orders: {operation: 'modified', decisions: ['DEC-orders', 'DEC-file']}},
      tables: {reports: {operation: 'added', decisions: ['DEC-file']}}
    }};
    const spec = new Spec(data), nav = new Navigation(spec);
    nav.select(nav.preferred('Дизайн'));
    assert.deepEqual(nav.outline('').map(row => row.id),
      ['design#overview', 'design#changes', 'DEC-orders', 'DEC-draft']);
    assert.deepEqual(spec.target('design#overview').page.roots.map(p => p.id), ['DEC-orders', 'DEC-draft']);
    const page = spec.target('design#changes').page;
    assert.deepEqual(page.missing, ['DEC-draft']);
    assert.deepEqual(page.changeGroups.map(g => [g.title, ...g.operations.map(op => op.items.length)]),
      [['Модули', 1, 1, 0], ['API', 0, 0, 1], ['Таблицы', 1, 0, 0], ['Интерфейс', 0, 1, 0]]);
    assert.deepEqual(page.changeGroups[0].operations[1].items,
      [{name: 'orders', decisions: ['DEC-orders', 'DEC-file']}]);
    assert.deepEqual(spec.find('Дизайн', 'orders').map(p => p.id), ['DEC-orders', 'DEC-file']);
    assert.equal(spec.match('Дизайн', 'GET /download').page.id, 'DEC-file');
    assert.equal(spec.match('Дизайн', 'таблицы').page.id, 'DEC-file');
    assert.equal(spec.match('Дизайн', 'интерфейс').page.id, 'DEC-file');
    assert.equal(spec.match('Дизайн', 'кнопка').page.id, 'DEC-file');
    assert.ok(nav.select(page.id));
    nav.toggleChanges('modules');
    assert.equal(topic(requestContext('spec.md', nav)), 'Обзор изменений');
    assert.ok(nav.open('DEC-file'));
    assert.equal(topic(requestContext('spec.md', nav)), 'Обзор изменений  →  DEC-file');
    const restored = new Navigation(new Spec(data), nav);
    assert.equal(restored.popup.page.id, 'DEC-file');
    restored.back();
    assert.equal(restored.current, 'design#changes');
    assert.ok(restored.expandedChanges.has('modules'));
    assert.ok(restored.collapsed.has('DEC-orders'));
    restored.select('DEC-orders');
    restored.open('design#changes');
    restored.open('DEC-file');
    assert.equal(topic(requestContext('spec.md', restored)), 'DEC-orders  →  Обзор изменений  →  DEC-file');
    data.sections.splice(2);
    data.changes = {modules: {orders: {operation: 'modified', decisions: ['DEC-orders']}}};
    const single = new Spec(data);
    assert.equal(new Navigation(single).preferred('Дизайн'), 'DEC-orders');
    assert.deepEqual(single.target('design#changes').page.missing, []);
    delete data.changes;
    const draft = new Navigation(new Spec(data), nav);
    assert.equal(draft.current, 'DEC-orders');
    assert.equal(draft.popup, undefined);
  }
});

test('a single decision opens directly and branches arriving in a draft start folded', () => {
  const data = example(), nav = new Navigation(new Spec(data));
  assert.equal(nav.preferred('Дизайн'), 'DEC-date');
  data.sections.splice(5, 0, {file: 'design.md', level: 3, id: 'DEC-child', title: 'Деталь'});
  const updated = new Navigation(new Spec(data), nav);
  updated.select(updated.preferred('Дизайн'));
  assert.deepEqual(updated.outline('').map(r => r.id), ['design#overview', 'DEC-date']);
  updated.select('DEC-child');
  assert.equal(updated.outline('').at(-1).selected, true);
});

test('criteria use their real local numbers and full targets even in a folded or filtered outline', () => {
  const data = example();
  data.sections[2].basis.scenarios = {'Обратный порядок дат': ['AC-date-range-3']};
  const spec = new Spec(data), nav = new Navigation(spec);
  nav.select('REQ-date-range');
  const ids = (query = '') => nav.outline(query).map(row => row.id);
  assert.deepEqual(ids(), ['requirements#overview', 'REQ-date-range', 'REQ-mail']);
  nav.toggle('REQ-date-range');
  nav.toggle('REQ-mail');
  assert.deepEqual(ids(), ['requirements#overview', 'REQ-date-range', 'AC-date-range-3', 'AC-date-range-1', 'REQ-mail', 'AC-mail-1']);
  assert.equal(spec.target('AC-date-range-3').label, 'AC-3');
  assert.equal(spec.target('AC-date-range-3').preview, 'Обратный порядок дат');
  assert.equal(spec.target('AC-date-range-1').preview, 'Скачать отчёт.');
  assert.deepEqual(ids('AC-1'), ['REQ-date-range', 'AC-date-range-1', 'REQ-mail', 'AC-mail-1']);
  nav.toggle('REQ-date-range');
  assert.equal(nav.outline('')[1].expanded, false);
  for (const query of ['AC-date-range-3', 'ac-3', 'неверных', 'порядок дат'])
    assert.deepEqual(ids(query), ['REQ-date-range', 'AC-date-range-3']);
  assert.deepEqual(ids(), ['requirements#overview', 'REQ-date-range', 'REQ-mail', 'AC-mail-1']);
  nav.select(spec.match(nav.group, 'ac-3').acceptance);
  assert.equal(nav.outline('')[1].expanded, true);
  assert.equal(nav.outline('')[2].selected, true);
  assert.equal(nav.popup, undefined);
  assert.equal(topic(requestContext('/spec.md', nav)), 'REQ-date-range  →  AC-date-range-3');
});

test('refresh retains folded branches and falls back to the owning requirement if a criterion disappears', () => {
  const data = example(), nav = new Navigation(new Spec(data));
  nav.select('AC-mail-1');
  const updated = new Navigation(new Spec(data), nav);
  assert.equal(updated.current, 'AC-mail-1');
  assert.equal(updated.outline('')[1].expanded, false);
  data.sections.find(section => section.id === 'REQ-mail').parts = [];
  const removed = new Navigation(new Spec(data), updated);
  assert.equal(removed.current, 'REQ-mail');
  assert.equal(removed.preferred('Требования'), 'REQ-mail');
  assert.deepEqual(removed.outline('').map(row => row.id), ['requirements#overview', 'REQ-date-range', 'REQ-mail']);
  assert.equal(removed.outline('')[2].expanded, undefined);
});

test('a section keeps its journal references folded separately from the text and other sections', () => {
  for (const [count, word] of [[1, 'запись'], [2, 'записи'], [8, 'записей'], [11, 'записей'],
    [14, 'записей'], [21, 'запись'], [24, 'записи']]) {
    assert.equal(basisTitle(count), 'Основания решений · ' + count + ' ' + word);
  }
  const data = example();
  data.history = [];
  data.event_summaries = {'J-2': 'Отключить письмо.'};
  const req = 'REQ-date-range';
  data.sections.find(s => s.id === 'DEC-date').basis = {events: ['J-2']};
  const spec = new Spec(data), nav = new Navigation(spec);
  assert.equal(spec.eventSummaries['J-2'], 'Отключить письмо.');
  assert.deepEqual(spec.find('Требования', 'Отключить письмо.'), []);
  assert.deepEqual(spec.usedBy.get('J-2'), [req, 'DEC-date']);
  nav.select('AC-date-range-3');
  assert.equal(nav.expandedBasis.size, 0);
  nav.toggleBasis(req);
  assert.ok(nav.open('J-2'));
  assert.ok(nav.popup.page.pending);
  data.history = example().history;
  const reloaded = new Navigation(new Spec(data), nav);
  assert.deepEqual([...reloaded.expandedBasis], [req]);
  assert.equal(reloaded.popup.page.event.id, 'J-2');
  assert.equal(reloaded.popup.page.event.decision, 'Уточнение');
  reloaded.back();
  assert.equal(reloaded.current, 'AC-date-range-3');
  reloaded.toggleBasis(req);
  assert.equal(reloaded.expandedBasis.size, 0);
});

test('linked events share one popup, preserve their source and refresh the selected event', () => {
  const spec = new Spec(example());
  assert.deepEqual(spec.revisions.get('J-1'), ['J-2', 'J-3']);
  assert.deepEqual(spec.revisions.get('J-3'), ['J-4']);
  assert.equal(spec.questions.get('Q-1'), 'J-4');
  assert.deepEqual(spec.history.map(e => e.id), ['J-1', 'J-2', 'J-3', 'J-4']);
  assert.deepEqual(spec.usedBy.get('J-2'), ['REQ-date-range']);
  const nav = new Navigation(spec);
  nav.select('TASK-export');
  nav.open('AC-date-range-3');
  nav.open('J-2');
  nav.open('J-4');
  assert.deepEqual(nav.stack, ['AC-date-range-3', 'J-4']);
  assert.equal(requestContext('/a/spec.md', nav).section, 'J-4');
  nav.open('J-2');
  const updated = example();
  const requirement = updated.sections.find(s => s.id === 'REQ-date-range');
  requirement.title = 'Другой заголовок';
  const restored = new Navigation(new Spec(updated), nav);
  assert.equal(restored.popup.page.id, 'J-2');
  restored.back();
  assert.equal(restored.popup.page.title, 'Другой заголовок');
  assert.equal(restored.popup.acceptance, 'AC-date-range-3');
  requirement.parts.splice(1, 1);
  const removed = new Navigation(new Spec(updated), restored);
  assert.equal(removed.popup, undefined);
  assert.equal(removed.current, 'TASK-export');
});

test('a click opens a section, previews project text or sends the full web URL to the browser', () => {
  const spec = new Spec(example()), calls = [];
  const cx = {open_url: url => calls.push(['browser', url])};
  const view = {
    open: id => calls.push(['section', id]),
    previewLink: url => calls.push(['file', url])
  };
  const github = 'https://github.com/team/project/blob/main/check_test.go#L58-L89';
  const file = '../../../src/cli/internal/spec/check.go#L28-L30';
  for (const link of ['spec.md#AC-mail-1', '#J-1', file, '#L4', github]) {
    spec.followLink('design.md', link, view, cx);
  }
  assert.deepEqual(calls, [
    ['section', 'AC-mail-1'], ['section', 'J-1'], ['file', file], ['file', 'design.md#L4'], ['browser', github]
  ]);
  for (const url of ['file:///tmp/x', 'javascript:alert(1)', '//example.org/a', 'https://user:pw@example.org/']) {
    spec.followLink('design.md', url, view, cx);
    assert.equal(view.notice.full, url);
    assert.equal(view.notice.label, 'Копировать адрес');
  }
  assert.equal(calls.length, 5);
});

test('link captions stay readable in criterion previews, selections and questions', () => {
  const link = '../../../src/cli/internal/legacy/apply/inputs.go#L129-L158';
  const part = {acceptance: 'AC-date-range-3', markdown: 'См. [условия запуска](' + link + ').',
    blocks: [{runs: [{text: 'См. '}, {text: 'условия запуска', link}, {text: '.'}]}]};
  const data = example();
  data.sections[2].parts[1] = part;
  const spec = new Spec(data), nav = new Navigation(spec);
  nav.select(part.acceptance);
  const caption = 'См. условия запуска.';
  assert.equal(spec.target(part.acceptance).preview, caption);
  assert.equal(requestContext('spec.md', nav).criterion, caption);
  const {value, pieces} = layoutProse(part.blocks);
  assert.equal(value, caption);
  const [, first, last] = pieces[0].lines[0];
  assert.equal(excerpt(value, first, last).text, 'условия запуска.');
  assert.equal(first.fragments[0].link, link);
  assert.equal(last.fragments[0].link, link);
  assert.equal(last.fragments[1].link, undefined);
});

test('an illustration keeps its own source and cannot become the selected criterion or a local task', () => {
  const data = example();
  const title = 'Иллюстративный пример из учебного плана';
  const path = '../../../src/skills/sdd-change/templates/split/tasks.md#TASK-export';
  const part = {example: title, markdown: '[Период в учебном плане](' + path + ')'};
  data.sections[2].parts.splice(1, 0, part);
  const spec = new Spec(data), nav = new Navigation(spec);
  nav.select('AC-date-range-1');
  const {page} = spec.target(nav.current);
  assert.equal(spec.find('Требования', 'учебного плана')[0], page);
  assert.equal(spec.target('AC-date-range-1').description, 'Скачать отчёт.');
  assert.deepEqual(spec.target(page.id).children, ['AC-date-range-3', 'AC-date-range-1']);
  const slot = JSON.stringify([page.id, 1, title]);
  assert.equal(nav.expandedExamples.size, 0);
  nav.toggleExample(slot);
  assert.equal(new Navigation(new Spec(data), nav).expandedExamples.has(slot), true);
  const context = requestContext('spec.md', nav, {page: page.id, example: title, text: 'Период'});
  assert.equal(context.acceptance, undefined);
  assert.ok(promptFor(context, 'Что это?').includes(title));
  const opened = [];
  spec.followLink(page.file, path, {previewLink: url => opened.push(url)}, {});
  assert.deepEqual(opened, [path]);
  nav.toggleExample(slot);
  assert.equal(nav.expandedExamples.size, 0);
});

test('local Markdown links are scoped and the journal and state stay out of search', () => {
  const data = example();
  data.sections.find(s => s.id === 'TASK-export').task.verification = [
    {criteria: ['AC-date-range-3'], test_description: 'Поменять даты местами.'}
  ];
  const spec = new Spec(data);
  assert.equal(spec.resolve('spec.md', '#заказы'), spec.first);
  const parent = spec.resolve('spec.md', '#что-меняется');
  assert.deepEqual(spec.targets.get(parent).page.children, ['REQ-date-range', 'REQ-mail']);
  assert.notEqual(spec.resolve('spec.md', 'context.md#заказы'), spec.first);
  assert.equal(spec.resolve('tasks.md', './spec.md#req-date-range-' + encodeURIComponent('выбор-периода')), 'REQ-date-range');
  assert.equal(spec.resolve('tasks.md', '#AC-mail-1'), 'AC-mail-1');
  for (const link of ['../spec.md', 'file:///spec.md', 'https://example.com/#AC-mail-1', '%ZZ', '#AC-date-range-2'])
    assert.equal(spec.resolve('tasks.md', link), undefined);
  for (const group of menu) {
    assert.ok(spec.find(group, '').every(p => p.file));
    for (const query of ['БЕЗ ПИСЕМ', 'J-2', 'state']) assert.equal(spec.match(group, query), undefined);
  }
  assert.equal(spec.match('Требования', 'AC-date-range-3').acceptance, 'AC-date-range-3');
  assert.deepEqual(spec.find('План', 'AC-date-range-1').map(p => p.id), ['TASK-export']);
  assert.equal(spec.match('Постановка', 'AC-date-range-3'), undefined);
  assert.equal(spec.match('Требования', 'Исходные данные'), undefined);
  assert.equal(spec.match('Постановка', 'местами'), undefined);
  assert.deepEqual(spec.find('План', 'местами').map(p => p.id), ['TASK-export']);
  const duplicate = example();
  const parts = duplicate.sections.find(s => s.id === 'REQ-date-range').parts;
  parts.push(parts[1]);
  assert.throws(() => new Spec(duplicate), /AC-date-range-3/);
});

test('a draft never defaults to a journal entry and can show state before spec.md exists', () => {
  const empty = new Spec({sections: []});
  const waiting = new Navigation(empty);
  assert.equal(waiting.current, undefined);
  assert.equal(empty.waiting, true);
  assert.deepEqual(requestContext('/changes/x/spec.md', waiting), {file: '/changes/x/spec.md'});
  const partial = new Spec({sections: [], state: {status: 'waiting', decision_ids: ['J-2']}, event_count: 4});
  const nav = new Navigation(partial, waiting);
  assert.equal(partial.waiting, true);
  assert.equal(nav.current, undefined);
  assert.equal(nav.preferred('Требования'), undefined);
  assert.equal(nav.preferred('План'), undefined);
  assert.equal(partial.resolve('spec.md', '#J-4'), 'J-4');
  assert.equal(partial.resolve('spec.md', 'decisions.jsonl#J-1'), 'J-1');
  assert.equal(partial.resolve('spec.md', '#J-5'), undefined);
  assert.equal(nav.select('J-4'), false);
  assert.equal(nav.select('state'), false);
  nav.open('state');
  nav.open('J-4');
  assert.equal(nav.popup.page.pending, true);
  const spec = new Spec(example());
  assert.equal(spec.waiting, false);
  assert.equal(new Navigation(spec, waiting).current, spec.first);
  const restored = new Navigation(spec, nav);
  assert.equal(restored.current, spec.first);
  assert.equal(restored.popup.page.event.id, 'J-4');
  assert.ok(restored.back());
  assert.equal(restored.popup.page.id, 'state');
});

test('a question keeps its task, criterion, selected text or journal decision when the view changes', () => {
  const spec = new Spec(example()), nav = new Navigation(spec);
  const file = '/project/sdd/changes/orders/spec.md';
  assert.equal(topic(requestContext(file)), 'Вся спецификация');
  nav.select('TASK-export');
  nav.open('AC-date-range-3');
  const context = requestContext(file, nav);
  const form = specQuestion(file, nav);
  const selection = requestContext(file, nav, {page: 'REQ-date-range', text: 'отчёт', acceptance: 'AC-date-range-1'});
  nav.open('J-2');
  const journal = requestContext(file, nav, {page: 'REQ-date-range', text: 'Другая страница'});
  nav.select('REQ-mail');
  assert.deepEqual(context, {file, source: 'spec.md', title: 'Выбор периода', section: 'REQ-date-range',
    acceptance: 'AC-date-range-3', from: 'TASK-export', criterion: 'Отказ при неверных датах.'});
  assert.equal(topic(context), 'TASK-export  →  REQ-date-range  →  AC-date-range-3');
  assert.equal(selection.quote, 'отчёт');
  assert.equal(selection.acceptance, 'AC-date-range-1');
  assert.equal(selection.criterion, 'Скачать отчёт.');
  assert.deepEqual(journal, {file, source: 'decisions.jsonl', title: 'Уточнение', section: 'J-2',
    question: 'Q-1', from: 'TASK-export', via: ['AC-date-range-3']});
  assert.equal(topic(journal), 'TASK-export  →  AC-date-range-3  →  J-2  →  Q-1');
  const question = promptFor(context, 'Почему?');
  assert.deepEqual([form.file, form.topic, form.title, ...form.details], [file, topic(context), context.title, context.criterion]);
  assert.equal(form.prompt('Почему?'), question);
  assert.match(question, /без изменения файлов/);
  for (const fragment of [file, topic(context), context.title, context.criterion, 'Почему?'])
    assert.ok(question.includes(fragment));
  assert.ok(promptFor(selection, 'Почему?').includes('«отчёт»'));
  assert.ok(promptFor(journal, 'Почему?').includes('decisions.jsonl'));
  assert.ok(promptFor({file}, 'С чего начать?').includes(file));
});

test('spec reads merge the current state and only the selected decision or review', async () => {
  const {history, ...document} = example();
  const state = {stage: 'plan', target_stage: 'plan', status: 'completed', ready: null,
    ready_reason: 'Редакция не подтверждена', review: {review_id: 'R-1', status: 'partial'}};
  const calls = [];
  const request = async (...args) => {
    calls.push(args);
    const result = args[0] === '--event' ? {history} : args[0] === '--review'
      ? {review: {...state.review, reports: [{assignment_id: 'A-1'}]}} : {...document, state};
    return readResult({code: 0, stdout: JSON.stringify({ok: true, result})});
  };
  const load = async page => new Spec(JSON.parse(await readView(request, page)));
  const base = await load();
  assert.equal(base.readiness, state.ready_reason);
  assert.equal(base.target('R-1').page.pending, true);
  assert.deepEqual((await load(base.target('J-2').page)).history, history);
  const reviewed = await load(base.target('R-1').page);
  assert.equal(reviewed.target('R-1').page.review.reports[0].assignment_id, 'A-1');
  assert.deepEqual(calls, [[], [], ['--event', 'J-2'], [], ['--review', 'R-1']]);
  assert.equal(new Spec({...document, state: null}).status, 'Нет локальной истории');
  assert.throws(() => readResult({code: 1, stdout: '{"ok":false,"error":{"message":"bad document"}}'}), /bad document/);
});

test('watch retries before directory creation, combines saves and recovers from a partial edit', async () => {
  let poll, timer, retry, watch, saving;
  const reads = [], updates = [], errors = [];
  const cx = {
    spawn: work => work(cx), notify() {},
    timer: {
      every: (_, tick) => { poll = () => tick(cx); },
      after: (_, tick) => { assert.ok(!timer); return timer = () => { timer = null; tick(cx); }; }
    },
    sleep: () => new Promise(resolve => { retry = resolve; })
  };
  const reader = follow('/change/spec.md', cx, {
    watchFolder: () => {
      if (!retry) throw Error('directory does not exist');
      watch = Promise.withResolvers();
      watch.promise.cancel = () => watch.resolve([]);
      return watch.promise;
    },
    read: () => { reads.push(true); saving = Promise.withResolvers(); return saving.promise; },
    update: raw => { updates.push(raw); return !raw || raw === 'with history'; },
    failed: err => errors.push(err.message)
  });
  saving.resolve('');
  await saving.promise;
  poll();
  saving.resolve('draft');
  await saving.promise;
  retry();
  await Promise.resolve();
  const change = async path => { const event = watch; event.resolve([path]); await event.promise; };
  await change('/change/other.md');
  assert.equal(timer, undefined);
  await change('/change/tasks.md');
  await change('/change/decisions.jsonl');
  timer();
  await change('/change/spec.md');
  timer();
  assert.equal(reads.length, 3);
  saving.reject(Error('partial'));
  await saving.promise.catch(() => {});
  assert.deepEqual(errors, ['partial']);
  assert.equal(reads.length, 4);
  saving.resolve('draft');
  await saving.promise;
  assert.deepEqual(updates, ['', 'draft', 'draft']);
  await change('/change');
  timer();
  // A click on a journal link while a document refresh is in flight
  // requests its history as soon as that read finishes.
  reader.refresh();
  assert.equal(reads.length, 5);
  saving.resolve('draft');
  await saving.promise;
  assert.equal(reads.length, 6);
  saving.resolve('with history');
  await saving.promise;
  // A report only changes the local database. No file event wakes the view.
  poll();
  assert.equal(reads.length, 7);
  saving.resolve('review received');
  await saving.promise;
  reader.refresh();
  reader.stop();
  saving.resolve('closed');
  await saving.promise;
  assert.deepEqual(updates, ['', 'draft', 'draft', 'with history', 'review received']);
});
