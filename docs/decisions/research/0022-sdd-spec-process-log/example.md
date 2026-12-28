# От первого вопроса до готового плана

Пример для [проекта контрактов sdd-spec](contracts.md). Идентификаторы условны.
После каждой команды записи показан JSON для stdin. Строки ответов отдельно
помечены. Пример показывает, что сообщает автор и что достраивает CLI.

## Поручение и этап

`mise exec -- sdd skill spec start --change export`

```json
{
  "assignment": "Подготовь план выгрузки отчёта. Отчёт должен быть в CSV.",
  "decisions": [
    {"type":"decision","context":"Формат отчёта","decision":"Выгружать в CSV."}
  ]
}
```

CLI открывает сессию процесса и этап `brief`. Формат получает номер `J-1`.
Вопрос ещё никто не задавал. Автор пишет постановку в `spec.md` и вызывает
`mise exec -- sdd skill spec check --change export`. После успешной сверки
переходит к требованиям.

`mise exec -- sdd skill spec progress --change export`

```json
{"progress":"Определены цель и формат.","next_step":"Уточнить доставку.","next_stage":"requirements"}
```

## Частичный ответ

`mise exec -- sdd skill spec ask --change export`

```json
{"text":"Как и кому доставлять отчёт?","context":"От получателей зависит проверка доступа.","recommendation":"Дать заказчику ссылку на скачивание."}
```

CLI выдаёт `Q-1` и переходит в `waiting`. Автор задаёт вопрос и завершает ход.
Следующий `UserPromptSubmit` показывает, что получено сообщение. Его смысл
фиксирует автор.

`mise exec -- sdd skill spec decide --change export`

```json
{
  "actor":"user",
  "answer":"Отправляем по почте. Получателей обсудим отдельно.",
  "decisions":[
    {"type":"decision","question_id":"Q-1","context":"Доставка отчёта","decision":"Отправлять по почте."}
  ],
  "questions":[
    {"question_id":"Q-1","status":"partial","text":"Кому отправлять отчёт?"}
  ]
}
```

Ответ CLI при успешной записи четырёх событий одного действия
`answer_received → decision → question_updated → waiting_finished`

```json
{"ok":true,"event_ids":[31,32,33,34],"result":{"decision_ids":["J-2"],"question_ids":[],"status":"active"}}
```

В `read --change export` у `Q-1` осталась только нерешённая часть,
`next_question` равен `null`, `decision_ids` равен `["J-1","J-2"]`.
Если проекция не записалась после транзакции, вместо успешного ответа будет код 1.

```json
{"ok":false,"error":{"code":"projection_failed","message":"Не удалось заменить decisions.jsonl"},"event_ids":[31,32,33,34],"result":{"decision_ids":["J-2"],"question_ids":[],"status":"active"}}
```

В этом случае после устранения причины автор передаёт `{}` в `start` той же сессии.
В проекции по-прежнему два решения. После согласованной паузы автор возвращается
к оставшейся части вопроса.

`mise exec -- sdd skill spec ask --change export`

```json
{"question_id":"Q-1","text":"Кому отправлять отчёт?","context":"Способ доставки уже определён."}
```

`mise exec -- sdd skill spec decide --change export`

```json
{
  "actor":"user",
  "answer":"Только автору запроса.",
  "decisions":[
    {"type":"decision","question_id":"Q-1","context":"Получатели","decision":"Отправлять только автору запроса."}
  ],
  "questions":[{"question_id":"Q-1","status":"closed","reason":"Известны способ доставки и единственный получатель."}]
}
```

CLI выдаёт `J-3`. На один открытый вопрос приходятся два выбора для обсуждения
и два содержательных ответа. Длительность ожидания нельзя вывести из числа решений.

## Два рецензента и судья

Автор завершает требования, критерии, дизайн и план через `progress` и `check`.
Документы сохранены в Git. Пользователь просит ревью.

`mise exec -- sdd skill spec review start --change export`

```json
{"request":"Проведи независимое ревью плана.","scope":"Весь комплект и обработчик выгрузки."}
```

