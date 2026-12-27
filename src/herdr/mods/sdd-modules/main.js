import {div, View} from 'gpui-kit';
import {Input, InputState} from 'gpui-base';
import {appHome, checking, exec, nextCommand, pickFiles, props, readTextFile, settings, theme} from 'herdr';
import {basename, dirname, join} from 'path';
import {ModuleDiagram, MOD_NAME, moduleExports, permissionLabel} from './diagram.js';
import {diagramQuestion} from './agent.js';
import {currentAgent, questionAction, QuestionForm, questionOverlays} from './shared/compose.js';
import {feedbackButton} from './shared/feedback-form.js';
import {button, Canvas, click, col, color, inheritanceInk, packageIcon, row, text} from './canvas.js';

function moduleInfo(t, node, size, showPackage = false) {
  const ink = color(t, node);
  const line = row(5).flex_none();
  if (node.external) line.child(packageIcon(size + 2, ink));
  const fields = [node.external && 'Библиотека', node.kind, node.flavor, showPackage && node.label !== node.package && node.package];
  return line.child(text(fields.filter(Boolean).join(' · '), size, ink, 600));
}

async function read(file) {
  const receipt = await readTextFile(join(appHome(), 'mods', MOD_NAME, '.sdd-herdr.json'));
  const reader = JSON.parse(receipt)?.reader;
  if (!reader?.startsWith('/')) throw Error('Установите мод командой sdd herdr install.');
  let result;
  try {
    result = await exec(reader, ['modules', 'read', '--file', file]);
  } catch (err) {
    throw Error('Не удалось запустить SDD CLI. Если он перемещён, повторите sdd herdr install. ' + err);
  }
  if (result.code !== 0) throw Error(result.stderr.trim() || 'Не удалось прочитать modules.yaml.');
  return JSON.parse(result.stdout);
}

export default class Modules extends View {
  init(_, cx) {
    this.focus = cx.focus_handle();
    this.initQuery(false);
    this.canvas = new Canvas();
    this.size = {width: 1050, height: 720};
    if (checking()) return;
    const {file, agent} = props() ?? {};
    if (file) this.open(file, cx, agent);
    // Poll only the declaration and its Go module path. Watching the root recursively
    // would also watch every build output and dependency directory.
    this.poll = cx.timer.every(2000, cx => this.refresh(cx));
    cx.spawn(async cx => {
      for (;;) {
        const action = await nextCommand();
        if (action === 'focus') (this.form?.input ?? (this.finding ? this.query : this.focus)).focus();
        else if (action === 'back') this.back();
        else if (action === 'ask') this.ask();
        else if (action === 'refresh') this.refresh(cx, true);
        cx.notify();
      }
    });
  }

  initQuery(go) {
    this.goQuery = go;
    const placeholder = go ? 'Имя, алиас, путь импорта Go, kind или flavor' : 'Имя, алиас, JVM-пакет, kind или flavor';
    this.query = InputState.new({placeholder});
    this.query.on('change', (_, cx) => cx.notify());
    this.query.on('submit', (_, cx) => {
      const node = this.diagram?.find(this.query.value())[0];
      if (node) this.jump(node);
      cx.notify();
    });
  }

  async close() {
    this.poll?.cancel();
    this.reading = null;
    await this.form?.dispose();
  }

  pick(cx) {
    cx.spawn(async cx => {
      try {
        const files = await pickFiles({prompt: 'Выбрать modules.yaml'});
        if (files?.length) this.open(files[0], cx);
      } catch (err) { this.error = String(err); }
      cx.notify();
    });
  }

  open(file, cx, agent) {
    if (this.form || this.sending) return;
    if (typeof file !== 'string' || !file.startsWith('/') || basename(file) !== 'modules.yaml') {
      this.error = 'Выберите файл modules.yaml.';
      return;
    }
    if (file !== this.file) {
      this.file = file;
      this.origin = agent;
      this.notice = null;
      this.finding = false;
      this.diagram = this.previous = this.reading = null;
      this.canvas.reset();
    }
    this.error = '';
    this.refresh(cx, true);
  }

