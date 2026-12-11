#include "corebackend.h"
#include <QGuiApplication>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QStandardPaths>
#include <QSysInfo>

using namespace Qt::StringLiterals;

int main(int argc, char *argv[])
{
    QGuiApplication app(argc, argv);
    app.setApplicationName(u"ProdPanel"_s);

    // The app's private storage; Android removes it with the app.
    CoreBackend backend(QStandardPaths::writableLocation(QStandardPaths::AppDataLocation), QSysInfo::machineHostName());

    QQmlApplicationEngine engine;
    engine.rootContext()->setContextProperty(u"backend"_s, &backend);
    engine.loadFromModule("ProdPanelMobile", "Probe");
    if (engine.rootObjects().isEmpty())
        return 1;
    return app.exec();
}
