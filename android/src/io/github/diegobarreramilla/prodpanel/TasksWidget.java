package io.github.diegobarreramilla.prodpanel;

import android.app.PendingIntent;
import android.appwidget.AppWidgetManager;
import android.appwidget.AppWidgetProvider;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Paint;
import android.graphics.RectF;
import android.graphics.Typeface;
import android.os.Bundle;
import android.text.format.DateFormat;
import android.util.TypedValue;
import android.view.View;
import android.widget.RemoteViews;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.File;
import java.io.FileInputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.text.SimpleDateFormat;
import java.util.Calendar;
import java.util.Date;
import java.util.Locale;

/**
 * The home screen widget: the pending tasks and, when wide enough and a PC
 * gave it today, the day's time as the panel's ring. It only informs; a tap
 * opens the app.
 *
 * It reads widget.json, which the Go core writes in the app's files
 * (internal/mobile/snapshot.go), so it draws without starting Qt. The colors
 * and texts come from the app, in "style", and follow its theme and language.
 */
public class TasksWidget extends AppWidgetProvider {
    private static final int ROWS = 6;
    private static final int[] ROW = {R.id.row0, R.id.row1, R.id.row2, R.id.row3, R.id.row4, R.id.row5};
    private static final int[] DOT = {R.id.dot0, R.id.dot1, R.id.dot2, R.id.dot3, R.id.dot4, R.id.dot5};
    private static final int[] TEXT = {R.id.text0, R.id.text1, R.id.text2, R.id.text3, R.id.text4, R.id.text5};
    private static final int[] DUE = {R.id.due0, R.id.due1, R.id.due2, R.id.due3, R.id.due4, R.id.due5};

    /** Called by the app when widget.json changes. */
    public static void refresh(Context context) {
        AppWidgetManager m = AppWidgetManager.getInstance(context);
        int[] ids = m.getAppWidgetIds(new ComponentName(context, TasksWidget.class));
        for (int id : ids)
            draw(context, m, id);
    }

    @Override
    public void onUpdate(Context context, AppWidgetManager m, int[] ids) {
        for (int id : ids)
            draw(context, m, id);
    }

    @Override
    public void onAppWidgetOptionsChanged(Context context, AppWidgetManager m, int id, Bundle options) {
        draw(context, m, id);
    }

    /** The theme, as the app sent it, with dark defaults until it does. */
    private static final class Style {
        int surface = 0xff1c1c1e, ink = 0xfff5f5f7, ink2 = 0xadf5f5f7, accent = 0xff409cff, track = 0x17f5f5f7;
        int[] priority = {0x61f5f5f7, 0xff64d2ff, 0xffff9f0a, 0xffff453a};
        int high = 0xffff453a;
        float opacity = 0.9f;
        boolean square = false, mono = false;
        Locale locale = Locale.getDefault();
        String title = "Tasks", empty = "Nothing to do", today = "today", tomorrow = "tomorrow", yesterday = "yesterday";

        Style(JSONObject s) {
            if (s == null)
                return;
            surface = color(s, "surface", surface);
            ink = color(s, "ink", ink);
            ink2 = color(s, "ink2", ink2);
            accent = color(s, "accent", accent);
            track = color(s, "track", track);
            high = color(s, "high", high);
            priority = new int[] {color(s, "neutral", priority[0]), color(s, "low", priority[1]), color(s, "medium", priority[2]), high};
            opacity = (float) s.optDouble("opacity", opacity);
            square = s.optBoolean("square", false);
            mono = s.optBoolean("mono", false);
            String tag = s.optString("locale", "");
            if (!tag.isEmpty())
                locale = Locale.forLanguageTag(tag.replace('_', '-'));
            JSONObject t = s.optJSONObject("texts");
            if (t != null) {
                title = t.optString("title", title);
                empty = t.optString("empty", empty);
                today = t.optString("today", today);
                tomorrow = t.optString("tomorrow", tomorrow);
                yesterday = t.optString("yesterday", yesterday);
            }
        }

        /** "#rrggbb" or "#aarrggbb", as QML writes colors. */
        private static int color(JSONObject s, String key, int fallback) {
            try {
                return Color.parseColor(s.getString(key));
            } catch (Exception e) {
                return fallback;
            }
        }
    }

