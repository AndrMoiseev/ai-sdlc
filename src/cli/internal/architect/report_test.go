package architect

import "testing"

func TestReportReferences(t *testing.T) {
	shared := func(path string) bool { return path == "../../../../modules.yaml" }
	for _, content := range []string{
		"# Границы модулей\n\nПроверили 4 из 12 зон. В `src/shop/Order.kt` заказ зависит от цен.",
		"[Модули](../../../../modules.yaml#shop) и [заказы](#orders)",
		"[Заказы][tree]\n\n[tree]: ../../../../modules.yaml",
	} {
		if err := checkReportMarkdown([]byte(content), shared); err != nil {
			t.Errorf("rejected %q: %v", content, err)
		}
	}
	for _, content := range []string{
		"", "`~/draft`", "`/home/user/note`", "`$HOME/note`", "`${HOME}/file`",
		"См. .sdd/architect/audits", "«/home/user/details»", "metrics/architecture-indicators.json", "logs/tool.log", "вывод в `collection.json`", "см. `selections/groups.jsonl`",
		"[история](file:///home/user/log)", "[данные](%2Fhome%2Fuser%2Flog)",
		"[личное](../../../../../notes)", "[файл](report-draft.md)", "![график](~/graph.png)",
		"<file:///var/data>", "<a href='note'>note</a>", "[примечание][n]\n\n[n]: ../../../../../note",
		"[unused]: ../../../../../note", "[label](//localhost/secret)", "[источник](https://localhost/private)",
		"[note](#section \"~/file\")", "&#47;home/user", "`file:///tmp/note`",
	} {
		if err := checkReportMarkdown([]byte(content), shared); err == nil {
			t.Errorf("accepted %q", content)
		}
	}
}
