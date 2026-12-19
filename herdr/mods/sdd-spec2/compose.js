import {div} from 'gpui-kit';
import {Textarea, TextareaState} from 'gpui-base';
import {agents, focused, hc, run, terminals} from 'herdr';
import {openingAgent, Question, questionError, ready, requestContext, topic} from './agent.js';
import {button, click, col, row, text, tint} from './article.js';

export function currentAgent(origin) {
  if (origin) return openingAgent(origin, focused()?.space, agents(), terminals());
}

export class QuestionForm {
  constructor(view) {
    this.view = view;
    this.question = new Question(requestContext(view.file, view.nav, view.selection));
    this.input = TextareaState.new({rows: 4, placeholder: 'Что вы хотите уточнить?'});
    this.input.on('change', (_, cx) => { cx.notify(); });
    this.input.focus();
  }

  close() {
    if (this.view.form !== this) return;
    this.view.form = null;
    this.input.release();
    this.view.focus.focus();
  }

  submit(cx) {
    const {view, question} = this;
    if (view.form !== this) return;
    const value = this.input.value().trim();
    if (!value) return;
    // hc can take several seconds. Keep the draft off screen until delivery
    // is confirmed so a refusal can restore the same input and context.
    view.form = null;
    view.sending = true;
    view.focus.focus();
    cx.spawn(async cx => {
      try {
        await question.send(value, {
          agent: () => currentAgent(view.origin), hc, run,
          onSent: () => {
            view.sending = false;
            this.input.release();
            cx.notify();
          }
        });
      } catch (error) {
        const report = questionError(error, question.sent);
        if (question.sent) {
          view.notice = {...report, label: 'Скопировать ошибку'};
        } else {
          view.sending = false;
          this.error = report;
          view.form = this;
          this.input.focus();
        }
        cx.notify();
      }
    });
  }

  render(t, width, height) {
    const {context} = this.question;
    const agent = currentAgent(this.view.origin);
    const path = topic(context);
    const details = col(5).flex_none().p(12).rounded(8).bg(tint(t))
      .child(text(path, 14, t.accent, 600));
    if (context.title) details.child(text(context.title, 15, t.foreground, 550));
    if (context.criterion) details.child(text(context.criterion, 14, t.foreground));
    if (context.quote) details.child(text('«' + context.quote + '»', 14, t.foreground));
    const file = context.file + (context.source && context.source !== 'spec.md' ? ' · ' + context.source : '');
    details.child(text(file, 12, t.muted).truncate().tooltip(file));
    const form = col(14).id('question-content').min_h(0).overflow_y_scrollbar().p(20)
      .child(text('Вопрос агенту', 20, t.foreground, 650).flex_none())
      .child(details)
      .child(Textarea.new(this.input).h(110).flex_none().px(12).py(9).text_size(15).text_color(t.foreground)
        .rounded(8).border_1().border_color(t.accent).bg(t.surface));
    const hint = !agent ? 'Сессия агента завершена. Отправка недоступна.'
      : agent.status === 'blocked' ? 'Агент ждёт вашего ответа в чате.'
      : !ready(agent) ? 'Агент работает. Вопрос можно отправить, когда он освободится.'
      : 'После отправки Herdr переключится на чат с агентом.';
    if (!this.error || !ready(agent)) form.child(text(hint, 13, t.muted).flex_none());
    if (this.error) {
      const error = this.error;
      form.child(col(7).flex_none().p(10).bg(t.surface).rounded(8)
        .child(row(8).flex_wrap()
          .child(text(error.message, 14, t.blocked, 550).flex_1())
          .child(button(t, 'copy-error', error.copied ? 'Скопировано' : 'Скопировать ошибку', cx => {
            cx.write_to_clipboard(error.full);
            error.copied = true;
          })))
        .child(text(error.details, 12, t.muted)));
    }
    const actions = row(8).flex_none().justify_end().flex_wrap()
      .child(button(t, 'cancel-question', 'Отмена', () => this.close()));
    if (agent) {
      const submit = ready(agent) && this.input.value().trim() ? cx => this.submit(cx) : null;
      actions.child(button(t, 'send-question', 'Отправить и перейти в чат', submit, true));
    }
    form.child(actions);
    return div().absolute().inset_0().flex().items_center().justify_center().bg('#070c1999')
      .child(click(div().absolute().inset_0(), 'question-shade', () => this.close()))
      .child(col().id('question').w(Math.min(600, width - 20)).max_h(height - 24).bg(t.popover)
        .border_1().border_color(t.border).rounded(12).shadow_lg().overflow_hidden()
        // The article underneath takes keyboard focus on mouse down, before click.
        .on_mouse_down('left', (_, cx) => cx.stop_propagation())
        .on_click((_, cx) => cx.stop_propagation()).child(form));
  }
}
