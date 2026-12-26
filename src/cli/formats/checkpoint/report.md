# Отчёт checkpoint

Ответ `checkpoint` включает `head`, `accepted_commit`, `checkpoint_ref`, `dirty`, `changes`, `status`, `diagnostics`, `exit_code`. Операции записи также сообщают `previous_accepted`, `created_commit` и `ref_updated`. Ссылка Git имеет вид `refs/sdd/checkpoints/<work_kind>/<change-id>/<worktree-key>` и относится к конкретному рабочему дереву. [Контракт контрольных точек](../../../skills/sdd-shared/references/api.md#git-checkpoint-operations).

[Все форматы SDD CLI](../../formats.md).
