#pragma once
#include <QQuickView>
#include <QVariantMap>

// Pins the view to the desktop, below every normal window.
class PanelWindow : public QQuickView
{
    Q_OBJECT
public:
    PanelWindow();
    // Applies the [panel] section of the configuration; safe to call repeatedly.
    void apply(const QVariantMap &panel);
    // Where the tiles are, so that only they blur the wallpaper.
    Q_INVOKABLE void setTiles(const QVariantList &rects, qreal radius);

#ifdef Q_OS_WIN
    void followDesktop();

protected:
    bool nativeEvent(const QByteArray &type, void *message, qintptr *result) override;
#endif

private:
#ifdef HAVE_X11
    void pinOnX11();
#endif
#ifdef Q_OS_WIN
    void pinToDesktop();
    bool m_raised = false;
#endif
    void reposition();
    void updateBlur();

    QMetaObject::Connection m_geometry;
    bool m_layerShell = false;
    QString m_position = QStringLiteral("top-right");
    int m_margin = 32;
    QList<QRectF> m_tiles;
    qreal m_radius = 12;
    bool m_blur = true;
};
