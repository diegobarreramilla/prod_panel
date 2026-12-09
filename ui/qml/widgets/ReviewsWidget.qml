import QtQuick
import ProdPanel

PullList {
    id: root
    pulls: ctx.snap.github?.data?.reviews ?? []
    total: ctx.snap.github?.data?.review ?? 0
    title: ctx.tr.t("widget.reviews")
    url: "https://github.com/pulls/review-requested"
    lead: Avatar { ctx: root.ctx; login: parent?.pull.author ?? "" }
    note: p => `${p.author} · ${ctx.tr.ago(new Date(p.created), ctx.now)}`
}
