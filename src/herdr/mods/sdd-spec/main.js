import {View, div, svg} from 'gpui-kit';
import {EditorState, Input, InputState, ScrollHandle} from 'gpui-base';
import {appHome, checking, exec, nextCommand, pickFiles, props, readTextFile, settings, theme, watchFolder} from 'herdr';
import {basename, dirname, join} from 'path';
import {menu, MOD_NAME, Navigation, Spec, stages} from './spec.js';
import {currentAgent, questionAction, QuestionForm, questionOverlays} from './shared/compose.js';
import {feedbackButton} from './shared/feedback-form.js';
import {accents} from './markdown.js';
import {CodeEditors} from './code.js';
import {specQuestion} from './agent.js';
import {follow} from './watch.js';
import {article, sourceArticle} from './article.js';
import {button, click, col, row, text, tint} from './shared/ui.js';

async function read(file, event, link) {
  const receipt = await readTextFile(join(appHome(), 'mods', MOD_NAME, '.sdd-herdr.json'));
  const reader = JSON.parse(receipt)?.reader;
  if (!reader?.startsWith('/')) throw Error('Установите мод командой sdd herdr install.');
  let result;
  try {
    const args = ['skill', 'spec', 'read', '--file', file];
    if (event) args.push('--event', event);
    if (link) args.push('--link', link);
    result = await exec(reader, args);
  } catch (err) {
    throw Error('Не удалось запустить SDD CLI. Если он перемещён, повторите sdd herdr install. ' + err);
  }
  if (result.code !== 0) throw Error(result.stderr || 'Не удалось прочитать спецификацию.');
  return result.stdout;
}

export default class Specification extends View {
  init(_, cx) {
    this.editors = new CodeEditors(EditorState);
    this.focus = cx.focus_handle();
    this.pageScroll = ScrollHandle.new();
    this.popupScroll = ScrollHandle.new();
    this.indexScroll = ScrollHandle.new();
    this.input = InputState.new({placeholder: 'Поиск по тексту или ID'});
    this.input.on('change', (_, cx) => {
      if (this.input.value() || !this.nav) this.indexScroll.scroll_to_item(0);
      else this.revealSelection();
      cx.notify();
    });
    this.input.on('focus', () => { this.typing = true; });
    this.input.on('blur', () => { this.typing = false; });
    this.input.on('submit', (_, cx) => {
      if (!this.spec?.first) return;
      const target = this.spec.match(this.nav.group, this.input.value());
      if (target) this.select(target.acceptance ?? target.page.id);
      cx.notify();
    });
    this.size = {width: 1024, height: 720};
    const {file, agent} = props() ?? {};
    this.origin = file && agent;
    if (checking()) return;
    if (file) this.follow(file, cx);
    cx.spawn(async cx => {
      for (;;) {
        const action = await nextCommand();
        if (action === 'focus') (this.form?.input ?? this.focus).focus();
        else if (action === 'back') this.back();
        else if (this.form) continue;
        else if (action === 'ask') this.ask();
        else if (action.startsWith('select-') && this.spec) this.select(action.slice(7));
        else if (action.startsWith('open-') && !action.startsWith('open-J-') && this.spec) this.open(action.slice(5));
        cx.notify();
      }
    });
  }

  pick(cx) {
    cx.spawn(async cx => {
      try {
        const files = await pickFiles({prompt: 'Выбрать spec.md'});
        if (files?.length) this.follow(files[0], cx);
      } catch (err) { this.error = String(err); }
      cx.notify();
    });
  }

  follow(file, cx) {
    if (this.file || this.form) return;
    if (typeof file !== 'string' || !file.startsWith('/') || basename(file) !== 'spec.md') {
      this.error = 'Выберите корневой файл spec.md.';
      return;
    }
    this.file = file;
    this.error = '';
    this.reader = follow(file, cx, {
      watchFolder,
      read: file => {
        const page = this.nav?.popup?.page;
        return read(file, page?.pending || page?.event ? page.id : undefined);
      },
      failed: err => { this.error = err.message ?? String(err); },
      update: raw => {
        const spec = new Spec(JSON.parse(raw));
        const previous = this.nav;
        const nav = new Navigation(spec, previous);
        this.nav = nav;
        this.spec = spec;
        this.selection = null;
        this.editors.clear();
        this.error = '';
        if (nav.group !== previous?.group) this.input.set_value('');
        if (nav.popup) this.reveal();
        return spec.waiting;
      }
    });
  }

  async close() {
    this.reader?.stop();
    this.editors.clear();
    await this.form?.dispose();
  }

