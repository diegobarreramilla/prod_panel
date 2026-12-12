import QtQuick
import ProdPanel

// The task form: text, priority, date and time. The desktop shows it in a
// window of its own (TaskEditor.qml), the phone in a sheet. Enter saves.
Item {
    id: form
    required property Theme theme
    required property I18n tr
    property var task: null // to edit; null for a new one
    // Larger targets for fingers.
    property bool touch: false
    signal finished()

    readonly property TaskTime when: TaskTime { tr: form.tr }
    property int priority: 0
    property string day: ""  // "2026-12-10", or "" without a date
    property string time: "" // "17:30", or "" for any time that day
    property bool calendar: false
    property date month: new Date() // shown in the calendar
    readonly property string today: when.iso(new Date())
    readonly property string tomorrow: { const d = new Date(); d.setDate(d.getDate() + 1); return when.iso(d) }
    // What the time field holds, as the user types it ("" when a chip chose).
    property string typed: ""
    readonly property bool timeOk: typed === "" || parseTime(typed) !== ""
    // Times people pick most; for today, only those still ahead.
    readonly property var presets: ["09:00", "12:00", "15:00", "18:00", "21:00"]
        .filter(t => day !== today || t > new Date().toTimeString().slice(0, 5))
    readonly property bool valid: field.text.trim() !== "" && timeOk && backend.connected
    readonly property string due: day === "" ? "" : time === "" ? day : day + "T" + time
    readonly property bool changed: field.text.trim() !== (task?.text ?? "")
    readonly property int chipHeight: touch ? 36 : 28

    implicitHeight: body.implicitHeight

    function load(t) {
        task = t
        field.text = t?.text ?? ""
        priority = t?.priority ?? 0
        day = t?.due ? t.due.slice(0, 10) : ""
        time = t?.due && when.timed(t.due) ? t.due.slice(11) : ""
        hour.text = time !== "" && presets.indexOf(time) < 0 ? showTime(time) : ""
        typed = ""
        hour.focus = false // a sheet opens again where it was left
        calendar = false
        if (day) month = when.end(day)
        // Ready to retype on the desktop; on a phone, a selection would only get in the way.
        if (touch) field.deselect()
        else field.selectAll()
    }
    function focusText() { field.forceActiveFocus() }
    function pick(d) {
        day = d
        if (d === "") { time = ""; hour.text = ""; typed = ""; calendar = false }
    }
    // "23:20", "2320", "9", "9.30", "11pm", "11:20 p.m." or the locale's own
    // AM/PM words → "23:20"; "" if it is not a time.
    function parseTime(s) {
        let t = s.trim().toLowerCase()
        let half = ""
        const pm = [tr.locale.pmText.toLowerCase(), "午後", "오후", "下午", "pm", "p.m.", "p.m", "p"]
        const am = [tr.locale.amText.toLowerCase(), "午前", "오전", "上午", "am", "a.m.", "a.m", "a"]
        for (const [list, mark] of [[pm, "p"], [am, "a"]]) {
            const w = list.find(x => x !== "" && (t.endsWith(x) || t.startsWith(x)))
            if (w && !half) {
                half = mark
                t = (t.startsWith(w) ? t.slice(w.length) : t.slice(0, -w.length)).trim()
            }
        }
        // Any separator a number pad has: Android's has no ':'.
        const m = t.match(/^(\d{1,2})(?:\s*[:.,h\-]?\s*(\d{2}))?$/)
        if (!m) return ""
        let h = Number(m[1]); const min = Number(m[2] ?? 0)
        if (half && (h < 1 || h > 12)) return ""
        if (half === "p" && h < 12) h += 12
        if (half === "a" && h === 12) h = 0
        if (h > 23 || min > 59) return ""
        return String(h).padStart(2, "0") + ":" + String(min).padStart(2, "0")
    }
    // Whether the locale writes times with AM/PM.
    readonly property bool halfDay: /[ap]/i.test(tr.locale.timeFormat(Locale.ShortFormat))
    // "23:20" as the locale writes it: "23:20" or "11:20 PM".
    function showTime(hm) {
        const d = new Date(2000, 0, 1, Number(hm.slice(0, 2)), Number(hm.slice(3)))
        return d.toLocaleTimeString(tr.locale, Locale.ShortFormat)
    }
    function save() {
        if (!valid) return
        const t = { text: field.text.trim(), priority: priority, due: due }
        if (task) backend.task("edit", Object.assign(t, { id: task.id }))
        else backend.task("add", t)
        finished()
    }
    function remove() {
        backend.task("delete", task.id)
        finished()
    }

    component Chip: Rectangle {
        id: chip
        property string text
        property color dot: "transparent"
        property bool selected: false
        signal picked()
        width: chipRow.implicitWidth + (form.touch ? 28 : 22); height: form.chipHeight
        radius: form.theme.corner(14)
        antialiasing: radius > 0
        color: selected ? form.theme.alpha(form.theme.accent, 0.24)
             : form.theme.alpha(form.theme.ink, chipHover.hovered ? 0.13 : 0.07)
        Row {
            id: chipRow
            anchors.centerIn: parent
            spacing: 6
            Rectangle {
                visible: chip.dot.a > 0
                anchors.verticalCenter: parent.verticalCenter
                width: 8; height: 8; radius: form.theme.square ? 1 : 4
                antialiasing: true
                color: chip.dot
            }
            PText {
                theme: form.theme; text: chip.text; font.pixelSize: form.touch ? 14 : 12; tabular: false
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
        theme: form.theme
        tabular: false
        font.weight: primary ? Font.DemiBold : Font.Normal
        opacity: enabled ? 1 : 0.35
        color: primary || actionHover.hovered ? form.theme.accent : form.theme.ink2
        Accessible.role: Accessible.Button
        Accessible.name: text
        HoverHandler { id: actionHover; cursorShape: Qt.PointingHandCursor }
        TapHandler { margin: form.touch ? 12 : 0; onTapped: action.picked() }
    }

    Column {
        id: body
        width: parent.width
        spacing: form.touch ? 20 : 16

        Item {
            width: parent.width; height: form.touch ? 40 : 30
            TextInput {
                id: field
                anchors.fill: parent
                verticalAlignment: TextInput.AlignVCenter
                color: form.theme.ink
                selectionColor: form.theme.accent
                selectedTextColor: form.theme.surface
                font.family: form.theme.family; font.pixelSize: form.touch ? 19 : 17; font.weight: Font.Medium
                maximumLength: 300
                clip: true
                Keys.onReturnPressed: form.save()
                Keys.onEnterPressed: form.save()
                Accessible.name: form.tr.t("tasks.placeholder")
            }
            PText {
                theme: form.theme; secondary: true
                anchors.verticalCenter: parent.verticalCenter
                visible: field.text === ""
                text: form.tr.t("tasks.placeholder")
                font.pixelSize: form.touch ? 19 : 17; tabular: false
            }
        }

        Flow {
            width: parent.width
            spacing: 6
            Repeater {
                model: [3, 2, 1, 0]
                Chip {
                    required property int modelData
                    text: form.tr.t("tasks.priority." + modelData)
                    dot: modelData > 0 ? form.theme.priority(modelData) : "transparent"
                    selected: form.priority === modelData
                    onPicked: form.priority = modelData
                }
            }
        }

        Flow {
            width: parent.width
            spacing: 6
            Chip { text: form.tr.t("tasks.due.none"); selected: form.day === ""; onPicked: form.pick("") }
            Chip { text: form.when.cap(form.tr.t("time.today")); selected: form.day === form.today; onPicked: form.pick(form.today) }
            Chip { text: form.when.cap(form.tr.t("time.tomorrow")); selected: form.day === form.tomorrow; onPicked: form.pick(form.tomorrow) }
            Chip {
                readonly property bool other: form.day !== "" && form.day !== form.today && form.day !== form.tomorrow
                text: other ? form.tr.locale.toString(form.when.end(form.day), form.tr.t("date.short")) : form.tr.t("tasks.pick")
                selected: other || form.calendar
                onPicked: form.calendar = !form.calendar
            }
        }

        Loader { // built only while open
            active: form.calendar
            visible: active
            width: parent.width
            sourceComponent: Column {
                id: cal
                spacing: 4
                readonly property int first: form.tr.locale.firstDayOfWeek
                readonly property date start: { // the first cell
                    const d = new Date(form.month.getFullYear(), form.month.getMonth(), 1)
                    d.setDate(1 - (d.getDay() - first + 7) % 7)
                    return d
                }
                Item {
                    width: parent.width; height: 26
                    PText {
                        theme: form.theme
                        anchors.verticalCenter: parent.verticalCenter
                        text: form.tr.locale.toString(form.month, "MMMM yyyy")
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
                                onPicked: form.month = new Date(form.month.getFullYear(), form.month.getMonth() + modelData, 1)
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
                            theme: form.theme; secondary: true; font.pixelSize: 11
                            width: body.width / 7; height: 20
                            horizontalAlignment: Text.AlignHCenter
                            text: form.tr.locale.dayName((cal.first + index) % 7, Locale.NarrowFormat)
                        }
                    }
                    Repeater {
                        model: 42
                        Item {
                            id: cell
                            required property int index
                            readonly property date date: { const d = new Date(cal.start); d.setDate(d.getDate() + index); return d }
                            readonly property string iso: form.when.iso(date)
                            readonly property bool chosen: iso === form.day
                            width: body.width / 7; height: form.touch ? 40 : 30
                            Rectangle {
                                anchors.centerIn: parent
                                width: form.touch ? 36 : 28; height: width
                                radius: form.theme.corner(14)
                                antialiasing: true
                                color: cell.chosen ? form.theme.accent : cellHover.hovered ? form.theme.track : "transparent"
                                border { width: cell.iso === form.today && !cell.chosen ? 1 : 0; color: form.theme.accent }
                            }
                            PText {
                                theme: form.theme
                                anchors.centerIn: parent
                                text: cell.date.getDate()
                                font.pixelSize: form.touch ? 14 : 12
                                color: cell.chosen ? form.theme.surface : form.theme.ink
                                opacity: cell.date.getMonth() === form.month.getMonth() ? (cell.iso < form.today ? 0.45 : 1) : 0.25
                            }
                            HoverHandler { id: cellHover; cursorShape: Qt.PointingHandCursor }
                            TapHandler { onTapped: { form.pick(cell.iso); form.calendar = false } }
                        }
                    }
                }
            }
        }

        Flow { // time, once there is a date
            visible: form.day !== ""
            width: parent.width
            spacing: 6
            Chip { text: form.tr.t("tasks.anytime"); selected: form.time === ""; onPicked: { form.time = ""; hour.text = ""; form.typed = "" } }
            Repeater {
                model: form.presets
                Chip {
                    required property string modelData
                    // "9 AM" rather than "9:00 AM"; "9:00" stays, it reads as a time.
                    text: form.halfDay
                        ? form.showTime(modelData).replace(/[:.]00(?=\D)/, "") : form.showTime(modelData)
                    selected: form.time === modelData && form.typed === "" && hour.text === ""
                    onPicked: { form.time = modelData; hour.text = ""; form.typed = ""; hour.focus = false }
                }
            }
            Rectangle { // any other time, typed
                readonly property bool chosen: hour.text !== "" && form.timeOk
                width: Math.max(hint.implicitWidth, hour.contentWidth + 2) + (form.touch ? 28 : 22)
                height: form.chipHeight
                radius: form.theme.corner(14)
                antialiasing: radius > 0
                color: chosen && !hour.activeFocus ? form.theme.alpha(form.theme.accent, 0.24)
                     : form.theme.alpha(form.theme.ink, hourHover.hovered ? 0.13 : 0.07)
                border { width: hour.activeFocus || !form.timeOk ? 1.5 : 0; color: form.timeOk ? form.theme.accent : form.theme.high }
                TextInput {
                    id: hour
                    anchors.centerIn: parent
                    width: parent.width - (form.touch ? 28 : 22)
                    horizontalAlignment: TextInput.AlignHCenter
                    color: form.theme.ink
                    selectionColor: form.theme.accent
                    selectedTextColor: form.theme.surface
                    font.family: form.theme.family; font.pixelSize: form.touch ? 14 : 12
                    font.weight: parent.chosen ? Font.DemiBold : Font.Normal
                    font.features: ({ "tnum": 1 })
                    maximumLength: 12
                    // A number pad, or letters too where "pm" is needed; no
                    // suggestions, so each key arrives at once.
                    inputMethodHints: (form.halfDay ? Qt.ImhPreferNumbers : Qt.ImhDigitsOnly | Qt.ImhFormattedNumbersOnly)
                                      | Qt.ImhNoPredictiveText | Qt.ImhNoAutoUppercase
                    // displayText includes what an Android keyboard has not committed yet.
                    onDisplayTextChanged: {
                        if (!activeFocus) return
                        form.typed = displayText
                        const t = form.parseTime(displayText)
                        if (t !== "" || displayText.trim() === "") form.time = t
                    }
                    onEditingFinished: { // tidy it up: "2320" → "23:20", "11pm" → "11:00 PM"
                        form.typed = ""
                        if (form.time !== "" && form.parseTime(text) !== "") text = form.showTime(form.time)
                        else if (form.parseTime(text) === "") text = ""
                    }
                    Keys.onReturnPressed: form.save()
                    Keys.onEnterPressed: form.save()
                    Accessible.name: form.tr.t("tasks.time")
                }
                PText {
                    id: hint
                    theme: form.theme
                    anchors.centerIn: parent
                    visible: hour.displayText === "" && !hour.activeFocus
                    text: form.tr.t("tasks.pick_time")
                    font.pixelSize: form.touch ? 14 : 12; tabular: false
                }
                HoverHandler { id: hourHover; cursorShape: Qt.IBeamCursor }
                TapHandler { onTapped: hour.forceActiveFocus() }
            }
        }

        Item {
            width: parent.width; height: form.touch ? 36 : 24
            Action {
                visible: form.task !== null
                anchors.verticalCenter: parent.verticalCenter
                text: form.tr.t("tasks.delete")
                color: form.theme.high
                onPicked: form.remove()
            }
            Row {
                anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                spacing: 22
                Action { text: form.tr.t("tasks.cancel"); onPicked: form.finished() }
                Action { text: form.tr.t("tasks.save"); primary: true; enabled: form.valid; onPicked: form.save() }
            }
        }
    }
}
