import QtQuick
import ProdPanel

// The phone's settings, in a sheet: theme, language, the paired PC and
// privacy. Few on purpose; the rest follows the PC or needs no choosing.
Sheet {
    id: root
    required property I18n tr
    required property var snap
    required property date now
    readonly property var cfg: snap.config ?? ({})
    readonly property var pc: snap.pc ?? null
    readonly property Registry registry: Registry {}
    readonly property SyncStatus status: SyncStatus {}
    property bool pairing: false // a link was sent and no answer came yet
    signal licensesRequested()
    readonly property var gh: snap.github ?? ({})
    readonly property var login: gh.login ?? null
    readonly property string user: snap.github_user ?? ""

    onSnapChanged: if (pairing && (pc || snap.pair_error)) pairing = false
    onClosed: link.text = ""

    function themeName(id) {
        if (id === "auto") return tr.t("common.auto")
        return id.split("-").map(w => w[0].toUpperCase() + w.slice(1)).join(" ")
    }
    function pair(uri) {
        pairing = true
        backend.pair(uri)
    }

    component Toggle: Item {
        id: row
        property alias text: label.text
        property bool on: false
        signal toggled()
        width: parent.width; height: 48
        PText {
            id: label
            theme: root.theme
            anchors { left: parent.left; right: knob.left; rightMargin: 12; verticalCenter: parent.verticalCenter }
            tabular: false; font.pixelSize: 14
            wrapMode: Text.Wrap; elide: Text.ElideNone
        }
        Rectangle { // a switch
            id: knob
            anchors { right: parent.right; verticalCenter: parent.verticalCenter }
            width: 46; height: 28; radius: root.theme.corner(14)
            antialiasing: radius > 0
            color: row.on ? root.theme.accent : root.theme.track
            Behavior on color { ColorAnimation { duration: 150 } }
            Rectangle {
                x: row.on ? knob.width - width - 3 : 3; y: 3
                width: 22; height: 22; radius: root.theme.corner(11)
                antialiasing: radius > 0
                color: row.on ? root.theme.surface : root.theme.ink2
                Behavior on x { NumberAnimation { duration: 150 } }
            }
            Accessible.role: Accessible.CheckBox
            Accessible.checked: row.on
            Accessible.name: label.text
            TapHandler { margin: 10; onTapped: row.toggled() }
        }
    }

    component Section: PText {
        theme: root.theme; secondary: true
        font.pixelSize: 12; font.weight: Font.DemiBold
        topPadding: 6
    }

    Column {
        width: parent.width
        spacing: 14

        Item {
            width: parent.width; height: 32
            PText {
                theme: root.theme
                anchors.verticalCenter: parent.verticalCenter
                text: root.theme.title(root.tr.t("mobile.settings"))
                font.pixelSize: 20; font.weight: Font.DemiBold; tabular: false
            }
            PText {
                theme: root.theme
                anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                text: root.tr.t("mobile.done")
                color: root.theme.accent; font.pixelSize: 15; font.weight: Font.DemiBold; tabular: false
                Accessible.role: Accessible.Button
                Accessible.name: text
                TapHandler { margin: 14; onTapped: root.close() }
            }
        }

        Section { text: root.theme.title(root.tr.t("set.theme")) }
        Flow {
            width: parent.width
            spacing: 8
            Repeater {
                model: root.registry.themes
                MChip {
                    required property string modelData
                    readonly property var preset: root.theme.presets[modelData]
                    theme: root.theme
                    text: root.themeName(modelData)
                    selected: (root.cfg.panel?.theme ?? "auto") === modelData
                    swatch: preset ? [preset.surface, preset.accent] : []
                    onPicked: backend.set("panel.theme", modelData)
                }
            }
        }
        Row { // the accent: the theme's own, or one of the desktop's
            id: accents
            spacing: 12
            readonly property string current: root.cfg.panel?.accent ?? ""
            readonly property string own: root.theme.presets[root.cfg.panel?.theme ?? "auto"]?.accent ?? "#0a84ff"
            Repeater {
                model: ["", "#0a84ff", "#bf5af2", "#ff375f", "#ff9f0a", "#30d158", "#8e8e93"]
                Rectangle {
                    required property string modelData
                    readonly property bool picked: accents.current.toLowerCase() === modelData
                    width: 32; height: 32; radius: 16
                    antialiasing: true
                    color: "transparent"
                    border { width: picked ? 2 : 0; color: root.theme.ink }
                    Rectangle {
                        anchors.centerIn: parent
                        width: 24; height: 24; radius: 12
                        antialiasing: true
                        color: modelData === "" ? accents.own : modelData
                    }
                    Accessible.role: Accessible.RadioButton
                    Accessible.checked: picked
                    Accessible.name: modelData === "" ? root.tr.t("common.auto") : modelData
                    TapHandler { margin: 4; onTapped: backend.set("panel.accent", parent.modelData) }
                }
            }
        }
        Toggle { // with a PC, the same look on both
            visible: !!root.pc
            text: root.tr.t("mobile.sync_look")
            on: root.cfg.phone?.sync_look ?? true
            onToggled: backend.set("phone.sync_look", !on)
        }

        Section { text: root.theme.title(root.tr.t("page.language")) }
        Flow {
            width: parent.width
            spacing: 8
            Repeater {
                model: [{ code: "auto", name: root.tr.t("common.auto") }].concat(backend.locales())
                MChip {
                    required property var modelData
                    theme: root.theme
                    text: modelData.name
                    selected: (root.cfg.general?.language ?? "auto") === modelData.code
                    onPicked: backend.set("general.language", modelData.code)
                }
            }
        }

        Section { text: root.theme.title(root.tr.t("mobile.computer")) }
        Column { // paired: how it goes, and what to do
            visible: !!root.pc
            width: parent.width
            spacing: 12
            PText {
                theme: root.theme
                width: parent.width
                text: root.pc ? root.pc.name : ""
                font.pixelSize: 16; font.weight: Font.Medium; tabular: false
            }
            PText {
                theme: root.theme; secondary: true
                width: parent.width; wrapMode: Text.Wrap
                text: root.pc ? root.status.text(root.pc, root.tr, root.now) : ""
                color: root.pc?.error_code ? root.theme.high : root.theme.ink2
            }
            PText { // it may have moved: it is looked for, and scanning again keeps everything
                theme: root.theme; secondary: true
                width: parent.width; wrapMode: Text.Wrap; elide: Text.ElideNone
                visible: ["offline", "no_answer"].indexOf(root.pc?.error_code ?? "") >= 0
                text: root.tr.t("mobile.rescan_hint")
            }
            Flow {
                width: parent.width
                spacing: 8
                MChip { theme: root.theme; text: root.tr.t("mobile.sync"); onPicked: backend.sync() }
                MChip { theme: root.theme; text: root.tr.t("phone.unpair"); tint: root.theme.high; onPicked: backend.unpair() }
            }
        }
        Column { // not paired: how to
            visible: !root.pc
            width: parent.width
            spacing: 12
            PText {
                theme: root.theme; secondary: true
                width: parent.width; wrapMode: Text.Wrap; elide: Text.ElideNone
                text: root.tr.t("mobile.pair_hint")
            }
            Rectangle {
                width: parent.width; height: 44
                radius: root.theme.corner(10)
                antialiasing: radius > 0
                color: root.theme.track
                border { width: link.activeFocus ? 1.5 : 0; color: root.theme.accent }
                TextInput {
                    id: link
                    anchors { fill: parent; leftMargin: 14; rightMargin: 14 }
                    verticalAlignment: TextInput.AlignVCenter
                    color: root.theme.ink
                    selectionColor: root.theme.accent
                    font.family: root.theme.family; font.pixelSize: 14
                    inputMethodHints: Qt.ImhUrlCharactersOnly | Qt.ImhNoPredictiveText
                    clip: true
                    onAccepted: if (/^prodpanel:\/\//.test(text.trim())) root.pair(text.trim())
                    Accessible.name: root.tr.t("mobile.paste")
                }
                PText {
                    theme: root.theme; secondary: true
                    anchors { left: parent.left; leftMargin: 14; right: parent.right; rightMargin: 14; verticalCenter: parent.verticalCenter }
                    visible: link.text === "" && !link.activeFocus
                    text: root.tr.t("mobile.paste"); tabular: false
                }
            }
            Row {
                spacing: 14
                MChip {
                    theme: root.theme
                    text: root.tr.t("phone.pair")
                    enabled: /^prodpanel:\/\//.test(link.text.trim()) && !root.pairing
                    opacity: enabled ? 1 : 0.4
                    onPicked: root.pair(link.text.trim())
                }
                PText {
                    theme: root.theme
                    anchors.verticalCenter: parent.verticalCenter
                    visible: root.pairing || !!root.snap.pair_error
                    text: root.pairing ? root.tr.t("mobile.pairing") : root.tr.t("mobile.error." + root.snap.pair_error)
                    color: root.pairing ? root.theme.ink2 : root.theme.high
                    width: root.width - 160; wrapMode: Text.Wrap; elide: Text.ElideNone
                }
            }
        }

        Section { text: "GitHub" }
        Column { // the phone's own account: connected, connecting or not
            width: parent.width
            spacing: 12
            PText {
                theme: root.theme
                visible: root.user !== ""
                width: parent.width
                text: "@" + root.user
                font.pixelSize: 16; font.weight: Font.Medium; tabular: false
            }
            PText {
                theme: root.theme; secondary: true
                visible: root.user === ""
                width: parent.width; wrapMode: Text.Wrap; elide: Text.ElideNone
                textFormat: root.login ? Text.StyledText : Text.PlainText
                // The code is all GitHub sends: letters, digits and a dash.
                text: root.login ? root.tr.t("mobile.login_code", { code: `<b>${root.login.user_code.replace(/[^\w-]/g, "")}</b>` })
                    : root.tr.t(root.pc ? "mobile.github_hint_pc" : "mobile.github_hint")
            }
            PText {
                theme: root.theme
                visible: text !== ""
                width: parent.width; wrapMode: Text.Wrap; elide: Text.ElideNone
                color: root.theme.high
                text: !root.login && /^login_|^unauthorized$/.test(root.gh.error_code ?? "")
                    ? root.tr.t("touch." + (root.gh.error_code === "unauthorized" ? "problem.reconnect" : "error." + root.gh.error_code)) : ""
            }
            Flow {
                width: parent.width
                spacing: 8
                MChip {
                    theme: root.theme
                    visible: root.user === "" && !root.login
                    text: root.tr.t("mobile.connect")
                    onPicked: backend.connectGitHub()
                }
                MChip {
                    theme: root.theme
                    visible: !!root.login
                    text: root.tr.t("mobile.open_github")
                    onPicked: {
                        clipboard.text = root.login.user_code
                        clipboard.selectAll()
                        clipboard.copy()
                        if (/^https:\/\//.test(root.login.url)) Qt.openUrlExternally(root.login.url)
                    }
                }
                MChip { theme: root.theme; visible: !!root.login; text: root.tr.t("tasks.cancel"); onPicked: backend.cancelGitHub() }
                MChip {
                    theme: root.theme
                    visible: root.user !== "" && !root.login
                    text: root.tr.t("mobile.disconnect"); tint: root.theme.high
                    onPicked: backend.disconnectGitHub()
                }
            }
            Toggle { // asked for when connecting: once connected, it connects again
                visible: !root.login
                text: root.tr.t("set.private_repos")
                on: root.cfg.github?.private ?? false
                onToggled: {
                    backend.set("github.private", !on)
                    // GitHub grants scopes per login; the current token stays
                    // until the new one comes.
                    if (root.user !== "") backend.connectGitHub()
                }
            }
        }

        Toggle {
            text: root.tr.t("set.private")
            on: root.cfg.panel?.private ?? false
            onToggled: backend.set("panel.private", !on)
        }

        Section { text: root.theme.title(root.tr.t("mobile.about")) }
        Item {
            width: parent.width; height: 36
            PText {
                theme: root.theme; secondary: true
                anchors.verticalCenter: parent.verticalCenter
                text: "ProdPanel " + backend.version
            }
            MChip {
                theme: root.theme
                anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                text: root.tr.t("mobile.licenses")
                onPicked: root.licensesRequested()
            }
        }
    }
    TextEdit { id: clipboard; visible: false } // Qt Quick's way to the clipboard
}
