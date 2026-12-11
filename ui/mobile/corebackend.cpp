#include "corebackend.h"
#include <QJSValue>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QMetaObject>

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
}

CoreBackend::~CoreBackend()
{
    if (m_started)
        pp_stop(); // after it returns, emitSnapshot is no longer called
}

// The core calls this on its own thread; the JSON is copied before returning
// and parsed on the GUI thread.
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
