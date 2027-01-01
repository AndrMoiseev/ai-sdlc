import { View, div, image } from 'gpui-kit';
import { Scrollbar, Textarea, TextareaState, TextView } from 'gpui-base';
import { agents, appHome, checking, focused, hc, home, nextCommand, pickFiles, props,
  readTextFile, run, settings, theme, watchFolder, writeTextFile } from 'herdr';
import { feedbackButton } from './shared/feedback-form.js';
import { basename, dirname, join } from 'path';
import { createHash, randomUUID } from 'crypto';
import * as fs from 'fs/promises';
import { ASSETS_DIR, MOD_NAME, questionContext, readPresentation, savedSelection, selectedRefs,
  selection, slideAction, slideHistory } from './presentation.js';
import { mapAction } from './map.js';
import { sequenceAction } from './sequence.js';
import { stateAction } from './states.js';
import { questionAgent, questionStore } from './questions.js';
import { drawSlide } from './slides.js';
import { blue, box, button, click, col, ink, line, link, linkButton, muted, number,
  mono, pale, paper, row, rule, sans, tag, white } from './ui.js';

const spacer = () => div().flex_1();
const format = q => q.context + '\n\n' + q.text;
const scroll = (id, content) => div().relative().min_h(0).min_w(0).flex_1()
  .child(col().id(id).absolute().inset_0().overflow_y_scroll().child(content.flex_none()))
  .child(Scrollbar.vertical(id).absolute().inset_0());

// image() читает только из каталога Herdr. Ключ по содержимому разделяет
// одноимённые иллюстрации и меняется при правке рисунка в презентации.
async function cacheImage(path) {
  const bytes = await fs.readFile(path);
  const hash = createHash('sha256').update(bytes).digest('hex');
  const asset = 'cache/' + MOD_NAME + '/' + hash + path.slice(path.lastIndexOf('.'));
  const dest = join(appHome(), asset);
  if (!await fs.exists(dest)) {
    await fs.mkdir(dirname(dest), {recursive: true});
    await fs.writeFile(dest, bytes);
  }
  return asset;
}

export default class PresentationViewer extends View {
  init(_, cx) {
    this.handle = cx.focus_handle();
    this.size = {width: 1060, height: 700};
    this.page = 0;
    this.history = [];
    this.returnIds = [];
    this.choices = new Map();
    this.drafts = new Map();
    this.notes = [];
    this.request = 0;
    this.reading = false;
    this.input = TextareaState.new({rows: 4, placeholder: 'Что обсудить или изменить?'});
    this.input.on('change', (_, cx) => {
      this.confirm = null;
      this.message = '';
      if (this.context) this.drafts.set(this.context, this.input.value());
      cx.notify();
    });
    if (checking()) return;
    const p = props() ?? {};
    this.launchFile = p.file;
    this.address = p.agent;
    if (p.file) this.load(p.file, cx);
    cx.spawn(async cx => {
      for (;;) {
        const action = await nextCommand();
        if (action === 'focus') this.focus();
        else this.command(action, cx);
        cx.notify();
      }
    });
  }

  slide() { return this.presentation?.slides[this.page]; }
  state() { return this.choices.get(this.slide().id); }
  choose(state) {
    const next = this.slide().reveal ? {reveal:this.state()?.reveal, ...state} : state;
    this.choices.set(this.slide().id, next);
    this.focus();
  }
  panel() { return this.history[this.history.length - 1]; }

  focus() {
    if (this.form) this.form.input.focus();
    else if (this.panel()?.name === 'ask') this.input.focus();
    else this.handle.focus();
  }

  async close() {
    this.pendingWatch?.cancel();
    this.pause();
    this.input.release();
    await this.form?.dispose();
  }

  feedbackContext() {
    this.pause();
    if (this.error && this.requestedFile !== this.file) return {file: this.requestedFile, error: this.error};
    const slide = this.slide();
    const selection = slide && 'Слайд ' + (this.page + 1) + ' · ' + slide.id + '\n' +
      JSON.stringify(savedSelection(slide, this.state()));
    return {file: this.file ?? this.requestedFile, selection, error: this.error};
  }

