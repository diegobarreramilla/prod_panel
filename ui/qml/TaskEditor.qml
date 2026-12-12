import QtQuick
import QtQuick.Window
import ProdPanel

// Writes a task. A window of its own, because the panel, below every window,
// never takes the keyboard. Enter saves, Escape closes.
Window {
    id: win
    property var task: null // to edit; null for a new one
    property int taskId: -1 // or its id, looked up in the snapshot (--edit-task)
    signal finished()

    readonly property var config: backend.snapshot.config ?? ({})
    readonly property Theme theme: Theme { panel: win.config.panel ?? ({}) }
    readonly property I18n tr: I18n { setting: win.config.general?.language ?? "auto" }
    readonly property TaskTime when: TaskTime { tr: win.tr }

    property int priority: 0
    property string day: ""  // "2026-12-10", or "" without a date
    property string time: "" // "17:30", or "" for any time that day
    property bool calendar: false
    property date month: new Date() // shown in the calendar
    readonly property string today: when.iso(new Date())
    readonly property string tomorrow: { const d = new Date(); d.setDate(d.getDate() + 1); return when.iso(d) }
    readonly property bool timeOk: time === "" || /^([01]\d|2[0-3]):[0-5]\d$/.test(time)
    readonly property bool valid: field.text.trim() !== "" && timeOk && backend.connected
    readonly property string due: day === "" ? "" : time === "" ? day : day + "T" + time
    property bool wasActive: false

    function load(t) {
        task = t
        field.text = t?.text ?? ""
        priority = t?.priority ?? 0
        day = t?.due ? t.due.slice(0, 10) : ""
        time = t?.due && when.timed(t.due) ? t.due.slice(11) : ""
        hour.text = time
        if (day) month = when.end(day)
        field.selectAll()
    }
    function pick(d) {
        day = d
        if (d === "") { time = ""; hour.text = ""; calendar = false }
    }
    function save() {
        if (!valid) return
        const t = { text: field.text.trim(), priority: priority, due: due }
        if (task) backend.task("edit", Object.assign(t, { id: task.id }))
        else backend.task("add", t)
        close()
    }
    function remove() {
        backend.task("delete", task.id)
        close()
    }

    flags: Qt.Window | Qt.FramelessWindowHint
    color: "transparent"
    title: tr.t(task ? "tasks.edit" : "tasks.new")
    width: 400
    height: body.implicitHeight + 40
    // Where the system lets a window choose (X11, Windows): a third down the screen.
    x: Screen.virtualX + (Screen.width - width) / 2
    y: Screen.virtualY + Screen.height / 4
    visible: true

    Component.onCompleted: {
        if (taskId >= 0) {
            const t = (backend.snapshot.tasks ?? []).find(t => t.id === taskId)
            if (t) load(t)
        } else {
            load(task)
        }
        requestActivate()
        field.forceActiveFocus()
    }
    Connections { // --edit-task may start before the first snapshot
        target: backend
        enabled: win.taskId >= 0 && !win.task
        function onSnapshotChanged() {
            const t = (backend.snapshot.tasks ?? []).find(t => t.id === win.taskId)
            if (t) win.load(t)
        }
    }
    // Clicking elsewhere closes it, like a popover, unless something was written.
    onActiveChanged: {
        if (active) wasActive = true
        else if (wasActive && field.text.trim() === (task?.text ?? "")) close()
    }
    onClosing: finished()

    Shortcut { sequence: "Escape"; onActivated: win.close() }
    Shortcut { sequences: ["Ctrl+Return", "Ctrl+Enter"]; onActivated: win.save() }
    Repeater {
        model: 4
        Item {
            required property int index
            Shortcut { sequence: "Ctrl+" + index; onActivated: win.priority = index }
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

    component Chip: Rectangle {
        id: chip
        property string text
        property color dot: "transparent"
        property bool selected: false
        signal picked()
        width: chipRow.implicitWidth + 22; height: 28
        radius: win.theme.corner(14)
        antialiasing: radius > 0
        color: selected ? win.theme.alpha(win.theme.accent, 0.24)
             : win.theme.alpha(win.theme.ink, chipHover.hovered ? 0.13 : 0.07)
        Row {
            id: chipRow
            anchors.centerIn: parent
            spacing: 6
            Rectangle {
                visible: chip.dot.a > 0
                anchors.verticalCenter: parent.verticalCenter
                width: 8; height: 8; radius: win.theme.square ? 1 : 4
                antialiasing: true
                color: chip.dot
            }
            PText {
                theme: win.theme; text: chip.text; font.pixelSize: 12; tabular: false
                font.weight: chip.selected ? Font.DemiBold : Font.Normal
            }
        }
        Accessible.role: Accessible.RadioButton
        Accessible.checked: selected
        Accessible.name: text
        HoverHandler { id: chipHover; cursorShape: Qt.PointingHandCursor }
        TapHandler { onTapped: chip.picked() }
    }

    component Action: PText {
        id: action
        property bool primary: false
        signal picked()
        theme: win.theme
        tabular: false
        font.weight: primary ? Font.DemiBold : Font.Normal
        opacity: enabled ? 1 : 0.35
        color: primary || actionHover.hovered ? win.theme.accent : win.theme.ink2
        Accessible.role: Accessible.Button
        Accessible.name: text
        HoverHandler { id: actionHover; cursorShape: Qt.PointingHandCursor }
        TapHandler { onTapped: action.picked() }
    }

    Column {
        id: body
        x: 20; y: 20
        width: parent.width - 40
        spacing: 16

        Item {
            width: parent.width; height: 30
            TextInput {
                id: field
                anchors.fill: parent
                verticalAlignment: TextInput.AlignVCenter
                color: win.theme.ink
                selectionColor: win.theme.accent
                selectedTextColor: win.theme.surface
                font.family: win.theme.family; font.pixelSize: 17; font.weight: Font.Medium
                maximumLength: 300
                clip: true
                Keys.onReturnPressed: win.save()
                Keys.onEnterPressed: win.save()
                Accessible.name: win.tr.t("tasks.placeholder")
            }
            PText {
                theme: win.theme; secondary: true
                anchors.verticalCenter: parent.verticalCenter
                visible: field.text === ""
                text: win.tr.t("tasks.placeholder")
                font.pixelSize: 17; tabular: false
            }
        }

        Flow {
            width: parent.width
            spacing: 6
            Repeater {
                model: [3, 2, 1, 0]
                Chip {
                    required property int modelData
                    text: win.tr.t("tasks.priority." + modelData)
                    dot: modelData > 0 ? win.theme.priority(modelData) : "transparent"
                    selected: win.priority === modelData
                    onPicked: win.priority = modelData
                }
            }
        }

        Flow {
            width: parent.width
            spacing: 6
            Chip { text: win.tr.t("tasks.due.none"); selected: win.day === ""; onPicked: win.pick("") }
            Chip { text: win.when.cap(win.tr.t("time.today")); selected: win.day === win.today; onPicked: win.pick(win.today) }
            Chip { text: win.when.cap(win.tr.t("time.tomorrow")); selected: win.day === win.tomorrow; onPicked: win.pick(win.tomorrow) }
            Chip {
                readonly property bool other: win.day !== "" && win.day !== win.today && win.day !== win.tomorrow
                text: other ? win.tr.locale.toString(win.when.end(win.day), win.tr.t("date.short")) : win.tr.t("tasks.pick")
                selected: other || win.calendar
                onPicked: win.calendar = !win.calendar
            }
        }

        Loader { // built only while open
            active: win.calendar
            visible: active
            width: parent.width
            sourceComponent: Column {
                id: cal
                spacing: 4
                readonly property int first: win.tr.locale.firstDayOfWeek
                readonly property date start: { // the first cell
                    const d = new Date(win.month.getFullYear(), win.month.getMonth(), 1)
                    d.setDate(1 - (d.getDay() - first + 7) % 7)
                    return d
                }
                Item {
                    width: parent.width; height: 26
                    PText {
                        theme: win.theme
                        anchors.verticalCenter: parent.verticalCenter
                        text: win.tr.locale.toString(win.month, "MMMM yyyy")
                        font.weight: Font.DemiBold; tabular: false
                    }
                    Row {
                        anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                        spacing: 18
                        Repeater {
                            model: [-1, 1]
                            Action {
                                required property int modelData
                                text: modelData < 0 ? "‹" : "›"
                                font.pixelSize: 18
                                onPicked: win.month = new Date(win.month.getFullYear(), win.month.getMonth() + modelData, 1)
                            }
                        }
                    }
                }
                Grid {
                    columns: 7
                    Repeater {
                        model: 7
                        PText {
                            required property int index
                            theme: win.theme; secondary: true; font.pixelSize: 11
                            width: body.width / 7; height: 20
                            horizontalAlignment: Text.AlignHCenter
                            text: win.tr.locale.dayName((cal.first + index) % 7, Locale.NarrowFormat)
                        }
                    }
                    Repeater {
                        model: 42
                        Item {
                            id: cell
                            required property int index
                            readonly property date date: { const d = new Date(cal.start); d.setDate(d.getDate() + index); return d }
                            readonly property string iso: win.when.iso(date)
                            readonly property bool chosen: iso === win.day
                            width: body.width / 7; height: 30
                            Rectangle {
                                anchors.centerIn: parent
                                width: 28; height: 28
                                radius: win.theme.corner(14)
                                antialiasing: true
                                color: cell.chosen ? win.theme.accent : cellHover.hovered ? win.theme.track : "transparent"
                                border { width: cell.iso === win.today && !cell.chosen ? 1 : 0; color: win.theme.accent }
                            }
                            PText {
                                theme: win.theme
                                anchors.centerIn: parent
                                text: cell.date.getDate()
                                font.pixelSize: 12
                                color: cell.chosen ? win.theme.surface : win.theme.ink
                                opacity: cell.date.getMonth() === win.month.getMonth() ? (cell.iso < win.today ? 0.45 : 1) : 0.25
                            }
                            HoverHandler { id: cellHover; cursorShape: Qt.PointingHandCursor }
                            TapHandler { onTapped: { win.pick(cell.iso); win.calendar = false } }
                        }
                    }
                }
            }
        }

        Row { // time, once there is a date
            visible: win.day !== ""
            spacing: 12
            height: 28
            PText {
                theme: win.theme; secondary: true
                anchors.verticalCenter: parent.verticalCenter
                text: win.tr.t("tasks.time")
            }
            Rectangle {
                width: 74; height: 28
                radius: win.theme.corner(6)
                antialiasing: radius > 0
                color: win.theme.track
                border { width: hour.activeFocus || !win.timeOk ? 1.5 : 0; color: win.timeOk ? win.theme.accent : win.theme.high }
                TextInput {
                    id: hour
                    anchors { fill: parent; leftMargin: 10; rightMargin: 10 }
                    verticalAlignment: TextInput.AlignVCenter
                    horizontalAlignment: TextInput.AlignHCenter
                    color: win.theme.ink
                    selectionColor: win.theme.accent
                    font.family: win.theme.family; font.pixelSize: 13
                    font.features: ({ "tnum": 1 })
                    maximumLength: 5
                    inputMethodHints: Qt.ImhTime
                    validator: RegularExpressionValidator { regularExpression: /[0-9:]*/ }
                    // "9", "930" and "9:30" all mean 09:30.
                    onTextEdited: {
                        const m = text.match(/^(\d{1,2}):?(\d{2})?$/)
                        win.time = text === "" ? "" : m ? String(m[1]).padStart(2, "0") + ":" + (m[2] ?? "00") : text
                    }
                    Keys.onReturnPressed: win.save()
                    Keys.onEnterPressed: win.save()
                    Accessible.name: win.tr.t("tasks.time")
                }
                PText {
                    theme: win.theme; secondary: true
                    anchors.centerIn: parent
                    visible: hour.text === "" && !hour.activeFocus
                    text: "--:--"
                }
            }
        }

        Item {
            width: parent.width; height: 24
            Action {
                visible: win.task !== null
                anchors.verticalCenter: parent.verticalCenter
                text: win.tr.t("tasks.delete")
                color: win.theme.high
                onPicked: win.remove()
            }
            Row {
                anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                spacing: 22
                Action { text: win.tr.t("tasks.cancel"); onPicked: win.close() }
                Action { text: win.tr.t("tasks.save"); primary: true; enabled: win.valid; onPicked: win.save() }
            }
        }
    }
}
