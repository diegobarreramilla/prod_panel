#include "panelwindow.h"
#include <QGuiApplication>
#include <QPainterPath>
#include <QScreen>
#include <QTimer>

#ifdef HAVE_LAYERSHELL
#include <LayerShellQt/Window>
#endif
#ifdef HAVE_KWINDOWSYSTEM
#include <KWindowEffects>
#endif

using namespace Qt::StringLiterals;

PanelWindow::PanelWindow()
{
    setColor(Qt::transparent);
    setTitle(u"ProdPanel"_s);
    setResizeMode(QQuickView::SizeViewToRootObject);
#ifdef Q_OS_WIN
    setFlags(Qt::Tool | Qt::FramelessWindowHint | Qt::WindowDoesNotAcceptFocus);
    pinToDesktop();
#else
    setFlags(Qt::FramelessWindowHint | Qt::WindowStaysOnBottomHint | Qt::WindowDoesNotAcceptFocus);
#endif

#ifdef HAVE_LAYERSHELL
    // Mutter (GNOME) does not implement layer-shell.
    if (QGuiApplication::platformName().startsWith("wayland"_L1)
        && !qEnvironmentVariable("XDG_CURRENT_DESKTOP").contains("GNOME"_L1)) {
        m_layerShell = true;
        auto *ls = LayerShellQt::Window::get(this);
        // Bottom, not Background: the latter is where Plasma draws the wallpaper.
        ls->setLayer(LayerShellQt::Window::LayerBottom);
        ls->setScope(u"prodpanel"_s);
        ls->setKeyboardInteractivity(LayerShellQt::Window::KeyboardInteractivityNone);
#ifdef HAVE_LAYERSHELL_ACTIVATE
        ls->setActivateOnShow(false);
#endif
        ls->setCloseOnDismissed(false);
    }
#endif
    auto resized = [this] {
        if (!m_layerShell)
            reposition();
        updateBlur();
    };
    connect(this, &QWindow::widthChanged, this, resized);
    connect(this, &QWindow::heightChanged, this, resized);
    connect(this, &QWindow::visibleChanged, this, &PanelWindow::updateBlur);
#ifdef HAVE_X11
    if (QGuiApplication::platformName() == "xcb"_L1)
        connect(this, &QWindow::visibleChanged, this, [this](bool on) {
            // Once the window manager has it: before, it drops these requests.
            if (on)
                QTimer::singleShot(300, this, &PanelWindow::pinOnX11);
        });
#endif
    // The taskbar moved, the resolution changed...
    auto follow = [this, resized](QScreen *s) {
        disconnect(m_geometry);
        if (s)
            m_geometry = connect(s, &QScreen::availableGeometryChanged, this, resized);
    };
    connect(this, &QWindow::screenChanged, this, follow);
    follow(screen());

    // Screens come and go on suspend, with the monitor off or unplugged. The
    // compositor closes a layer surface whose output disappears, and Qt keeps
    // the window "visible" without it, so map it again once they settle.
    m_outputs = new QTimer(this);
    m_outputs->setSingleShot(true);
    m_outputs->setInterval(800);
    connect(m_outputs, &QTimer::timeout, this, [this] { place(true); });
    connect(qGuiApp, &QGuiApplication::screenAdded, m_outputs, qOverload<>(&QTimer::start));
    connect(qGuiApp, &QGuiApplication::screenRemoved, m_outputs, qOverload<>(&QTimer::start));
    connect(qGuiApp, &QGuiApplication::primaryScreenChanged, m_outputs, qOverload<>(&QTimer::start));
}

// Qt puts windows on a placeholder while there is no output at all.
static bool isReal(const QScreen *s)
{
    return s && !s->name().isEmpty() && !s->geometry().isEmpty();
}

void PanelWindow::apply(const QVariantMap &panel)
{
    m_position = panel.value(u"position"_s, m_position).toString();
    m_margin = panel.value(u"margin"_s, m_margin).toInt();
    m_blur = panel.value(u"blur"_s, m_blur).toBool() && panel.value(u"opacity"_s, 1.0).toReal() < 1;
    m_panel = panel;
    place(false);
}

void PanelWindow::present()
{
    m_wanted = true;
    if (isReal(screen()))
        show();
}

void PanelWindow::place(bool force)
{
    const QString name = m_panel.value(u"screen"_s).toString();
    QScreen *target = isReal(QGuiApplication::primaryScreen()) ? QGuiApplication::primaryScreen() : nullptr;
    const auto screens = QGuiApplication::screens();
    for (QScreen *s : screens) {
        if (!target && isReal(s))
            target = s;
        if (isReal(s) && s->name() == name)
            target = s;
    }
    if (!target) {
        hide(); // nothing to show it on; screenAdded brings it back
        return;
    }
    if (force || target != screen()) {
        // A layer surface cannot change output once mapped: map it again.
        hide();
        setScreen(target);
#ifdef HAVE_LAYERSHELL
#ifdef HAVE_LAYERSHELL_SCREEN
        if (m_layerShell) // older versions take the window's own screen, set above
            LayerShellQt::Window::get(this)->setScreen(target);
#endif
#endif
    }
    if (m_wanted)
        show();
    reposition();
    updateBlur();
}

void PanelWindow::setTiles(const QVariantList &rects, qreal radius)
{
    m_tiles.clear();
    for (const QVariant &r : rects)
        m_tiles << r.toRectF();
    m_radius = radius;
    updateBlur();
    update(); // the blur, like the position, waits for a commit
}

void PanelWindow::reposition()
{
    const bool top = m_position.contains("top"_L1), bottom = m_position.contains("bottom"_L1);
    const bool left = m_position.contains("left"_L1), right = m_position.contains("right"_L1);
#ifdef HAVE_LAYERSHELL
    if (m_layerShell) {
        using W = LayerShellQt::Window;
        W::Anchors a = W::AnchorNone;
        a.setFlag(W::AnchorTop, top);
        a.setFlag(W::AnchorBottom, bottom);
        a.setFlag(W::AnchorLeft, left);
        a.setFlag(W::AnchorRight, right);
        const QMargins margins(m_margin, m_margin, m_margin, m_margin);
        auto *ls = W::get(this);
        if (ls->anchors() == a && ls->margins() == margins)
            return;
        ls->setAnchors(a);
        ls->setMargins(margins);
        // Wayland applies both on the next surface commit, and the software
        // renderer only commits when it paints. requestUpdate() is not enough:
        // with nothing dirty in the scene, no frame is produced.
        update();
        return;
    }
#endif
    if (!screen())
        return;
    const QRect r = screen()->availableGeometry().adjusted(m_margin, m_margin, -m_margin, -m_margin);
    const int x = left ? r.left() : right ? r.right() - width() + 1 : r.center().x() - width() / 2;
    const int y = top ? r.top() : bottom ? r.bottom() - height() + 1 : r.center().y() - height() / 2;
    setPosition(x, y);
}

void PanelWindow::updateBlur()
{
#ifdef HAVE_KWINDOWSYSTEM
    if (!isVisible())
        return;
    QRegion region;
    for (const QRectF &r : std::as_const(m_tiles)) {
        QPainterPath path;
        path.addRoundedRect(r, m_radius, m_radius);
        region += QRegion(path.toFillPolygon().toPolygon());
    }
    KWindowEffects::enableBlurBehind(this, m_blur && !region.isEmpty(), region);
#endif
}
