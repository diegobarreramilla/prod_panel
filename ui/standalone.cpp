#include "standalone.h"
#include <QCoreApplication>
#include <QDeadlineTimer>
#include <QDir>
#include <QFileInfo>
#include <QLocalServer>
#include <QLocalSocket>
#include <QProcess>
#include <QThread>

using namespace Qt::StringLiterals;

// The daemon exits with this code when another one is already running.
static constexpr int alreadyRunning = 3;

static QString panelName()
{
    return u"prodpanel-panel-"_s + qEnvironmentVariable("USER", qEnvironmentVariable("USERNAME"));
}

bool Standalone::enabled() { return !Platform::systemdManaged(); }

static QProcess *daemonProcess = nullptr;
static QDeadlineTimer nextStart;
static bool daemonMissing = false;
static int daemonExits = 0; // in a row, without another daemon to explain them

void Standalone::ensureDaemon()
{
    if (!daemonProcess || daemonProcess->state() != QProcess::NotRunning || !nextStart.hasExpired())
        return;
    nextStart.setRemainingTime(5000); // a crashing daemon must not take the CPU with it
    daemonProcess->start(Platform::daemonPath(), {u"daemon"_s, u"--with-parent"_s});
}

void Standalone::start()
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
    QLocalServer::removeServer(panelName()); // left over from a crash; tell() already found nobody
    if (!server->listen(panelName()))
        qWarning("%s", qPrintable(server->errorString()));

    // systemd restarts its own daemon; a second one would compete with it.
    if (Platform::systemdManaged())
        return;
    if (!QFileInfo::exists(Platform::daemonPath())) {
        daemonMissing = true;
        qWarning("No daemon at %s", qPrintable(Platform::daemonPath()));
        return;
    }
    daemonProcess = new QProcess(qApp);
    QDir().mkpath(QFileInfo(Platform::logPath()).path());
    daemonProcess->setStandardOutputFile(QProcess::nullDevice());
    daemonProcess->setStandardErrorFile(Platform::logPath());
    // Another daemon, e.g. a systemd service, is already serving: leave it be.
    QObject::connect(daemonProcess, &QProcess::finished, daemonProcess, [](int code, QProcess::ExitStatus status) {
        if (status == QProcess::NormalExit && code == alreadyRunning) {
            nextStart.setRemainingTime(60000);
            daemonExits = 0;
            return;
        }
        ++daemonExits;
        qWarning("The daemon exited (code %d); see %s", code, qPrintable(Platform::logPath()));
    });
    QObject::connect(daemonProcess, &QProcess::errorOccurred, daemonProcess, [](QProcess::ProcessError e) {
        if (e == QProcess::FailedToStart) {
            ++daemonExits;
            qWarning("The daemon did not start: %s", qPrintable(daemonProcess->errorString()));
        }
    });
    // It ends with this process, even in a crash: that closes its input.
    QObject::connect(qApp, &QCoreApplication::aboutToQuit, daemonProcess, [] {
        daemonProcess->closeWriteChannel();
        if (!daemonProcess->waitForFinished(3000))
            daemonProcess->kill();
    });
    ensureDaemon();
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
        QThread::msleep(100);
    QThread::msleep(500); // no longer answering, about to end
    return true;
}

QString Standalone::daemonState()
{
    if (daemonMissing || (daemonProcess && !QFileInfo::exists(Platform::daemonPath())))
        return u"missing"_s;
    return daemonExits >= 2 ? u"failing"_s : QString();
}

bool Standalone::startsAtLogin() { return Platform::startsAtLogin(); }
void Standalone::setStartsAtLogin(bool on) { Platform::setStartsAtLogin(on); }
