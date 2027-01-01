import {div, image, svg} from 'gpui-kit';
import {Checkbox, Editor, EditorState, Textarea, TextareaState} from 'gpui-base';
import {appHome, exec, readTextFile, window as appWindow, writeTextFile} from 'herdr';
import {join} from 'path';
import * as fs from 'fs/promises';
import {diagramImage, Feedback, kinds, repository, showFeedbackFile} from './feedback.js';
import {button, col, row, text, tint} from './ui.js';

export function feedbackButton(view, mod, t, compact = false) {
  const action = view.sending ? null : cx => {
    if (view.form) return;
    view.form = new FeedbackForm(view, mod, cx);
  };
  const label = 'Обратная связь';
  const control = compact ? svg('mods/' + mod + '/shared/feedback.svg').size(18).text_color(t.foreground) : label;
  return button(t, 'feedback', control, action).accessibility_label(label)
    .tooltip('Сообщить о проблеме, предложить идею или задать вопрос на GitHub');
}

function check(t, id, label, checked, toggle) {
  return Checkbox.new('feedback-' + id).checked(checked).accessibility_label(label)
    .cursor_pointer().flex().items_center().gap(9).py(4)
    .child(row().size(18).flex_none().justify_center().rounded(4).border_1()
      .border_color(checked ? t.solid : t.muted).bg(checked ? t.solid : t.surface)
      .child(text(checked ? '✓' : '', 13, t.solid_foreground, 650)))
    .child(text(label, 14, t.foreground, 550))
    .on_change((checked, cx) => { toggle(checked, cx); cx.notify(); });
}

class FeedbackForm {
  constructor(view, mod, cx) {
    this.view = view;
    this.feedback = new Feedback(mod, view.feedbackContext());
    this.input = TextareaState.new({rows: 4, placeholder: 'Что произошло или что вы хотите предложить?'});
    this.input.on('change', (_, cx) => cx.notify());
    this.input.focus();
    this.run(cx, async () => {
      const receipt = await readTextFile(join(appHome(), 'mods', mod, '.sdd-herdr.json'));
      const {reader, version} = JSON.parse(receipt) ?? {};
      if (!reader?.startsWith('/')) throw Error('Установите мод командой sdd herdr install.');
      this.reader = reader;
      this.feedback.version = version;
    });
  }

  run(cx, action) {
    if (this.busy) return;
    this.busy = true;
    this.error = '';
    cx.spawn(async cx => {
      try {
        await action(cx);
      } catch (e) {
        this.error = e.message ?? String(e);
      } finally {
        this.busy = false;
        if (this.closed) await this.discard();
        else cx.notify();
      }
    });
  }

  async cli(...args) {
    const result = await exec(this.reader, ['herdr', 'feedback', ...args], {timeout: 40000});
    if (result.code !== 0) throw Error(result.stderr.trim() || 'Не удалось выполнить команду SDD CLI.');
    return JSON.parse(result.stdout);
  }

  toggle(checked, cx) {
    const f = this.feedback;
    f.includeContext = checked;
    if (checked && f.file && !f.snapshot) {
      this.run(cx, async cx => {
        try {
          const args = ['prepare', f.file];
          if (f.diagram) {
            // Only accept a frame painted for this request, never another tab.
            this.captureColor = '#' + Math.floor(Math.random() * 0x1000000).toString(16).padStart(6, '0');
            args.push('--diagram', this.captureColor);
            cx.notify();
            await cx.sleep(100);
            if (this.closed) return;
          }
          f.snapshot = await this.cli(...args);
        } catch (error) {
          f.includeContext = false;
          throw error;
        } finally {
          this.captureColor = null;
        }
      });
    }
  }

  async publish(request) {
    const {snapshot} = this.feedback;
    // With consent off we only need a private directory for this one call.
    const {directory} = snapshot ?? await this.cli('prepare');
    const dir = join(appHome(), 'cache', directory);
    const path = join(dir, '.issue.json');
    try {
      await writeTextFile(path, JSON.stringify(request), null);
      return await this.cli('publish', directory);
    } finally {
      // A local cleanup error must never turn a created issue into a retry.
      try {
        if (await fs.exists(path)) await fs.unlink(path);
        if (!snapshot) await fs.rmdir(dir);
      } catch {
        this.cleanupWarning = 'Не удалось удалить временные данные в ' + dir;
      }
    }
  }

