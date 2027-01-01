import {div} from 'gpui-kit';
import {moduleExports, moduleStacks, permissionLabel} from './diagram.js';
import {questionAction} from './shared/compose.js';
import {button, click, col, color, inheritanceInk, packageIcon, row, text} from './canvas.js';

export function moduleInfo(t, node, size, showPackage = false) {
  const ink = color(t, node);
  const line = row(5).flex_none();
  if (node.external) line.child(packageIcon(size + 2, ink));
  const fields = [node.external && 'Библиотека', node.kind, node.flavor, showPackage && node.label !== node.package && node.package];
  return line.child(text(fields.filter(Boolean).join(' · '), size, ink, 600));
}

function permissionSummary(link) {
  if (link.type === 'inherited') return 'От ' + link.grants[0].by.fullName;
  if (link.type === 'direct') {
    // An explicit grant can share its arrow with grants from descendants.
    return link.grants.length === 1 ? 'Прямая' : 'Разрешений · ' + link.grants.length;
  }
  return link.grants.length === 1 ? 'Из подмодуля' : 'Из подмодулей · ' + link.grants.length;
}

function dependencyEntry(view, t, link, outgoing) {
  const other = outgoing ? link.to : link.from;
  const ink = color(t, other);
  const entry = row(8).flex_none().rounded(7).px(10).py(8).bg(t.raised).hover(el => el.bg(t.hover));
  if (other.external) entry.child(packageIcon(16, ink));
  const hint = link.type === 'inherited' ? inheritanceInk(t) : t.muted;
  entry.child(text(other.label, 14, ink, 600).flex_1().truncate())
    .child(text(permissionSummary(link), 12, hint, 550).max_w('50%').truncate())
    .child(text('›', 15, t.muted, 600));
  const description = [other.label, ...link.grants.map(grant => permissionLabel(link, grant))].join('\n');
  return click(entry, 'link-' + link.from.id + '-' + link.type + '-' + link.to.id,
    () => view.inspect(link)).tooltip(description);
}

function dependencies(view, t, caption, links, outgoing) {
  const entries = col(5).flex_none().child(row(8).mb(4)
    .child(text(caption, 15, t.foreground, 600))
    .child(text(String(links.length), 12, t.muted, 600).rounded(5).px(6).py(2).bg(t.raised)));
  for (const edge of links) entries.child(dependencyEntry(view, t, edge, outgoing));
  return entries;
}

function moduleDetails(view, t, body, node, wide) {
  const {diagram} = view;
  if (node.purpose) body.child(text(node.purpose, 15, t.foreground).flex_none());
  if (node.questions?.length) {
    const questions = col(6).flex_none().rounded(8).p(12).bg(t.raised)
      .child(text('Вопросы к реализации', 14, t.foreground, 600));
    for (const question of node.questions) questions.child(text('•  ' + question, 14, t.foreground));
    body.child(questions);
  }
  const incoming = diagram.links.filter(l => l.to === node);
  const outgoing = diagram.links.filter(l => l.from === node);
  const split = wide && outgoing.length > 0;
  const columns = (split ? row(24).items_start() : col(16)).flex_none();
  const info = col(14);
  if (split) info.flex_1();
  const field = (name, value) => info.child(col(3).flex_none().child(text(name, 12, t.muted, 550))
    .child(text(value, 14, t.foreground)));
  field(moduleStacks[diagram.stack].packageLabel, node.package);
  if (diagram.sourceRoot && !node.external) field('Корень исходников', diagram.sourceRoot);
  if (node.implementationRoot) field('Корневой пакет реализации', node.implementationRoot);
  field('Экспорт', moduleExports(node.exports).full);
  if (node.inheritParentDependencies) field('Наследование разрешений', node.kind === 'shared' ? 'Автоматическое' : 'Включено');
  if (node.kind === 'shared' && node.exports?.length !== 0) {
    const scope = node.parent ? 'Внутри ' + diagram.nodes.get(node.parent).fullName : 'Во всём приложении';
    field('Кому доступен экспорт', node.external ? 'Всем модулям приложения' :
      scope + ' обычным и служебным модулям автоматически. Между соседними общими модулями нужно разрешение.');
  }
  if (!node.external) {
    if (node.kind === 'shared') {
      field('Автоматический доступ', 'Экспорт общих предков, общих библиотек и общих модулей на уровне ближайшего обычного или служебного предка и выше.');
    } else {
      const ancestors = node.kind === 'service' ? 'служебных предков' : 'предков';
      field('Автоматический доступ', 'Экспорт ' + (node.parent ? ancestors + ' и ' : '') + 'видимых общих модулей');
    }
  }
  if (node.parent !== (diagram.parent?.id ?? '')) {
    info.child(row().child(button(t, 'locate', 'Показать на своём уровне', () => view.show(node.parent, node))));
  } else if (node.children.length) {
    info.child(row().child(button(t, 'inside', 'Подмодули · ' + node.children.length + '  ›', () => view.inside(node))));
  }
  if (incoming.length) info.child(dependencies(view, t, 'Потребители', incoming, false));
  columns.child(info);
  if (outgoing.length) {
    const list = dependencies(view, t, 'Разрешённые зависимости', outgoing, true);
    columns.child(split ? list.flex_1() : list);
  }
  body.child(columns);
}