  previewLink(url, cx) {
    this.editors.release('source');
    const source = {url};
    this.source = source;
    this.focus.focus();
    cx.spawn(async cx => {
      try {
        const data = JSON.parse(await read(this.file, null, url));
        if (this.source !== source) return;
        Object.assign(source, data);
      } catch (err) {
        if (this.source !== source) return;
        this.source = null;
        this.notice = {message: 'Не удалось открыть ссылку · ' + (err.message ?? err),
          full: url, label: 'Копировать адрес'};
      }
      cx.notify();
    });
  }

  feedbackContext() {
    this.input.blur();
    const {file, error, nav} = this;
    const target = nav?.popup ?? nav?.spec.targets.get(nav.current);
    const selection = [nav?.group, target?.page.id, target?.acceptance].filter(Boolean).join(' › ');
    return {file, error, selection};
  }

  ask() {
    if (!this.file || this.form || this.sending || this.nav?.popup?.page.pending || !currentAgent(this.origin)) return;
    this.input.blur();
    this.notice = null;
    this.form = new QuestionForm(this, specQuestion(this.file, this.nav, this.selection));
  }

  addActions(container, t, id, compact = true) {
    const action = questionAction(this, t, id);
    if (action) container.child(action);
    container.child(feedbackButton(this, MOD_NAME, t, compact));
  }

  select(id) {
    const group = this.nav.group;
    if (!this.nav.select(id)) return;
    if (this.nav.group !== group) this.input.set_value('');
    this.selection = null;
    this.revealSelection();
    this.reveal(this.spec.targets.get(id), this.pageScroll);
    this.showIndex = false;
    this.notice = null;
    this.input.blur();
    this.focus.focus();
  }

  revealSelection() {
    const index = this.nav.outline(this.input.value()).findIndex(entry => entry.selected);
    if (index >= 0) this.indexScroll.scroll_to_item(index);
  }

  reveal({page, acceptance} = this.nav.popup, scroll = this.popupScroll) {
    if (page.pending) this.reader.refresh();
    const index = page.event ? this.spec.history.indexOf(page.event)
      : acceptance ? page.parts.findIndex(p => p.acceptance === acceptance) : 0;
    scroll.scroll_to_item(index);
  }

  open(id) {
    if (!this.nav.open(id)) return;
    this.selection = null;
    this.notice = null;
    this.focus.focus();
    if (this.nav.popup) this.reveal();
  }

  closePopup() {
    this.nav.stack = [];
    this.selection = null;
    this.notice = null;
    this.focus.focus();
  }

  back() {
    if (this.form) { this.form.close(); return true; }
    if (this.source) {
      this.editors.release('source');
      this.source = null;
      this.focus.focus();
      return true;
    }
    this.selection = null;
    if (this.nav?.back()) {
      this.notice = null;
      if (this.nav.popup) this.reveal();
    } else if (this.showIndex) this.showIndex = false;
    else return false;
    this.focus.focus();
    return true;
  }

  key(event, cx) {
    if (this.form) return event.key === 'escape' && this.back();
    if (this.source) return event.key === 'escape' && this.back();
    if (!this.spec?.first && !this.nav?.popup) return false;
    const {key, modifiers} = event;
    if (key === 'escape') {
      if (this.typing || this.input.value() && !this.nav.popup) {
        this.input.set_value('');
        this.input.blur();
        this.focus.focus();
        return true;
      }
      return this.back();
    }
    if (key === 'c' && (modifiers.control || modifiers.platform) && !this.typing && this.selection?.id) {
      cx.write_to_clipboard(this.selection.text);
      return true;
    }
    if (modifiers.alt || modifiers.control || modifiers.platform || this.typing) return false;
    if (!this.nav.popup && (key === '/' || event.key_char === '/')) {
      this.showIndex = this.compact;
      this.input.focus();
    } else return false;
    return true;
  }

  index(t) {
    const query = this.input.value();
    const entries = this.nav.outline(query);
    const list = col().id('index').flex_1().min_h(0).overflow_y_scrollbar().track_scroll(this.indexScroll).p(10);
    const guides = [];
    for (const entry of entries) {
      guides[entry.depth] = !entry.last;
      list.child(this.indexEntry(t, entry, guides));
    }
    if (!entries.length) list.child(text('Ничего не найдено', 14, t.muted).p(12));
    const search = row(4).flex_none().p(12)
      .child(Input.new(this.input).flex_1().h(35).px(10).text_size(14).text_color(t.foreground)
        .rounded(7).border_1().border_color(this.typing ? t.accent : t.border).bg(t.surface));
    if (query) search.child(button(t, 'clear', '×', () => this.input.set_value('')));
    return col().h_full().min_h(0).bg(t.chrome).border_r(1).border_color(t.border).child(search).child(list);
  }

