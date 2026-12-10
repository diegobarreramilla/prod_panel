#include "standalone.h"
#include <QByteArray>

void Standalone::runDaemon() {}
void Standalone::listen() {}
bool Standalone::tell(const QByteArray &) { return false; }
bool Standalone::quit() { return false; }
bool Standalone::startsAtLogin() { return false; }
void Standalone::setStartsAtLogin(bool) {}
void Standalone::connectGitHub() {}
