import QtQuick
import ProdPanel

// Only where the panel manages itself, without systemd.
Column {
    id: page
    required property var ui
    readonly property var tr: ui.tr
    SSwitch {
        ui: page.ui; label: page.tr.t("set.autostart"); key: ""
        current: backend.startsAtLogin
        onPicked: on => backend.startsAtLogin = on
    }
    SRow {
        ui: page.ui; label: "GitHub"
        PText { // the code to type on GitHub, while connecting
            theme: page.ui.theme
            readonly property var login: backend.snapshot.github?.login ?? null
            visible: !!login
            anchors.verticalCenter: parent.verticalCenter
            text: login ? page.tr.t("problem.login_code", { code: login.user_code, url: login.url.replace("https://", "") }) : ""
        }
        SButton { ui: page.ui; text: page.tr.t("set.connect"); onClicked: backend.connectGitHub() }
    }
    SRow {
        ui: page.ui; label: "ProdPanel"
        SButton { ui: page.ui; text: page.tr.t("set.quit"); onClicked: { backend.quitPanel(); Qt.quit() } }
    }
}