CLI возвращает `R-1`. Автор открывает две сессии. Пример для первой линзы
с предполагаемыми [параметрами запуска](journal.md#поручения-через-herdr) и
условным адресом `t7`. Текст поручения в примере сокращён.

```sh
mise exec -- sdd agent open-session --profile sdd-spec-reviewer --role sdd-spec.reviewer --review R-1 --lens consistency
mise exec -- sdd agent send-assignment t7 'Проверь согласованность export с ответами пользователя. Передай отчёт через report.'
```

`mise exec -- sdd skill spec report --change export --assignment A-1`

```json
{
  "status":"complete",
  "text":"Проверил решения и критерии. Критерий допускает отправку чужого отчёта.",
  "limitations":[],
  "findings":[
    {"location":"AC-delivery-1","basis":"J-3","problem":"Не определён отказ постороннему получателю.","impact":"Отчёт может уйти другому человеку.","measure":"Добавить сценарий отказа.","verification":"Проверить подмену адресата."}
  ]
}
```

Вторая линза `simplicity` независимо возвращает пустой список находок.

`mise exec -- sdd skill spec report --change export --assignment A-2`

```json
{"status":"complete","text":"Проверил простоту плана. Лишних этапов нет.","limitations":[],"findings":[]}
```

Судья получает оба исходных отчёта через `read --change export --review R-1`.

`mise exec -- sdd skill spec report --change export --assignment A-3`

```json
{
  "status":"complete",
  "text":"Пробел подтверждён. Требование об адресате уже принято.",
  "limitations":[],
  "judgments":[
    {"finding_ids":["A-1/1"],"problem":"confirmed","measure":"required","reason":"Подмена нарушает J-3.","verification":"Убедиться, что адресат не может быть заменён."}
  ]
}
```

Автор добавляет сценарий отказа, критерий и связь с задачей, повторяет сверку.

`mise exec -- sdd skill spec review finish --change export`

```json
{
  "review_id":"R-1",
  "summary":"Обе линзы завершены. Исправлено одно замечание.",
  "limitations":["Независимая проверка новой редакции не проводилась."],
  "outcomes":[
    {"finding_id":"A-1/1","status":"fixed","reason":"Добавлен AC-delivery-2.","verification":"AC-delivery-2 требует отказа при подмене, критерий включён в TASK-delivery."}
  ]
}
```

## Позднее изменение и завершение

Пользователь меняет решение. Старая редакция и отчёты `R-1` остаются в истории.

`mise exec -- sdd skill spec decide --change export`

```json
{
  "actor":"user",
  "answer":"Вместо почты пусть автор запроса скачивает отчёт в личном кабинете.",
  "decisions":[
    {"type":"revision","supersedes":"J-2","context":"Доставка отчёта","decision":"Дать автору запроса скачивание в личном кабинете вместо письма."}
  ]
}
```

CLI выдаёт `J-4`. В `decisions.jsonl` четыре строки. Действуют `J-1`, `J-3`
и `J-4`. Ссылка на `J-2` в `yaml trace` теперь вызовет ошибку сверки.

`mise exec -- sdd skill spec progress --change export`

```json
{"progress":"Изменён способ доставки.","next_step":"Обновить сценарии выдачи отчёта.","next_stage":"requirements","reason":"Пересмотр по J-4 затронул права доступа."}
```

Автор пересматривает требования, критерии, дизайн и план, проходит этапы вперёд,
проверяет связи и фиксирует документы в Git. В сводке остаётся видно, к какой
редакции относится `R-1`.

`mise exec -- sdd skill spec finish --change export`

```json
{"status":"completed","summary":"План выгрузки CSV готов.","requirements_complete":true,"assessment":"Учтены формат, скачивание автором и отказ другим пользователям. Открытых вопросов нет."}
```

После успешной сверки `read` возвращает `status: completed`, `stage: plan`,
`ready: true`. Сессия автора больше не привязана к изменению. В другой рабочей
копии из Git читаются документы и история `J-1…J-4`. `state` там равен `null`.
