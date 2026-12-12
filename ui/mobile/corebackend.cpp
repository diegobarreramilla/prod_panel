#include "corebackend.h"
#include <QDir>
#include <QFile>
#include <QJSValue>
#include <QJsonArray>
#include <QJsonDocument>
#include <QFile>
#include <QJsonObject>
#include <QRegularExpression>
#include <QLocale>
#include <QMetaObject>
#ifdef Q_OS_ANDROID
#include <QCoreApplication>
#include <QJniObject>
#endif

using namespace Qt::StringLiterals;

extern "C" {
// cmd/prodcore
typedef void (*pp_emit_fn)(const char *json, void *ctx);
char *pp_start(char *dir, char *name, pp_emit_fn emit, void *ctx);
void pp_send(char *line);
void pp_stop(void);
void pp_free(char *s);
}

CoreBackend::CoreBackend(const QString &dir, const QString &name, QObject *parent)
    : QObject(parent)
{
    QByteArray d = dir.toUtf8(), n = name.toUtf8();
    if (char *err = pp_start(d.data(), n.data(), &CoreBackend::emitSnapshot, this)) {
        m_startError = QString::fromUtf8(err);
        pp_free(err);
        return;
    }
    m_started = true;
    m_discoveryPoll.setInterval(1000);
    connect(&m_discoveryPoll, &QTimer::timeout, this, &CoreBackend::takeFound);
}

CoreBackend::~CoreBackend()
{
    if (m_started)
        pp_stop(); // after it returns, emitSnapshot is no longer called
}

// The core calls this on its own thread; the JSON is copied before returning
// and parsed on the GUI thread. A queued call to a destroyed object is dropped.
void CoreBackend::emitSnapshot(const char *json, void *ctx)
{
    auto *self = static_cast<CoreBackend *>(ctx);
    QByteArray copy(json);
    QMetaObject::invokeMethod(self, [self, copy] {
        QJsonParseError err;
        const auto doc = QJsonDocument::fromJson(copy, &err);
        if (err.error != QJsonParseError::NoError || !doc.isObject())
            return;
        self->m_snapshot = doc.object().toVariantMap();
        Q_EMIT self->snapshotChanged();
        const int rev = self->m_snapshot.value(u"widget_rev"_s).toInt();
        if (rev != self->m_widgetRev) {
            self->m_widgetRev = rev;
            self->refreshWidget();
        }
        self->maybeDiscover();
    }, Qt::QueuedConnection);
}

void CoreBackend::send(const QByteArray &line)
{
    if (!m_started)
        return;
    QByteArray l = line;
    pp_send(l.data());
}

// A value from QML as compact JSON, as in ui/backend.cpp.
static QByteArray toJson(const QVariant &value)
{
    const QVariant plain = value.metaType() == QMetaType::fromType<QJSValue>() ? value.value<QJSValue>().toVariant() : value;
    const auto wrapped = QJsonDocument(QJsonArray{QJsonValue::fromVariant(plain)}).toJson(QJsonDocument::Compact);
    return wrapped.sliced(1, wrapped.size() - 2);
}

void CoreBackend::task(const QString &verb, const QVariant &payload)
{
    send("task " + verb.toUtf8() + ' ' + toJson(payload));
}

void CoreBackend::set(const QString &key, const QVariant &value)
{
    send("set " + key.toUtf8() + ' ' + toJson(value));
}

void CoreBackend::pair(const QString &uri)
{
    send("pair " + uri.trimmed().toUtf8());
}

void CoreBackend::sync()
{
    send("sync");
}

void CoreBackend::unpair()
{
    send("unpair");
}

void CoreBackend::openUrl(const QUrl &url)
{
    if (url.scheme() != "prodpanel"_L1 || url.host() != "pair"_L1)
        return;
    pair(url.toString(QUrl::FullyEncoded));
    Q_EMIT pairingStarted();
}

QVariantMap CoreBackend::locale(const QString &code) const
{
    QFile f(u":/locales/%1.json"_s.arg(code));
    return f.open(QIODevice::ReadOnly) ? QJsonDocument::fromJson(f.readAll()).object().toVariantMap() : QVariantMap();
}

