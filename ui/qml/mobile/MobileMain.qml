import QtQuick
import QtQuick.Window
import ProdPanel

// The phone app: the desktop panel's tiles in a scrolling column, two across
// in portrait and as many as fit in landscape, scaled to the screen's width.
// Pull down to sync with the PC; the sliders open the settings.
Window {
    id: app
    visible: true
    flags: Qt.Window | Qt.ExpandedClientAreaHint // draw behind the system bars
    title: "ProdPanel"

    readonly property var snap: backend.snapshot
    readonly property var cfg: snap.config ?? ({})
    readonly property Theme theme: Theme { panel: app.cfg.panel ?? ({}) }
    readonly property I18n tr: I18n { setting: app.cfg.general?.language ?? "auto" }
    readonly property SyncStatus status: SyncStatus {}
    property date now: new Date()

    // The page sits a little deeper than the tiles, as cards on a table.
    readonly property bool light: theme.surface.hslLightness > 0.5
    color: light ? Qt.darker(theme.surface, 1.05) : Qt.darker(theme.surface, 1.5)
    onLightChanged: backend.setLightBars(light)

    Timer { interval: 30000; running: true; repeat: true; onTriggered: app.now = new Date() }
    Connections { target: backend; function onSnapshotChanged() { app.now = new Date() } }
    Connections {
        target: backend
        function onSettingsRequested() { settings.open() }
        function onPairingStarted() { settings.pairing = true; settings.open() }
    }

    // The home screen widget draws with the app's colors and words; it gets
    // them through the core, which keeps them for when the app is closed.
    readonly property string widgetStyle: JSON.stringify({
        surface: `${theme.surface}`, ink: `${theme.ink}`, ink2: `${theme.ink2}`, accent: `${theme.accent}`,
        track: `${theme.track}`, neutral: `${theme.priority(0)}`, low: `${theme.low}`, medium: `${theme.medium}`, high: `${theme.high}`,
        square: theme.square, mono: theme.mono, opacity: 0.9, locale: tr.meta.locale ?? "en_US",
        texts: { title: tr.t("widget.tasks"), empty: tr.t("tasks.empty"), today: tr.t("time.today"),
                 tomorrow: tr.t("time.tomorrow"), yesterday: tr.t("time.yesterday") }
    })
    onWidgetStyleChanged: Qt.callLater(() => backend.set("widget.style", JSON.parse(app.widgetStyle)))
    Component.onCompleted: backend.setLightBars(light)

    Item {
        id: frame
        anchors.fill: parent
        focus: true
        readonly property real safeTop: SafeArea.margins.top
        readonly property real safeBottom: SafeArea.margins.bottom
        readonly property real inset: SafeArea.margins.left + margin
        readonly property real margin: 16
        readonly property real room: width - SafeArea.margins.left - SafeArea.margins.right - 2 * margin
        // Columns of the panel's 168 px tiles that fit, then scaled to fill the width.
        readonly property int columns: Math.max(2, Math.min(6, Math.floor((room + panel.gap) / (panel.side + panel.gap))))
        readonly property real zoom: room / (columns * (panel.side + panel.gap) - panel.gap)

        // Back closes what is open before leaving the app.
        Keys.onBackPressed: event => {
            if (tasks.opened) tasks.close()
            else if (licenses.opened) licenses.close()
            else if (settings.opened) settings.close()
            else event.accepted = false
        }

        Flickable {
            id: flick
            anchors.fill: parent
            topMargin: frame.safeTop
            bottomMargin: frame.safeBottom + frame.margin
            contentWidth: width
            contentHeight: header.height + panel.height * frame.zoom
            readonly property bool pulled: contentY < -topMargin - 72
            // Android gives the system bars' size after the window shows.
            onTopMarginChanged: if (!moving) contentY = -topMargin
            onDragEnded: if (pulled && app.snap.pc) backend.sync()

            Item {
                id: header
                x: frame.inset; width: frame.room; height: 76
                Column {
                    anchors { left: parent.left; right: gear.left; rightMargin: 12; verticalCenter: parent.verticalCenter }
                    spacing: 3
                    PText {
                        theme: app.theme
                        width: parent.width
                        text: { const s = app.tr.locale.toString(app.now, app.tr.t("mobile.date")); return app.theme.title(s.charAt(0).toUpperCase() + s.slice(1)) }
                        font.pixelSize: 22; font.weight: Font.DemiBold; tabular: false
                    }
                    PText {
                        theme: app.theme; secondary: true
                        width: parent.width
                        visible: text !== ""
                        font.pixelSize: 12
                        text: flick.pulled && app.snap.pc ? app.tr.t("mobile.pull")
                            : app.snap.pc ? `${app.snap.pc.name} · ${app.status.text(app.snap.pc, app.tr, app.now)}` : ""
                        color: app.snap.pc?.error_code && !flick.pulled ? app.theme.high : app.theme.ink2
                    }
                }
                Item { // the settings: two sliders, as on the desktop panel
                    id: gear
                    anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                    width: 18; height: 18
                    Repeater {
                        model: [{ y: 4, knob: 10 }, { y: 13, knob: 2 }]
                        Item {
                            required property var modelData
                            Rectangle { y: modelData.y; width: 18; height: 1.5; color: app.theme.ink2 }
                            Rectangle { x: modelData.knob; y: modelData.y - 2.5; width: 6; height: 6; radius: app.theme.square ? 1 : 3; antialiasing: true; color: app.theme.ink2 }
                        }
                    }
                    Accessible.role: Accessible.Button
                    Accessible.name: app.tr.t("mobile.settings")
                    TapHandler { margin: 14; onTapped: settings.open() }
                }
            }

            PanelView {
                id: panel
                x: frame.inset; y: header.height
                snap: app.snap
                connected: true
                touch: true
                wantedColumns: frame.columns
                now: app.now
                scale: frame.zoom
                transformOrigin: Item.TopLeft
                onTaskEditRequested: task => tasks.edit(task)
            }
        }

        Rectangle { // behind the status bar, once the tiles scroll under it
            width: parent.width; height: frame.safeTop
            color: app.color
            opacity: flick.contentY > -flick.topMargin + 4 ? 0.96 : 0
            Behavior on opacity { NumberAnimation { duration: 120 } }
        }

        TaskSheet { id: tasks; theme: app.theme; tr: app.tr; safeBottom: frame.safeBottom }
        MobileSettings {
            id: settings
            theme: app.theme; tr: app.tr; snap: app.snap; now: app.now; safeBottom: frame.safeBottom
            onLicensesRequested: licenses.open()
        }
        Licenses { id: licenses; theme: app.theme; tr: app.tr; safeBottom: frame.safeBottom }
    }
}
