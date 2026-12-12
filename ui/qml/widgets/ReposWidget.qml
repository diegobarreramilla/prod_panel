import QtQuick
import ProdPanel

// Repositories worked on lately: commits, pull requests or reviews, anyone's.
Item {
    id: root
    required property var ctx // the PanelView
    readonly property var tr: ctx.tr
    readonly property var gh: ctx.snap.github?.data ?? null
    readonly property bool hidden: ctx.panel.private ?? false
    // Three on the desktop; on a phone, as many as the tile is tall for.
    readonly property int shown: ctx.touch ? Math.max(3, Math.floor((height - 22) / 36)) : 3
    property int hoveredRow: -1
    readonly property var hovered: gh?.repos?.[hoveredRow] ?? null

    function describe(r) {
        // GitHub groups commits by day, so hours would be false precision.
        const then = new Date(r.last), today = new Date(ctx.now)
        const d = Math.round((today.setHours(0, 0, 0, 0) - then.setHours(0, 0, 0, 0)) / 86400000)
        const when = d <= 0 ? tr.t("time.today") : d === 1 ? tr.t("time.yesterday") : tr.t("time.days", { n: d })
        // What was done there: commits, pull requests or reviews.
        const done = [["repos.commits", r.commits], ["repos.pulls", r.pulls ?? 0], ["repos.reviews", r.reviews ?? 0]]
            .filter(k => k[1] > 0).map(k => tr.n(k[0], k[1]))
        return done.concat(when).join(" · ")
    }

    TileTitle {
        ctx: root.ctx
        text: root.tr.t("widget.repos")
        url: root.gh ? `https://github.com/${root.gh.login}?tab=repositories` : ""
        detail: root.hovered ? root.describe(root.hovered) : ""
    }
    Column {
        anchors { left: parent.left; right: parent.right; bottom: parent.bottom; bottomMargin: -4 }
        Repeater {
            model: (root.gh?.repos ?? []).slice(0, root.shown)
            TileRow {
                id: row
                required property var modelData
                readonly property var parts: modelData.name.split("/")
                readonly property bool own: parts[0] === root.gh?.login
                ctx: root.ctx
                text: root.hidden ? root.tr.t("repos.hidden") : parts[1]
                url: modelData.url
                // GitHub's own names, the same in every language.
                shortcuts: [["Issues", modelData.url + "/issues"], ["PRs", modelData.url + "/pulls"]]
                    .concat(own || root.hidden ? [] : [[parts[0], "https://github.com/" + parts[0]]])
                required property int index
                // By index: QML copies modelData, so comparing it never matches.
                onHoveredChanged: { if (hovered) root.hoveredRow = index; else if (root.hoveredRow === index) root.hoveredRow = -1 }
                icon: Rectangle {
                    width: 20; height: 20; radius: root.ctx.theme.corner(5)
                    antialiasing: true
                    color: root.ctx.theme.track
                    PText { theme: root.ctx.theme; secondary: true; anchors.centerIn: parent; text: root.hidden ? "·" : row.parts[1].charAt(0).toUpperCase(); font.pixelSize: 11; font.weight: Font.DemiBold }
                }
            }
        }
    }
}
