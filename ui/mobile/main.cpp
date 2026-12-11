#include "corebackend.h"
#include <QDesktopServices>
#include <QGuiApplication>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QStandardPaths>
#include <QSysInfo>
#ifdef Q_OS_ANDROID
#include <QJniObject>
#endif

using namespace Qt::StringLiterals;

// "Pixel 9", as the PC lists this phone.
static QString deviceName()
{
#ifdef Q_OS_ANDROID
    return QJniObject::callStaticMethod<jstring>("io/github/diegobarreramilla/prodpanel/Native", "deviceName").toString();
#else
    return QSysInfo::machineHostName();
#endif
}

int main(int argc, char *argv[])
{
    // As on the desktop: the software renderer, light on memory and the same
    // pixels everywhere (rounded tiles drew with stripes on some GPUs).
    if (!qEnvironmentVariableIsSet("QT_QUICK_BACKEND"))
        qputenv("QT_QUICK_BACKEND", "software");
    QGuiApplication app(argc, argv);
    app.setApplicationName(u"ProdPanel"_s);

    // The app's private storage; Android removes it with the app.
    CoreBackend backend(QStandardPaths::writableLocation(QStandardPaths::AppDataLocation), deviceName());
    // Pairing links (prodpanel://pair?...), from the camera's QR reader.
    QDesktopServices::setUrlHandler(u"prodpanel"_s, &backend, "openUrl");

    QQmlApplicationEngine engine;
    engine.rootContext()->setContextProperty(u"backend"_s, &backend);
    engine.loadFromModule("ProdPanel", "MobileMain");
    if (engine.rootObjects().isEmpty())
        return 1;
    return app.exec();
}
