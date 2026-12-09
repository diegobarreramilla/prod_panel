import QtQuick
import ProdPanel

Column {
    id: page
    required property var ui
    // Restored by the "Restore defaults" button.
    readonly property var keys: ["tracking.daily_goal_hours", "tracking.idle_minutes", "tracking.editors", "tracking.roots", "github.poll_seconds"]
    readonly property var tr: ui.tr
    SSlider { ui: page.ui; label: page.tr.t("set.goal"); key: "tracking.daily_goal_hours"; from: 0.5; to: 12; step: 0.5; format: v => page.tr.duration(v * 3600) }
    SSlider { ui: page.ui; label: page.tr.t("set.idle"); key: "tracking.idle_minutes"; from: 1; to: 60; format: v => `${v} ${page.tr.t("unit.minute")}` }
    SSlider { ui: page.ui; label: page.tr.t("set.poll"); key: "github.poll_seconds"; from: 30; to: 900; step: 30; format: v => v < 60 ? `${v} ${page.tr.t("unit.second")}` : `${v / 60} ${page.tr.t("unit.minute")}` }
    SSwitch { ui: page.ui; label: page.tr.t("set.editors"); key: "tracking.editors" }
    SRow {
        id: roots
        ui: page.ui; label: page.tr.t("set.roots")
        readonly property string value: (page.ui.get("tracking.roots") ?? []).join(", ")
        SField {
            ui: page.ui
            width: 300
            Accessible.name: roots.label
            text: roots.value
            placeholderText: page.tr.t("set.roots_hint")
            onEditingFinished: if (text !== roots.value) page.ui.set("tracking.roots", text.split(",").map(s => s.trim()).filter(s => s))
        }
    }
}
