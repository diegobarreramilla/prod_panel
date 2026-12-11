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
