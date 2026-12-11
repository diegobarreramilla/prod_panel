import QtQuick
import ProdPanel

// Things to do, most pressing first, as the daemon sorts them. The circle
// completes a task, a double click edits it, the wheel shows the rest and the
// title switches between today, this week, this month and all. By touch, a
// tap edits, the list scrolls with the finger and done tasks keep their ×.
Item {
    id: root
    required property var ctx // the PanelView
    readonly property var tr: ctx.tr
    readonly property var theme: ctx.theme
    readonly property TaskTime when: TaskTime { tr: root.tr }

    readonly property var views: ["all", "today", "week", "month"]
    readonly property string view: ctx.snap.config?.tasks?.view ?? "all"
    // Text, so that the list is only rebuilt when the tasks or the day change.
    readonly property string tasksKey: JSON.stringify(ctx.snap.tasks ?? [])
    readonly property string day: ctx.now.toDateString()
    readonly property var items: {
        day // filter again at midnight
        const all = JSON.parse(tasksKey), now = new Date()
        return view === "all" ? all : all.filter(t => when.inView(t.due, view, now))
    }
    readonly property int pending: items.filter(t => !t.done).length
    readonly property bool touch: ctx.touch
    readonly property int rowHeight: touch ? 44 : 34

    property int hoveredRow: -1
    readonly property var hovered: items[hoveredRow] ?? null

    // A new model resets the position: keep it, so that completing a task far
    // down does not jump back to the top.
    onItemsChanged: {
        const y = list.contentY
        list.model = items
        Qt.callLater(() => list.contentY = Math.max(0, Math.min(y, list.maxY)))
    }
    Component.onCompleted: list.model = items

    HoverHandler { id: tileHover }

    Item { // title, detail of what is pointed at, and +
        id: header
        width: parent.width; height: 18
        PText {
            id: title
            theme: root.theme
            anchors.verticalCenter: parent.verticalCenter
            text: root.theme.title(root.view === "all" ? root.tr.t("widget.tasks") : root.tr.t("tasks.view." + root.view))
                + (root.pending > 0 ? `  ${root.pending}` : "")
            color: titleHover.hovered ? root.theme.accent : root.theme.ink2
            font.pixelSize: 12; font.weight: Font.DemiBold
            tabular: false
            Accessible.role: Accessible.Button
            Accessible.name: text
            HoverHandler { id: titleHover; cursorShape: Qt.PointingHandCursor }
            TapHandler {
                onTapped: backend.set("tasks.view", root.views[(root.views.indexOf(root.view) + 1) % root.views.length])
            }
        }
        PText {
            theme: root.theme; secondary: true; font.pixelSize: 11
            anchors { left: title.right; leftMargin: 16; right: plus.left; rightMargin: 12; verticalCenter: parent.verticalCenter }
            horizontalAlignment: Text.AlignRight
            text: {
                const t = root.hovered
                if (!t) return ""
                return [t.priority > 0 ? root.tr.t("tasks.priority." + t.priority) : "", t.due ? root.when.long(t.due) : ""]
                    .filter(s => s).join(" · ")
            }
        }
        Item { // drawn, not a glyph, to stay crisp at any scale
            id: plus
            visible: tileHover.hovered || root.items.length === 0 || root.touch
            anchors { right: parent.right; verticalCenter: parent.verticalCenter }
            width: 11; height: 11
            readonly property color ink: plusHover.hovered ? root.theme.accent : root.theme.ink2
            Rectangle { y: 5; width: 11; height: 1.5; color: plus.ink }
            Rectangle { x: 5; width: 1.5; height: 11; color: plus.ink }
            Accessible.role: Accessible.Button
            Accessible.name: root.tr.t("tasks.new")
            HoverHandler { id: plusHover; margin: 6; cursorShape: Qt.PointingHandCursor }
            TapHandler { margin: root.touch ? 16 : 6; onTapped: root.ctx.taskEditRequested(null) }
        }
    }

    ListView {
        id: list
        anchors { top: header.bottom; topMargin: 6 }
        width: parent.width
        // Whole rows only: nothing is cut in half.
        height: Math.floor((root.height - header.height - 6) / root.rowHeight) * root.rowHeight
        clip: true
        interactive: root.touch // the wheel scrolls; dragging a desktop panel would be odd
        boundsBehavior: Flickable.StopAtBounds
        reuseItems: true
        readonly property real maxY: Math.max(0, root.items.length * root.rowHeight - height)

        NumberAnimation { id: glide; target: list; property: "contentY"; duration: 140; easing.type: Easing.OutCubic }
        WheelHandler {
            onWheel: event => {
                if (list.maxY === 0) return
                if (event.pixelDelta.y !== 0) { // touchpads: follow the fingers
                    glide.stop()
                    list.contentY = Math.max(0, Math.min(list.contentY - event.pixelDelta.y, list.maxY))
                    return
                }
                // A notch of the wheel is one row.
                const from = glide.running ? glide.to : list.contentY
                const to = Math.max(0, Math.min(Math.round(from / root.rowHeight - event.angleDelta.y / 120) * root.rowHeight, list.maxY))
                glide.stop()
                glide.from = list.contentY; glide.to = to
                glide.start()
            }
        }

        delegate: Item {
            id: row
            required property var modelData
            required property int index
            width: ListView.view.width
            height: root.rowHeight
            // Set at once when clicked; the daemon confirms after the stroke.
            property bool striking: false
            readonly property bool done: modelData.done > 0 || striking
            readonly property color tone: root.theme.priority(modelData.priority)
            ListView.onReused: striking = false

            HoverHandler {
                id: rowHover
                onHoveredChanged: { if (hovered) root.hoveredRow = row.index; else if (root.hoveredRow === row.index) root.hoveredRow = -1 }
            }
            TapHandler {
                onTapped: if (root.touch) root.ctx.taskEditRequested(row.modelData)
                onDoubleTapped: if (!root.touch) root.ctx.taskEditRequested(row.modelData)
            }
            Timer { // let the line cross the text before the list moves
                interval: 320; running: row.striking && row.modelData.done === 0
                onTriggered: backend.task("done", row.modelData.id)
            }

            Item {
                anchors.fill: parent
                opacity: row.done ? 0.42 : 1
                Behavior on opacity { NumberAnimation { duration: 200 } }

                Rectangle { // the check box, in the color of its priority
                    id: box
                    anchors.verticalCenter: parent.verticalCenter
                    width: 18; height: 18
                    radius: root.theme.square ? 2 : 9
                    antialiasing: true
                    color: row.done ? row.tone : boxHover.hovered ? root.theme.alpha(row.tone, 0.2) : "transparent"
                    border { width: row.done ? 0 : 1.5; color: row.tone }
                    PText {
                        theme: root.theme
                        anchors.centerIn: parent
                        visible: row.done
                        text: "✓"
                        color: root.theme.surface
                        font.pixelSize: 11; font.weight: Font.Bold
                    }
                    Accessible.role: Accessible.CheckBox
                    Accessible.checked: row.done
                    Accessible.name: row.modelData.text
                    HoverHandler { id: boxHover; margin: 6; cursorShape: Qt.PointingHandCursor }
                    TapHandler {
                        margin: root.touch ? 13 : 6 // 44 by touch
                        gesturePolicy: TapHandler.ReleaseWithinBounds // not also a tap on the row
                        onTapped: {
                            if (row.modelData.done > 0) backend.task("undo", row.modelData.id)
                            else row.striking = true
                        }
                    }
                }

                PText {
                    id: label
                    theme: root.theme
                    anchors { left: box.right; leftMargin: 12; right: side.left; rightMargin: 10; verticalCenter: parent.verticalCenter }
                    text: row.modelData.text
                    tabular: false
                    font.weight: Font.Medium
                    Rectangle { // crossed out, as on paper
                        anchors { verticalCenter: parent.verticalCenter; verticalCenterOffset: 1 }
                        height: 1.5
                        color: root.theme.ink
                        width: row.done ? Math.min(label.contentWidth, label.width) : 0
                        Behavior on width { enabled: row.striking; NumberAnimation { duration: 260; easing.type: Easing.OutQuad } }
                    }
                }

                Item {
                    id: side
                    anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                    readonly property bool cross: row.done && (rowHover.hovered || root.touch)
                    width: row.done ? (cross ? 16 : 0) : due.implicitWidth
                    height: parent.height
                    PText {
                        id: due
                        theme: root.theme
                        visible: !row.done && row.modelData.due !== ""
                        anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                        text: row.modelData.due ? root.when.short(row.modelData.due, root.ctx.now) : ""
                        color: root.when.overdue(row.modelData.due, root.ctx.now) ? root.theme.high : root.theme.ink2
                        font.pixelSize: 11
                    }
                    Item { // delete now, instead of when it expires
                        visible: side.cross
                        anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                        width: 10; height: 10
                        readonly property color ink: xHover.hovered ? root.theme.accent : root.theme.ink
                        Rectangle { anchors.centerIn: parent; width: 12; height: 1.5; rotation: 45; antialiasing: true; color: parent.ink }
                        Rectangle { anchors.centerIn: parent; width: 12; height: 1.5; rotation: -45; antialiasing: true; color: parent.ink }
                        Accessible.role: Accessible.Button
                        Accessible.name: root.tr.t("tasks.delete")
                        HoverHandler { id: xHover; margin: 8; cursorShape: Qt.PointingHandCursor }
                        TapHandler { margin: root.touch ? 16 : 8; gesturePolicy: TapHandler.ReleaseWithinBounds; onTapped: backend.task("delete", row.modelData.id) }
                    }
                }
            }
        }
    }

    Rectangle { // where in the list, while pointing at it
        visible: (tileHover.hovered || list.moving) && list.maxY > 0
        x: root.width + 8; width: 2; radius: 1
        y: list.y + list.visibleArea.yPosition * list.height
        height: list.visibleArea.heightRatio * list.height
        color: root.theme.alpha(root.theme.ink, 0.25)
    }

    Column {
        visible: root.items.length === 0
        anchors.centerIn: parent
        anchors.verticalCenterOffset: 9
        spacing: 6
        PText {
            theme: root.theme; secondary: true
            anchors.horizontalCenter: parent.horizontalCenter
            text: root.tr.t(root.view === "all" ? "tasks.empty" : "tasks.empty_view")
        }
        PText {
            theme: root.theme
            anchors.horizontalCenter: parent.horizontalCenter
            text: root.tr.t("tasks.add")
            color: addHover.hovered ? root.theme.accent : root.theme.ink
            font.weight: Font.Medium
            tabular: false
            Accessible.role: Accessible.Button
            Accessible.name: text
            HoverHandler { id: addHover; cursorShape: Qt.PointingHandCursor }
            TapHandler { onTapped: root.ctx.taskEditRequested(null) }
        }
    }
}
