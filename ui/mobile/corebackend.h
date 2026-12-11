#pragma once
#include <QObject>
#include <QVariantMap>

// The phone's Backend: the same snapshot and commands as the desktop one,
// but the core (internal/mobile, built as libprodcore.so) runs inside the
// app instead of behind a socket.
class CoreBackend : public QObject
{
    Q_OBJECT
    Q_PROPERTY(QVariantMap snapshot READ snapshot NOTIFY snapshotChanged)
    Q_PROPERTY(QString startError READ startError CONSTANT)

public:
    // dir: the app's private storage; name: this phone, as the PC lists it.
    CoreBackend(const QString &dir, const QString &name, QObject *parent = nullptr);
    ~CoreBackend() override;

    QVariantMap snapshot() const { return m_snapshot; }
    QString startError() const { return m_startError; }

    // As on the desktop: "add" or "edit" with {id, text, priority, due};
    // "done", "undo" or "delete" with an id. The core validates them.
    Q_INVOKABLE void task(const QString &verb, const QVariant &payload);
    // The URI from the PC's QR code.
    Q_INVOKABLE void pair(const QString &uri);
    Q_INVOKABLE void sync();
    Q_INVOKABLE void unpair();

Q_SIGNALS:
    void snapshotChanged();

private:
    static void emitSnapshot(const char *json, void *ctx); // from the core's thread
    void send(const QByteArray &line);

    QVariantMap m_snapshot;
    QString m_startError;
    bool m_started = false;
};
