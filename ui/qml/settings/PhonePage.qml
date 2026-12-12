import QtQuick
import ProdPanel

// Pair phones with a QR code and list the paired ones. See docs/PROTOCOLO_MOVIL.md.
Column {
    id: page
    required property var ui
    readonly property var tr: ui.tr
    readonly property var phone: backend.snapshot.phone ?? null
    readonly property var pairing: phone?.pairing ?? null
    readonly property var devices: phone?.devices ?? []
    readonly property var firewall: phone?.firewall ?? null
    spacing: 0

    // Seconds left on the code, ticking only while it is shown.
    property int secondsLeft: 0
    Timer {
        running: !!page.pairing
        interval: 1000; repeat: true; triggeredOnStart: true
        onTriggered: page.secondsLeft = Math.max(0, Math.round((Date.parse(page.pairing.expires) - Date.now()) / 1000))
    }

    PText {
        theme: page.ui.theme
        width: parent.width
        visible: !page.phone
        text: page.tr.t("phone.unavailable")
        wrapMode: Text.Wrap; elide: Text.ElideNone
        secondary: true
    }

    SRow {
        ui: page.ui
        visible: !!page.phone && !page.pairing
        label: page.tr.t("phone.pair_hint")
        SButton { ui: page.ui; text: page.tr.t("phone.pair"); onClicked: backend.pair(true) }
    }

    // The system firewall keeps phones out: open it with the system's consent.
    Column {
        visible: !!page.firewall && (page.firewall.blocked || page.firewall.error === "failed")
        width: parent.width
        topPadding: 12; bottomPadding: 12
        spacing: 8
        PText {
            theme: page.ui.theme
            width: parent.width
            text: page.tr.t("phone.firewall_blocked")
            font.weight: Font.DemiBold
            wrapMode: Text.Wrap; elide: Text.ElideNone
        }
        PText {
            theme: page.ui.theme
            width: parent.width
            readonly property string error: page.firewall?.error ?? ""
            text: error === "failed" ? page.tr.t("phone.firewall_failed")
                : error === "cancelled" ? page.tr.t("phone.firewall_cancelled")
                : page.tr.t("phone.firewall_detail")
            color: error ? page.ui.theme.priority(3) : page.ui.theme.ink2
            wrapMode: Text.Wrap; elide: Text.ElideNone
        }
        // What to type when the system could not ask (no polkit agent).
        TextEdit {
            visible: !!page.firewall?.command
            width: parent.width
            text: page.firewall?.command ?? ""
            readOnly: true; selectByMouse: true
            wrapMode: TextEdit.Wrap
            font.family: "monospace"; font.pixelSize: 12
            color: page.ui.theme.ink
            selectionColor: page.ui.theme.alpha(page.ui.theme.accent, 0.4)
        }
        SButton {
            ui: page.ui
            text: page.firewall?.busy ? page.tr.t("phone.firewall_waiting") : page.tr.t("phone.firewall_allow")
            enabled: !page.firewall?.busy
            onClicked: backend.allowFirewall()
        }
    }

    // The code: the phone's camera reads it from the screen.
    Item {
        visible: !!page.pairing
        width: parent.width
        height: qr.height + 40
        Rectangle {
            id: qr
            readonly property var rows: page.pairing?.qr ?? []
            readonly property int cell: Math.max(3, Math.floor(232 / Math.max(1, rows.length)))
            y: 20
            width: rows.length * cell + 2 * 4 * cell // four modules of quiet zone
            height: width
            radius: 8; antialiasing: true
            color: "white"
            Repeater {
                model: qr.rows
                Row {
                    required property string modelData
                    required property int index
                    x: 4 * qr.cell; y: (index + 4) * qr.cell
                    Repeater {
                        model: modelData.length
                        Rectangle {
                            required property int index
                            width: qr.cell; height: qr.cell
                            color: modelData[index] === "1" ? "black" : "transparent"
                        }
                    }
                }
            }
        }
        Column {
            anchors { left: qr.right; leftMargin: 24; right: parent.right; verticalCenter: qr.verticalCenter }
            spacing: 10
            PText {
                theme: page.ui.theme
                width: parent.width
                text: page.tr.t("phone.scan")
                font.pixelSize: 15; font.weight: Font.DemiBold
                wrapMode: Text.Wrap; elide: Text.ElideNone
            }
            PText {
                theme: page.ui.theme
                width: parent.width
                text: page.tr.t("phone.scan_detail")
                wrapMode: Text.Wrap; elide: Text.ElideNone
                secondary: true
            }
            PText {
                theme: page.ui.theme
                text: `${Math.floor(page.secondsLeft / 60)}:${String(page.secondsLeft % 60).padStart(2, "0")}`
                secondary: true
            }
            SButton { ui: page.ui; text: page.tr.t("phone.cancel"); onClicked: backend.pair(false) }
        }
    }

    // It cannot listen: say why, and where to change the port.
    PText {
        theme: page.ui.theme
        width: parent.width
        topPadding: 8; bottomPadding: 8
        visible: !!page.phone?.error
        text: page.tr.t("phone.port_error", { port: page.phone?.port ?? 0 })
        color: page.ui.theme.priority(3)
        wrapMode: Text.Wrap; elide: Text.ElideNone
    }

    Repeater {
        model: page.devices
        SRow {
            required property var modelData
            ui: page.ui
            label: `${modelData.name || page.tr.t("phone.unnamed")}  ·  ${page.tr.t("phone.seen", { when: page.ago(modelData.last_seen) })}`
            SButton { ui: page.ui; text: page.tr.t("phone.unpair"); onClicked: backend.unpair(modelData.id) }
        }
    }

    function ago(iso) {
        const min = Math.max(0, Math.round((Date.now() - Date.parse(iso)) / 60000))
        if (min < 2) return tr.t("phone.now")
        if (min < 60) return tr.n("phone.minutes_ago", min)
        if (min < 48 * 60) return tr.n("phone.hours_ago", Math.round(min / 60))
        return tr.n("phone.days_ago", Math.round(min / 1440))
    }
}
