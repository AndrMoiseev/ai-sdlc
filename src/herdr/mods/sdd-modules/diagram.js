export const MOD_NAME = 'sdd-modules';
const jvm = {packageLabel: 'JVM-пакет', search: 'JVM-пакет'};
export const moduleStacks = {
  java: {title: 'Java', ...jvm},
  kotlin: {title: 'Kotlin/JVM', ...jvm},
  go: {title: 'Go', packageLabel: 'Путь импорта Go', search: 'путь импорта Go'},
  python: {title: 'Python', packageLabel: 'Имя импорта Python', search: 'имя импорта Python'}
};

export function moduleReadArgs(stack, file) {
  if (!Object.hasOwn(moduleStacks, stack)) throw Error('Выберите стек приложения.');
  return ['modules', stack, 'read', '--file', file];
}

export const moduleKinds = ['regular', 'service', 'shared'];

// The CLI encodes omitted exports as null. An explicit [] is a closed API.
// Leave a long first package to the renderer and keep the count outside it.
export function moduleExports(packages, limit = Infinity) {
  if (packages === null) return {mode: 'all', label: 'Всё', full: 'Весь собственный код'};
  if (!packages.length) return {mode: 'none', label: 'Нет', full: 'Экспорт закрыт'};
  const full = packages.join(', ');
  let shown = packages.length;
  if (full.length > limit) {
    shown = 1;
    let length = packages[0].length;
    while (shown < packages.length) {
      length += 2 + packages[shown].length;
      if (length + (' +' + (packages.length - shown - 1)).length > limit) break;
      shown++;
    }
  }
  return {mode: 'some', label: packages.slice(0, shown).join(', '), extra: packages.length - shown, full};
}

export function permissionLabel(link, {source, by}) {
  if (by !== source) return 'Унаследовано от ' + by.fullName;
  return source === link.from ? 'Прямое разрешение' : 'Из подмодуля ' + source.fullName;
}

// Only group targets with the same consumers and no visible arrows.
function inheritedBlocks(links) {
  const incoming = new Map();
  for (const link of links) {
    if (!incoming.has(link.to)) incoming.set(link.to, []);
    incoming.get(link.to).push(link);
  }
  const byConsumers = new Map();
  for (const column of incoming.values()) {
    if (column.some(link => link.type !== 'inherited')) continue;
    // level() visits each consumer once, in declaration order.
    const key = JSON.stringify(column.map(link => link.from.id));
    if (!byConsumers.has(key)) byConsumers.set(key, []);
    byConsumers.get(key).push(column);
  }
  const blocks = new Map();
  for (const columns of byConsumers.values()) {
    columns.sort((a, b) => moduleKinds.indexOf(a[0].to.kind) - moduleKinds.indexOf(b[0].to.kind));
    const members = columns.map(column => column[0].to);
    const block = {members};
    for (const node of members) blocks.set(node, block);
  }
  return blocks;
}

// Parents come from the YAML structure. Neither dotted keys nor package paths
// (which can include an implementationRoot) encode the levels of this diagram.
export class ModuleDiagram {
  constructor({stack, sourceRoot, basePackage, modules, warnings = []}, previous) {
    this.stack = stack;
    this.sourceRoot = sourceRoot;
    this.rootLabel = basePackage || (sourceRoot === '.' ? 'Корень проекта' : sourceRoot);
    this.warnings = warnings.map(({location, message}) =>
      'modules.yaml:' + location.line + ' ' + location.pointer + ' · ' + message);
    // Composition roots are leaves in the declaration, not navigable modules.
    // Exclude them before indexing so search and child counts agree with the canvas.
    this.nodes = new Map(modules.filter(node => !node.compositionRoot)
      .map(node => [node.id, {...node, label: node.alias ?? node.fullName, children: []}]));
    this.top = [];
    for (const node of this.nodes.values()) {
      const siblings = node.parent ? this.nodes.get(node.parent).children : this.top;
      siblings.push(node);
    }
    const path = previous?.path() ?? [];
    const parent = path.reverse().find(node => this.nodes.get(node.id)?.children.length);
    this.show(parent?.id ?? '', previous?.selected?.id);
    if (previous && previous.parent?.id === this.parent?.id) {
      // Resolve every step against the new level, including parallel links
      // with the same endpoints but different sources of permission.
      for (const item of previous.detailHistory) {
        const current = this.resolveDetail(item);
        if (!current) {
          this.closeDetails();
          break;
        }
        this.inspect(current);
      }
    }
  }

