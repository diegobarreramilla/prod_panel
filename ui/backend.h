#pragma once
#include <QLocalSocket>
#include <QObject>
#include <QTimer>
#include <QVariantMap>

// Receives snapshots from the daemon's socket and exposes them to QML.
class Backend : public QObject
{
    Q_OBJECT
    Q_PROPERTY(QVariantMap snapshot READ snapshot NOTIFY snapshotChanged)
    Q_PROPERTY(bool connected READ connected NOTIFY connectedChanged)

public:
    explicit Backend(QObject *parent = nullptr);

    void connectToDaemon();
    bool loadFile(const QString &path);

    QVariantMap snapshot() const { return m_snapshot; }
    bool connected() const { return m_connected; }
    Q_INVOKABLE void refresh();

Q_SIGNALS:
    void snapshotChanged();
    void connectedChanged();

private:
    void readLines();
    bool parse(const QByteArray &line);
    void setConnected(bool on);

    QLocalSocket m_socket;
    QTimer m_retry;
    QVariantMap m_snapshot;
    bool m_connected = false;
};
