import QtQuick
import ProdPanel

Column {
    id: page
    required property var ui
    SCombo {
        ui: page.ui; label: page.ui.tr.t("page.language"); key: "general.language"
        options: [{ value: "auto", text: page.ui.tr.t("common.auto") }].concat(backend.locales().map(l => ({ value: l.code, text: l.name })))
    }
}
