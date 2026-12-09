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

private:
    void reposition();
    void updateBlur();

    bool m_layerShell = false;
    QString m_position = QStringLiteral("top-right");
    int m_margin = 32;
    qreal m_radius = 22;
    bool m_blur = true;
};
