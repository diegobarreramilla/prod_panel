#include "backend.h"
#include "panelwindow.h"
#include <QCommandLineParser>
#include <QDir>
#include <QGuiApplication>
#include <QLockFile>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQmlEngine>
#include <QTimer>
#include <unistd.h>

using namespace Qt::StringLiterals;

static int runSettings(QGuiApplication &app, Backend &backend, const QCommandLineParser &args)
{
    app.setDesktopFileName(u"prodpanel-settings"_s);
    QLockFile lock(QDir::tempPath() + u"/prodpanel-settings-%1.lock"_s.arg(getuid()));
    if (!args.isSet(u"screenshot"_s) && !lock.tryLock())
        return 0; // already open
    if (!args.isSet(u"snapshot"_s))
        backend.connectToDaemon();

    QQmlApplicationEngine engine;
    engine.rootContext()->setContextProperty(u"backend"_s, &backend);
    engine.setInitialProperties({{u"page"_s, args.value(u"page"_s).toInt()}});
    engine.loadFromModule("ProdPanel", "Settings");
    if (engine.rootObjects().isEmpty())
        return 1;
    if (args.isSet(u"screenshot"_s)) {
        auto *w = qobject_cast<QQuickWindow *>(engine.rootObjects().constFirst());
        QTimer::singleShot(800, w, [&app, &args, w] {
            app.exit(w->grabWindow().save(args.value(u"screenshot"_s)) ? 0 : 1);
        });
    }
    return app.exec();
}

int main(int argc, char *argv[])
{
    // A mostly static panel gains nothing from the GPU, and skipping the GL
    // driver saves a lot of memory.
    if (!qEnvironmentVariableIsSet("QT_QUICK_BACKEND"))
        qputenv("QT_QUICK_BACKEND", "software");

    QGuiApplication app(argc, argv);
    app.setApplicationName(u"prodpanel"_s);
    app.setDesktopFileName(u"prodpanel"_s);

    QCommandLineParser args;
    args.addHelpOption();
    args.addOptions({
        {u"snapshot"_s, u"Muestra un JSON en lugar de conectarse al servicio"_s, u"archivo"_s},
        {u"settings"_s, u"Abre los ajustes"_s},
        {u"page"_s, u"Página inicial de los ajustes"_s, u"n"_s},
        {u"screenshot"_s, u"Guarda una captura y termina"_s, u"png"_s},
    });
    args.process(app);

    Backend backend;
    if (args.isSet(u"snapshot"_s) && !backend.loadFile(args.value(u"snapshot"_s))) {
        qCritical("No se pudo leer el archivo");
        return 1;
    }
    if (args.isSet(u"settings"_s))
        return runSettings(app, backend, args);

    PanelWindow window;
    window.apply(backend.snapshot().value(u"config"_s).toMap().value(u"panel"_s).toMap());
    window.rootContext()->setContextProperty(u"backend"_s, &backend);
    window.rootContext()->setContextProperty(u"panelWindow"_s, &window);
    window.loadFromModule("ProdPanel", "Main");
    if (window.status() != QQuickView::Ready)
        return 1;

    QObject::connect(&backend, &Backend::snapshotChanged, &window, [&] {
        window.apply(backend.snapshot().value(u"config"_s).toMap().value(u"panel"_s).toMap());
        window.show();
    });

    if (args.isSet(u"screenshot"_s)) {
        window.show();
        QTimer::singleShot(600, &window, [&] {
            const bool ok = window.grabWindow().save(args.value(u"screenshot"_s));
            app.exit(ok ? 0 : 1);
        });
    } else if (args.isSet(u"snapshot"_s)) {
        window.show();
    } else {
        backend.connectToDaemon();
        // Without a daemon, still appear and say so.
        QTimer::singleShot(2500, &window, [&] { window.show(); });
    }
    return app.exec();
}
