import QtQuick

// Text that opens a page. It looks like the text around it until pointed at.
PText {
    id: link
    required property var ctx // the PanelView
    property string url
    // Also light up when something around it is pointed at.
    property bool lit: false
    readonly property bool active: url !== "" && (lit || hover.hovered)
    theme: ctx.theme
    color: active ? theme.accent : secondary ? theme.ink2 : theme.ink
    font.underline: url !== "" && hover.hovered
    tabular: false
    Accessible.role: url ? Accessible.Link : Accessible.StaticText
    Accessible.name: text
    HoverHandler { id: hover; enabled: link.url !== ""; cursorShape: Qt.PointingHandCursor }
    TapHandler { enabled: link.url !== ""; onTapped: link.ctx.open(link.url) }
}
