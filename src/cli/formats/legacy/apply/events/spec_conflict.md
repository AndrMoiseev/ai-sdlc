# Событие spec_conflict

Сохранить воспроизведение противоречия с контрактом и вернуть работу на спецификацию.

В [событии исполнения](../event.md) задайте `type: "spec_conflict"`. Укажите идентификатор задачи в `task_id`.

Обязательные поля `payload` — `reproduction`, `criteria`, `contract`.

Условия перехода показывает `sdd legacy apply help --event spec_conflict`.

[Все форматы SDD CLI](../../../../formats.md).
