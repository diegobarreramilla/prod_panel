import QtQuick
import ProdPanel

Column {
    id: root
    required property var ctx // the PanelView
    readonly property var tr: ctx.tr
    readonly property var gh: ctx.snap.github?.data ?? null
    readonly property bool hidden: ctx.panel.private ?? false
    spacing: 8

    Link {
        ctx: root.ctx
        text: root.tr.t("repos.title"); secondary: true; font.pixelSize: 12
        url: root.gh ? `https://github.com/${root.gh.login}?tab=repositories` : ""
    }
    Column {
        width: parent.width
        Repeater {
            model: (root.gh?.repos ?? []).slice(0, root.ctx.panel.repos_count ?? 6)
            Item {
                id: row
                required property var modelData
                readonly property var parts: modelData.name.split("/")
                width: parent.width
                height: 28

                Rectangle {
                    visible: hover.hovered
                    anchors { fill: parent; leftMargin: -8; rightMargin: -8 }
                    radius: root.ctx.theme.corner(6)
                    color: root.ctx.theme.alpha(root.ctx.theme.ink, 0.06)
                }
                // Other people's repositories show, and link to, their owner.
                Link {
                    id: owner
                    ctx: root.ctx; secondary: true
                    visible: !root.hidden && row.parts[0] !== root.gh?.login
                    anchors { left: parent.left; verticalCenter: parent.verticalCenter }
                    width: visible ? Math.min(implicitWidth, row.width * 0.25) : 0
                    text: row.parts[0]
                    url: "https://github.com/" + row.parts[0]
                }
                PText {
                    id: slash
                    theme: root.ctx.theme; secondary: true
                    visible: owner.visible
                    anchors { left: owner.right; verticalCenter: parent.verticalCenter }
                    width: visible ? implicitWidth : 0
                    text: "/"
                }
                Link {
                    ctx: root.ctx
                    anchors { left: slash.right; verticalCenter: parent.verticalCenter }
                    width: Math.min(implicitWidth, row.width - x - right.width - 12)
                    text: root.hidden ? root.tr.t("repos.hidden") : row.parts[1]
                    url: row.modelData.url
                    font.weight: Font.Medium
                }
                Item {
                    id: right
                    width: Math.max(meta.width, shortcuts.width); height: parent.height
                    anchors.right: parent.right
                    PText {
                        id: meta
                        theme: root.ctx.theme; secondary: true; font.pixelSize: 12
                        visible: !hover.hovered
                        anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                        // GitHub groups commits by day, so hours would be false precision.
                        text: {
                            const then = new Date(row.modelData.last), today = new Date(root.ctx.now)
                            const d = Math.round((today.setHours(0, 0, 0, 0) - then.setHours(0, 0, 0, 0)) / 86400000)
                            const when = d <= 0 ? root.tr.t("time.today") : d === 1 ? root.tr.t("time.yesterday") : root.tr.t("time.days", { n: d })
                            return `${root.tr.n("repos.commits", row.modelData.commits)} · ${when}`
                        }
                    }
                    Row {
                        id: shortcuts
                        visible: hover.hovered
                        spacing: 12
                        anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                        Repeater {
                            // GitHub's own names, the same in every language.
                            model: [["Issues", "/issues"], ["PRs", "/pulls"], ["↗", ""]]
                            Link {
                                required property var modelData
                                ctx: root.ctx; secondary: true; font.pixelSize: 12
                                text: modelData[0]
                                url: row.modelData.url + modelData[1]
                            }
                        }
                    }
                }
                HoverHandler { id: hover }
            }
        }
    }
}
