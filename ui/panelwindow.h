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

private:
    void reposition();
    void updateBlur();

    bool m_layerShell = false;
    QString m_position = QStringLiteral("top-right");
    int m_margin = 32;
    QList<QRectF> m_tiles;
    qreal m_radius = 12;
    bool m_blur = true;
};