QVariantList CoreBackend::locales() const
{
    QVariantList out;
    const auto files = QDir(u":/locales"_s).entryList({u"*.json"_s}, QDir::Files, QDir::Name);
    for (const QString &f : files) {
        const QString code = f.chopped(5);
        const auto meta = locale(code).value(u"_meta"_s).toMap();
        out << QVariantMap{{u"code"_s, code}, {u"name"_s, meta.value(u"name"_s)}};
    }
    return out;
}

// As in ui/backend.cpp.
QString CoreBackend::resolveLanguage(const QString &setting) const
{
    auto exists = [](const QString &c) { return QFile::exists(u":/locales/%1.json"_s.arg(c)); };
    QStringList wanted{setting};
    if (setting.isEmpty() || setting == "auto"_L1)
        wanted = QLocale::system().uiLanguages();
    for (const QString &w : std::as_const(wanted)) { // "pt-BR", then "pt"
        if (exists(w))
            return w;
        const QString base = w.section(u'-', 0, 0);
        if (exists(base))
            return base;
    }
    return u"en"_s;
}

void CoreBackend::setLightBars(bool light)
{
#ifdef Q_OS_ANDROID
    QJniObject::callStaticMethod<void>("io/github/diegobarreramilla/prodpanel/Native", "setLightBars",
                                       "(Landroid/content/Context;Z)V",
                                       QNativeInterface::QAndroidApplication::context().object(), jboolean(light));
#else
    Q_UNUSED(light)
#endif
}

// widget.json changed: the home screen widget draws it again.
void CoreBackend::refreshWidget()
{
#ifdef Q_OS_ANDROID
    QJniObject::callStaticMethod<void>("io/github/diegobarreramilla/prodpanel/TasksWidget", "refresh",
                                       "(Landroid/content/Context;)V",
                                       QNativeInterface::QAndroidApplication::context().object());
#endif
}

// The last round could not reach the PC: maybe it has a new address. Ask
// Android to look for it (Native.discover), at most every two minutes, and
// hand what it finds to the core, which tries it if it is the paired PC.
void CoreBackend::maybeDiscover()
{
#ifdef Q_OS_ANDROID
    const QVariantMap pc = m_snapshot.value(u"pc"_s).toMap();
    const QString code = pc.value(u"error_code"_s).toString();
    if (pc.isEmpty() || (code != "offline"_L1 && code != "no_answer"_L1))
        return;
    if (m_lastDiscovery.isValid() && m_lastDiscovery.elapsed() < 120000)
        return;
    m_lastDiscovery.start();
    QJniObject::callStaticMethod<void>("io/github/diegobarreramilla/prodpanel/Native", "discover",
                                       "(Landroid/content/Context;)V",
                                       QNativeInterface::QAndroidApplication::context().object());
    m_polls = 0;
    m_discoveryPoll.start();
#endif
}

void CoreBackend::takeFound()
{
#ifdef Q_OS_ANDROID
    const QString found = QJniObject::callStaticMethod<jstring>("io/github/diegobarreramilla/prodpanel/Native", "takeFound").toString();
    // "<fp> <host> <port>" per line; anything else would split the command.
    static const QRegularExpression line(u"^[A-Za-z0-9_-]{8,64} [0-9A-Za-z.:%_-]{1,253} [0-9]{1,5}$"_s);
    for (const QString &l : found.split(u'\n', Qt::SkipEmptyParts))
        if (line.match(l).hasMatch())
            send("found " + l.toUtf8());
#endif
    if (++m_polls >= 12) // the search lasts ten seconds
        m_discoveryPoll.stop();
}

QStringList CoreBackend::notice() const
{
    QFile f(u":/NOTICE.txt"_s);
    if (!f.open(QIODevice::ReadOnly))
        return {};
    static const QRegularExpression blank(u"\\n[ \\t]*\\n"_s);
    // A line that starts a list item or is indented keeps its break.
    static const QRegularExpression item(u"^(\\s|[*\\-•#]|\\(?[0-9a-z]{1,2}[.)] )"_s);
    QStringList out;
    for (const QString &para : QString::fromUtf8(f.readAll()).split(blank, Qt::SkipEmptyParts)) {
        QString text;
        for (const QString &line : para.split(u'\n')) {
            if (text.isEmpty())
                text = line;
            else if (item.match(line).hasMatch())
                text += u'\n' + line;
            else
                text += u' ' + line.trimmed();
        }
        if (!text.trimmed().isEmpty())
            out << text;
    }
    return out;
}