  refresh(cx, force = false) {
    if (!this.file || this.reading) return;
    const file = this.file, request = {};
    this.reading = request;
    cx.spawn(async cx => {
      try {
        const raw = await readTextFile(file);
        if (raw === null) throw Error('Жду появления файла ' + file);
        if (request !== this.reading) return;
        const goMod = () => readTextFile(join(dirname(file), 'go.mod'));
        const previousGo = this.diagram?.stack === 'go';
        const moduleText = previousGo ? await goMod() : null;
        if (!force && raw === this.previous && moduleText === this.previousModule) return;
        const declaration = await read(file);
        const nextModule = declaration.stack === 'go' ? (previousGo ? moduleText : await goMod()) : null;
        if (request !== this.reading) return;
        const diagram = new ModuleDiagram(declaration, this.diagram);
        if (diagram.parent?.id !== this.diagram?.parent?.id) this.canvas.reset();
        const go = diagram.stack === 'go';
        if (go !== this.goQuery) this.initQuery(go);
        this.diagram = diagram;
        this.previous = raw;
        this.previousModule = nextModule;
        this.error = '';
        cx.notify();
      } catch (err) {
        if (request !== this.reading) return;
        this.previous = null;
        this.error = err.message ?? String(err);
        cx.notify();
      } finally {
        if (request === this.reading) this.reading = null;
      }
    });
  }

  feedbackContext() {
    return {file: this.file, error: this.error, diagram: !!this.diagram?.cards.size};
  }

  ask() {
    if (!this.diagram || this.finding || this.form || this.sending || !currentAgent(this.origin)) return;
    this.notice = null;
    this.form = new QuestionForm(this, diagramQuestion(this.file, this.diagram, this.error));
  }

  select(item, center = false) {
    this.diagram.select(item);
    if (center || this.canvas.scale < 0.65) this.canvas.center = this.diagram.selected;
    this.focus.focus();
  }

  inside(node) {
    if (this.diagram.inside(node)) this.canvas.reset();
    this.focus.focus();
  }

  show(parent, node) {
    this.diagram.show(parent, node?.id);
    this.canvas.reset();
    this.canvas.center = node;
    this.focus.focus();
  }

  back() {
    if (this.form) this.form.close();
    else if (this.finding) this.find(false);
    else if (this.diagram?.selected) this.select(null);
    else if (this.diagram?.up()) {
      this.canvas.reset();
      this.canvas.center = this.diagram.selected;
    } else return false;
    return true;
  }

  key({key, modifiers}, cx) {
    if (this.form || this.finding) return key === 'escape' && this.back();
    if (modifiers.platform || modifiers.control || modifiers.alt) return false;
    if (key === 'r' || key === 'к') this.refresh(cx, true);
    else if (!this.diagram) return false;
    else if (key === '/') this.find(true);
    else if ((key === 'q' || key === 'й') && currentAgent(this.origin)) this.ask();
    else if (key === 'escape') return this.back();
    else if (key === 'enter' && this.diagram.selected) this.inside(this.diagram.selected);
    else if (key === '=' || key === '+') this.canvas.zoomBy(1.2);
    else if (key === '-') this.canvas.zoomBy(1/1.2);
    else if (key === '0') this.canvas.reset();
    else if (['left','right','up','down'].includes(key) && this.diagram.cards.size) {
      const cards = [...this.diagram.cards.values()];
      const delta = key === 'right' || key === 'down' ? 1 : -1;
      const i = cards.indexOf(this.diagram.selected);
      this.select(cards[i < 0 ? 0 : (i + delta + cards.length) % cards.length], true);
    } else return false;
    return true;
  }

  find(open) {
    this.finding = open;
    this.query.set_value('');
    if (open) this.query.focus();
    else { this.query.blur(); this.focus.focus(); }
  }

  jump(node) {
    this.find(false);
    this.show(node.parent, node);
  }

  search(t) {
    const term = this.query.value();
    const results = this.diagram.find(term);
    const bar = row(10).flex_none().p(12).bg(t.chrome)
      .child(Input.new(this.query).flex_1().h(35).px(10).text_size(14).text_color(t.foreground)
        .rounded(7).border_1().border_color(t.accent).bg(t.surface))
      .child(button(t, 'cancel', 'Закрыть', () => this.find(false)));
    const panel = col().flex_1().min_h(0).child(bar);
    const list = col(4).id('matches-' + term).flex_1().min_h(0).p(12).overflow_y_scrollbar();
    if (!results.length) list.child(text(term.trim() ? 'Ничего не найдено' : 'Поиск по всем уровням', 14, t.muted));
    for (const node of results) {
      const entry = col(3).flex_none().rounded(8).px(12).py(9).hover(el => el.bg(t.hover))
        .child(text(node.label, 16, t.foreground, 600))
        .child(moduleInfo(t, node, 13, true));
      if (node === results[0]) entry.bg(t.raised);
      list.child(click(entry, 'result-' + node.id, () => this.jump(node)));
    }
    return panel.child(list);
  }

