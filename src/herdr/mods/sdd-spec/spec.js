import {plainAccents} from './markdown.js';

export const MOD_NAME = 'sdd-spec';
export const stages = {brief: 'Постановка', requirements: 'Требования', acceptance: 'Критерии и контрпримеры',
  design: 'Дизайн', plan: 'План'};
export const actors = {user: 'Пользователь', orchestrator: 'Агент'};
export const eventTypes = {decision: 'Решение', revision: 'Пересмотр', cancellation: 'Отмена'};

const statusNames = {active: 'В работе', waiting: 'Ждём ответа', paused: 'Пауза',
  completed: 'Подготовка завершена', cancelled: 'Поручение отменено'};

export function versionLabel(version) {
  const commit = version.commit?.slice(0, 10) ?? 'Нет коммита';
  return commit + (version.dirty ? ' · есть незакоммиченные изменения' : '');
}

export function basisTitle(count) {
  const digit = count % 10, pair = count % 100;
  const word = pair >= 11 && pair <= 14 ? 'записей'
    : digit === 1 ? 'запись' : digit >= 2 && digit <= 4 ? 'записи' : 'записей';
  return 'Основания решений · ' + count + ' ' + word;
}

export const menu = ['Постановка', 'Требования', 'Дизайн', 'План'];
const groupByPrefix = {REQ: 'Требования', INV: 'Требования', DEC: 'Дизайн', TASK: 'План'};
const conditionNames = {CON: 'Ограничение', ASM: 'Допущение'};
const groupByFile = {'design.md': 'Дизайн', 'tasks.md': 'План'};
const areaNames = {
  modules: 'Модули', dependencies: 'Зависимости', terms: 'Термины', behavior: 'Поведение',
  api: 'API', queues: 'Очереди', events: 'События', files: 'Форматы файлов', contracts: 'Другие контракты',
  tables: 'Таблицы', indexes: 'Индексы БД', data: 'Другие данные', resources: 'Ресурсы',
  reliability: 'Надёжность', security: 'Безопасность', operations: 'Эксплуатация', transition: 'Переход'
};
const operationNames = {added: 'Добавлено', modified: 'Изменено', removed: 'Удалено'};

function areasFor(changes) {
  const standard = Object.entries(areaNames).filter(([area]) => changes[area]);
  const custom = Object.keys(changes).filter(area => area.startsWith('x-')).sort();
  return standard.concat(custom.map(area => [area, area.slice(2)]));
}

// Both the compact list on a decision and the aggregate use the same
// labels and order. CLI has already grouped the decisions for each object.
function changeGroups(changes = {}) {
  const groups = [];
  for (const [area, title] of areasFor(changes)) {
    const objects = Object.entries(changes[area]);
    const operations = Object.entries(operationNames).map(([operation, label]) => ({
      label, items: objects.filter(([, item]) => item.operation === operation)
        .map(([name, {decisions}]) => ({name, decisions}))
    }));
    groups.push({area, title, operations});
  }
  return groups;
}

function decisionChanges(changes) {
  const lines = [];
  for (const [area, title] of areasFor(changes)) {
    for (const [operation, label] of Object.entries(operationNames)) {
      const names = changes[area][operation];
      if (names?.length) lines.push({title, label, names});
    }
  }
  return lines;
}
const slug = title => title.toLowerCase().replace(/[^\p{L}\p{N}\s_-]/gu, '').trim().replace(/\s+/g, '-');

function addLink(index, key, id) {
  if (!index.has(key)) index.set(key, []);
  const links = index.get(key);
  if (!links.includes(id)) links.push(id);
}

function registerCriteria(page, register) {
  const scenarios = page.basis?.scenarios ?? {};
  const byCriterion = new Map();
  for (const [name, refs] of Object.entries(scenarios)) {
    for (const ref of refs ?? []) addLink(byCriterion, ref, name);
  }
  for (const part of page.parts) {
    const {acceptance, markdown} = part;
    if (!acceptance) continue;
    const item = register(acceptance, page);
    const names = byCriterion.get(acceptance);
    const title = names?.length === 1 && scenarios[names[0]].length === 1 ? names[0] : '';
    item.acceptance = acceptance;
    item.description = plainAccents(part);
    item.label = 'AC-' + acceptance.split('-').at(-1);
    item.preview = title || item.description.replace(/\s+/g, ' ');
    item.search = [acceptance, item.label, title, item.description, markdown].join(' ').toLowerCase();
  }
}

