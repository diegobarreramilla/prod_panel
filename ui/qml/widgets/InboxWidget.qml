import QtQuick
import ProdPanel

// What needs the user, most pressing first: their failing pull requests, other
// people's waiting for review, work not pushed and, last, the rest of theirs.
Item {
    id: root
    required property var ctx // the PanelView
    readonly property var tr: ctx.tr
    readonly property bool hidden: ctx.panel.private ?? false
    // Three on the desktop; on a phone, as many as the tile is tall for.
    readonly property int shown: ctx.touch ? Math.max(3, Math.floor((height - 22) / 36)) : 3
    readonly property var items: {
        const gh = ctx.snap.github?.data
        const mine = (gh?.pulls ?? []).map(p => ({ kind: "ci", ci: p.ci, text: p.title, url: p.url, iconUrl: p.ci ? p.url + "/checks" : "",
            detail: [`${p.repo.split("/").pop()} #${p.number}`, p.draft ? tr.t("pulls.draft") : "", p.ci ? tr.t("ci." + p.ci) : ""] }))
        const reviews = (gh?.reviews ?? []).map(p => ({ kind: "review", login: p.author, text: p.title, url: p.url,
            detail: [`${p.repo.split("/").pop()} #${p.number}`, p.author, tr.ago(new Date(p.created), ctx.now)] }))
        const local = (ctx.snap.unpushed ?? []).map(u => ({ kind: "push", text: tr.t("inbox.unpushed", { project: hidden ? "…" : u.name }), url: u.url,
            detail: [u.commits ? tr.n("repos.commits", u.commits) : "", u.changes ? tr.n("unpushed.changes", u.changes) : ""] }))
        return mine.filter(p => p.ci === "failure").concat(reviews, local, mine.filter(p => p.ci !== "failure"))
    }
    property int hoveredRow: -1
    readonly property var hovered: items[hoveredRow] ?? null

    TileTitle {
        ctx: root.ctx
        text: root.tr.t("widget.inbox") + (root.items.length > root.shown ? `  ${root.items.length}` : "")
        url: "https://github.com/pulls"
        detail: root.hovered && !root.hidden ? root.hovered.detail.filter(s => s).join(" · ") : ""
    }
    Column {
        anchors { left: parent.left; right: parent.right; bottom: parent.bottom; bottomMargin: -4 }
        Repeater {
            model: root.items.slice(0, root.shown)
            TileRow {
                id: row
                required property var modelData
                ctx: root.ctx
                text: root.hidden && modelData.kind !== "push" ? root.tr.t("repos.hidden") : modelData.text
                url: modelData.url
                required property int index
                // By index: QML copies modelData, so comparing it never matches.
                onHoveredChanged: { if (hovered) root.hoveredRow = index; else if (root.hoveredRow === index) root.hoveredRow = -1 }
                icon: Loader {
                    sourceComponent: ({ ci: check, review: face, push: arrow })[row.modelData.kind]
                    Component {
                        id: check
                        CheckIcon {
                            theme: root.ctx.theme; ci: row.modelData.ci
                            HoverHandler { enabled: !!row.modelData.iconUrl; cursorShape: Qt.PointingHandCursor }
                            TapHandler { enabled: !!row.modelData.iconUrl; onTapped: root.ctx.open(row.modelData.iconUrl) }
                        }
                    }
                    Component { id: face; Avatar { ctx: root.ctx; login: row.modelData.login; size: 20 } }
                    Component {
                        id: arrow
                        Rectangle {
                            width: 20; height: 20; radius: 10
                            antialiasing: true
                            color: root.ctx.theme.alpha(root.ctx.theme.accent, 0.22)
                            PText { theme: root.ctx.theme; anchors.centerIn: parent; text: "↑"; font.pixelSize: 12; font.weight: Font.Bold; color: root.ctx.theme.accent }
                        }
                    }
                }
            }
        }
    }
    Column {
        visible: root.items.length === 0
        anchors.centerIn: parent
        anchors.verticalCenterOffset: 8
        spacing: 8
        CheckIcon { theme: root.ctx.theme; ci: "success"; anchors.horizontalCenter: parent.horizontalCenter }
        PText { theme: root.ctx.theme; secondary: true; text: root.tr.t("inbox.empty") }
    }
}
