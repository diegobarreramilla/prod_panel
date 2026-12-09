import QtQuick

Text {
    required property var theme
    property bool secondary: false
    property bool tabular: true
    color: secondary ? theme.ink2 : theme.ink
    font.family: theme.family
    font.pixelSize: 13
    font.features: ({ "tnum": tabular ? 1 : 0 })
    elide: Text.ElideRight
    textFormat: Text.PlainText
}