  pick(cx) {
    cx.spawn(async cx => {
      try {
        const files = await pickFiles({prompt: 'Открыть presentation.json'});
        if (files?.[0]) this.load(files[0], cx);
      } catch (e) { this.error = String(e); }
      cx.notify();
    });
  }

  load(file, cx) {
    this.pause();
    if (typeof file !== 'string' || basename(file) !== 'presentation.json') {
      this.error = 'Выберите файл presentation.json';
      return;
    }
    this.requestedFile = file;
    const request = ++this.request;
    this.loading = true;
    cx.spawn(async cx => {
      try {
        const mod = join(appHome(), 'mods', MOD_NAME);
        const schema = JSON.parse(await readTextFile(join(mod, 'presentation.schema.json')));
        const dir = dirname(file);
        const presentation = await readPresentation(schema, name => readTextFile(join(dir, name)));
        const images = new Map();
        for (const {body} of presentation.slides) {
          if (body.image && !images.has(body.image)) {
            images.set(body.image, await cacheImage(join(dir, ASSETS_DIR, body.image)));
          }
        }
        if (request !== this.request) return;
        const oldId = this.slide()?.id;
        if (file !== this.file) {
          // A dropped file must never inherit the previous presentation's chat.
          if (file !== this.launchFile) this.address = undefined;
          this.context = this.excerpt = this.message = '';
          this.confirm = null;
          this.choices.clear();
          this.drafts.clear();
          this.history = [];
          this.returnIds = [];
          this.page = 0;
          this.file = file;
          this.notes = [];
          this.questions = questionStore(appHome(), file, {
            read: path => readTextFile(path),
            write: async (path, content, previous) => {
              await fs.mkdir(dirname(path), {recursive:true});
              await writeTextFile(path, content, previous);
            }
          });
          this.saving = false;
          this.refreshQuestions(cx);
          this.watch(file, cx);
        } else {
          this.page = Math.max(0, presentation.slides.findIndex(s => s.id === oldId));
          const ids = new Set(presentation.slides.map(s => s.id));
          this.returnIds = this.returnIds.filter(id => ids.has(id) && id !== presentation.slides[this.page].id);
          if (this.panel()?.name !== 'ask') this.history = [];
          else this.history = [this.panel()];
        }
        this.presentation = presentation;
        this.images = images;
        this.coverHover = this.coverPress = undefined;
        this.error = '';
      } catch (err) {
        if (request === this.request) this.error = String(err.message ?? err);
      } finally {
        if (request === this.request) this.loading = false;
        cx.notify();
      }
    });
  }

  watch(file, cx) {
    this.pendingWatch?.cancel();
    const dir = dirname(file);
    const assets = join(dir, ASSETS_DIR);
    cx.spawn(async cx => {
      while (file === this.file) {
        try {
          const watch = this.pendingWatch = watchFolder(dir);
          const changed = await watch;
          if (file !== this.file || !changed.length) return;
          if (changed.some(p => p === dir || p.endsWith('.json') || p === assets || dirname(p) === assets)) {
            await cx.sleep(100);
            if (this.file === file) this.load(file, cx);
          }
        } catch { return; } // «Обновить» доступно и без файлового наблюдения.
      }
    });
  }

  go(i, jump = false) {
    if (i < 0 || i >= this.presentation.slides.length) return;
    this.pause();
    this.returnIds = slideHistory(this.returnIds, this.slide().id, this.presentation.slides[i].id, jump);
    if (this.panel()?.name === 'ask') this.input.blur();
    this.history = [];
    this.page = i;
    this.coverHover = this.coverPress = undefined;
    this.excerpt = '';
    this.confirm = null;
    this.focus();
  }

  goTo(id) { this.go(this.presentation.slides.findIndex(s => s.id === id), true); }

  open(name, data) {
    this.pause();
    this.history.push({name, data});
    this.excerpt = '';
    this.focus();
  }

