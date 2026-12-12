import QtQuick
import QtTest
import "../qml"

// TaskTime without the app: a stand-in for I18n with only what it reads.
TestCase {
    name: "TaskTime"

    function stub(locale) {
        return {
            locale: Qt.locale(locale),
            t: key => key,
            localDate: iso => { const p = iso.split("-").map(Number); return new Date(p[0], p[1] - 1, p[2]) }
        }
    }
    TaskTime { id: en; tr: stub("en_US") }
    TaskTime { id: es; tr: stub("es_ES") }
    TaskTime { id: ja; tr: stub("ja_JP") }
    TaskTime { id: ko; tr: stub("ko_KR") }

    // What people type, on a keyboard with ':' or a number pad without it.
    function test_parse_data() {
        return [
            { tag: "colon", in: "23:20", out: "23:20" },
            { tag: "comma (number pad)", in: "23,20", out: "23:20" },
            { tag: "dot", in: "9.30", out: "09:30" },
            { tag: "dash", in: "7-05", out: "07:05" },
            { tag: "space", in: "23 20", out: "23:20" },
            { tag: "h", in: "18h30", out: "18:30" },
            { tag: "digits only", in: "2320", out: "23:20" },
            { tag: "hour only", in: "9", out: "09:00" },
            { tag: "midnight", in: "0", out: "00:00" },
            { tag: "pm", in: "11pm", out: "23:00" },
            { tag: "p.m.", in: "11:20 p.m.", out: "23:20" },
            { tag: "P", in: "7:15P", out: "19:15" },
            { tag: "12 am", in: "12am", out: "00:00" },
            { tag: "12 pm", in: "12 PM", out: "12:00" },
            { tag: "padded", in: "  8:00  ", out: "08:00" },
            { tag: "hour 24", in: "24:00", out: "" },
            { tag: "minute 60", in: "10:60", out: "" },
            { tag: "13 pm", in: "13pm", out: "" },
            { tag: "0 am", in: "0am", out: "" },
            { tag: "one minute digit", in: "9:5", out: "" },
            { tag: "words", in: "noon", out: "" },
            { tag: "empty", in: "", out: "" },
        ]
    }
    function test_parse(row) {
        compare(en.parse(row.in), row.out)
    }

    // The locale's own AM/PM words, before or after the time.
    function test_locale_words() {
        compare(es.parse("11:20 " + Qt.locale("es_ES").pmText), "23:20")
        compare(ja.parse("午後11:20"), "23:20")
        compare(ja.parse("午前9時"), "") // only digits and separators
        compare(ja.parse("午前9:05"), "09:05")
        compare(ko.parse("오후 3:00"), "15:00")
    }

    function test_clock() {
        compare(es.clock("23:20"), "23:20")
        verify(/11:20\s?PM/i.test(en.clock("23:20")), en.clock("23:20"))
        // What clock writes, parse reads back.
        for (const t of [en, es, ja, ko])
            for (const hm of ["00:00", "09:05", "12:00", "23:59"])
                compare(t.parse(t.clock(hm)), hm, t.tr.locale.name + " " + hm)
    }

    function test_views() {
        const now = new Date(2026, 11, 10, 12, 0) // Thursday
        verify(en.inView("", "all", now))
        verify(!en.inView("", "today", now))
        verify(en.inView("2026-12-09", "today", now)) // overdue
        verify(en.inView("2026-12-10T23:00", "today", now))
        verify(!en.inView("2026-12-11", "today", now))
        verify(en.inView("2026-12-12", "week", now)) // Saturday; the US week ends then
        verify(!en.inView("2026-12-13", "week", now))
        verify(es.inView("2026-12-13", "week", now)) // Sunday ends the Spanish week
        verify(en.inView("2026-12-31", "month", now))
        verify(!en.inView("2027-01-01", "month", now))
        compare(en.days("2026-12-11", now), 1)
        verify(en.overdue("2026-12-10T11:59", now))
        verify(!en.overdue("2026-12-10", now))
    }
}
