import QtQuick
import QtQuick.Window

// Root of the desktop window, which takes its size from here.
Item {
    id: root
    readonly property var panel: backend.snapshot.config?.panel ?? ({})
    readonly property real zoom: panel.scale ?? 1

    width: Math.ceil(view.width * zoom)
    height: Math.ceil(view.height * zoom)

    PanelView {
        id: view
        snap: backend.snapshot
        connected: backend.connected
        maxWidth: Screen.width > 0 ? Math.floor((Screen.width - 2 * (root.panel.margin ?? 32)) / root.zoom) : 100000
        scale: root.zoom
        transformOrigin: Item.TopLeft
        onRefreshRequested: backend.refresh()
        onSettingsRequested: backend.openSettings()
    }
    Timer { interval: 30000; running: true; repeat: true; onTriggered: view.now = new Date() }
    Connections { target: backend; function onSnapshotChanged() { view.now = new Date() } }
}
