import QtQuick

// Due dates of tasks: "" (none), "2026-12-10" (that day) or "2026-12-10T17:30",
// all in local time.
QtObject {
    required property var tr // I18n

    function iso(d) {
        const two = n => String(n).padStart(2, "0")
        return `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}`
    }
    function cap(s) { return s.charAt(0).toLocaleUpperCase() + s.slice(1) }
    function timed(due) { return due.length > 10 }
    // When it is due: its time, or the end of its day.
    function end(due) {
        const d = tr.localDate(due.slice(0, 10))
        if (timed(due)) {
            const hm = due.slice(11).split(":").map(Number)
            d.setHours(hm[0], hm[1])
        } else {
            d.setHours(23, 59, 59)
        }
        return d
    }
    function overdue(due, now) { return due !== "" && end(due) < now }
    // Whole days from today to the due day: 0 today, -1 yesterday.
    function days(due, now) {
        const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
        return Math.round((tr.localDate(due.slice(0, 10)) - today) / 86400000)
    }

    // A word or two for the list: "17:30", "tomorrow", "Fri", "Dec 24".
    function short(due, now) {
        const d = end(due), n = days(due, now)
        if (n === 0) return timed(due) ? d.toLocaleTimeString(tr.locale, Locale.ShortFormat) : cap(tr.t("time.today"))
        if (n === 1) return cap(tr.t("time.tomorrow"))
        if (n === -1) return cap(tr.t("time.yesterday"))
        if (n > 1 && n < 7) return cap(tr.locale.toString(d, "ddd"))
        return tr.locale.toString(d, tr.t("date.short"))
    }
    // The whole date, for the detail: "Friday, December 12, 17:30".
    function long(due) {
        const d = end(due)
        const day = tr.locale.toString(d, "dddd") + ", " + tr.locale.toString(d, tr.t("date.day"))
        return timed(due) ? day + ", " + d.toLocaleTimeString(tr.locale, Locale.ShortFormat) : day
    }

    // "23:20", "2320", "9", "9.30", "11pm", "11:20 p.m." or the locale's own
    // AM/PM words → "23:20"; "" if it is not a time.
    function parse(s) {
        let t = s.trim().toLowerCase()
        let half = ""
        const pm = [tr.locale.pmText.toLowerCase(), "午後", "오후", "下午", "pm", "p.m.", "p.m", "p"]
        const am = [tr.locale.amText.toLowerCase(), "午前", "오전", "上午", "am", "a.m.", "a.m", "a"]
        for (const [list, mark] of [[pm, "p"], [am, "a"]]) {
            const w = list.find(x => x !== "" && (t.endsWith(x) || t.startsWith(x)))
            if (w && !half) {
                half = mark
                t = (t.startsWith(w) ? t.slice(w.length) : t.slice(0, -w.length)).trim()
            }
        }
        // Any separator a number pad has: Android's has no ':'.
        const m = t.match(/^(\d{1,2})(?:\s*[:.,h\-]?\s*(\d{2}))?$/)
        if (!m) return ""
        let h = Number(m[1]); const min = Number(m[2] ?? 0)
        if (half && (h < 1 || h > 12)) return ""
        if (half === "p" && h < 12) h += 12
        if (half === "a" && h === 12) h = 0
        if (h > 23 || min > 59) return ""
        return String(h).padStart(2, "0") + ":" + String(min).padStart(2, "0")
    }
    // "23:20" as the locale writes it: "23:20" or "11:20 PM".
    function clock(hm) {
        const d = new Date(2000, 0, 1, Number(hm.slice(0, 2)), Number(hm.slice(3)))
        return d.toLocaleTimeString(tr.locale, Locale.ShortFormat)
    }

    // Whether a task belongs to a view: due by the end of today, of this week
    // or of this month (overdue ones included). Only "all" shows undated ones.
    function inView(due, view, now) {
        if (view === "all") return true
        if (due === "") return false
        const last = new Date(now.getFullYear(), now.getMonth(), now.getDate(), 23, 59, 59)
        if (view === "week")
            last.setDate(last.getDate() + (tr.locale.firstDayOfWeek + 6 - now.getDay()) % 7)
        else if (view === "month")
            last.setMonth(last.getMonth() + 1, 0)
        return end(due) <= last
    }
}
