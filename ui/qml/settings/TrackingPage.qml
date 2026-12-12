import QtQuick
import QtQuick.Dialogs
import ProdPanel

Column {
    id: page
    required property var ui
    // Restored by the "Restore defaults" button.
    readonly property var keys: ["tracking.daily_goal_hours", "tracking.idle_minutes", "tracking.editors", "tracking.roots", "github.poll_seconds", "github.private"]
    readonly property var tr: ui.tr
    SSlider { ui: page.ui; label: page.tr.t("set.goal"); key: "tracking.daily_goal_hours"; from: 0.5; to: 12; step: 0.5; format: v => page.tr.duration(v * 3600) }
    SSlider { ui: page.ui; label: page.tr.t("set.idle"); key: "tracking.idle_minutes"; from: 1; to: 60; format: v => `${v} ${page.tr.t("unit.minute")}` }
    SSlider { ui: page.ui; label: page.tr.t("set.poll"); key: "github.poll_seconds"; from: 30; to: 900; step: 30; format: v => v < 60 ? `${v} ${page.tr.t("unit.second")}` : `${v / 60} ${page.tr.t("unit.minute")}` }
    SSwitch { ui: page.ui; label: page.tr.t("set.editors"); key: "tracking.editors" }
    SSwitch { ui: page.ui; label: page.tr.t("set.private_repos"); key: "github.private" }
    // The code to type on GitHub shows on the panel, as when connecting there.
    SRow {
        id: account
        readonly property var gh: backend.snapshot.github ?? {}
        readonly property string user: gh.data?.login ?? ""
        readonly property bool connected: gh.status !== "disconnected" && user !== ""
        ui: page.ui; label: page.tr.t("set.github")
        PText {
            theme: page.ui.theme
            visible: account.connected
            anchors.verticalCenter: parent.verticalCenter
            color: page.ui.theme.ink2
            // A token from gh or the environment is theirs: it says so, and
            // only they can take it away.
            text: "@" + account.user + (account.gh.source && account.gh.source !== "keyring" ? " · " + account.gh.source : "")
        }
        SButton {
            ui: page.ui
            visible: !account.connected || account.gh.source === "keyring"
            text: page.tr.t(account.connected ? "set.github_disconnect" : "set.github_connect")
            onClicked: account.connected ? backend.disconnectGitHub() : backend.connectGitHub()
        }
    }
    SRow {
        ui: page.ui; label: page.tr.t("set.roots")
        SButton { ui: page.ui; text: page.tr.t("set.roots_add"); onClicked: picker.open() }
    }
    // The usual folders are always searched; the added ones can be removed.
    Repeater {
        model: (backend.snapshot.usual_roots ?? []).map(p => ({ path: p, added: false }))
            .concat(page.added.map(p => ({ path: p, added: true })))
        SRow {
            id: folder
            required property var modelData
            ui: page.ui; label: modelData.path
            PText {
                theme: page.ui.theme
                visible: !folder.modelData.added
                anchors.verticalCenter: parent.verticalCenter
                color: page.ui.theme.ink2
                text: page.tr.t("set.roots_auto")
            }
            SButton {
                ui: page.ui; visible: folder.modelData.added
                width: 32; leftPadding: 0; rightPadding: 0
                text: "×"; Accessible.name: page.tr.t("set.roots_remove", { path: folder.modelData.path })
                onClicked: page.ui.set("tracking.roots", page.added.filter(p => p !== folder.modelData.path))
            }
        }
    }
    readonly property var added: page.ui.get("tracking.roots") ?? []
    FolderDialog {
        id: picker
        title: page.tr.t("set.roots_add")
        onAccepted: {
            const p = backend.folderPath(selectedFolder)
            if (p && !page.added.includes(p))
                page.ui.set("tracking.roots", page.added.concat(p))
        }
    }
}