  async discard() {
    const {snapshot} = this.feedback;
    if (!snapshot) return;
    this.feedback.snapshot = null;
    const dir = join(appHome(), 'cache', snapshot.directory);
    try {
      await Promise.all(snapshot.files.map(file => fs.unlink(join(dir, file.name))));
      if (snapshot.files.some(file => file.name.startsWith('assets/'))) await fs.rmdir(join(dir, 'assets'));
      await fs.rmdir(dir);
    } catch {
      this.cleanupWarning = 'Не удалось удалить временные данные в ' + dir;
      if (this.closed) console.warn(this.cleanupWarning);
    }
  }

  async dispose() {
    this.closed = true;
    this.input.release();
    this.editor?.release();
    if (!this.busy) await this.discard();
  }

  close() {
    if (this.feedback.sending || this.view.form !== this) return;
    if (this.preview) {
      this.editor?.release();
      this.editor = this.preview = null;
      this.input.focus();
      return;
    }
    this.view.form = null;
    this.dispose();
    (this.view.handle ?? this.view.focus).focus();
  }

  show(file, cx) {
    this.run(cx, async () => {
      if (!/\.(jpg|png)$/.test(file.name)) {
        const value = await fs.readFile(join(appHome(), 'cache', this.feedback.snapshot.directory, file.name), 'utf8');
        if (this.closed) return;
        this.editor = EditorState.new({value, readonly: true, soft_wrap: true, folding: false, line_numbers: false});
      }
      this.preview = file;
    });
  }

  context(t, form) {
    const f = this.feedback;
    if (f.version) form.child(check(t, 'version', 'Версия мода и SDD CLI · ' + f.version,
      f.includeVersion, checked => { f.includeVersion = checked; }));
    if (!this.reader || !(f.file || f.details.length)) return;
    form.child(check(t, 'include', 'Приложить контекст и файлы', f.includeContext, (value, cx) => this.toggle(value, cx)));
    if (f.diagram && !f.snapshot) form.child(text('При включении Herdr сделает снимок окна. Сохранится только область схемы. PNG можно проверить и исключить.', 13, t.muted).pl(27).flex_none());
    if (!f.includeContext) return;
    const list = col(7).p(12).rounded(8).flex_none().bg(tint(t));
    for (const {label, text: value} of f.details) {
      list.child(check(t, label, label, f.selected(label), checked => f.select(label, checked)))
        .child(text(value, 13, t.muted).pl(27));
    }
    for (const file of f.snapshot?.files ?? []) {
      const {name, size} = file;
      const label = name === diagramImage ? 'Снимок схемы · PNG' : name;
      list.child(row(8).flex_wrap()
        .child(check(t, name, label, f.selected(name), checked => f.select(name, checked)).flex_1())
        .child(text(Math.ceil(size / 1024) + ' КБ', 12, t.muted))
        .child(button(t, 'preview-' + name, 'Просмотр', cx => this.show(file, cx))));
      if (name === diagramImage && f.selected(name)) {
        list.child(image(join('cache', f.snapshot.directory, name)).w_full().h(136).flex_none())
          .child(text('PNG сохранится отдельно. После публикации прикрепите его к комментарию на GitHub вручную.', 13, t.foreground));
      }
    }
    if (f.snapshot?.diagramError) list.child(text(f.snapshot.diagramError, 13, t.blocked));
    if (f.snapshot?.skipped?.length) list.child(text('Недоступны или превышают лимит 25 МБ · ' +
      f.snapshot.skipped.join(', '), 13, t.blocked));
    const count = f.files.length;
    if (f.snapshot?.files.length) {
      list.child(text('Выбрано файлов · ' + count + ' из ' + f.snapshot.files.length, 13, t.foreground, 550));
    }
    if (f.documents.length) {
      const needsZip = f.needsZip;
      if (!needsZip) list.child(check(t, 'zip', 'Собрать ZIP для ручной загрузки', f.zip, checked => { f.zip = checked; }));
      list.child(text(f.zip || needsZip
        ? 'Документы останутся в локальном ZIP. После публикации прикрепите архив к обращению вручную.'
        : 'Выбранные документы будут опубликованы в тексте обращения.', 13, t.foreground));
    }
    form.child(list);
  }

