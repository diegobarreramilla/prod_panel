import QtQuick
import QtQuick.Window

// Root of the desktop window, which takes its size from here.
Item {
    id: root
    readonly property var panel: backend.snapshot.config?.panel ?? ({})
    readonly property real wanted: panel.scale ?? 1
    // Never taller than the screen, however many sections there are. Leave room
    // for the desktop's own bar.
    readonly property real zoom: Screen.height > 0
        ? Math.min(wanted, (Screen.height - 2 * (panel.margin ?? 32) - 48) / view.height) : wanted

    width: Math.ceil(view.width * zoom)
    height: Math.ceil(view.height * zoom)

    PanelView {
        id: view
        snap: backend.snapshot
        connected: backend.connected
        maxWidth: Screen.width > 0 ? Math.floor((Screen.width - 2 * (root.panel.margin ?? 32)) / root.wanted) : 100000
        scale: root.zoom
        transformOrigin: Item.TopLeft
        onSettingsRequested: backend.openSettings()
        onTaskEditRequested: task => root.editTask(task)
    }

    // The task editor lives in this process, so that it opens at once and the
    // click on the panel can hand it the keyboard. It is freed when closed.
    function editTask(task) {
        if (editor.active) {
            editor.item.load(task)
            editor.item.requestActivate()
            return
        }
        editor.task = task
        editor.active = true
    }
    Loader {
        id: editor
        property var task: null
        active: false
        sourceComponent: TaskEditor {
            task: editor.task
            onFinished: Qt.callLater(() => editor.active = false)
        }
    }
    readonly property var blurred: view.tiles.map(r => Qt.rect(r.x * zoom, r.y * zoom, r.width * zoom, r.height * zoom))
    function sendTiles() { panelWindow.setTiles(blurred, view.radius * zoom) }
    onBlurredChanged: sendTiles()
    Component.onCompleted: sendTiles()
    Connections { target: view; function onRadiusChanged() { root.sendTiles() } }
    Timer { interval: 30000; running: true; repeat: true; onTriggered: view.now = new Date() }
    Connections { target: backend; function onSnapshotChanged() { view.now = new Date() } }
}