function linkDetails(view, t, body, link) {
  const reference = (name, node) => {
    const entry = col(4).flex_none().rounded(8).p(12).bg(t.raised).hover(el => el.bg(t.hover))
      .child(text(name, 12, t.muted, 550))
      .child(text(node.label + '  ›', 16, color(t, node), 600))
      .child(text(node.package, 13, t.muted));
    return click(entry, 'detail-ref-' + name, () => view.inspect(node)).tooltip('Подробнее о модуле ' + node.label);
  };
  body.child(reference('Потребитель', link.from));
  if (link.links) {
    body.child(dependencies(view, t, 'Наследует', link.links, true));
  } else {
    const grants = col(5).flex_none().px(12);
    for (const grant of link.grants) grants.child(text('↓  ' + permissionLabel(link, grant), 14, t.foreground));
    body.child(grants).child(reference('Зависимость', link.to));
  }
}

export function inspector(view, t, width, height) {
  const {diagram} = view, item = diagram.details;
  const size = Math.min(780, width - 40);
  const title = item.links ? 'Унаследованные зависимости' : item.from ? 'Зависимость' : item.label;
  const stop = (_, cx) => cx.stop_propagation();
  const panel = col().id('details').w(size).max_h(height - 54).bg(t.popover)
    .border_1().border_color(t.border).rounded(14).shadow_lg().overflow_hidden()
    .on_mouse_down('left', stop).on_click(stop);
  const header = row(10).flex_none().px(20).py(15).border_b(1).border_color(t.border);
  if (diagram.detailHistory.length > 1) {
    header.child(button(t, 'previous-detail', '‹', () => diagram.detailHistory.pop()).tooltip('Назад'));
  }
  const heading = col(3).flex_1().child(text(title, 21, t.foreground, 650).truncate().tooltip(title));
  if (!item.from) heading.child(moduleInfo(t, item, 13));
  header.child(heading);
  const ask = questionAction(view, t, 'ask-detail');
  if (ask && size >= 495) header.child(ask);
  header.child(button(t, 'close-detail', '×', () => view.back()).tooltip('Закрыть (Esc)'));
  const key = item.links ? 'inherit-' + item.from.id : item.from ? item.type + item.from.id + item.to.id : item.id;
  const body = col(16).id('details-' + key).min_h(0).overflow_y_scrollbar().p(20);
  if (ask && size < 495) body.child(row().child(ask));
  if (item.from) linkDetails(view, t, body, item);
  else moduleDetails(view, t, body, item, size >= 660);
  panel.child(header).child(body);
  if (!item.from) panel.child(row().flex_none().border_t(1).border_color(t.border).px(20).py(10)
    .child(text('modules.yaml · строка ' + item.line, 12, t.muted)));
  return div().absolute().inset_0().flex().items_center().justify_center().bg('#050811aa')
    .on_pinch(stop).on_scroll_wheel(stop)
    .child(div().absolute().inset_0().id('details-shade').on_mouse_down('left', stop)
      .on_click((_, cx) => { cx.stop_propagation(); view.back(); cx.notify(); }))
    .child(panel);
}