  diagramCommand(action) {
    const body = this.slide()?.body;
    const update = body?.kind === 'map' ? mapAction : body?.kind === 'states' ? stateAction : null;
    if (!update) return false;
    const {frame, item} = this.slide().reveal ? selection(this.slide(), this.state()) : {};
    const state = frame ? update(frame.body, {...this.state(), id:item?.id}, action)
      : update(body, this.state(), action);
    if (!state) return false;
    this.choose(state);
    return true;
  }

  pause() {
    this.playback?.cancel();
    this.playback = undefined;
  }

  sequenceCommand(action, cx) {
    const slide = this.slide();
    const {body} = slide;
    if (action === 'pause' || (this.playback && ['play', 'p', 'з'].includes(action))) {
      this.pause();
      return true;
    }
    if (['play', 'p', 'з'].includes(action)) {
      const {steps, index} = selection(slide, this.state());
      if (steps.length === 1) return true;
      if (index === steps.length - 1) this.choose(sequenceAction(body, this.state(), 'step-first'));
      this.focus();
      this.playback = cx.timer.every(5000, cx => {
        const next = sequenceAction(body, this.state(), 'step-next');
        if (next) this.choices.set(slide.id, next);
        if (!next || next.id === steps.at(-1).id) this.pause();
        cx.notify();
      });
      return true;
    }
    const state = sequenceAction(body, this.state(), action);
    if (!state) return false;
    this.pause();
    this.choose(state);
    return true;
  }

  back() {
    if (this.form) { this.form.close(); return true; }
    if (!this.panel()) {
      if (this.playback) { this.pause(); return true; }
      if (this.diagramCommand('back')) return true;
      if (!this.returnIds.length) return false;
      this.goTo(this.returnIds.at(-1));
      return true;
    }
    if (this.panel()?.name === 'ask') this.input.blur();
    this.history.pop();
    this.excerpt = '';
    this.confirm = null;
    this.focus();
    return true;
  }

  ask(cx) {
    if (this.panel()?.name === 'ask') return;
    const p = this.panel(), detail = p?.data;
    const section = detail && [detail.id, detail.title].filter(Boolean).join(' · ');
    this.context = questionContext(this.presentation, this.page, this.state(), section, this.excerpt);
    this.questionTarget = {slide:this.slide().id, state:savedSelection(this.slide(), this.state())};
    this.input.set_value(this.drafts.get(this.context) ?? '');
    this.message = '';
    this.open('ask');
    this.refreshQuestions(cx);
  }

  command(key, cx) {
    if (this.form) return (key === 'escape' || key === 'back') && this.back();
    if (!this.presentation) return false;
    if ((key === 'escape' || key === 'back') && this.back()) return true;
    if (this.panel()?.name === 'ask') return false;
    if (key === 'ask' || key === '?' || key === 'q' || key === 'й') { this.ask(cx); return true; }
    if (this.panel()) return false;
    if (this.slide().body.kind === 'sequence' && this.sequenceCommand(key, cx)) return true;
    const next = slideAction(this.slide(), this.state(), key);
    if (next) { this.choose(next); return true; }
    if ((['inside','undo','reset','current'].includes(key) || key.startsWith('mode-') ||
      key.startsWith('select-') || key.startsWith('take-') || key.startsWith('enter-') ||
      key.startsWith('level-')) && this.diagramCommand(key)) return true;
    // Herdr позволяет агенту по просьбе зрителя показать конкретный фрагмент.
    if (key.startsWith('slide-')) { this.goTo(key.slice(6)); return true; }
    if (key.startsWith('source-')) {
      const source = this.presentation.sources.find(s => s.id === key.slice(7));
      if (source) this.open('source', source);
      return true;
    }
    const last = this.presentation.slides.length - 1;
    switch (key) {
      case 'right': case 'next': case 'space': case 'pagedown': this.go(this.page + 1); break;
      case 'left': case 'prev': case 'pageup': this.go(this.page - 1); break;
      case 'home': case 'first': this.go(0); break;
      case 'end': case 'last': this.go(last); break;
      case 'f': case 'а': this.reading = !this.reading; break;
      case 'escape': if (!this.reading) return false; this.reading = false; break;
      case 'index': case 'i': case 'ш': this.open('index'); break;
      case 'sources': case 's': case 'ы': this.open('sources'); break;
      case 'reload': case 'r': case 'к': this.load(this.file, cx); break;
      default: return false;
    }
    return true;
  }

