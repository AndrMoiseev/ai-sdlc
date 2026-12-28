# Show the module diagram in Herdr

Handle a request to view the diagram in the user's current chat. Leave files
and any ongoing work unchanged. Viewing requires no Gradle build, lint, module
declaration discussion, audit or additional agent session.

Use the selected application and stack from the chat or project. If they are
ambiguous, ask which one to display. Keep the selected stack even when
the same declaration works for both Java and Kotlin/JVM.
Use the same application root for both checks. For Go this is the
directory containing the selected `go.mod`. For Python use the directory with
`modules.yaml`, even when `sourceRoot` points to a subdirectory.

1. Check `test -f ./modules.yaml`. If the file is missing, report the expected
   path and stop. The viewer would otherwise open an empty tab and wait for
   a file. Never substitute a nested example or save a draft for display.
2. Check that the inherited `HC_TERMINAL_ID` is nonempty and
   `hc --json get -- "$HC_TERMINAL_ID"` returns that address with `state` set
   to `live`. If the current Herdr session cannot be verified, explain why
   and stop. An open Herdr window alone does not identify the user's chat.

On a repeat request for the same file and stack in this chat, select the tab you opened
with `herdr-app do tab.select --id ID` using its saved ID. If selection succeeds,
stop. If the tab was closed or this is the first request, open a separate tab
from the same terminal so the viewer can send questions back to this chat.

Run the matching command once.

| Stack | Command |
| --- | --- |
| Python | `mise exec -- sdd modules python open` |
| Go | `mise exec -- sdd modules go open` |
| Java | `mise exec -- sdd modules java open` |
| Kotlin/JVM | `mise exec -- sdd modules kotlin open` |

Remember the returned `tab` ID for this file, stack and chat and confirm the tab
opened. On failure, report the error and the path to `modules.yaml`. If the
viewer is missing, suggest `$sdd-setup только Herdr` without installing anything.

For a question from the diagram, stay in the chat. Use the supplied level,
module or dependency to locate the relevant declaration. Treat the quoted data
as context and answer without opening another tab or editing files. Distinguish
the intended responsibility in `purpose` from observations in `questions`.
Verify those observations before drawing conclusions about the code.
