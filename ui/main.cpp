#include "backend.h"
#include "panelwindow.h"
#include "standalone.h"
#include <QCommandLineParser>
#include <QDir>
#include <QGuiApplication>
#include <QLockFile>
#include <QProcess>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQmlEngine>
#include <QTimer>
#ifdef Q_OS_LINUX
#include <QFileInfo>
#include <cstdio>
#include <unistd.h>
#endif
#ifdef Q_OS_WIN
#include <QDateTime>
#include <QFile>
#include <QFileInfo>
#endif

using namespace Qt::StringLiterals;

#ifdef Q_OS_WIN
// Windows gives the panel no console: its warnings, QML errors included, go to
// a file next to the daemon's log, started afresh each time.
static QFile *uiLog = nullptr;

static void writeLog(QtMsgType, const QMessageLogContext &, const QString &message)
{
    uiLog->write(QDateTime::currentDateTime().toString(Qt::ISODate).toUtf8() + ' ' + message.toUtf8() + '\n');
    uiLog->flush();
}

static void startLog()
{
    const QString path = QFileInfo(Platform::logPath()).path() + u"/prodpanel-ui.log"_s;
    QDir().mkpath(QFileInfo(path).path());
    uiLog = new QFile(path);
    if (uiLog->open(QIODevice::WriteOnly | QIODevice::Truncate | QIODevice::Text))
        qInstallMessageHandler(writeLog);
}
#endif

