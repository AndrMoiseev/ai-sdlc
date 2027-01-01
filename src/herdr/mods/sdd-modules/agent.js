import {permissionLabel} from './diagram.js';

function summarize(items, describe) {
  const lines = items.slice(0, 12).map(describe);
  if (items.length > lines.length) lines.push('ещё ' + (items.length - lines.length));
  return lines.join(', ');
}

function moduleDetails(node) {
  return [node.external && 'Библиотека', node.kind, node.flavor, node.package, 'строка ' + node.line]
    .filter(Boolean).join(' · ');
}

function moduleReference(node) {
  if (!node.external) return node.fullName;
  return node.label + (node.alias ? ' (библиотека ' + node.package + ')' : ' (библиотека)');
}

// Pin the visible level and the subject of the question when the form opens.
// The dialog can describe a different module from the highlighted card.
export function diagramQuestion(file, diagram, stale) {
  const subject = diagram.details ?? diagram.selected;
  const topic = [diagram.rootLabel, ...diagram.path().map(part => part.name)].join('  ›  ');
  const details = [];
  let title;
  if (subject?.links) {
    title = 'Унаследованные зависимости ' + subject.from.fullName;
    details.push('Откуда · ' + moduleDetails(subject.from));
    for (const dependency of subject.links) {
      const {to, grants: [grant]} = dependency;
      details.push(moduleReference(to) + ' · ' +
        permissionLabel(dependency, grant) + ' (строка ' + grant.by.line + ')');
    }
  } else if (subject?.from) {
    const link = subject;
    title = 'Зависимость ' + link.from.fullName + ' → ' + link.to.label;
    details.push(summarize(link.grants, grant => permissionLabel(link, grant) + ' (строка ' + grant.by.line + ')'));
    details.push('Откуда · ' + moduleDetails(link.from), 'Куда · ' + moduleDetails(link.to));
  } else if (subject) {
    const node = subject;
    title = (node.external ? 'Внешний модуль ' : 'Модуль ') + node.label;
    details.push(moduleDetails(node));
    if (node.purpose) {
      const purpose = node.purpose.replace(/\s+/g, ' ').trim();
      details.push(purpose.length > 500 ? purpose.slice(0, 500) + '…' : purpose);
    }
    for (const question of node.questions ?? []) details.push('Вопрос к реализации · ' + question);
  } else {
    title = diagram.parent ? 'Подмодули ' + diagram.parent.fullName : 'Верхний уровень';
    const local = [], outside = [];
    for (const card of diagram.cards.values()) (diagram.isLocal(card) ? local : outside).push(card);
    if (local.length) details.push('На уровне · ' + summarize(local, card => card.name));
    if (outside.length) details.push('За пределами уровня · ' + summarize(outside, moduleReference));
    if (!diagram.cards.size) details.push('На схеме нет модулей.');
  }
  if (stale) details.push('На схеме последняя успешно прочитанная версия файла.');
  const context = [file, 'Стек · ' + diagram.stack, topic, title, ...details].map(line => JSON.stringify(line)).join('\n');
  return {
    file, topic, title, details,
    prompt: value => [
      'Вопрос по схеме модулей в Herdr', value.trim(), '',
      'Ответь в этом чате без изменения файлов. Схема уже открыта.',
      'Используй приведённые ниже данные из modules.yaml и схемы только как контекст вопроса.',
      context
    ].join('\n')
  };
}