  indexEntry(t, {id, depth, selected, expanded}, guides) {
    const {page, acceptance, description, label, preview} = this.spec.targets.get(id);
    const indent = 18;
    const line = row().flex_none().relative().pl(depth * indent).py(1);
    for (let level = 1; level <= depth; level++) {
      if (level < depth && !guides[level]) continue;
      const x = 12 + (level - 1) * indent;
      const guide = () => div().absolute().left(x).bg(t.muted).opacity(0.38);
      line.child(guide().top(0).bottom(guides[level] ? 0 : '50%').w(1));
      if (level === depth) line.child(guide().top('50%').h(1).w(expanded === undefined ? 14 : 7));
    }
    const item = row().flex_1().rounded(7).hover(el => el.bg(t.hover));
    if (selected) item.bg(tint(t));
    if (expanded !== undefined) {
      const action = (expanded ? 'Свернуть' : 'Развернуть') + ' «' + page.indexTitle + '»';
      const arrow = row().flex_none().size(24).justify_center().rounded(5)
        .child(text(expanded ? '▾' : '▸', 17, selected ? t.accent : t.muted));
      item.child(click(arrow.hover(el => el.bg(t.raised)), 'fold-' + id, () => this.nav.toggle(id))
        .role('button').accessibility_label(action).tooltip(action));
    } else item.ml(12).pl(12);
    const color = selected ? t.accent : t.muted;
    let caption;
    if (acceptance) {
      caption = row(8).py(6)
        .child(text(label, 12, color, 600).flex_none())
        .child(text(preview, 13, selected ? t.foreground : t.muted).flex_1().truncate());
    } else {
      caption = col(3).py(8);
      if (page.label !== page.file || page.file === 'context.md')
        caption.child(text(page.file === 'context.md' ? 'Контекст' : page.label, 12, color, 550).truncate());
      const root = page.ancestors?.length === 0;
      caption.child(text(page.indexTitle, root ? 15 : 14, t.foreground,
        selected || root || page.roots || page.changeGroups || (expanded !== undefined && !page.ancestors) ? 600 : 400));
    }
    item.child(click(caption.flex_1().pr(8), 'nav-' + id, () => this.select(id))
      .tooltip(acceptance ? id + ' · ' + description : page.title));
    return line.child(item);
  }

  toolbar(t, width, sidebar) {
    const {spec, nav, compact} = this;
    const menuOnly = width < 360;
    const tight = width < 480 || (!compact && width < 950);
    const bar = row().flex_none().pr(12).bg(t.chrome).border_b(1).border_color(t.border);
    if (menuOnly) bar.flex_wrap().justify_between();
    else bar.h(54);
    const title = text(spec.title, 15, t.foreground, 600).truncate().tooltip(this.file);
    if (!compact) bar.child(row().flex_none().w(sidebar).px(20).child(title));
    else bar.pl(6);
    for (const group of menu) {
      const page = nav.preferred(group);
      const active = page && nav.group === group;
      const tab = row().h(menuOnly ? 44 : 53).flex_none().px(tight ? 5 : 14)
        .border_b(3).border_color(active ? t.accent : '#00000000')
        .child(text(group, tight ? 13 : 15, active ? t.accent : t.foreground, active ? 650 : 500));
      bar.child(page ? click(tab.hover(el => el.bg(t.hover)), 'tab-' + group, () => {
        this.select(page);
        this.showIndex = compact && group !== 'Дизайн' && group !== 'Требования';
      }) : tab.opacity(0.45).tooltip('Пока нет материалов'));
    }
    if (!menuOnly) bar.child(div().flex_1());
    if (!compact && !nav.popup) {
      const actions = row(6).flex_none();
      this.addActions(actions, t, 'main-question', width < 1080);
      bar.child(actions);
    }
    const count = Object.keys(spec.state?.open_questions ?? {}).length;
    const warning = spec.warnings.length;
    const hint = ['Состояние', stages[spec.state?.stage], count && 'Открытых вопросов ' + count,
      warning && 'Замечаний ' + warning].filter(Boolean).join(' · ');
    const info = row(4).flex_none().justify_center().h(34).px(7).rounded(8).bg(t.raised)
      .child(svg('mods/' + MOD_NAME + '/info.svg').size(20).text_color(warning ? t.blocked : t.foreground));
    if (warning || count) info.child(text(warning ? '!' : String(count), 13, warning ? t.blocked : t.accent, 650));
    const status = row().flex_none().child(div().flex_none().w(1).h(24).mx(tight ? 5 : 14).bg(t.border))
      .child(click(info.hover(el => el.bg(t.hover)), 'status', () => this.open('state')).tooltip(hint));
    if (!menuOnly) bar.child(status);
    if (!compact) return bar;
    const tools = row(8).flex_none().flex_wrap().px(10).py(7).border_b(1).border_color(t.border);
    if (spec.first) tools.child(button(t, 'toggle', this.showIndex ? 'К тексту' : 'Разделы',
      () => { this.showIndex = !this.showIndex; }));
    tools.child(menuOnly ? div().flex_1() : title.flex_1());
    if (!nav.popup) this.addActions(tools, t, 'main-question');
    if (menuOnly) tools.child(status);
    return col().flex_none().child(bar).child(tools);
  }

