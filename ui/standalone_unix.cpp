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

void Platform::connectGitHub()
{
    // In order of how likely they are to be the one the user chose.
    const QList<QStringList> terminals = {
        {u"x-terminal-emulator"_s, u"-e"_s}, {u"kgx"_s, u"--"_s}, {u"gnome-terminal"_s, u"--"_s},
        {u"konsole"_s, u"-e"_s}, {u"xfce4-terminal"_s, u"-x"_s}, {u"mate-terminal"_s, u"-x"_s},
        {u"lxterminal"_s, u"-e"_s}, {u"ptyxis"_s, u"--"_s}, {u"tilix"_s, u"-e"_s}, {u"kitty"_s},
        {u"alacritty"_s, u"-e"_s}, {u"foot"_s}, {u"wezterm"_s, u"start"_s, u"--"_s}, {u"xterm"_s, u"-e"_s},
    };
    for (QStringList t : terminals) {
        const QString exe = QStandardPaths::findExecutable(t.takeFirst());
        if (!exe.isEmpty()) {
            QProcess::startDetached(exe, t << daemonPath() << u"login"_s << u"--pause"_s);
            return;
        }
    }
}