  attachments(t, form, {diagram, archive}) {
    const file = (path, format, name) => {
      const show = cx => this.run(cx, () => showFeedbackFile(path, {
        platform: appWindow()?.platform, exec
      }));
      form.child(text(path, 13, t.muted).flex_none())
        .child(row(8).flex_none().flex_wrap()
          .child(button(t, 'show-' + format, 'Показать ' + name + ' в файловом менеджере', this.busy ? null : show))
          .child(button(t, 'copy-' + format, 'Скопировать путь к ' + format, cx => cx.write_to_clipboard(path))));
    };
    form.child(text('Вложения сохранены на компьютере. Прикрепите их вручную.', 15, t.foreground, 550));
    if (diagram) file(diagram, 'PNG', 'снимок');
    if (archive) file(archive, 'ZIP', 'архив');
    if (this.error) form.child(text(this.error, 14, t.blocked).flex_none());
    form.child(text('Проверьте, нет ли в файлах чувствительных данных. Файл станет общедоступным сразу после выбора, ещё до отправки комментария.', 14, t.blocked, 550).flex_none())
      .child(text('1. Нажмите «Открыть на GitHub» и прокрутите страницу до поля «Add a comment».', 14, t.foreground).flex_none())
      .child(text('2. Перетащите файл из файлового менеджера в поле или нажмите на скрепку слева под ним («Paste, drop, or click to add files»).', 14, t.foreground).flex_none())
      .child(text('3. Дождитесь загрузки всех вложений и нажмите «Comment». После этого удалите локальные копии.', 14, t.foreground).flex_none());
  }

  render(t, width, height) {
    const f = this.feedback;
    const form = col(11).id(this.preview ? 'feedback-preview' : 'feedback-content').min_h(0).overflow_y_scrollbar().p(20);
    const actions = row(8).flex_none().justify_end().flex_wrap();
    const close = label => button(t, 'feedback-close', label, () => this.close());
    if (this.preview) {
      form.child(text(this.preview.name, 17, t.foreground, 600));
      const content = this.editor ? Editor.new(this.editor) :
        image(join('cache', f.snapshot.directory, this.preview.name));
      form.child(content.w_full().h(Math.max(140, height - 190)).flex_none());
      actions.child(close('К обращению'));
    } else if (f.result) {
      const {url, archive, diagram} = f.result;
      form.child(text('Обращение опубликовано', 20, t.foreground, 650)).child(text(url, 14, t.accent));
      if (diagram || archive) this.attachments(t, form, f.result);
      actions.child(close('Закрыть')).child(button(t, 'open-issue', 'Открыть на GitHub', cx => cx.open_url(url), true));
    } else if (this.busy) {
      form.child(text(f.sending ? 'Публикую на GitHub…' : 'Готовлю данные…', 15, t.foreground));
    } else {
      const options = row(6).flex_wrap();
      for (const kind of kinds) options.child(button(t, 'kind-' + kind, kind, () => { f.kind = kind; }, kind === f.kind));
      form.child(text('Обратная связь · ' + f.mod, 19, t.foreground, 650).flex_none())
        .child(options.flex_none())
        .child(Textarea.new(this.input).h(108).flex_none().px(12).py(9).text_size(15).text_color(t.foreground)
          .rounded(8).border_1().border_color(t.accent).bg(t.surface));
      this.context(t, form);
      form.child(text('Это публичное обращение в ' + repository +
        '. Проверьте, нет ли в тексте и выбранных файлах паролей, персональных или других чувствительных данных.', 14, t.blocked, 550).flex_none());
      if (this.error) form.child(text(this.error, 14, t.blocked).flex_none());
      actions.child(close('Отмена'));
      const value = this.input.value();
      actions.child(button(t, 'publish-feedback', 'Опубликовать на GitHub', this.reader && value.trim() ? cx => {
        this.run(cx, async () => {
          await f.send(this.input.value(), request => this.publish(request));
          await this.discard();
        });
      } : null, true));
    }
    if (this.cleanupWarning) form.child(text(this.cleanupWarning, 13, t.blocked));
    form.child(actions);
    return div().id('feedback-shade').absolute().inset_0().flex().items_center().justify_center().bg('#070c1999')
      .on_mouse_down('left', (_, cx) => cx.stop_propagation())
      .on_click((_, cx) => cx.stop_propagation())
      .child(col().w(Math.min(650, width - 20)).max_h(height - 24).bg(t.popover)
        .border_1().border_color(t.border).rounded(12).shadow_lg().overflow_hidden().child(form));
  }
}
