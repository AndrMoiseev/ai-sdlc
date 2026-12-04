# Политика анализа — `analysis_policy`

Пороги измерений, правила отбора и ранжирования. Полный снимок политики сохраняется в `collection.json`. [Схема CLI](../../internal/architect/assets/analysis-policy.schema.json) · [Встроенные значения](../../internal/architect/assets/analysis-policy.json)

Политика определяет, какие измерения попадут в выборки. Сверяйте результаты аудита со снимком из [манифеста сбора](collection.md).

В настройках проекта можно переопределить отдельные пороги. Например, этот фрагмент задаёт минимальное число участников цикла. Чтобы увидеть значение для проекта, выполните `sdd skill architect read-policy --get signals.cycle.minimum_members`.

```json
{"signals": {"cycle": {"minimum_members": 3}}}
```

[Все форматы SDD CLI](../../formats.md).
