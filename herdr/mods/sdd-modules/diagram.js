export const MOD_NAME = 'sdd-modules';

export function permissionLabel(link, {source, by}) {
  if (by !== source) return 'Унаследовано от ' + by.fullName;
  return source === link.from ? 'Прямое разрешение' : 'Из подмодуля ' + source.fullName;
}

// Parents come from the YAML structure. Neither dotted keys nor JVM packages
// (which can include an implementationRoot) encode the levels of this diagram.
export class ModuleDiagram {
  constructor({basePackage, modules}, previous) {
    this.basePackage = basePackage;
    // Composition roots are leaves in the declaration, not navigable modules.
    // Exclude them before indexing so search and child counts agree with the canvas.
    this.nodes = new Map(modules.filter(node => !node.compositionRoot)
      .map(node => [node.id, {...node, children: []}]));
    this.top = [];
    for (const node of this.nodes.values()) {
      const siblings = node.parent ? this.nodes.get(node.parent).children : this.top;
      siblings.push(node);
    }
    const path = previous?.path() ?? [];
    const parent = path.reverse().find(node => this.nodes.get(node.id)?.children.length);
    this.show(parent?.id ?? '', previous?.selected?.id);
    if (previous?.selectedLink) {
      this.selectedLink = this.links.find(link =>
        link.from.id === previous.selectedLink.from.id && link.to === this.selected);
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
      if ([node.name, node.fullName, node.package].some(name => name.toLowerCase() === term)) {
        exact.push(node);
      } else if ([node.fullName, node.package, node.kind, node.flavor, node.purpose]
        .some(value => value?.toLowerCase().includes(term))) matches.push(node);
    }
    return exact.concat(matches);
  }

  show(parent, selected) {
    this.parent = this.nodes.get(parent);
    const {cards, links} = this.level();
    this.cards = cards;
    this.links = links;
    this.select(cards.get(selected));
  }

  // Selecting an arrow opens its target and retains the exact permission.
  select(item) {
    this.selectedLink = item?.to ? item : undefined;
    this.selected = item?.to ?? item;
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
    // Project a dependency onto a visible branch only when it leaves that
    // branch. Keep the actual consumer for the inspector, including deep ones.
    for (const branch of local) {
      const byTarget = new Map();
      const visit = source => {
        for (const {target, declaredBy} of source.dependencies ?? []) {
          const to = this.nodes.get(target);
          // Only a new grant to a global target can cross this boundary
          // from deeper down. Sibling grants stay inside the branch.
          if (source !== branch && (declaredBy !== source.id || to.parent)) continue;
          cards.set(target, to);
          let link = byTarget.get(target);
          if (!link) {
            link = {from: branch, to, grants: [], type: source !== branch ? 'nested'
              : declaredBy === source.id ? 'direct' : 'inherited'};
            byTarget.set(target, link);
            links.push(link);
          }
          link.grants.push({source, by: this.nodes.get(declaredBy)});
        }
        for (const child of source.children) visit(child);
      };
      visit(branch);
    }
    // Shared APIs are available without a grant. Show those targets without
    // manufacturing a fan of arrows for all regular and service consumers.
    if (this.parent && this.parent.kind !== 'shared') {
      for (const node of this.top) if (node.kind === 'shared') cards.set(node.id, node);
    }
    return {cards, links};
  }
}