// AC numbers are indexed by their full names, never by position in a list.
export class Spec {
  constructor({sections, changes, state, review, event_count = 0, event_summaries = {}, question_events = {}, history = [], warnings = []}) {
    this.targets = new Map();
    this.anchors = new Map();
    this.coverage = new Map();
    this.usedBy = new Map();
    this.dependents = new Map();
    this.revisions = new Map();
    this.eventCount = event_count;
    this.eventSummaries = event_summaries;
    this.questions = new Map(Object.entries(question_events));
    this.history = history;
    this.warnings = warnings;
    this.state = state;
    this.status = statusNames[state?.status] ?? 'Нет локальной истории';
    this.readiness = state?.ready === true ? 'План готов к реализации'
      : state?.ready_reason ?? (state?.status === 'completed' && state.stage === 'plan'
        ? 'Текущая редакция плана не подтверждена' : null);
    this.groups = new Map(menu.map(group => [group, []]));
    const register = (id, page) => {
      if (this.targets.has(id)) throw Error('Повторяется идентификатор ' + id);
      const item = {page};
      this.targets.set(id, item);
      if (page.file && !id.includes('#')) this.anchors.set(page.file + '#' + id.toLowerCase(), id);
      return item;
    };
    const parents = [], pages = [];
    for (const section of sections) {
      const {file, id, title, task, basis} = section;
      const prefix = id?.split('-')[0];
      const group = groupByPrefix[prefix] ?? groupByFile[file] ?? 'Постановка';
      const anchor = file + '#' + slug(id ? id + '. ' + title : title);
      let key = anchor;
      for (let n = 1; this.anchors.has(key); n++) key = anchor + '-' + n;
      const page = {...section, id: id || key, label: id || file, group, title: title || group, children: [],
        condition: conditionNames[prefix], parts: section.parts ?? []};
      register(page.id, page);
      if (basis?.changes) page.changeLines = decisionChanges(basis.changes);
      pages.push(page);
      while (parents.length && (parents.at(-1).file !== file || parents.at(-1).level >= page.level)) parents.pop();
      // Descriptive headings can sit between two named sections. They stay
      // in the outline, but do not add an obligation or a decision.
      const enclosing = parents.findLast(p => p.label !== p.file);
      if (!id && enclosing?.ancestors) page.group = enclosing.group;
      if (prefix === 'REQ' || prefix === 'INV' || prefix === 'DEC') {
        const parent = prefix !== 'INV' && enclosing?.id.startsWith(prefix + '-') ? enclosing : undefined;
        page.ancestors = parent ? [...parent.ancestors, parent.id] : [];
        page.details = [];
        parent?.details.push(id);
        for (const ref of page.basis?.depends_on ?? []) addLink(this.dependents, ref, id);
      }
      parents.at(-1)?.children.push(page.id);
      if (page.level) parents.push(page);
      if (!this.anchors.has(file)) this.anchors.set(file, page.id);
      this.anchors.set(key, page.id);
      for (const heading of section.anchors ?? []) this.anchors.set(file + '#' + slug(heading), page.id);
      registerCriteria(page, register);
      for (const ref of task?.covers ?? []) addLink(this.coverage, ref, page.id);
      for (const refs of [task?.depends_on, basis?.events, basis?.decisions, basis?.constraints, basis?.assumptions])
        for (const ref of refs ?? []) addLink(this.usedBy, ref, page.id);
    }
    // Keep the brief separate from the REQ entries nested under its headings.
    // Compact specs can also wrap decisions or tasks in their own heading.
    for (let i = pages.length - 1; i >= 0; i--) {
      const page = pages[i];
      if (page.file !== 'spec.md' || page.label !== page.file || page.level <= 1 || !page.children.length) continue;
      const groups = new Set(page.children.map(id => this.targets.get(id).page.group));
      if (groups.size === 1 && (!groups.has('Требования') || page.children.every(id => id.startsWith('INV-')))) page.group = groups.values().next().value;
    }
    for (const page of pages) {
      this.groups.get(page.group).push(page);
      const overview = page.id === this.anchors.get('spec.md') && page.label === 'spec.md' && page.level === 1;
      page.indexTitle = overview ? 'Обзор' : page.title;
      if (overview) {
        page.constraints = pages.filter(p => p.id.startsWith('CON-')).map(p => p.id);
        page.assumptions = pages.filter(p => p.id.startsWith('ASM-')).map(p => p.id);
      }
      // Research may follow the article in another file. Build reverse
      // links for in-bundle sources without fetching other citations.
      for (const source of page.basis?.sources ?? []) {
        const target = /^(?:\.\/)?context\.md(?:#|$)/.test(source) && this.resolve(page.file, source);
        if (target) {
          (page.research ??= []).push(target);
          addLink(this.usedBy, target, page.id);
        } else (page.citations ??= []).push(source);
      }
      page.search = searchText(page, this.targets);
      // The article can link across tabs. The outline connects only entries
      // in the same tab, with each criterion under its own requirement.
      const item = this.targets.get(page.id);
      item.children = page.parts.filter(p => p.acceptance).map(p => p.acceptance);
      for (const id of page.children) {
        if (this.targets.get(id).page.group === page.group) item.children.push(id);
      }
      for (const id of item.children) this.targets.get(id).parent = page.id;
    }
    // Search and links still lead to the authored paragraphs. An overview
    // has no Markdown anchor and is never a parent in either tree.
    for (const [group, id, title] of [
      ['Требования', 'requirements#overview', 'Основные требования'],
      ['Дизайн', 'design#overview', 'Ключевые решения']
    ]) {
      const entries = this.groups.get(group);
      const nodes = entries.filter(page => page.ancestors);
      if (nodes.length < 2) continue;
      const file = nodes[0].file;
      const overview = {id, label: file, file, group, title, indexTitle: title,
        search: title.toLowerCase(), parts: [], roots: nodes.filter(page => !page.ancestors.length)};
      register(id, overview);
      entries.unshift(overview);
    }
    const groups = changeGroups(changes);
    if (groups.length) {
      const entries = this.groups.get('Дизайн');
      const decisions = entries.filter(page => page.ancestors);
      const file = decisions[0].file, title = 'Обзор изменений';
      const overview = {id: 'design#changes', file, label: file, title, indexTitle: title, group: 'Дизайн',
        search: title.toLowerCase(), parts: [], changeGroups: groups,
        missing: decisions.filter(p => !p.changeLines).map(p => p.id)};
      register(overview.id, overview);
      entries.splice(entries[0].roots ? 1 : 0, 0, overview);
    }
    // State and linked events are popup destinations only, never index entries.
    register('state', {id: 'state', label: 'Состояние', title: 'Ход работы', state});
    if (state?.review) {
      const id = state.review.review_id;
      const loaded = review?.review_id === id;
      register(id, {id, label: id, title: 'Независимое ревью', pending: !loaded, review: loaded ? review : state.review});
    }
    for (const event of history) {
      if (event.supersedes) addLink(this.revisions, event.supersedes, event.id);
      register(event.id, {id: event.id, label: event.id, title: event.decision || event.context, event});
    }
    this.waiting = !this.anchors.has('spec.md');
    this.first = this.anchors.get('spec.md') ?? pages[0]?.id;
    this.title = this.waiting ? 'Черновик' : this.targets.get(this.first).page.title;
  }

  target(id) {
    const target = this.targets.get(id);
    if (target) return target;
    if (/^J-[1-9]\d*$/.test(id) && Number(id.slice(2)) <= this.eventCount)
      return {page: {id, label: id, title: 'Событие ' + id, pending: true}};
  }

  find(group, text) {
    const pages = this.groups.get(group) ?? [];
    const query = text.trim().toLowerCase();
    return query ? pages.filter(page => page.search.includes(query)) : pages;
  }

  match(group, query) {
    const id = query.trim();
    const exact = this.targets.get(id) ?? this.targets.get(this.resolve('spec.md', '#' + id));
    if (exact?.page.group === group) return exact;
    const page = this.find(group, query)[0];
    if (!page) return;
    const local = page.parts.find(p => p.acceptance && this.targets.get(p.acceptance).label === id.toUpperCase());
    return this.targets.get(local?.acceptance ?? page.id);
  }

  // Markdown headings can be localized and percent-encoded. Keep anchors
  // scoped to their own file even when two documents share a heading.
  resolve(file, url) {
    let link;
    try { link = decodeURIComponent(url).replace(/^\.\//, ''); } catch { return; }
    const event = /^(?:decisions\.jsonl)?#(J-[1-9]\d*)$/.exec(link)?.[1];
    if (event && this.target(event)) return event;
    if (link.startsWith('#') && this.targets.has(link.slice(1))) return link.slice(1);
    const key = link.startsWith('#') ? file + link : link;
    return this.anchors.get(key.toLowerCase());
  }

  // Only a click can leave the in-memory document. In particular, reloading,
  // following a citation and typing in search never read a project file.
  followLink(file, url, view, cx) {
    const id = this.resolve(file, url);
    if (id) return view.open(id);
    if (/^https?:\/\/[^\s\\/@?#]+(?:[/?#][^\s\\]*)?$/i.test(url)) {
      cx.open_url(url);
      return;
    }
    if (url && !/^(?:[a-z][a-z\d+.-]*:|\/|\\)/i.test(url)) {
      return view.previewLink(url.startsWith('#') ? file + url : url, cx);
    }
    view.notice = {message: 'Недопустимый адрес · ' + url, full: url, label: 'Копировать адрес'};
  }
}

function searchText({id, title, indexTitle, label, condition, parts, task, basis, changeLines}, targets) {
  return [id, title, indexTitle, label, condition, ...parts.map(p => p.acceptance ? targets.get(p.acceptance).search : [p.example, plainAccents(p), p.markdown].join(' ')),
    ...(changeLines ?? []).flatMap(line => [line.title, line.label, ...line.names]),
    task?.covers, task?.depends_on, ...(task?.verification ?? []).flatMap(v => [v.criteria, v.test_description]),
    basis?.sources, basis?.decisions, basis?.models, basis?.depends_on, basis?.constraints, basis?.assumptions,
    basis?.impact, basis?.verification, ...Object.entries(basis?.scenarios ?? {})]
    .join(' ').toLowerCase();
}

export class Navigation {
  constructor(spec, previous) {
    this.spec = spec;
    this.positions = new Map(previous?.positions);
    this.expandedChanges = new Set(previous?.expandedChanges);
    this.expandedExamples = new Set(previous?.expandedExamples);
    this.expandedBasis = new Set(previous?.expandedBasis);
    this.collapsed = new Set();
    for (const id of previous?.collapsed ?? []) {
      if (spec.targets.get(id)?.children?.length) this.collapsed.add(id);
    }
    // Fold new branches (including local criteria) once. Reloading a
    // draft must not undo an explicit expansion.
    for (const [id, item] of spec.targets) {
      if (item.page.ancestors && item.children?.length && !previous?.spec.targets.get(id)?.children?.length)
        this.collapsed.add(id);
    }
    for (const [group, id] of this.positions) {
      const old = previous.spec.targets.get(id);
      if (old?.acceptance && !spec.targets.has(id)) this.positions.set(group, old.page.id);
    }
    this.current = spec.targets.has(previous?.current) ? previous.current : this.preferred(previous?.group) ?? spec.first;
    this.stack = [];
    if (previous && (this.current === previous.current || !previous.current)) {
      for (const id of previous.stack) {
        if (!spec.target(id)) break;
        this.stack.push(id);
      }
    }
  }

  get group() { return this.spec.targets.get(this.current)?.page.group ?? menu[0]; }

  preferred(group) {
    const id = this.positions.get(group);
    if (group && this.spec.targets.get(id)?.page.group === group) return id;
    const entries = this.spec.groups.get(group);
    return entries?.find(page => page.roots || page.ancestors)?.id ?? entries?.[0]?.id;
  }

  select(id) {
    const group = this.spec.targets.get(id)?.page.group;
    if (!group) return false;
    for (let parent = this.spec.targets.get(id).parent; parent; parent = this.spec.targets.get(parent).parent)
      this.collapsed.delete(parent);
    this.positions.set(group, id);
    this.current = id;
    this.stack = [];
    return true;
  }

  toggle(id) {
    if (!this.spec.targets.get(id)?.children?.length) return;
    if (!this.collapsed.delete(id)) this.collapsed.add(id);
  }

  toggleChanges(area) {
    if (!this.expandedChanges.delete(area)) this.expandedChanges.add(area);
  }

  toggleExample(key) {
    if (!this.expandedExamples.delete(key)) this.expandedExamples.add(key);
  }

  toggleBasis(id) {
    if (!this.expandedBasis.delete(id)) this.expandedBasis.add(id);
  }

  outline(text) {
    const query = text.trim().toLowerCase();
    const {targets, groups} = this.spec;
    const rows = [];
    let active = this.current;
    for (let id = targets.get(active)?.parent; id && !query; id = targets.get(id).parent) {
      if (this.collapsed.has(id)) active = id;
    }
    const visit = (id, depth) => {
      const {page, search, children} = targets.get(id);
      const row = {id, depth, selected: active === id};
      rows.push(row);
      if (children?.length && !query) row.expanded = !this.collapsed.has(id);
      let lastChild;
      if (row.expanded !== false) {
        for (const child of children ?? []) lastChild = visit(child, depth + 1) ?? lastChild;
      }
      if (lastChild) lastChild.last = true;
      // Search through folded branches without changing them. Keep the
      // path to each result, but do not count those ancestors as matches.
      if (query && !lastChild && !(search ?? page.search).includes(query)) {
        rows.pop();
        return;
      }
      return row;
    };
    for (const page of groups.get(this.group)) {
      if (!targets.get(page.id).parent) visit(page.id, 0);
    }
    return rows;
  }

  open(id) {
    const target = this.spec.target(id);
    if (!target) return false;
    if (id === this.current) this.stack = [];
    else if (this.popup?.page.event && target.page.event)
      this.stack[this.stack.length - 1] = id;
    else {
      const index = this.stack.indexOf(id);
      if (index < 0) this.stack.push(id);
      else this.stack.splice(index + 1);
    }
    return true;
  }

  back() { return !!this.stack.pop(); }
  get popup() { return this.spec.target(this.stack.at(-1)); }
}
