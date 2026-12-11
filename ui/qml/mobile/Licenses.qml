import QtQuick
import ProdPanel

// The licenses of what the app ships (ui/mobile/NOTICE.txt), read only
// while open: it is long.
Sheet {
    id: root
    required property I18n tr

    Column {
        width: parent.width
        spacing: 14
        PText {
            theme: root.theme
            width: parent.width
            text: root.tr.t("mobile.licenses")
            font.pixelSize: 20; font.weight: Font.DemiBold; tabular: false
            wrapMode: Text.Wrap; elide: Text.ElideNone
        }
        // Paragraphs, not one text: the software renderer draws a text that
        // tall with broken glyphs.
        Loader {
            active: root.visible // until it has slid away
            width: parent.width
            sourceComponent: Column {
                spacing: 10
                Repeater {
                    model: backend.notice()
                    PText {
                        required property string modelData
                        theme: root.theme
                        width: parent.width
                        readonly property bool heading: modelData.startsWith("==== ")
                        secondary: !heading
                        text: heading ? modelData.slice(5, -5) : modelData
                        topPadding: heading ? 14 : 0
                        font.pixelSize: heading ? 13 : 11
                        font.weight: heading ? Font.DemiBold : Font.Normal
                        tabular: false
                        wrapMode: Text.Wrap; elide: Text.ElideNone
                    }
                }
            }
        }
    }
}
