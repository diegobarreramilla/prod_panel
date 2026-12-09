import QtQuick
import ProdPanel

Column {
    id: page
    required property var ui
    // Restored by the "Restore defaults" button.
    readonly property var keys: ["panel.header", "panel.private", "panel.ring", "panel.chart", "panel.weeks", "panel.repos_count", "panel.widgets", "panel.stats"]
    readonly property var tr: ui.tr
    SSwitch { ui: page.ui; label: page.tr.t("set.header"); key: "panel.header" }
    SSwitch { ui: page.ui; label: page.tr.t("set.private"); key: "panel.private" }
    SSwitch { ui: page.ui; label: page.tr.t("set.ring"); key: "panel.ring" }
    SSwitch { ui: page.ui; label: page.tr.t("set.chart"); key: "panel.chart" }
    SSlider { ui: page.ui; label: page.tr.t("set.weeks"); key: "panel.weeks"; from: 8; to: 52 }
    SSlider { ui: page.ui; label: page.tr.t("set.repos_count"); key: "panel.repos_count"; from: 1; to: 15 }
    SOrder { ui: page.ui; label: page.tr.t("set.widgets"); key: "panel.widgets"; prefix: "widget."; all: Object.keys(page.ui.registry.widgets) }
    SOrder { ui: page.ui; label: page.tr.t("widget.stats"); key: "panel.stats"; prefix: "stats."; all: Object.keys(page.ui.registry.stats) }
}