  toolbar(t, width) {
    const {diagram} = this, path = diagram.path();
    const bar = row(6).flex_none().px(12).py(10).bg(t.chrome).border_b(1).border_color(t.border);
    const crumbs = row(4).flex_1().flex_wrap();
    const crumb = (name, id, next) => {
      const label = text(name, 15, next ? t.muted : t.foreground, 600).truncate().py(5).px(5);
      if (next) crumbs.child(click(label.rounded(6).hover(el => el.bg(t.hover)), 'level-' + id,
        () => this.show(id, next)).tooltip(name)).child(text('›', 18, t.muted));
      else crumbs.child(label.tooltip(name));
    };
    if (diagram.parent) bar.child(button(t, 'up', '↑', () => this.show(diagram.parent.parent, diagram.parent))
      .tooltip('На уровень выше'));
    crumb(diagram.basePackage, '', path[0]);
    path.forEach((node, i) => crumb(node.name, node.id, path[i + 1]));
    bar.child(crumbs);
    const action = questionAction(this, t, 'ask');
    if (width >= (action ? 980 : 810)) {
      const counts = ['Модулей ' + diagram.cards.size, 'Связей ' + diagram.links.length];
      if (diagram.badges.size) counts.push('Стрелок ' + diagram.arrows.length);
      bar.child(text(counts.join('   ·   '), 13, t.muted).flex_none().mr(10));
    }
    bar.child(button(t, 'find', 'Поиск', () => this.find(true)).tooltip('Найти модуль (/)'));
    if (action) bar.child(this.sending ? action : action.tooltip('Спросить о текущем уровне или выбранном элементе (Q)'));
    return bar.child(feedbackButton(this, MOD_NAME, t, width < (action ? 810 : 660)));
  }

  footer(t, width) {
    const {canvas, diagram} = this;
    const bar = row(6).px(12).py(8).flex_none().bg(t.chrome).border_t(1).border_color(t.border);
    const legend = row(15).flex_1().flex_wrap();
    if (width > 510) {
      const types = new Set(diagram.links.map(link => link.type));
      if (types.size && width > 820) legend.child(text('Разрешённые связи', 13, t.foreground, 550));
      if (types.has('direct')) legend.child(text('⟶  Прямая', 13, t.muted));
      if (types.has('inherited')) legend.child(row(6).child(div().w(15).h(10).rounded(2).bg(inheritanceInk(t)))
        .child(text('Наследует зависимости', 13, t.muted)));
      if (types.has('nested')) legend.child(text('···→  Из подмодуля', 13, t.muted));
      if (!types.size) legend.child(text('Нет объявленных связей на этом уровне', 13, t.muted));
    }
    return bar.child(legend)
      .child(button(t, 'minus', '−', () => canvas.zoomBy(1/1.2)))
      .child(text(Math.round(canvas.scale * 100) + '%', 13, t.foreground, 550).flex_none().px(5))
      .child(button(t, 'plus', '+', () => canvas.zoomBy(1.2)))
      .child(button(t, 'fit', 'Вписать', () => canvas.reset()).tooltip('Вся схема (0)'));
  }

  dependencyEntry(t, link, outgoing) {
    const other = outgoing ? link.to : link.from;
    const ink = color(t, other);
    const target = row(6).child(text(outgoing ? '→' : '←', 14, ink, 600).flex_none());
    if (other.external) target.child(packageIcon(16, ink));
    const entry = col(4).flex_none().rounded(8).p(10).bg(t.raised).hover(el => el.bg(t.hover))
      .child(target.child(text(other.label, 14, ink, 600)));
    for (const grant of link.grants) entry.child(text(permissionLabel(link, grant), 13, t.muted));
    return click(entry, 'link-' + link.type + '-' + other.id, () => this.select(outgoing ? link : other, true));
  }