  // Адрес передаёт запускающая вкладка. В JSON презентации адресата нет.
  agent() {
    return questionAgent(this.address, {agents, focused});
  }

  send(cx) {
    const a = this.agent(), text = this.input.value().trim();
    if (!a || this.sending || this.saving || !text || !['idle', 'done'].includes(a.status)) return;
    const q = {context: this.context, text};
    if (this.confirm?.address !== a.address) { this.confirm = {address:a.address}; return; }
    this.confirm = null;
    this.sending = true;
    const sourceFile = this.file;
    cx.spawn(async cx => {
      try {
        const result = await hc(['send', '--if', 'idle', '--', a.address, format(q)]);
        if (result.code !== 0) throw new Error(result.stderr || 'Агент сейчас занят.');
        if (this.file !== sourceFile || this.context !== q.context) return;
        if (this.input.value().trim() === text) {
          this.drafts.delete(this.context);
          this.input.set_value('');
        }
        this.message = 'Вопрос передан. Ответ появится в чате ' + a.address + '.';
      } catch (e) {
        if (this.file === sourceFile && this.context === q.context) this.message = 'Отправить не удалось. ' + e.message;
      }
      finally { this.sending = false; cx.notify(); }
    });
  }

  refreshQuestions(cx) {
    if (this.saving) return;
    const store = this.questions;
    const request = this.notesRequest = {};
    cx.spawn(async cx => {
      try {
        const notes = await store.load();
        if (this.notesRequest === request) this.notes = notes;
      } catch (e) {
        if (this.notesRequest === request) this.message = 'Не удалось прочитать вопросы. ' + e.message;
      }
      cx.notify();
    });
  }

  editQuestions(cx, change, saved) {
    if (this.saving) return;
    this.notesRequest = null;
    this.confirm = null;
    this.saving = true;
    const store = this.questions;
    cx.spawn(async cx => {
      try {
        const notes = await change(store);
        if (store !== this.questions) return;
        this.notes = notes;
        if (saved) saved();
        else this.message = 'Вопрос удалён.';
      } catch (e) {
        if (store === this.questions) this.message = 'Изменения не сохранены. ' + e.message;
      } finally {
        if (store === this.questions) this.saving = false;
        cx.notify();
      }
    });
  }

  saveQuestion(cx) {
    const text = this.input.value().trim();
    if (!text) return;
    const note = {id: randomUUID(), ...this.questionTarget, context: this.context, text};
    this.editQuestions(cx, store => store.add(note), () => {
      if (this.context === note.context && this.input.value().trim() === text) {
        this.input.set_value('');
        this.drafts.delete(note.context);
      }
      this.message = 'Вопрос сохранён на этом устройстве.';
    });
  }

  exportQuestions(cx) {
    const path = join(home(), 'presentation-questions-' + Date.now() + '.md');
    const content = this.notes.map(n => '## ' + format(n)).join('\n\n') + '\n';
    cx.spawn(async cx => {
      try { await writeTextFile(path, content, null); this.message = 'Сохранено в ' + path; }
      catch (e) { this.message = String(e); }
      cx.notify();
    });
  }

