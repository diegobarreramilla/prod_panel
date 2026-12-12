#include "backend.h"
#include "standalone.h"
#include <QCoreApplication>
#include <QRegularExpression>
#include <QDir>
#include <QFile>
#include <QJSValue>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QLocale>
#include <QProcess>
#ifdef Q_OS_UNIX
#include <unistd.h>
#endif

using namespace Qt::StringLiterals;

// Must match ipc.SocketPath() in the daemon.
static QString socketPath()
{
#ifdef Q_OS_WIN
    return u"prodpanel-"_s + qEnvironmentVariable("USERNAME"); // a named pipe
#else
    const QString dir = qEnvironmentVariable("XDG_RUNTIME_DIR");
    if (!dir.isEmpty())
        return dir + u"/prodpanel.sock"_s;
    return QDir::tempPath() + u"/prodpanel-%1.sock"_s.arg(getuid());
#endif
}

Backend::Backend(QObject *parent)
    : QObject(parent)
{
    m_retry.setInterval(1000);
    m_retry.setSingleShot(true);
    connect(&m_retry, &QTimer::timeout, this, [this] {
        if (m_manage) {
            if (const QString s = Standalone::daemonState(); s != m_daemonState) {
                m_daemonState = s;
                Q_EMIT daemonStateChanged();
            }
        }
        connectToDaemon();
    });
    connect(&m_socket, &QLocalSocket::readyRead, this, &Backend::readLines);
    connect(&m_socket, &QLocalSocket::connected, this, [this] { setConnected(true); });
    connect(&m_socket, &QLocalSocket::stateChanged, this, [this](QLocalSocket::LocalSocketState s) {
        if (s == QLocalSocket::UnconnectedState) {
            setConnected(false);
            m_retry.start();
            if (m_manage)
                Standalone::ensureDaemon(); // it may have crashed
        }
    });
    connect(&m_socket, &QLocalSocket::errorOccurred, this, [this] { m_retry.start(); });
}

Backend::~Backend()
{
    // Closing the socket would call back into members already destroyed.
    m_socket.disconnect(this);
    // A window that sends a command and closes, such as the task editor, ends
    // the process: deliver the command first.
    if (m_socket.state() == QLocalSocket::ConnectedState)
        m_socket.waitForBytesWritten(1000);
}

void Backend::connectToDaemon(bool manage)
{
    m_manage = m_manage || manage;
    if (m_socket.state() == QLocalSocket::UnconnectedState)
        m_socket.connectToServer(socketPath());
}

bool Backend::loadFile(const QString &path)
{
    QFile f(path);
    if (!f.open(QIODevice::ReadOnly) || !parse(f.readAll()))
        return false;
    setConnected(true);
    return true;
}

// A value from QML as compact JSON.
static QByteArray toJson(const QVariant &value)
{
    // Arrays and objects arrive wrapped in a QJSValue, which JSON would turn to null.
    const QVariant plain = value.metaType() == QMetaType::fromType<QJSValue>() ? value.value<QJSValue>().toVariant() : value;
    // JSON documents cannot be bare values: wrap it in an array and unwrap.
    const auto wrapped = QJsonDocument(QJsonArray{QJsonValue::fromVariant(plain)}).toJson(QJsonDocument::Compact);
    return wrapped.sliced(1, wrapped.size() - 2);
}

void Backend::set(const QString &key, const QVariant &value)
{
    send("set " + key.toUtf8() + ' ' + toJson(value));
}

void Backend::task(const QString &verb, const QVariant &payload)
{
    send("task " + verb.toUtf8() + ' ' + toJson(payload));
}

void Backend::reset(const QStringList &keys)
{
    send("reset " + keys.join(u' ').toUtf8());
}

void Backend::openSettings()
{
    // A separate process, so its memory is freed when the window closes.
    QProcess::startDetached(QCoreApplication::applicationFilePath(), {u"--settings"_s});
}

bool Backend::standalone() const { return Standalone::enabled(); }

QString Backend::logPath() const { return QDir::toNativeSeparators(Platform::logPath()); }

bool Backend::startsAtLogin() const { return Standalone::startsAtLogin(); }

void Backend::setStartsAtLogin(bool on)
{
    Standalone::setStartsAtLogin(on);
    Q_EMIT startsAtLoginChanged();
}

void Backend::quitPanel() { Standalone::tell("quit"); }

void Backend::connectGitHub() { send("login"); }

void Backend::disconnectGitHub() { send("logout"); }

void Backend::pair(bool start) { send(start ? "pair start" : "pair cancel"); }

void Backend::unpair(const QString &id)
{
    // Device ids are base64url; anything else would split the command.
    static const QRegularExpression valid(QStringLiteral("^[A-Za-z0-9_-]{1,64}$"));
    if (valid.match(id).hasMatch())
        send("unpair " + id.toUtf8());
}

void Backend::allowFirewall() { send("firewall allow"); }

void Backend::send(const QByteArray &command)
{
    if (m_socket.state() == QLocalSocket::ConnectedState)
        m_socket.write(command + '\n');
}

QVariantMap Backend::locale(const QString &code) const
{
    QFile f(u":/locales/%1.json"_s.arg(code));
    return f.open(QIODevice::ReadOnly) ? QJsonDocument::fromJson(f.readAll()).object().toVariantMap() : QVariantMap();
}

QString Backend::folderPath(const QUrl &url) const
{
    const QString path = QDir::cleanPath(url.toLocalFile());
    const QString home = QDir::homePath();
    if (path.isEmpty())
        return {};
    if (path == home)
        return QStringLiteral("~");
    if (path.startsWith(home + '/'))
        return QDir::toNativeSeparators("~" + path.sliced(home.size()));
    return QDir::toNativeSeparators(path);
}

QVariantList Backend::locales() const
{
    QVariantList out;
    const auto files = QDir(u":/locales"_s).entryList({u"*.json"_s}, QDir::Files, QDir::Name);
    for (const QString &f : files) {
        const QString code = f.chopped(5);
        const auto meta = locale(code).value(u"_meta"_s).toMap();
        out << QVariantMap{{u"code"_s, code}, {u"name"_s, meta.value(u"name"_s)}};
    }
    return out;
}

QString Backend::resolveLanguage(const QString &setting) const
{
    auto exists = [](const QString &c) { return QFile::exists(u":/locales/%1.json"_s.arg(c)); };
    QStringList wanted{setting};
    if (setting.isEmpty() || setting == "auto"_L1)
        wanted = QLocale::system().uiLanguages();
    for (const QString &w : std::as_const(wanted)) { // "pt-BR", then "pt"
        if (exists(w))
            return w;
        const QString base = w.section(u'-', 0, 0);
        if (exists(base))
            return base;
    }
    return u"en"_s;
}

void Backend::readLines()
{
    QByteArray latest;
    while (m_socket.canReadLine())
        latest = m_socket.readLine();
    if (!latest.isEmpty())
        parse(latest);
}

bool Backend::parse(const QByteArray &line)
{
    const auto doc = QJsonDocument::fromJson(line);
    if (!doc.isObject())
        return false;
    const auto next = doc.object().toVariantMap();
    if (next == m_snapshot)
        return true;
    m_snapshot = next;
    Q_EMIT snapshotChanged();
    return true;
}

void Backend::setConnected(bool on)
{
    if (m_connected == on)
        return;
    m_connected = on;
    Q_EMIT connectedChanged();
}
