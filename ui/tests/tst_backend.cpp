// Runs the real Backend from QML against a fake daemon.
#include "../backend.h"
#include <QLocalServer>
#include <QQmlContext>
#include <QQmlEngine>
#include <QQmlExpression>
#include <QTemporaryDir>
#include <QTest>

using namespace Qt::StringLiterals;

class TestBackend : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void commands_data()
    {
        QTest::addColumn<QString>("js");
        QTest::addColumn<QByteArray>("sent");
        QTest::newRow("text") << u"backend.set('panel.theme', 'nord')"_s << QByteArray("set panel.theme \"nord\"\n");
        QTest::newRow("bool") << u"backend.set('panel.blur', false)"_s << QByteArray("set panel.blur false\n");
        QTest::newRow("integer") << u"backend.set('panel.columns', 4)"_s << QByteArray("set panel.columns 4\n");
        QTest::newRow("decimal") << u"backend.set('panel.scale', 1.25)"_s << QByteArray("set panel.scale 1.25\n");
        QTest::newRow("list") << u"backend.set('panel.widgets', ['stats', 'focus'])"_s << QByteArray("set panel.widgets [\"stats\",\"focus\"]\n");
        QTest::newRow("derived list") << u"backend.set('panel.widgets', ['a', 'b'].filter(x => x !== 'a').concat('c'))"_s << QByteArray("set panel.widgets [\"b\",\"c\"]\n");
        QTest::newRow("empty list") << u"backend.set('panel.stats', [])"_s << QByteArray("set panel.stats []\n");
        QTest::newRow("task add") << u"backend.task('add', { text: 'café', priority: 2, due: '' })"_s
                                  << QByteArray("task add {\"due\":\"\",\"priority\":2,\"text\":\"café\"}\n");
        QTest::newRow("task done") << u"backend.task('done', 7)"_s << QByteArray("task done 7\n");
        QTest::newRow("reset") << u"backend.reset(['panel.theme', 'panel.blur'])"_s << QByteArray("reset panel.theme panel.blur\n");
    }

    void commands()
    {
        QFETCH(QString, js);
        QFETCH(QByteArray, sent);
        QTemporaryDir dir;
        QLocalServer daemon;
#ifdef Q_OS_WIN
        qputenv("USERNAME", "test");
        QVERIFY(daemon.listen(u"prodpanel-test"_s));
#else
        qputenv("XDG_RUNTIME_DIR", dir.path().toUtf8());
        QVERIFY(daemon.listen(dir.filePath(u"prodpanel.sock"_s)));
#endif

        Backend backend;
        backend.connectToDaemon();
        QTRY_VERIFY(backend.connected());
        QTRY_VERIFY(daemon.hasPendingConnections());
        auto *peer = daemon.nextPendingConnection();

        QQmlEngine engine;
        engine.rootContext()->setContextProperty(u"backend"_s, &backend);
        QQmlExpression expr(engine.rootContext(), nullptr, js);
        expr.evaluate();
        QVERIFY2(!expr.hasError(), qPrintable(expr.error().toString()));
        QTRY_VERIFY(peer->canReadLine());
        QCOMPARE(peer->readLine(), sent);
    }
};

QTEST_GUILESS_MAIN(TestBackend)
#include "tst_backend.moc"
