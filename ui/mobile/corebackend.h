#pragma once
#include <QElapsedTimer>
#include <QObject>
#include <QTimer>
#include <QUrl>
#include <QVariantMap>

// The phone's Backend: the same snapshot and commands as the desktop one
// (ui/backend.h), but the core (internal/mobile, built as libprodcore.so)
// runs inside the app instead of behind a socket.
class CoreBackend : public QObject
{
    Q_OBJECT
    Q_PROPERTY(QVariantMap snapshot READ snapshot NOTIFY snapshotChanged)
    Q_PROPERTY(QString startError READ startError CONSTANT)
    // As on the desktop, for the shared QML: the core is always there.
    Q_PROPERTY(bool connected READ connected CONSTANT)
    Q_PROPERTY(bool standalone READ standalone CONSTANT)
    Q_PROPERTY(QString version READ version CONSTANT)

public:
    // dir: the app's private storage; name: this phone, as the PC lists it.
    CoreBackend(const QString &dir, const QString &name, QObject *parent = nullptr);
    ~CoreBackend() override;

    QVariantMap snapshot() const { return m_snapshot; }
    QString startError() const { return m_startError; }
    bool connected() const { return true; }
    bool standalone() const { return false; }
    QString version() const { return QStringLiteral(PRODPANEL_VERSION); }
    // The licenses of what the app ships, for Settings → About: paragraphs
    // with their line breaks taken out, so they wrap to the phone's width.
    Q_INVOKABLE QStringList notice() const;

    // As on the desktop: "add" or "edit" with {id, text, priority, due};
    // "done", "undo" or "delete" with an id. The core validates them.
    Q_INVOKABLE void task(const QString &verb, const QVariant &payload);
    // Changes an option such as "panel.theme"; the core validates and saves it.
    Q_INVOKABLE void set(const QString &key, const QVariant &value);
    Q_INVOKABLE void reset(const QStringList &) {}
    // The URI from the PC's QR code.
    Q_INVOKABLE void pair(const QString &uri);
    Q_INVOKABLE void sync();
    Q_INVOKABLE void unpair();
    // GitHub's device login; the panel then shows the code. Cancel stops it.
    Q_INVOKABLE void connectGitHub() { send("login"); }
    Q_INVOKABLE void cancelGitHub() { send("login cancel"); }
    Q_INVOKABLE void disconnectGitHub() { send("logout"); }
    Q_INVOKABLE void openSettings() { Q_EMIT settingsRequested(); }

    // Translations, as on the desktop.
    Q_INVOKABLE QVariantMap locale(const QString &code) const;
    Q_INVOKABLE QVariantList locales() const; // [{code, name}]
    Q_INVOKABLE QString resolveLanguage(const QString &setting) const;

    // Dark icons on the system bars for a light theme, and the reverse.
    Q_INVOKABLE void setLightBars(bool light);

public Q_SLOTS:
    // prodpanel://pair?... opened from the camera or a browser.
    void openUrl(const QUrl &url);

Q_SIGNALS:
    void snapshotChanged();
    void settingsRequested();
    // A pairing link arrived: the app shows that it is pairing.
    void pairingStarted();

private:
    static void emitSnapshot(const char *json, void *ctx); // from the core's thread
    void send(const QByteArray &line);
    void refreshWidget();
    // When the PC cannot be reached, look for it on the local network.
    void maybeDiscover();
    void takeFound();

    QVariantMap m_snapshot;
    QString m_startError;
    bool m_started = false;
    int m_widgetRev = -1;
    QElapsedTimer m_lastDiscovery;
    QTimer m_discoveryPoll;
    int m_polls = 0;
};
