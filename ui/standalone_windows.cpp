#include "standalone.h"
#include <QCoreApplication>
#include <QDir>
#include <QLocalServer>
#include <QLocalSocket>
#include <QProcess>
#include <QSettings>
#include <QTimer>
#include <qt_windows.h>

using namespace Qt::StringLiterals;

static QString daemonPath()
{
    return QDir::toNativeSeparators(QCoreApplication::applicationDirPath() + u"/prodpanel.exe"_s);
}

static QString panelName()
{
    return u"prodpanel-panel-"_s + qEnvironmentVariable("USERNAME");
}

void Standalone::runDaemon()
{
    auto *p = new QProcess(qApp);
    const QString logs = qEnvironmentVariable("LOCALAPPDATA") + u"/prodpanel"_s;
    QDir().mkpath(logs);
    p->setStandardOutputFile(QProcess::nullDevice());
    p->setStandardErrorFile(logs + u"/prodpanel.log"_s);
    // It ends when this process does, even in a crash: that closes its input.
    auto start = [p] { p->start(daemonPath(), {u"daemon"_s, u"--with-parent"_s}); };
    // If it stops, or cannot start, try again without hurry.
    QObject::connect(p, &QProcess::stateChanged, p, [p, start](QProcess::ProcessState s) {
        if (s == QProcess::NotRunning)
            QTimer::singleShot(5000, p, start);
    });
    QObject::connect(qApp, &QCoreApplication::aboutToQuit, p, [p] {
        p->disconnect();
        p->closeWriteChannel();
        if (!p->waitForFinished(3000))
            p->kill();
    });
    start();
}

void Standalone::listen()
{
    auto *server = new QLocalServer(qApp);
    server->setSocketOptions(QLocalServer::UserAccessOption);
    QObject::connect(server, &QLocalServer::newConnection, server, [server] {
        while (auto *c = server->nextPendingConnection()) {
            QObject::connect(c, &QLocalSocket::disconnected, c, &QObject::deleteLater);
            QObject::connect(c, &QLocalSocket::readyRead, c, [c] {
                while (c->canReadLine()) {
                    const QByteArray line = c->readLine().trimmed();
                    if (line == "quit")
                        qApp->quit();
                    else if (line == "settings")
                        QProcess::startDetached(QCoreApplication::applicationFilePath(), {u"--settings"_s});
                }
            });
        }
    });
    if (!server->listen(panelName()))
        qWarning("%s", qPrintable(server->errorString()));
}

bool Standalone::tell(const QByteArray &message)
{
    QLocalSocket s;
    s.connectToServer(panelName());
    if (!s.waitForConnected(1000))
        return false;
    s.write(message + '\n');
    s.waitForBytesWritten(1000);
    s.disconnectFromServer();
    return true;
}

bool Standalone::quit()
{
    if (!tell("quit"))
        return false;
    for (int i = 0; i < 50 && tell(""); ++i)
        Sleep(100);
    Sleep(500); // no longer answering, about to end
    return true;
}

static const QString runKey = uR"(HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Run)"_s;

bool Standalone::startsAtLogin()
{
    return QSettings(runKey, QSettings::NativeFormat).contains(u"ProdPanel"_s);
}

void Standalone::setStartsAtLogin(bool on)
{
    QSettings s(runKey, QSettings::NativeFormat);
    if (on)
        s.setValue(u"ProdPanel"_s, QString(u'"' + QDir::toNativeSeparators(QCoreApplication::applicationFilePath()) + u'"'));
    else
        s.remove(u"ProdPanel"_s);
}

void Standalone::connectGitHub()
{
    QProcess p;
    p.setProgram(daemonPath());
    p.setArguments({u"login"_s, u"--pause"_s});
    p.setCreateProcessArgumentsModifier([](QProcess::CreateProcessArguments *a) {
        a->flags = (a->flags & ~CREATE_NO_WINDOW) | CREATE_NEW_CONSOLE;
        a->startupInfo->dwFlags &= ~STARTF_USESTDHANDLES;
    });
    p.startDetached();
}
