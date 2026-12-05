# Состояние независимой сессии — `session.json`

Во внешнем каталоге сессии CLI хранит `session.json`, рабочий каталог `work/` и копию отправленного запроса. В `session.json` записаны имя исполнителя `worker_id`, адрес терминала `terminal_address`, рабочие пути, `selection` и `launch_arguments`. Команды используют сохранённые значения `HC_SESSION` и `HC_SOCKET` и проверяют по адресу имя и аргументы запущенного процесса.

[Контракт независимой сессии](../../../skills/sdd-architect/references/agent-session.md).

[Все форматы SDD CLI](../../formats.md).
