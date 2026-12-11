import QtQuick
import QtQuick.Window
import ProdPanel

// Writes a task, in a window of its own, because the panel, below every
// window, never takes the keyboard. Enter saves, Escape closes.
Window {
    id: win
    property var task: null // to edit; null for a new one
    property int taskId: -1 // or its id, looked up in the snapshot (--edit-task)
    signal finished()

    readonly property var config: backend.snapshot.config ?? ({})
    readonly property Theme theme: Theme { panel: win.config.panel ?? ({}) }
    readonly property I18n tr: I18n { setting: win.config.general?.language ?? "auto" }
    property bool wasActive: false

    function load(t) { form.load(t) }

    flags: Qt.Window | Qt.FramelessWindowHint
    color: "transparent"
    title: tr.t(form.task ? "tasks.edit" : "tasks.new")
    width: 400
    height: form.implicitHeight + 40
    // Where the system lets a window choose (X11, Windows): a third down the screen.
    x: Screen.virtualX + (Screen.width - width) / 2
    y: Screen.virtualY + Screen.height / 4
    visible: true

    Component.onCompleted: {
        if (taskId >= 0) {
            const t = (backend.snapshot.tasks ?? []).find(t => t.id === taskId)
            if (t) form.load(t)
        } else {
            form.load(task)
        }
        requestActivate()
        form.focusText()
    }
    Connections { // --edit-task may start before the first snapshot
        target: backend
        enabled: win.taskId >= 0 && !form.task
        function onSnapshotChanged() {
            const t = (backend.snapshot.tasks ?? []).find(t => t.id === win.taskId)
            if (t) form.load(t)
        }
    }
    // Clicking elsewhere closes it, like a popover, unless something was written.
    onActiveChanged: {
        if (active) wasActive = true
        else if (wasActive && !form.changed) close()
    }
    onClosing: finished()

    Shortcut { sequence: "Escape"; onActivated: win.close() }
    Shortcut { sequences: ["Ctrl+Return", "Ctrl+Enter"]; onActivated: form.save() }
    Repeater {
        model: 4
        Item {
            required property int index
            Shortcut { sequence: "Ctrl+" + index; onActivated: form.priority = index }
        }
    }

    Rectangle {
        anchors.fill: parent
        radius: win.theme.corner(14)
        antialiasing: radius > 0
        color: win.theme.surface
        border { width: win.theme.frame; color: win.theme.frameColor }
        // Without a title bar, the background moves it.
        DragHandler { target: null; onActiveChanged: if (active) win.startSystemMove() }
    }

    TaskForm {
        id: form
        theme: win.theme; tr: win.tr
        x: 20; y: 20
        width: parent.width - 40
        onFinished: win.close()
    }
}
