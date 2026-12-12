import QtQuick
import ProdPanel

Column {
    id: page
    required property var ui
    // Restored by the "Restore defaults" button.
    readonly property var keys: ["panel.private", "panel.widgets", "panel.stats", "tasks.keep_hours"]
    readonly property var tr: ui.tr
    SSwitch { ui: page.ui; label: page.tr.t("set.private"); key: "panel.private" }
    SOrder { ui: page.ui; label: page.tr.t("set.widgets"); key: "panel.widgets"; prefix: "widget."; all: Object.keys(page.ui.registry.widgets) }
    SOrder { ui: page.ui; label: page.tr.t("widget.stats"); key: "panel.stats"; prefix: "stats."; max: 4; all: Object.keys(page.ui.registry.stats) }
    SSegments {
        ui: page.ui; label: page.tr.t("set.tasks_keep"); key: "tasks.keep_hours"
        options: [1, 3, 24].map(h => ({ value: h, text: `${h} ${page.tr.t("unit.hour")}` }))
            .concat({ value: 0, text: page.tr.t("tasks.keep_forever") })
    }
}