  questionPanel() {
    const area = col(13).child(box(pale).p(13).child(line(this.context, 13)))
      .child(Textarea.new(this.input).h(114).px(12).py(8).text_size(15).text_color(ink)
        .rounded(10).bg(white).border_1().border_color(blue));
    const a = this.agent();
    const copy = (cx, s) => { cx.write_to_clipboard(s); this.message = 'Скопировано.'; };
    const actions = row(8).flex_wrap();
    const value = this.input.value().trim();
    if (a) {
      const ready = ['idle', 'done'].includes(a.status);
      area.child(line('Чат ' + a.app + ' · ' + a.address + (ready ? '   /   Ответ появится в чате.' : '   /   Сейчас занят.'), 13, muted));
      if (ready && value && !this.sending && !this.saving) actions.child(button('send', this.confirm?.address === a.address ?
        'Подтвердить отправку в ' + a.address : 'Спросить агента', cx => this.send(cx), true));
      actions.child(button('chat', 'К чату', () => run('agent.focus', {terminal: a.address})));
    } else {
      area.child(line('Чат не подключён. Нажмите «Сохранить вопрос», чтобы оставить его на этом устройстве.', 13, muted));
    }
    if (value && !this.saving && !this.sending) actions.child(button('save', 'Сохранить вопрос', cx => this.saveQuestion(cx), !a));
    if (value) actions.child(button('copy', 'Копировать с контекстом', cx => copy(cx, format({context: this.context, text: value}))));
    area.child(actions);
    if (this.message || this.sending || this.saving)
      area.child(line(this.sending ? 'Отправка…' : this.saving ? 'Сохранение…' : this.message, 13, link, 560));
    area.child(row(10).flex_wrap().pt(10).border_t(1).border_color(rule)
      .child(line('Сохранённые вопросы · ' + this.notes.length, 16, ink, 560))
      .when(!!this.notes.length, el => el.child(button('export', 'Сохранить .md', cx => this.exportQuestions(cx)))
        .child(button('copy-all', 'Копировать все', cx => copy(cx, this.notes.map(format).join('\n\n')))))
      .when(!!this.notes.length, el => el.child(button('copy-path', 'Копировать путь к файлу', cx => copy(cx, this.questions.path))
        .tooltip(this.questions.path))));
    this.notes.forEach((q, i) => area.child(box().p(13).gap(7)
      .child(line(q.context, 12, muted)).child(line(q.text, 15))
      .child(row(16).flex_wrap().child(linkButton('copy-' + i, 'Копировать', cx => copy(cx, format(q))))
        .child(linkButton('goto-' + i, 'К слайду', () => {
          this.goTo(q.slide);
          if (q.state && this.slide().id === q.slide) this.choose(q.state);
        }))
        .child(linkButton('delete-' + i, this.confirm === q.id ? 'Точно удалить?' : 'Удалить', cx => {
          if (this.confirm !== q.id) this.confirm = q.id;
          else this.editQuestions(cx, store => store.remove(q.id));
        })))));
    return area;
  }

