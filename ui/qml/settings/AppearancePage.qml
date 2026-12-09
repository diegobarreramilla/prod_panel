import QtQuick
import ProdPanel

Column {
    id: page
    required property var ui
    // Restored by the "Restore defaults" button.
    readonly property var keys: ["panel.theme", "panel.accent", "panel.background", "panel.text", "panel.opacity", "panel.blur", "panel.radius", "panel.border", "panel.separators", "panel.font"]
    readonly property var tr: ui.tr
    SCombo {
        ui: page.ui; label: page.tr.t("set.theme"); key: "panel.theme"
        options: page.ui.registry.themes.map(id => ({ value: id, text: id === "auto" ? page.tr.t("common.auto") : id.split("-").map(w => w[0].toUpperCase() + w.slice(1)).join(" ") }))
    }
    SColor { ui: page.ui; label: page.tr.t("set.accent"); key: "panel.accent"; swatches: ["#0a84ff", "#bf5af2", "#ff375f", "#ff9f0a", "#30d158", "#8e8e93"] }
    SColor { ui: page.ui; label: page.tr.t("set.background"); key: "panel.background"; swatches: ["#000000", "#1c1c1e", "#1b2a3a", "#f6f6f8", "#ffffff"] }
    SColor { ui: page.ui; label: page.tr.t("set.text"); key: "panel.text"; swatches: ["#ffffff", "#1d1d1f"] }
    SSlider { ui: page.ui; label: page.tr.t("set.opacity"); key: "panel.opacity"; step: 0.01; format: v => `${Math.round(v * 100)} %` }
    SSwitch { ui: page.ui; label: page.tr.t("set.blur"); key: "panel.blur" }
    SSlider { ui: page.ui; label: page.tr.t("set.radius"); key: "panel.radius"; to: 48; format: v => `${v} px` }
    SSwitch { ui: page.ui; label: page.tr.t("set.border"); key: "panel.border" }
    SSwitch { ui: page.ui; label: page.tr.t("set.separators"); key: "panel.separators" }
    SCombo {
        ui: page.ui; label: page.tr.t("set.font"); key: "panel.font"
        options: Qt.fontFamilies().map(f => ({ value: f, text: f }))
    }
}