  path() {
    const path = [];
    for (let node = this.parent; node; node = this.nodes.get(node.parent)) path.push(node);
    return path.reverse();
  }

  isLocal(node) {
    return !node.external && node.parent === (this.parent?.id ?? '');
  }

  find(query) {
    const term = query.trim().toLowerCase();
    if (!term) return [];
    const exact = [], matches = [];
    for (const node of this.nodes.values()) {
      if ([node.name, node.label, node.package].some(name => name.toLowerCase() === term)) {
        exact.push(node);
      } else if ([node.label, node.package, node.kind, node.flavor, node.purpose]
        .some(value => value?.toLowerCase().includes(term))) matches.push(node);
    }
    return exact.concat(matches);
  }

  show(parent, selected) {
    this.parent = this.nodes.get(parent);
    const {cards, links} = this.level();
    this.cards = cards;
    this.links = links;
    this.arrows = [];
    this.badges = new Map();
    for (const link of links) {
      if (link.type !== 'inherited') {
        this.arrows.push(link);
        continue;
      }
      const from = link.from;
      if (!this.badges.has(from)) this.badges.set(from, {from, links: []});
      this.badges.get(from).links.push(link);
    }
    this.blocks = this.badges.size ? inheritedBlocks(links) : new Map();
    this.selected = cards.get(selected);
    this.detailHistory = [];
  }

  // The highlighted card stays put while the user follows links in the dialog.
  get details() {
    return this.detailHistory.at(-1);
  }

  inspect(item) {
    this.detailHistory.push(item);
  }

  closeDetails() {
    this.detailHistory.length = 0;
  }

  resolveDetail(item) {
    if (item.links) return this.badges.get(this.cards.get(item.from.id));
    if (!item.from) return this.cards.get(item.id);
    return this.links.find(link => link.type === item.type &&
      link.from.id === item.from.id && link.to.id === item.to.id);
  }

  inside(node) {
    if (!node?.children.length || !this.isLocal(node)) return false;
    this.show(node.id);
    return true;
  }

  up() {
    if (!this.parent) return false;
    this.show(this.parent.parent, this.parent.id);
    return true;
  }

  level() {
    const local = this.parent?.children ?? this.top;
    const cards = new Map(local.map(node => [node.id, node]));
    const links = [];
    const path = this.path();
    const levels = new Set(['', ...path.map(node => node.id)]);
    // Project a dependency onto a visible branch only when it leaves that
    // branch. Keep the actual consumer for the inspector, including deep ones.
    for (const branch of local) {
      const byTarget = new Map();
      const visit = source => {
        for (const {target, declaredBy} of source.dependencies ?? []) {
          const to = this.nodes.get(target);
          // Keep grants to this level or an enclosing one. Grants between
          // descendants stay inside their branch until the user opens it.
          if (source !== branch && (declaredBy !== source.id || !levels.has(to.parent))) continue;
          cards.set(target, to);
          let link = byTarget.get(target);
          if (!link) {
            link = {from: branch, to, grants: [], type: source !== branch ? 'nested'
              : declaredBy === source.id ? 'direct' : 'inherited'};
            // A descendant may also have an explicit grant to this target.
            // Its arrow must not absorb the parent's inherited permission.
            if (link.type !== 'inherited') byTarget.set(target, link);
            links.push(link);
          }
          link.grants.push({source, by: this.nodes.get(declaredBy)});
        }
        for (const child of source.children) visit(child);
      };
      visit(branch);
    }
    // An all-shared level inherits grants along its shared chain. Automatic
    // access starts at the first regular or service branch above it.
    const allShared = local.every(node => node.kind === 'shared');
    const lastAutomatic = allShared ? path.findLastIndex(node => node.kind !== 'shared') : path.length - 1;
    for (const [index, branch] of path.entries()) {
      const siblings = branch.parent ? this.nodes.get(branch.parent).children : this.top;
      for (const node of siblings) {
        if (node !== branch && node.kind === 'shared' && (node.external || index <= lastAutomatic)) {
          cards.set(node.id, node);
        }
      }
    }
    return {cards, links};
  }
}
