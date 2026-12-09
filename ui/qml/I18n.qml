import QtQuick

// Looks up texts in ui/locales/<code>.json.
QtObject {
    id: i18n
    property string setting: "auto"
    readonly property string code: backend.resolveLanguage(setting)
    readonly property var texts: backend.locale(code)
    readonly property var meta: texts._meta ?? ({})
    readonly property var locale: Qt.locale(meta.locale ?? "en_US")

    function fill(text, args) {
        return text.replace(/\{(\w+)\}/g, (_, k) => args?.[k] ?? "")
    }
    function t(key, args) {
        return fill(texts[key] ?? key, args)
    }
    // Plural text. The rules are named in _meta.plural; add new ones here and
    // in locales_test.go.
    function n(key, count, args) {
        const forms = texts[key] ?? ({})
        let form = "other"
        switch (meta.plural) {
        case "one_other": form = count === 1 ? "one" : "other"; break
        case "zero_one": form = count <= 1 ? "one" : "other"; break
        case "slavic": {
            const d = count % 10, dd = count % 100
            form = d === 1 && dd !== 11 ? "one" : d >= 2 && d <= 4 && !(dd >= 12 && dd <= 14) ? "few" : "many"
        }
        }
        return fill(forms[form] ?? key, Object.assign({ n: number(count) }, args))
    }

    function number(x) { return locale.toString(x) }
    function duration(sec) {
        const h = Math.floor(sec / 3600), m = Math.floor(sec % 3600 / 60)
        const hours = `${h} ${t("unit.hour")}`, minutes = `${m} ${t("unit.minute")}`
        return h === 0 ? minutes : m === 0 ? hours : `${hours} ${minutes}`
    }
    function localDate(iso) { // "2026-01-31" at local midnight, not UTC
        const p = iso.split("-").map(Number)
        return new Date(p[0], p[1] - 1, p[2])
    }
    function ago(date, now) {
        const s = Math.max(0, (now - date) / 1000)
        if (s < 60) return t("time.now")
        if (s < 3600) return t("time.minutes", { n: Math.floor(s / 60) })
        if (s < 86400) return t("time.hours", { n: Math.floor(s / 3600) })
        return t("time.days", { n: Math.floor(s / 86400) })
    }
}
