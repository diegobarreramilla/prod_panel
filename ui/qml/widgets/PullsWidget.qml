import QtQuick
import ProdPanel

PullList {
    id: root
    pulls: ctx.snap.github?.data?.pulls ?? []
    total: ctx.snap.github?.data?.open ?? 0
    title: ctx.tr.t("widget.pulls")
    url: "https://github.com/pulls"
    lead: Item {
        id: lead
        readonly property var pull: parent?.pull
        width: 18; height: 18
        CheckIcon { theme: root.ctx.theme; ci: lead.pull?.ci ?? "" }
        HoverHandler { enabled: !!lead.pull?.ci; cursorShape: Qt.PointingHandCursor }
        TapHandler { enabled: !!lead.pull?.ci; onTapped: root.ctx.open(lead.pull.url + "/checks") }
    }
    note: p => [p.draft ? ctx.tr.t("pulls.draft") : "", p.ci ? ctx.tr.t("ci." + p.ci) : ""].filter(s => s).join(" · ")
}
