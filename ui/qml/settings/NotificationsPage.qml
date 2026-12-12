import QtQuick
import ProdPanel

Column {
    id: page
    required property var ui
    // Restored by the "Restore defaults" button.
    readonly property var keys: ["notifications.enabled", "notifications.task_lead_minutes", "notifications.morning",
        "notifications.evening", "notifications.github_ci", "notifications.github_reviews", "notifications.github_merged",
        "general.check_updates"]
    readonly property var tr: ui.tr
    readonly property bool on: ui.get("notifications.enabled") === true
    // Other times can be written in config.toml.
    function times(list) {
        return list.map(t => ({ value: t, text: t })).concat({ value: "", text: tr.t("common.off") })
    }

    SSwitch { ui: page.ui; label: page.tr.t("set.notify"); key: "notifications.enabled" }
    Column {
        width: parent.width
        enabled: page.on
        opacity: enabled ? 1 : 0.45
        SSegments {
            ui: page.ui; label: page.tr.t("set.notify_lead"); key: "notifications.task_lead_minutes"
            options: [5, 15, 30, 60].map(m => ({ value: m, text: `${m} ${page.tr.t("unit.minute")}` }))
                .concat({ value: 0, text: page.tr.t("set.notify_at_due") })
        }
        SSegments { ui: page.ui; label: page.tr.t("set.notify_morning"); key: "notifications.morning"; options: page.times(["07:00", "08:00", "09:00", "10:00"]) }
        SSegments { ui: page.ui; label: page.tr.t("set.notify_evening"); key: "notifications.evening"; options: page.times(["17:00", "18:00", "18:30", "19:00", "20:00"]) }
        SSwitch { ui: page.ui; label: page.tr.t("set.notify_ci"); key: "notifications.github_ci" }
        SSwitch { ui: page.ui; label: page.tr.t("set.notify_reviews"); key: "notifications.github_reviews" }
        SSwitch { ui: page.ui; label: page.tr.t("set.notify_merged"); key: "notifications.github_merged" }
    }
    // Also shown at the foot of the sidebar, so it does not wait on the switch above.
    SSwitch { ui: page.ui; label: page.tr.t("set.check_updates"); key: "general.check_updates" }
}
