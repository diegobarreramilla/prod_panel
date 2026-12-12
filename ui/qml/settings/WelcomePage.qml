import QtQuick
import QtQuick.Dialogs
import ProdPanel

// The first start: a few choices, each already made, and "Start". Everything
// here is also in the settings.
Column {
    id: page
    required property var ui
    readonly property var tr: ui.tr
    readonly property var gh: backend.snapshot.github ?? {}
    readonly property var login: gh.login ?? null
    readonly property string user: gh.data?.login ?? ""
    readonly property var roots: (backend.snapshot.usual_roots ?? []).concat(ui.get("tracking.roots") ?? [])

    PText {
        theme: page.ui.theme
        text: page.tr.t("welcome.title")
        font.pixelSize: 26; font.weight: Font.DemiBold
    }
    Item { width: 1; height: 8 }
    PText {
        theme: page.ui.theme; secondary: true
        width: parent.width; wrapMode: Text.Wrap
        text: page.tr.t("welcome.intro")
    }
    Item { width: 1; height: 16 }

    SCombo {
        ui: page.ui; label: page.tr.t("page.language"); key: "general.language"
        options: [{ value: "auto", text: page.tr.t("common.auto") }].concat(backend.locales().map(l => ({ value: l.code, text: l.name })))
    }
    SRow {
        ui: page.ui; label: page.tr.t("set.github")
        PText { // connected, or the code to type on GitHub
            theme: page.ui.theme
            visible: page.user !== "" || !!page.login
            anchors.verticalCenter: parent.verticalCenter
            color: page.login ? page.ui.theme.ink : page.ui.theme.ink2
            text: page.login ? page.login.user_code.replace(/[^\w-]/g, "") : "@" + page.user
            font.weight: page.login ? Font.DemiBold : Font.Normal
        }
        SButton {
            ui: page.ui
            visible: !!page.login
            text: page.tr.t("welcome.open_github")
            onClicked: if (/^https:\/\//.test(page.login.url)) Qt.openUrlExternally(page.login.url)
        }
        SButton {
            ui: page.ui
            visible: page.user === "" && !page.login
            text: page.tr.t("set.github_connect")
            onClicked: backend.connectGitHub()
        }
    }
    SRow {
        ui: page.ui; label: page.tr.t("set.roots")
        PText {
            theme: page.ui.theme; secondary: true
            anchors.verticalCenter: parent.verticalCenter
            width: Math.min(implicitWidth, page.width * 0.45); elide: Text.ElideMiddle
            text: page.roots.length ? page.roots.join(", ") : page.tr.t("welcome.no_roots")
        }
        SButton { ui: page.ui; text: page.tr.t("set.roots_add"); onClicked: picker.open() }
    }
    SSwitch { // where systemd does not start it
        ui: page.ui; label: page.tr.t("set.autostart"); key: ""
        visible: backend.standalone
        current: backend.startsAtLogin
        onPicked: on => backend.startsAtLogin = on
    }
    Item { width: 1; height: 24 }
    SButton {
        ui: page.ui; selected: true
        text: page.tr.t("welcome.start")
        onClicked: page.ui.finishWelcome()
    }

    FolderDialog {
        id: picker
        title: page.tr.t("set.roots_add")
        onAccepted: {
            const p = backend.folderPath(selectedFolder), added = page.ui.get("tracking.roots") ?? []
            if (p && !added.includes(p))
                page.ui.set("tracking.roots", added.concat(p))
        }
    }
}
