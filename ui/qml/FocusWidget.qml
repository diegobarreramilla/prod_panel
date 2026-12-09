import QtQuick

Column {
    id: root
    required property var theme
    required property var snap
    required property date now
    readonly property bool wanted: true
    readonly property var focus_: snap.focus ?? ({ today: 0, goal: 1, project: "", week: [] })
    property var hovered: null
    spacing: 18

    Item {
        width: parent.width
        height: 78

        Column {
            spacing: 2
            anchors.verticalCenter: parent.verticalCenter
            Label { theme: root.theme; text: "Tiempo de hoy"; secondary: true }
            Row {
                spacing: 3
                Repeater {
                    model: {
                        const h = Math.floor(root.focus_.today / 3600), m = Math.floor(root.focus_.today % 3600 / 60)
                        return h > 0 ? [[h, "h"], [m, "min"]] : [[m, "min"]]
                    }
                    Row {
                        required property var modelData
                        spacing: 3
                        Label { id: num; theme: root.theme; text: modelData[0]; font.pixelSize: 38; font.weight: Font.DemiBold; font.letterSpacing: -1 }
                        Label { theme: root.theme; text: modelData[1]; secondary: true; font.pixelSize: 16; rightPadding: 5; anchors.baseline: num.baseline }
                    }
                }
            }
            Label {
                theme: root.theme; secondary: true
                width: root.width - 100
                text: root.focus_.project ? `Ahora en ${root.focus_.project}` : `Meta: ${root.theme.hours(root.focus_.goal)}`
            }
        }
        Ring {
            width: 72; height: 72
            anchors { right: parent.right; verticalCenter: parent.verticalCenter }
            value: root.focus_.today / root.focus_.goal
            color: root.theme.accent; track: root.theme.track
            Label {
                theme: root.theme
                anchors.centerIn: parent
                text: `${Math.round(100 * root.focus_.today / root.focus_.goal)}%`
                font.weight: Font.DemiBold; font.pixelSize: 14
            }
        }
    }

    Column {
        width: parent.width
        spacing: 10
        Label {
            theme: root.theme; secondary: true; font.pixelSize: 12
            width: parent.width
            text: {
                if (root.hovered)
                    return `${Qt.locale("es_ES").toString(root.theme.localDate(root.hovered.date), "dddd d")}: ${root.theme.hours(root.hovered.seconds)}`
                const total = root.focus_.week.reduce((a, d) => a + d.seconds, 0)
                return `Últimos 7 días: ${root.theme.hours(total)}`
            }
        }
        Row {
            id: bars
            width: parent.width
            readonly property real peak: Math.max(3600, ...root.focus_.week.map(d => d.seconds))
            Repeater {
                model: root.focus_.week
                Item {
                    id: day
                    required property var modelData
                    required property int index
                    readonly property bool today: index === root.focus_.week.length - 1
                    width: bars.width / 7
                    height: 72
                    Rectangle {
                        width: 22; radius: 4; antialiasing: true
                        height: Math.max(3, 52 * day.modelData.seconds / bars.peak)
                        anchors { bottom: letter.top; bottomMargin: 5; horizontalCenter: parent.horizontalCenter }
                        color: day.modelData.seconds === 0 ? root.theme.track
                             : day.today || hover.hovered ? root.theme.accent : root.theme.alpha(root.theme.accent, 0.42)
                    }
                    Label {
                        id: letter
                        theme: root.theme; secondary: !day.today; font.pixelSize: 11
                        font.weight: day.today ? Font.DemiBold : Font.Normal
                        anchors { bottom: parent.bottom; horizontalCenter: parent.horizontalCenter }
                        text: Qt.locale("es_ES").dayName(root.theme.localDate(day.modelData.date).getDay(), Locale.NarrowFormat)
                    }
                    HoverHandler { id: hover; onHoveredChanged: root.hovered = hovered ? day.modelData : null }
                }
            }
        }
    }
}
