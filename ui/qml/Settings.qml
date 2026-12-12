import QtQuick
import QtQuick.Controls.Basic
import ProdPanel

ApplicationWindow {
    id: win
    property int page: 0
    // The first start: only the welcome page, then the panel.
    property bool welcome: false
    readonly property var config: backend.snapshot.config ?? ({})

    // What the pages need, under the name "ui".
    readonly property Theme theme: Theme { panel: Object.assign({}, win.config.panel, { background: "", text: "" }) }
    readonly property I18n tr: I18n { setting: win.config.general?.language ?? "auto" }
    readonly property Registry registry: Registry {}
    function get(key) { const k = key.split("."); return config[k[0]]?.[k[1]] }
    function set(key, value) { backend.set(key, value) }
    // Seen, whether by "Start" or by closing the window: it does not come back.
    function finishWelcome() {
        if (welcome && get("general.welcomed") === false)
            backend.set("general.welcomed", true)
        Qt.quit()
    }
    onClosing: if (welcome && get("general.welcomed") === false) backend.set("general.welcomed", true)

    // To add a page: a file in settings/ and a line here.
    readonly property var pages: welcome ? [{ id: "welcome", file: "WelcomePage.qml" }] : [
        { id: "appearance", file: "AppearancePage.qml", preview: true },
        { id: "layout", file: "LayoutPage.qml", preview: true },
        { id: "content", file: "ContentPage.qml", preview: true },
        { id: "tracking", file: "TrackingPage.qml" },
        { id: "notifications", file: "NotificationsPage.qml" },
        { id: "phone", file: "PhonePage.qml" },
        { id: "language", file: "LanguagePage.qml" }
    ].concat(backend.standalone ? [{ id: "system", file: "SystemPage.qml" }] : [])

    visible: true
    width: welcome ? 720 : 940; height: welcome ? 440 : 760
    minimumWidth: welcome ? 600 : 800; minimumHeight: welcome ? 400 : 480
    title: tr.t(welcome ? "welcome.title" : "settings.title")
    color: theme.surface

    Rectangle {
        id: sidebar
        visible: !win.welcome
        width: visible ? 200 : 0; height: parent.height
        color: win.theme.alpha(win.theme.ink, 0.05)
        Column {
            x: 12; y: 20
            width: parent.width - 24
            spacing: 4
            Repeater {
                model: win.pages
                Button {
                    id: tab
                    required property var modelData
                    required property int index
                    readonly property bool current: win.page === index
                    width: parent.width; height: 36
                    leftPadding: 12
                    onClicked: win.page = index
                    contentItem: PText {
                        theme: win.theme
                        text: win.tr.t("page." + tab.modelData.id)
                        verticalAlignment: Text.AlignVCenter
                        font.weight: tab.current ? Font.DemiBold : Font.Normal
                    }
                    background: Rectangle {
                        radius: 6
                        color: tab.current ? win.theme.alpha(win.theme.accent, 0.25) : tab.hovered ? win.theme.track : "transparent"
                        border { width: tab.visualFocus ? 2 : 0; color: win.theme.accent }
                    }
                }
            }
        }
    }

    // The version, and a newer one to download, at the foot of the sidebar.
    Column {
        visible: !win.welcome
        anchors { left: sidebar.left; right: sidebar.right; bottom: sidebar.bottom; margins: 24 }
        spacing: 4
        PText {
            theme: win.theme; secondary: true
            visible: !!backend.snapshot.version
            text: "ProdPanel " + (backend.snapshot.version ?? "")
            font.pixelSize: 12
        }
        PText {
            id: newer
            readonly property var release: backend.snapshot.update ?? null
            visible: release !== null
            width: parent.width
            wrapMode: Text.Wrap
            theme: win.theme
            color: link.hovered ? win.theme.accent : win.theme.ink
            text: release ? win.tr.t("set.update", { version: release.version }) : ""
            font.pixelSize: 12
            HoverHandler { id: link; cursorShape: Qt.PointingHandCursor }
            TapHandler { onTapped: if (/^https:\/\//.test(newer.release.url)) Qt.openUrlExternally(newer.release.url) }
        }
    }

    Item {
        anchors { left: sidebar.right; right: parent.right; top: parent.top; bottom: parent.bottom }

        Rectangle { // preview over a stand-in wallpaper
            id: preview
            visible: win.pages[win.page].preview === true
            width: parent.width
            height: visible ? 260 : 0
            clip: true
            gradient: Gradient {
                GradientStop { position: 0; color: "#5b7c99" }
                GradientStop { position: 1; color: "#8a6f8f" }
            }
            PanelView {
                anchors.centerIn: parent
                snap: backend.snapshot
                connected: backend.connected
                scale: Math.min(1, (preview.width - 32) / width, (preview.height - 32) / height)
            }
            MouseArea { anchors.fill: parent; acceptedButtons: Qt.AllButtons } // look, don't touch
        }

        Flickable {
            id: scroll
            anchors { left: parent.left; right: parent.right; top: preview.bottom; bottom: parent.bottom }
            contentHeight: body.height + 48
            clip: true
            boundsBehavior: Flickable.StopAtBounds
            ScrollBar.vertical: ScrollBar {}
            Column {
                id: body
                x: 32; y: 16
                width: scroll.width - 64
                spacing: 20
                enabled: backend.connected || win.pages[win.page].id === "system"
                opacity: enabled ? 1 : 0.5
                Loader {
                    id: loader
                    width: parent.width
                    function open() { setSource(Qt.resolvedUrl("settings/" + win.pages[win.page].file), { ui: win }); scroll.contentY = 0 }
                    Component.onCompleted: open()
                    Connections { target: win; function onPageChanged() { loader.open() } }
                }
                SButton {
                    ui: win
                    visible: loader.item?.keys !== undefined
                    text: win.tr.t("common.reset")
                    onClicked: backend.reset(loader.item.keys)
                }
            }
        }
        PText {
            theme: win.theme
            visible: !backend.connected
            anchors { bottom: parent.bottom; left: parent.left; right: parent.right; margins: 16 }
            text: backend.standalone ? win.tr.t("problem.starting") : win.tr.t("problem.daemon", { cmd: "systemctl --user start prodpanel" })
        }
    }
}
