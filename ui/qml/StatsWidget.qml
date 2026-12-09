import QtQuick

Row {
    id: root
    required property var theme
    required property var snap
    required property date now
    readonly property bool wanted: true
    readonly property var gh: snap.github?.data ?? null

    Repeater {
        model: [
            { value: root.snap.commits_today ?? 0, label: "Commits hoy", url: "" },
            { value: root.gh ? root.gh.merged : "–", label: "PR aceptados", url: "https://github.com/pulls?q=is%3Apr+is%3Amerged+author%3A%40me" },
            { value: root.gh ? root.gh.review : "–", label: "Por revisar", url: "https://github.com/pulls/review-requested" },
            { value: root.gh ? root.snap.github.streak : "–", label: "Días de racha", url: "" }
        ]
        Item {
            id: tile
            required property var modelData
            width: root.width / 4
            height: col.height
            Column {
                id: col
                width: parent.width
                spacing: 1
                Label { theme: root.theme; text: tile.modelData.value; font.pixelSize: 24; font.weight: Font.DemiBold; color: hover.hovered && tile.modelData.url ? root.theme.accent : root.theme.ink }
                Label { theme: root.theme; text: tile.modelData.label; secondary: true; font.pixelSize: 11 }
            }
            HoverHandler { id: hover; cursorShape: tile.modelData.url ? Qt.PointingHandCursor : Qt.ArrowCursor }
            TapHandler { enabled: tile.modelData.url !== ""; onTapped: Qt.openUrlExternally(tile.modelData.url) }
        }
    }
}
