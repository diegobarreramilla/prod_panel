#pragma once
#include <QByteArray>

// What systemd does on Linux and the panel must do by itself on Windows: run
// the daemon, start at login and stay a single instance.
namespace Standalone
{
#ifdef Q_OS_WIN
inline constexpr bool enabled = true;
#else
inline constexpr bool enabled = false;
#endif

// Runs the daemon for as long as this process lives.
void runDaemon();
// Obeys the messages below.
void listen();
// Asks the running panel to "quit" or to open the "settings". False if there is none.
bool tell(const QByteArray &message);
// Closes the running panel and waits for it, so that its files can be replaced.
bool quit();

bool startsAtLogin();
void setStartsAtLogin(bool on);
// Opens a console that asks for the GitHub token.
void connectGitHub();
}
