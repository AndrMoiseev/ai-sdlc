# Команды SDD CLI

| Было | Стало |
|---|---|
| `sdd version` | `sdd version` |
| `sdd modules lint` | `sdd lint kotlin-modules` |
| `sdd setup audit` | `sdd skill setup audit-project` |
| `sdd setup progress` | `sdd skill setup progress` |
| `sdd setup jvm-step` | `sdd skill setup check-jvm-step` |
| `sdd setup typespec` | `sdd skill setup inspect-typespec` |
| `sdd setup detekt` | `sdd skill setup check-detekt` |
| `sdd setup inspect` | `sdd skill setup inspect-roles` |
| `sdd setup plan` | `sdd skill setup plan-roles` |
| `sdd setup apply` | `sdd skill setup apply-roles` |
| `sdd setup collection` | `sdd skill setup set-collection-scope` |
| `sdd setup session` | `sdd skill setup configure-session` |
| `sdd architect metrics policy` | `sdd skill architect read-policy` |
| `sdd architect metrics collection-settings` | `sdd skill architect read-collection-settings` |
| `sdd architect metrics configure` | `sdd skill architect configure-collection` |
| `sdd architect metrics collect` | `sdd skill architect collect-metrics` |
| `sdd architect metrics evidence` | `sdd skill architect read-evidence` |
| `sdd architect metrics status` | `sdd skill architect show-project-status` |
| `sdd architect metrics rank` | `sdd skill architect rank-recommendations` |
| `sdd architect audit-state read` | `sdd skill architect read-audit-state` |
| `sdd architect audit-state check` | `sdd skill architect check-audit-state` |
| `sdd architect audit-state write` | `sdd skill architect write-audit-state` |
| `sdd session open` | `sdd skill architect open-session` |
| `sdd session send` | `sdd skill architect send-assignment` |
| `sdd session wait` | `sdd skill architect wait-session` |
| `sdd session inspect` | `sdd skill architect inspect-session` |
| `sdd session interrupt` | `sdd skill architect interrupt-session` |
| `sdd session result` | `sdd skill architect read-session-result` |
| `sdd session close` | `sdd skill architect close-session` |
| `sdd simplicity` | `sdd skill spec render-simplicity-instructions` |
| `sdd explorer create-directory` | `sdd skill spec create-explorer-directory` |
| `sdd explorer save-request` | `sdd skill spec save-explorer-request` |
| `sdd explorer save-artifact` | `sdd skill spec save-explorer-artifact` |
| `sdd explorer save-result` | `sdd skill spec save-explorer-result` |
| `sdd explorer recover` | `sdd skill spec recover-explorer-result` |
| `sdd apply --request FILE`, `operation=validate` | `sdd skill apply validate` |
| `sdd apply --request FILE`, `operation=initialize` | `sdd skill apply initialize` |
| `sdd apply --request FILE`, `operation=read` | `sdd skill apply read` |
| `sdd apply --request FILE`, `operation=audit` | `sdd skill apply audit` |
| `sdd apply --request FILE`, `operation=read_object` | `sdd skill apply read-object` |
| `sdd apply --request FILE`, `operation=available` | `sdd skill apply list-available-tasks` |
| `sdd apply --request FILE`, `operation=resolve_agent` | `sdd skill apply resolve-agent` |
| `sdd apply --request FILE`, `operation=explorer_basis` | `sdd skill apply read-explorer-basis` |
| `sdd apply --request FILE`, `operation=event` | `sdd skill apply event` |
| `sdd apply --request FILE`, `operation=recover_lock` | `sdd skill apply recover-lock` |
| `sdd apply --request FILE`, `operation=dashboard` | `sdd skill apply render-dashboard` |
| `sdd apply --request FILE`, `operation=serve` | `sdd skill apply serve-dashboard` |
| `sdd apply --request FILE`, `operation=stop_server` | `sdd skill apply stop-dashboard` |
| `sdd apply --request FILE`, `operation=help`, также `--help-operation` и `--help-event` | `sdd skill apply help` |
| `sdd check --stage documents` | `sdd skill shared check-documents` |
| `sdd check --stage plan` | `sdd skill shared check-plan` |
| `sdd resolve-agent` | `sdd skill shared resolve-agent` |
| `sdd explorer validate` | `sdd skill shared validate-explorer-assignment` |
| `sdd checkpoint inspect` | `sdd skill shared inspect-checkpoint` |
| `sdd checkpoint initialize` | `sdd skill shared initialize-checkpoint` |
| `sdd checkpoint accept` | `sdd skill shared accept-checkpoint` |
| `sdd checkpoint create` | `sdd skill shared create-checkpoint` |
