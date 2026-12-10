import QtQuick

// Someone's GitHub picture, or their initial. Opens their profile.
Item {
    id: avatar
    required property var ctx // the PanelView
    required property string login
    property int size: 18
    width: size; height: size

    Rectangle {
        anchors.fill: parent
        visible: image.status !== Image.Ready
        radius: avatar.ctx.theme.corner(avatar.size / 2)
        antialiasing: true
        color: avatar.ctx.theme.alpha(avatar.ctx.theme.accent, 0.3)
        PText { theme: avatar.ctx.theme; anchors.centerIn: parent; text: avatar.login.charAt(0).toUpperCase(); font.pixelSize: avatar.size * 0.55; font.weight: Font.DemiBold }
    }
    Image {
        id: image
        anchors.fill: parent
        source: avatar.ctx.snap.github?.data?.avatars?.[avatar.login] ?? ""
        smooth: true; mipmap: true
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
    TapHandler { onTapped: avatar.ctx.open("https://github.com/" + avatar.login) }
}
