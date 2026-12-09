#include "backend.h"
#include <QDir>
#include <QFile>
#include <QJsonDocument>
#include <QJsonObject>
#include <QStandardPaths>
#include <unistd.h>

using namespace Qt::StringLiterals;

// Must match ipc.SocketPath() in the daemon.
static QString socketPath()
{
    const QString dir = qEnvironmentVariable("XDG_RUNTIME_DIR");
    if (!dir.isEmpty())
        return dir + u"/prodpanel.sock"_s;
    return QDir::tempPath() + u"/prodpanel-%1.sock"_s.arg(getuid());
}

Backend::Backend(QObject *parent)
    : QObject(parent)
{
    m_retry.setInterval(3000);
    m_retry.setSingleShot(true);
    connect(&m_retry, &QTimer::timeout, this, &Backend::connectToDaemon);
    connect(&m_socket, &QLocalSocket::readyRead, this, &Backend::readLines);
    connect(&m_socket, &QLocalSocket::connected, this, [this] { setConnected(true); });
    connect(&m_socket, &QLocalSocket::stateChanged, this, [this](QLocalSocket::LocalSocketState s) {
        if (s == QLocalSocket::UnconnectedState) {
            setConnected(false);
            m_retry.start();
        }
    });
    connect(&m_socket, &QLocalSocket::errorOccurred, this, [this] { m_retry.start(); });
}

void Backend::connectToDaemon()
{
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

void Backend::refresh()
{
    if (m_socket.state() == QLocalSocket::ConnectedState)
        m_socket.write("refresh\n");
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
    m_snapshot = doc.object().toVariantMap();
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
