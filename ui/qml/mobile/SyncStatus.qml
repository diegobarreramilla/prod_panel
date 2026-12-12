import QtQuick

// How the sync with the PC is going, in a few words.
QtObject {
    function text(pc, tr, now) {
        if (!pc) return ""
        if (pc.syncing) return tr.t("mobile.syncing")
        if (pc.error_code) return tr.t("mobile.error." + pc.error_code)
        if (!pc.last_sync) return tr.t("mobile.never")
        return tr.t("mobile.synced", { when: tr.ago(new Date(pc.last_sync * 1000), now) })
    }
}