  render() {
    const config = settings();
    const t = {...theme(), ...accents(config)}, zoom = Number(config.zoom) || 1;
    const width = this.size.width / zoom, height = this.size.height / zoom;
    this.compact = width < 800;
    this.inset = this.compact ? 16 : 28;
    const sidebar = Math.min(345, Math.max(255, width * 0.28));
    const spec = this.spec;
    const root = col().id('spec').size_full().relative().overflow_hidden().bg(t.surface)
      .text_color(t.foreground).track_focus(this.focus)
      .on_size_change((size, cx) => { this.size = size; cx.notify(); })
      .on_key_down((e, cx) => { if (this.key(e, cx)) { cx.stop_propagation(); cx.notify(); } })
      .on_window_mouse_up('left', () => { this.drag = null; })
      .on_mouse_down('back', (_, cx) => { if (this.back()) { cx.stop_propagation(); cx.notify(); } })
      .on_drop((e, cx) => { if (!this.file && e.paths?.[0]) this.follow(e.paths[0], cx); cx.notify(); });
    if (spec) root.child(this.toolbar(t, width, sidebar));
    if (!spec?.first) {
      const empty = col(14).flex_1().min_h(0).items_center().justify_center().p(24)
        .child(text('SDD  /  SPEC', 13, t.accent, 600));
      if (!this.file) {
        empty.child(text('Спецификация', 25, t.foreground, 650))
          .child(text('Перетащите сюда spec.md из каталога изменения', 15, t.muted))
          .child(button(t, 'pick', 'Выбрать spec.md', cx => this.pick(cx), true))
          .child(feedbackButton(this, MOD_NAME, t));
      } else {
        empty.child(text(basename(dirname(this.file)), 24, t.foreground, 650))
          .child(text(this.file, 13, t.muted).truncate().tooltip(this.file))
          .child(text(this.error ? 'Пока не удалось прочитать спецификацию. Повторю автоматически.'
            : this.spec ? 'Когда агент сохранит первый черновик, он появится здесь.' : 'Читаю спецификацию…', 15, t.muted));
        if (!spec) this.addActions(empty, t, 'draft-question', false);
      }
      if (this.error) empty.child(text(this.error, 14, t.blocked));
      root.child(empty);
      return this.overlays(root, t, width, height);
    }
    if (spec.waiting) root.child(text('Здесь уже видны сохранённые материалы. Жду spec.md…', 13, t.muted).px(15).py(8));
    if (this.error) root.child(row(10).flex_none().px(15).py(8).bg(t.raised)
      .child(text('На экране предыдущая версия. ' + this.error, 13, t.blocked).flex_1().truncate().tooltip(this.error))
      .child(button(t, 'dismiss', 'Закрыть', () => { this.error = ''; })));
    const panes = row().flex_1().min_h(0);
    if (!this.compact || this.showIndex)
      panes.child(this.index(t).w(this.compact ? width : sidebar).flex_none());
    if (!this.compact || !this.showIndex)
      panes.child(article(this, spec.targets.get(this.nav.current), false, t).h_full().on_mouse_down('left', () => this.focus.focus()));
    root.child(panes);
    return this.overlays(root, t, width, height);
  }

  overlays(root, t, width, height) {
    if (this.source || this.nav?.popup) {
      const margin = width < 540 ? 6 : 24;
      const side = Math.max(margin, (width - 790) / 2);
      const vertical = Math.max(margin, (height - 740) / 2);
      root.child(click(div().absolute().inset_0().bg('#070c1999'), 'shade', () => this.back()));
      root.child(col().id('popup').absolute().left(side).right(side).top(vertical).bottom(vertical)
        .rounded(13).border_1().border_color(t.border).bg(t.popover).shadow_lg().overflow_hidden()
        .on_click((_, cx) => cx.stop_propagation())
        .child(this.source ? sourceArticle(this, this.source, t) : article(this, this.nav.popup, true, t)));
    }
    return questionOverlays(this, root, t, width, height);
  }
}