    private static JSONObject read(Context context) {
        File f = new File(context.getFilesDir(), "widget.json");
        try (FileInputStream in = new FileInputStream(f)) {
            byte[] b = new byte[(int) Math.min(f.length(), 1 << 20)];
            int n = 0;
            while (n < b.length) {
                int r = in.read(b, n, b.length - n);
                if (r < 0)
                    break;
                n += r;
            }
            return new JSONObject(new String(b, 0, n, StandardCharsets.UTF_8));
        } catch (IOException | org.json.JSONException e) {
            return new JSONObject();
        }
    }

    private static void draw(Context context, AppWidgetManager m, int id) {
        JSONObject data = read(context);
        Style s = new Style(data.optJSONObject("style"));
        RemoteViews v = new RemoteViews(context.getPackageName(), R.layout.widget_tasks);

        // The background: the theme's surface, a little translucent, as the
        // panel over the wallpaper.
        int bg = s.square ? R.id.bg_square : R.id.bg_round;
        v.setViewVisibility(R.id.bg_round, s.square ? View.GONE : View.VISIBLE);
        v.setViewVisibility(R.id.bg_square, s.square ? View.VISIBLE : View.GONE);
        v.setInt(bg, "setColorFilter", s.surface | 0xff000000);
        v.setInt(bg, "setImageAlpha", Math.round(255 * Math.max(0.3f, Math.min(1f, s.opacity))));

        Bundle o = m.getAppWidgetOptions(id);
        int width = o.getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_WIDTH, 110);
        int height = o.getInt(AppWidgetManager.OPTION_APPWIDGET_MAX_HEIGHT, 110);

        JSONArray tasks = data.optJSONArray("tasks");
        int pending = data.optInt("pending", 0);
        String title = s.mono ? s.title.toLowerCase(s.locale) : s.title;
        v.setTextViewText(R.id.title, pending > 0 ? title + "  " + pending : title);
        v.setTextColor(R.id.title, s.ink2);

        // Something that needs the user on GitHub, as a dot and a number.
        int ci = data.optInt("ci_failing", 0);
        v.setViewVisibility(R.id.alert, ci > 0 ? View.VISIBLE : View.GONE);
        if (ci > 0) {
            v.setTextViewText(R.id.alert, "● CI " + ci);
            v.setTextColor(R.id.alert, s.high);
        }

        // As many rows as fit: 16 dp of padding, the title and 26 dp a row.
        int fit = Math.max(1, Math.min(ROWS, (height - 32 - 20) / 26));
        int shown = tasks == null ? 0 : Math.min(fit, tasks.length());
        Date now = new Date();
        for (int i = 0; i < ROWS; i++) {
            if (i >= shown) {
                v.setViewVisibility(ROW[i], View.GONE);
                continue;
            }
            JSONObject t = tasks.optJSONObject(i);
            v.setViewVisibility(ROW[i], View.VISIBLE);
            v.setTextViewText(TEXT[i], t.optString("text"));
            v.setTextColor(TEXT[i], s.ink);
            int p = Math.max(0, Math.min(3, t.optInt("priority")));
            v.setInt(DOT[i], "setColorFilter", over(s.priority[p], s.surface));
            String due = t.optString("due", "");
            v.setTextViewText(DUE[i], due.isEmpty() ? "" : shortDue(due, now, s));
            v.setTextColor(DUE[i], !due.isEmpty() && end(due).before(now) ? s.high : s.ink2);
        }
        v.setViewVisibility(R.id.empty, shown == 0 ? View.VISIBLE : View.GONE);
        v.setTextViewText(R.id.empty, s.empty);
        v.setTextColor(R.id.empty, s.ink2);

        // Today's time, only if the PC sent it today and there is room.
        JSONObject focus = data.optJSONObject("focus");
        boolean fresh = focus != null && data.optLong("synced", 0) * 1000 >= startOfDay(now);
        if (fresh && width >= 220) {
            v.setViewVisibility(R.id.ring, View.VISIBLE);
            v.setImageViewBitmap(R.id.ring, ring(context, focus.optInt("today"), Math.max(1, focus.optInt("goal", 1)), s));
        } else {
            v.setViewVisibility(R.id.ring, View.GONE);
        }

        Intent open = context.getPackageManager().getLaunchIntentForPackage(context.getPackageName());
        if (open != null) {
            PendingIntent pi = PendingIntent.getActivity(context, 0, open, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
            v.setOnClickPendingIntent(android.R.id.background, pi);
        }
        m.updateAppWidget(id, v);
    }

