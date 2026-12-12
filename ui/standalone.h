#pragma once
#include <QByteArray>
#include <QString>

// What systemd does when it is set up, and the panel must do by itself
// otherwise (Windows, AppImage, packages): run the daemon, start at login and
// stay a single instance.
namespace Standalone
{
// False when systemd starts ProdPanel, and the System settings do not apply.
bool enabled();

// Obeys tell() and keeps the daemon running, unless another one already is.
void start();
// Starts the daemon if it is not running; cheap to call often.
void ensureDaemon();
// Asks the running panel to "quit" or to open the "settings". False if there is none.
bool tell(const QByteArray &message);
// Closes the running panel and waits for it, so that its files can be replaced.
bool quit();
// Why there is no daemon yet: "missing" (its program is gone, e.g. taken by an
// antivirus), "failing" (it keeps exiting) or "" (starting, or fine).
QString daemonState();

bool startsAtLogin();
void setStartsAtLogin(bool on);
}

// Per system: standalone_unix.cpp, standalone_windows.cpp.
class QProcess;
namespace Platform
{
QString daemonPath();
QString logPath();
bool systemdManaged();
bool startsAtLogin();
void setStartsAtLogin(bool on);
}
