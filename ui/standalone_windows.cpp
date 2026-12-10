#include "standalone.h"
#include <QCoreApplication>
#include <QDir>
#include <QProcess>
#include <QSettings>
#include <qt_windows.h>

using namespace Qt::StringLiterals;

QString Platform::daemonPath()
{
    return QDir::toNativeSeparators(QCoreApplication::applicationDirPath() + u"/prodpanel.exe"_s);
}

QString Platform::logPath()
{
    return qEnvironmentVariable("LOCALAPPDATA") + u"/prodpanel/prodpanel.log"_s;
}

bool Platform::systemdManaged() { return false; }

static const QString runKey = uR"(HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Run)"_s;

bool Platform::startsAtLogin()
{
    return QSettings(runKey, QSettings::NativeFormat).contains(u"ProdPanel"_s);
}

void Platform::setStartsAtLogin(bool on)
{
    QSettings s(runKey, QSettings::NativeFormat);
    if (on)
        s.setValue(u"ProdPanel"_s, QString(u'"' + QDir::toNativeSeparators(QCoreApplication::applicationFilePath()) + u"\" --autostart"_s));
    else
        s.remove(u"ProdPanel"_s);
}

void Platform::connectGitHub()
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
