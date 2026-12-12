#include "standalone.h"
#include <QCoreApplication>
#include <QDir>
#include <QFileInfo>
#include <QFile>
#include <QProcess>
#include <QStandardPaths>

using namespace Qt::StringLiterals;

QString Platform::daemonPath()
{
    return QCoreApplication::applicationDirPath() + u"/prodpanel"_s;
}

QString Platform::logPath()
{
    return QStandardPaths::writableLocation(QStandardPaths::GenericStateLocation) + u"/prodpanel/prodpanel.log"_s;
}

// The user services of `make install`, once enabled.
bool Platform::systemdManaged()
{
    const QString units = QStandardPaths::writableLocation(QStandardPaths::GenericConfigLocation) + u"/systemd/user/"_s;
    return QFile::exists(units + u"graphical-session.target.wants/prodpanel-ui.service"_s);
}

// The system-wide entry of a package, which the user's file overrides.
static const QString entryName = u"autostart/prodpanel.desktop"_s;

static QString userEntry()
{
    return QStandardPaths::writableLocation(QStandardPaths::GenericConfigLocation) + u'/' + entryName;
}

bool Platform::startsAtLogin()
{
    QFile f(QStandardPaths::locate(QStandardPaths::GenericConfigLocation, entryName));
    if (!f.open(QIODevice::ReadOnly))
        return false;
    return !f.readAll().contains("\nHidden=true");
}

void Platform::setStartsAtLogin(bool on)
{
    // The AppImage moves with its file, not with what it unpacks.
    const QString self = qEnvironmentVariable("APPIMAGE", QCoreApplication::applicationFilePath());
    QDir().mkpath(QFileInfo(userEntry()).path());
    QFile f(userEntry());
    if (!f.open(QIODevice::WriteOnly | QIODevice::Truncate))
        return;
    f.write("[Desktop Entry]\nType=Application\nName=ProdPanel\nIcon=prodpanel\n");
    f.write("Exec=\"" + self.toUtf8() + "\" --autostart\n");
    f.write("X-GNOME-Autostart-enabled=" + QByteArray(on ? "true" : "false") + '\n');
    if (!on)
        f.write("Hidden=true\n");
}