    /** A translucent color as it looks over the background: a color filter would ignore its alpha. */
    private static int over(int c, int bg) {
        float a = Color.alpha(c) / 255f;
        return Color.rgb(Math.round(Color.red(c) * a + Color.red(bg) * (1 - a)),
                Math.round(Color.green(c) * a + Color.green(bg) * (1 - a)),
                Math.round(Color.blue(c) * a + Color.blue(bg) * (1 - a)));
    }

    private static long startOfDay(Date now) {
        Calendar c = Calendar.getInstance();
        c.setTime(now);
        c.set(Calendar.HOUR_OF_DAY, 0);
        c.set(Calendar.MINUTE, 0);
        c.set(Calendar.SECOND, 0);
        c.set(Calendar.MILLISECOND, 0);
        return c.getTimeInMillis();
    }

    /** When a due date ends: its time, or the end of its day (ui/qml/TaskTime.qml). */
    private static Date end(String due) {
        try {
            if (due.length() > 10)
                return new SimpleDateFormat("yyyy-MM-dd'T'HH:mm", Locale.ROOT).parse(due);
            Date d = new SimpleDateFormat("yyyy-MM-dd", Locale.ROOT).parse(due);
            return new Date(d.getTime() + 86_399_000L);
        } catch (Exception e) {
            return new Date(Long.MAX_VALUE);
        }
    }

    private static String cap(String s, Locale l) {
        return s.isEmpty() ? s : s.substring(0, 1).toUpperCase(l) + s.substring(1);
    }

    /** "17:30", "Tomorrow", "Fri" or "Dec 24", as the panel's tasks tile. */
    private static String shortDue(String due, Date now, Style s) {
        Date d = end(due);
        long days = Math.round((startOfDay(d) - startOfDay(now)) / 86_400_000.0);
        if (days == 0)
            return due.length() > 10 ? new SimpleDateFormat(DateFormat.getBestDateTimePattern(s.locale, "jmm"), s.locale).format(d) : cap(s.today, s.locale);
        if (days == 1)
            return cap(s.tomorrow, s.locale);
        if (days == -1)
            return cap(s.yesterday, s.locale);
        if (days > 1 && days < 7)
            return cap(new SimpleDateFormat("EEE", s.locale).format(d), s.locale);
        return new SimpleDateFormat(DateFormat.getBestDateTimePattern(s.locale, "dMMM"), s.locale).format(d);
    }

    /** The panel's ring, with the time inside ("2h 30m"). */
    private static Bitmap ring(Context context, int seconds, int goal, Style s) {
        float dp = TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, 1, context.getResources().getDisplayMetrics());
        int size = Math.round(72 * dp);
        Bitmap b = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888);
        Canvas c = new Canvas(b);
        float stroke = 6 * dp, r = (size - stroke) / 2f;
        RectF box = new RectF(stroke / 2, stroke / 2, size - stroke / 2, size - stroke / 2);

        Paint p = new Paint(Paint.ANTI_ALIAS_FLAG);
        p.setStyle(Paint.Style.STROKE);
        p.setStrokeWidth(stroke);
        p.setColor(s.track);
        c.drawOval(box, p);
        float sweep = 360f * Math.min(1f, seconds / (float) goal);
        if (sweep > 0) {
            p.setColor(s.accent);
            p.setStrokeCap(s.square ? Paint.Cap.BUTT : Paint.Cap.ROUND);
            c.drawArc(box, -90, sweep, false, p);
        }

        int h = seconds / 3600, m = seconds % 3600 / 60;
        String text = h > 0 ? h + "h " + m + "m" : m + "m";
        Paint t = new Paint(Paint.ANTI_ALIAS_FLAG);
        t.setColor(s.ink);
        t.setTypeface(Typeface.create(s.mono ? Typeface.MONOSPACE : Typeface.DEFAULT, Typeface.BOLD));
        t.setTextAlign(Paint.Align.CENTER);
        t.setTextSize(15 * dp);
        while (t.measureText(text) > 2 * r - 2 * stroke && t.getTextSize() > 9 * dp)
            t.setTextSize(t.getTextSize() - dp);
        Paint.FontMetrics fm = t.getFontMetrics();
        c.drawText(text, size / 2f, size / 2f - (fm.ascent + fm.descent) / 2, t);
        return b;
    }
}