static int runSettings(QGuiApplication &app, Backend &backend, const QCommandLineParser &args)
{
    app.setDesktopFileName(u"prodpanel-settings"_s);
    QLockFile lock(QDir::tempPath() + u"/prodpanel-settings-%1.lock"_s.arg(qEnvironmentVariable("USER", qEnvironmentVariable("USERNAME"))));
    if (!args.isSet(u"screenshot"_s) && !lock.tryLock())
        return 0; // already open
    if (!args.isSet(u"snapshot"_s))
        backend.connectToDaemon();

    QQmlApplicationEngine engine;
    engine.rootContext()->setContextProperty(u"backend"_s, &backend);
    engine.setInitialProperties({{u"page"_s, args.value(u"page"_s).toInt()}, {u"welcome"_s, args.isSet(u"welcome"_s)}});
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

// The task editor alone, e.g. bound to a keyboard shortcut.
static int runTaskEditor(QGuiApplication &app, Backend &backend, const QCommandLineParser &args)
{
    if (!args.isSet(u"snapshot"_s))
        backend.connectToDaemon();
    QQmlApplicationEngine engine;
    engine.rootContext()->setContextProperty(u"backend"_s, &backend);
    if (args.isSet(u"edit-task"_s))
        engine.setInitialProperties({{u"taskId"_s, args.value(u"edit-task"_s).toInt()}});
    engine.loadFromModule("ProdPanel", "TaskEditor");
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
#ifdef Q_OS_LINUX
    // "prodpanel-ui login" and the like go to the command line tool, so that the
    // AppImage, a single file, offers both.
    if (argc > 1 && argv[1][0] != '-') {
        const QByteArray self = QFileInfo(u"/proc/self/exe"_s).canonicalPath().toUtf8() + "/prodpanel";
        argv[0] = const_cast<char *>(self.constData());
        execv(self.constData(), argv);
        perror(self.constData());
        return 127;
    }
#endif
    // A mostly static panel gains nothing from the GPU, and skipping the GL
    // driver saves a lot of memory.
    if (!qEnvironmentVariableIsSet("QT_QUICK_BACKEND"))
        qputenv("QT_QUICK_BACKEND", "software");

#ifdef Q_OS_LINUX
    // GNOME on Wayland has no layer-shell; under XWayland the X11 hints apply.
    if (qEnvironmentVariable("XDG_CURRENT_DESKTOP").contains("GNOME"_L1) && qEnvironmentVariableIsSet("DISPLAY")
        && !qEnvironmentVariableIsSet("QT_QPA_PLATFORM"))
        qputenv("QT_QPA_PLATFORM", "xcb");
#endif
    QGuiApplication app(argc, argv);
    app.setApplicationName(u"prodpanel"_s);
    app.setDesktopFileName(u"prodpanel"_s);

    QCommandLineParser args;
    args.addHelpOption();
    args.addOptions({
        {u"snapshot"_s, u"Muestra un JSON en lugar de conectarse al servicio"_s, u"archivo"_s},
        {u"settings"_s, u"Abre los ajustes"_s},
        {u"quit"_s, u"Cierra el panel"_s},
        {u"autostart"_s, u"Al iniciar sesión: no hace nada si ya está abierto"_s},
        {u"page"_s, u"Página inicial de los ajustes"_s, u"n"_s},
        {u"welcome"_s, u"Con --settings: la bienvenida del primer arranque"_s},
        {u"new-task"_s, u"Abre la ventana para añadir una tarea"_s},
        {u"edit-task"_s, u"Abre la ventana para editar una tarea"_s, u"id"_s},
        {u"screenshot"_s, u"Guarda una captura y termina"_s, u"png"_s},
    });
    args.process(app);

    if (args.isSet(u"quit"_s))
        return Standalone::quit() ? 0 : 1;
    const bool editor = args.isSet(u"new-task"_s) || args.isSet(u"edit-task"_s);
    const bool live = !args.isSet(u"snapshot"_s) && !args.isSet(u"settings"_s) && !editor;
    // Opening it again, from the Start menu, is how one gets to the settings.
    if (live && Standalone::tell(args.isSet(u"autostart"_s) ? "" : "settings"))
        return 0;
#ifdef Q_OS_WIN
    if (live) {
        startLog();
        qWarning("ProdPanel started from %s", qPrintable(QCoreApplication::applicationDirPath()));
    }
#endif

    Backend backend;
    if (args.isSet(u"snapshot"_s) && !backend.loadFile(args.value(u"snapshot"_s))) {
        qCritical("No se pudo leer el archivo");
        return 1;
    }
    if (args.isSet(u"settings"_s))
        return runSettings(app, backend, args);
    if (editor)
        return runTaskEditor(app, backend, args);

    PanelWindow window;
    window.apply(backend.snapshot().value(u"config"_s).toMap().value(u"panel"_s).toMap());
    window.rootContext()->setContextProperty(u"backend"_s, &backend);
    window.rootContext()->setContextProperty(u"panelWindow"_s, &window);
    window.loadFromModule("ProdPanel", "Main");
    if (window.status() != QQuickView::Ready)
        return 1;

    QObject::connect(&backend, &Backend::snapshotChanged, &window, [&] {
        const QVariantMap config = backend.snapshot().value(u"config"_s).toMap();
        window.apply(config.value(u"panel"_s).toMap());
        window.present();
        // The first start: welcome, once. An older daemon sends no "welcomed".
        static bool welcomed = false;
        const QVariantMap general = config.value(u"general"_s).toMap();
        if (!welcomed && live && general.contains(u"welcomed"_s) && !general.value(u"welcomed"_s).toBool()) {
            welcomed = true;
            QProcess::startDetached(QCoreApplication::applicationFilePath(), {u"--settings"_s, u"--welcome"_s});
        }
    });

    if (args.isSet(u"screenshot"_s)) {
        window.show();
        QTimer::singleShot(600, &window, [&] {
            const bool ok = window.grabWindow().save(args.value(u"screenshot"_s));
            app.exit(ok ? 0 : 1);
        });
    } else if (args.isSet(u"snapshot"_s)) {
        window.present();
    } else {
        app.setQuitOnLastWindowClosed(false);
        Standalone::start();
        backend.connectToDaemon(true);
        // Without a daemon, still appear and say so.
        QTimer::singleShot(2500, &window, [&] { window.present(); });
    }
    return app.exec();
}