  inspector(t, side) {
    const {diagram} = this, {selected: node, selectedLink} = diagram;
    const panel = col().flex_none().bg(t.chrome).border_color(t.border);
    if (side) panel.w(330).border_l(1);
    else panel.h('40%').border_t(1);
    const title = selectedLink?.links ? 'Унаследованные зависимости' : selectedLink ? 'Зависимость' : node.label;
    panel.child(row(8).flex_none().px(16).py(10)
      .child(text(title, 17, t.foreground, 650).flex_1().truncate().tooltip(title))
      .child(button(t, 'close', '×', () => this.select(null)).tooltip('Закрыть (Esc)')));
    const detail = selectedLink?.links ? 'inherited' : selectedLink?.from.id ?? '';
    const body = col(14).id('details-' + node.id + '-' + detail)
      .flex_1().min_h(0).overflow_y_scrollbar().px(16).pb(20);
    const field = (name, value) => body.child(col(3).flex_none().child(text(name, 12, t.muted, 550))
      .child(text(value, 14, t.foreground)));
    if (selectedLink?.links) {
      const consumer = col(3).flex_none().rounded(8).p(10).bg(t.raised).hover(el => el.bg(t.hover))
        .child(text('Потребитель', 12, t.muted)).child(text(node.fullName, 15, t.foreground, 600));
      body.child(click(consumer, 'consumer', () => this.select(node, true)));
      for (const link of selectedLink.links) body.child(this.dependencyEntry(t, link, true));
      return panel.child(body);
    }
    if (selectedLink) {
      const {from, to, grants} = selectedLink;
      const dependency = col(5).flex_none().rounded(8).p(10).bg(t.raised).hover(el => el.bg(t.hover))
        .child(text(from.fullName + ' → ' + to.label, 15, t.foreground, 600));
      for (const grant of grants) dependency.child(text(permissionLabel(selectedLink, grant), 13, t.muted));
      body.child(click(dependency, 'consumer', () => this.select(from, true))
        .tooltip('Открыть модуль ' + from.fullName));
      body.child(text(node.label, 17, t.foreground, 650).flex_none());
    }
    body.child(moduleInfo(t, node, 14));
    if (node.purpose) body.child(text(node.purpose, 15, t.foreground).flex_none());
    if (node.parent !== (diagram.parent?.id ?? '')) {
      body.child(button(t, 'locate', 'Показать на своём уровне', () => this.show(node.parent, node)));
    } else if (node.children.length) {
      body.child(button(t, 'inside', 'Открыть подмодули  ›', () => this.inside(node)));
    }
    field(diagram.stack === 'go' ? 'Путь импорта Go' : 'JVM-пакет', node.package);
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
    for (const outgoing of [true, false]) {
      const links = diagram.links.filter(link => link !== selectedLink && (outgoing ? link.from : link.to) === node);
      if (!links.length) continue;
      const heading = outgoing ? 'Разрешённые зависимости' : selectedLink ? 'Другие потребители' : 'Потребители';
      body.child(text(heading, 13, t.muted, 550).flex_none());
      for (const link of links) body.child(this.dependencyEntry(t, link, outgoing));
    }
    body.child(text('modules.yaml · строка ' + node.line, 12, t.muted).flex_none());
    return panel.child(body);
  }

  render() {
    const t = theme(), zoom = Number(settings().zoom) || 1;
    const width = this.size.width / zoom;
    const root = col().id('modules').size_full().relative().overflow_hidden().bg(t.surface)
      .text_color(t.foreground).track_focus(this.focus)
      .on_size_change((size, cx) => { this.size = size; cx.notify(); })
      .on_key_down((event, cx) => { if (this.key(event, cx)) { cx.stop_propagation(); cx.notify(); } })
      .on_mouse_down('back', (_, cx) => { if (this.back()) { cx.stop_propagation(); cx.notify(); } })
      .on_drop((event, cx) => { if (event.paths?.length) this.open(event.paths[0], cx); cx.notify(); });
    if (!this.diagram) {
      const empty = col(15).id('start').flex_1().min_h(0).overflow_y_scrollbar().p(24)
        .child(col(14).flex_none().items_center().py(46)
          .child(text('Схема модулей', 25, t.foreground, 650))
          .child(text(this.file || 'Перетащите сюда modules.yaml из корня проекта', 15, t.muted))
          .child(button(t, 'choose', 'Выбрать modules.yaml', cx => this.pick(cx)))
          .child(feedbackButton(this, MOD_NAME, t)));
      if (this.error) empty.child(text(this.error, 14, t.blocked).flex_none());
      else if (this.file) empty.child(text('Читаю декларацию…', 14, t.muted));
      return questionOverlays(this, root.child(empty), t, width, this.size.height / zoom);
    }
    if (this.finding) root.child(this.search(t));
    else this.renderDiagram(root, t, width, zoom);
    // Keep the form and notices out of the frame while taking the picture.
    if (this.form?.captureColor) return root.child(col().absolute().inset_0()
      .on_mouse_down('left', (_, cx) => cx.stop_propagation())
      .on_click((_, cx) => cx.stop_propagation())
      .on_scroll_wheel((_, cx) => cx.stop_propagation()));
    return questionOverlays(this, root, t, width, this.size.height / zoom);
  }

  renderDiagram(root, t, width, zoom) {
    root.child(this.toolbar(t, width));
    if (this.error) root.child(text('Показана предыдущая версия. ' + this.error, 14, t.blocked)
      .truncate().flex_none().px(16).py(9).tooltip(this.error));
    if (!this.diagram.cards.size) return root.child(text('В modules.yaml пока нет модулей.', 16, t.muted).p(24));
    const side = width >= 910;
    const area = (side ? row().items_stretch() : col()).flex_1().min_h(0)
      .child(this.canvas.render(this, t, zoom));
    if (this.diagram.selected) area.child(this.inspector(t, side));
    return root.child(area).child(this.footer(t, width));
  }
}
