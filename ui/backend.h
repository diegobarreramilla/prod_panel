#pragma once
#include <QLocalSocket>
#include <QObject>
#include <QTimer>
#include <QUrl>
#include <QVariantMap>

// Receives snapshots from the daemon's socket and exposes them to QML.
class Backend : public QObject
{
    Q_OBJECT
    Q_PROPERTY(QVariantMap snapshot READ snapshot NOTIFY snapshotChanged)
    Q_PROPERTY(bool standalone READ standalone CONSTANT) // see standalone.h
    Q_PROPERTY(bool startsAtLogin READ startsAtLogin WRITE setStartsAtLogin NOTIFY startsAtLoginChanged)
    Q_PROPERTY(bool connected READ connected NOTIFY connectedChanged)
    // While not connected: why, see Standalone::daemonState().
    Q_PROPERTY(QString daemonState READ daemonState NOTIFY daemonStateChanged)
    Q_PROPERTY(QString logPath READ logPath CONSTANT)

public:
    explicit Backend(QObject *parent = nullptr);
    ~Backend() override;

    // manage: start the daemon again if it goes away (see standalone.h).
    void connectToDaemon(bool manage = false);
    bool loadFile(const QString &path);

    QVariantMap snapshot() const { return m_snapshot; }
    bool connected() const { return m_connected; }
    QString daemonState() const { return m_daemonState; }
    QString logPath() const;
    // Changes an option such as "panel.theme"; the daemon validates and saves it.
    Q_INVOKABLE void set(const QString &key, const QVariant &value);
    Q_INVOKABLE void reset(const QStringList &keys);
    // Tasks: "add" or "edit" with {id, text, priority, due}; "done", "undo" or
    // "delete" with an id. The daemon validates them.
    Q_INVOKABLE void task(const QString &verb, const QVariant &payload);
    Q_INVOKABLE void openSettings();
    // A folder chosen in a dialog, as the config stores it ("~/..." under home).
    Q_INVOKABLE QString folderPath(const QUrl &url) const;

    bool standalone() const;
    bool startsAtLogin() const;
    void setStartsAtLogin(bool on);
    Q_INVOKABLE void quitPanel();
    // The daemon asks GitHub for a code, which arrives in github.login.
    Q_INVOKABLE void connectGitHub();
    // Forgets the token ProdPanel keeps; one from gh or the environment stays.
    Q_INVOKABLE void disconnectGitHub();
    // Phones: "start" or "cancel" pairing, or unpair a device.
    Q_INVOKABLE void pair(bool start);
    Q_INVOKABLE void unpair(const QString &id);
    // Opens the firewall to phones on local networks; the system asks first.
    Q_INVOKABLE void allowFirewall();

    // Translations: one JSON file per language, built into the binary.
    Q_INVOKABLE QVariantMap locale(const QString &code) const;
    Q_INVOKABLE QVariantList locales() const; // [{code, name}]
    Q_INVOKABLE QString resolveLanguage(const QString &setting) const;

Q_SIGNALS:
    void snapshotChanged();
    void connectedChanged();
    void daemonStateChanged();
    void startsAtLoginChanged();

private:
    void readLines();
    void send(const QByteArray &command);
    bool parse(const QByteArray &line);
    void setConnected(bool on);

    QLocalSocket m_socket;
    QTimer m_retry;
    QVariantMap m_snapshot;
    bool m_connected = false;
    bool m_manage = false;
    QString m_daemonState;
};