  renderPanel() {
    const {name, data} = this.panel(), all = name === 'all';
    const labels = {index:'Содержание', sources:'Источники слайда', all:'Все источники',
      source:data?.id, detail:data?.label, ask:'Вопросы и замечания'};
    const head = row(8).flex_none().px(16).py(12).border_b(1).border_color(rule)
      .child(line(labels[name], 16, ink, 560).flex_1())
      .when(!['ask','index'].includes(name), el => el.child(button('ask-more', 'Вопрос', cx => this.ask(cx))))
      .child(button('close', this.history.length > 1 ? '← Назад' : 'Закрыть', () => this.back()));
    const list = col(10).p(17).pb(32);
    if (name === 'ask') list.child(this.questionPanel());
    if (name === 'index') {
      this.presentation.slides.forEach((slide, i) => list.child(click(row(12).p(11).rounded(9)
        .bg(this.page === i ? pale : white).hover(el => el.bg(pale))
        .child(mono(number(i + 1), 13)).child(line(slide.title, 15, ink, 560).flex_1()), 'toc-' + i, () => this.goTo(slide.id))));
      list.child(line('← →  Слайды     ↑ ↓  Шаги     I  Содержание     S  Источники     F  Только слайд     Q  Вопрос     Esc  Назад     R  Обновить', 13, muted));
      if (this.presentation.sources.length) list.child(linkButton('all', 'Все источники', () => this.open('all')));
      list.child(button('pick', 'Открыть другую презентацию', cx => this.pick(cx)));
    } else if (['sources','all'].includes(name)) {
      const refs = selectedRefs(this.slide(), this.state());
      const sources = this.presentation.sources.filter(s => all || refs.includes(s.id));
      list.child(tag(all ? this.presentation.title : this.slide().title, 12));
      for (const s of sources) list.child(click(box().p(14).gap(4).hover(el => el.border_color(blue))
        .child(mono(s.id, 12)).child(line(s.title, 15, ink, 560)), 'src-' + s.id, () => this.open('source', s)));
      if (!sources.length) list.child(line('К этому слайду пока нет источников.', 14, muted));
      if (!all && this.presentation.sources.length) list.child(linkButton('all', 'Все источники · ' + this.presentation.sources.length, () => this.open('all')));
      if (!all) (this.slide().details ?? []).forEach((d, i) => list.child(linkButton('more-' + i, d.label, () => this.open('detail', d))));
    } else if (name === 'detail' || name === 'source') {
      if (data.origin) list.child(mono(data.origin, 12));
      list.child(line(data.title, 22, ink, 660));
      const paragraphs = [data, ...(data.rows ?? [])];
      paragraphs.forEach((p, i) => {
        if (i) list.child(line(p.title, 16, ink, 560).pt(10));
        list.child(TextView.markdown('body-' + this.slide().id + '-' + (data.id ?? data.label) + '-' + i,
          p.text.replace(/!\[/g, '\\![')).raw_html(false).on_link_click(() => {}).selectable(true).scrollable(false)
          .on_selection_change((s) => { if (s?.text) this.excerpt = s.text; })
          .text_size(15).text_color(ink).w_full());
      });
      if (name === 'detail' && this.presentation.sources.length)
        list.child(linkButton('sources', 'К источникам слайда', () => this.open('sources')));
    }
    return col().id('drawer').size_full().bg(paper).border_l(1).border_color(rule)
      .on_click((_, cx) => cx.stop_propagation()).child(head)
      .child(scroll('panel-' + name + '-' + (data?.id ?? data?.label ?? this.page), list));
  }

  render() {
    const zoom = Number(settings().zoom) || 1;
    const width = this.size.width / zoom, height = this.size.height / zoom;
    const root = col().id('presentation').size_full().relative().overflow_hidden().text_color(ink).bg(paper)
      .font_family(sans)
      .track_focus(this.handle)
      .on_mouse_down('left', () => { if (!this.panel()) this.handle.focus(); })
      .on_mouse_down('back', (_, cx) => {
        if (this.back()) { cx.stop_propagation(); cx.notify(); }
      })
      .on_size_change((size, cx) => { this.size = size; cx.notify(); })
      .on_key_down((event, cx) => {
        if (event.modifiers.control || event.modifiers.platform || event.modifiers.alt) return;
        if (this.command(event.key_char === '?' ? '?' : event.key, cx)) { cx.stop_propagation(); cx.notify(); }
      })
      .on_drop((e, cx) => { if (!this.form && e.paths?.[0]) this.load(e.paths[0], cx); cx.notify(); });
    const feedback = compact => feedbackButton(this, MOD_NAME, {raised:white, foreground:ink, border:rule}, compact);
    if (!this.presentation) {
      root.child(col(18).p(30).size_full().items_center().justify_center()
        .child(tag('Herdr   /   Презентации', 13))
        .child(line(this.loading ? 'Загружаю слайды…' : 'Выберите presentation.json', 26, ink, 660))
        .when(!!this.error, el => el.child(line(this.error, 15, '#a03b23')))
        .child(button('open', 'Открыть файл', cx => this.pick(cx), true))
        .child(feedback(false)));
      if (this.form) root.child(this.form.render(theme(), width, height));
      return root;
    }
    const p = this.presentation, n = p.slides.length;
    const scale = Math.min(1.35, Math.max(0.82, Math.min(width / 1080, height / 685)));
    const inset = Math.max(14, Math.round(width * 0.042));
    const compact = width < 700, bar = compact ? 52 : Math.round(64 * scale);
    const size = Math.max(12, Math.round(13 * scale));
    const returnId = this.returnIds.at(-1);
    const previous = returnId ? p.slides.findIndex(s => s.id === returnId) : -1;
    const nested = selection(this.slide(), this.state()).parents?.length ?? 0;
    const canReturn = nested > 0 || previous >= 0;
    const backButton = () => {
      const target = nested ? this.slide() : p.slides[previous];
      const parentLabel = this.slide().body.kind === 'states' ? 'На уровень выше' : 'К карте';
      const label = compact ? 'Назад' : nested ? parentLabel : target.body.kind === 'cover' ? 'К обложке' : 'К слайду ' + number(previous + 1);
      return click(row(9).flex_none().px(11).py(7).rounded(9).bg(pale).hover(el => el.bg('#dae1ff'))
        .child(line('← ' + label, size, link, 560))
        .when(!compact, el => el.child(mono('Esc', size - 1, muted))), 'slide-back', () => this.back())
        .tooltip('Назад · ' + target.title + ' (Esc)');
    };
    const header = row(compact ? 6 : 10).px(inset).h(bar).flex_none().border_b(1).border_color(rule)
      .when(canReturn && !this.reading, el => el.child(backButton()));
    if (!canReturn || width > 520) header.child(click(row(9).child(image('mods/' + MOD_NAME + '/mark.svg').size(22))
      .child(line(p.title, Math.round(20 * scale), ink, 660).truncate()), 'brand', () => this.go(0)));
    if (p.subtitle && width > (canReturn ? 1140 : 980)) header.child(line(p.subtitle, size, muted).truncate());
    header.child(spacer()).child(button('toc', compact ? 'Слайды' : 'Содержание', () => this.open('index'), false, size))
      .child(button('question', (compact ? 'Вопрос' : 'Задать вопрос') + (this.notes.length ? ' · ' + this.notes.length : ''),
        cx => this.ask(cx), false, size))
      .child(feedback(width < 960))
      .when(width > 425, el => el.child(button('reload', '↻', cx => this.load(this.file, cx), false, size)))
      .when(!compact, el => el.child(click(row().p(7).rounded(6).hover(s => s.bg(pale))
        .child(image('mods/' + MOD_NAME + '/expand.svg').size(17)), 'read', () => { this.reading = true; })));
    const footer = row(10).h(bar).px(inset).flex_none().border_t(1).border_color(rule);
    if (p.sources.length) footer.child(button('refs', width < 450 ? 'Текст' : 'Источники', () => this.open('sources'), false, size));
    footer.child(spacer()).child(mono(number(this.page + 1) + ' / ' + number(n), size, muted));
    if (!compact && width > 480 + n * 20) footer.child(row(5).children(p.slides.map((slide, i) =>
      click(col().w(Math.min(25, (width - 460) / n - 6)).h(26).justify_center()
        .child(div().h(4).rounded_full().bg(i === this.page ? blue : i < this.page ? '#a4aff4' : rule))
        .hover(e => e.opacity(0.65)), 'progress-' + i, () => this.goTo(slide.id)))));
    footer.child(spacer()).child(button('prev', '←', () => this.go(this.page - 1), false, size).opacity(this.page ? 1 : 0.38))
      .child(button('next', this.page === n - 1 ? 'В начало' : 'Далее   →', () => this.go((this.page + 1) % n), true, size));
    if (!this.reading) root.child(header);
    if (this.error) root.child(row(9).px(inset).py(6).bg('#fbe8d7')
      .child(line('Сохранена предыдущая версия. ' + this.error, 13, '#923516').flex_1())
      .child(button('dismiss-error', 'Закрыть', () => { this.error = ''; })));
    root.child(scroll('slide-' + this.slide().id + (nested ? '-inside-' + nested : ''), col().px(inset)
      .child(drawSlide(this, width - inset * 2, height - (this.reading ? 0 : bar * 2), scale))));
    if (!this.reading) root.child(footer);
    else {
      if (canReturn) root.child(backButton().absolute().left(12).bottom(6));
      root.child(click(line(canReturn ? '↙   F' : '↙   Esc', 12, muted).absolute().right(12).bottom(6).px(8).py(4).bg(paper).rounded(6),
        'leave-reading', () => { this.reading = false; }));
    }
    if (this.panel()) {
      const panelWidth = Math.min(width, Math.max(465, width * 0.43));
      root.child(click(div().absolute().left(0).top(0).bottom(0).right(panelWidth).bg('#15192566'), 'shade', () => this.back()));
      root.child(div().absolute().right(0).top(0).bottom(0).w(panelWidth).child(this.renderPanel()));
    }
    if (this.form) root.child(this.form.render(theme(), width, height));
    return root;
  }
}
