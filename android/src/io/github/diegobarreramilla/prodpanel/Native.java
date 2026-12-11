package io.github.diegobarreramilla.prodpanel;

import android.app.Activity;
import android.content.Context;
import android.os.Build;
import android.view.View;
import android.view.Window;
import android.view.WindowInsetsController;

/** What the Qt app asks of Android through JNI (ui/mobile/corebackend.cpp). */
public final class Native {
    private Native() {}

    /** Dark icons on the status and navigation bars for a light theme. */
    @SuppressWarnings("deprecation") // the else branch, for Android 9 and 10
    public static void setLightBars(Context context, boolean light) {
        if (!(context instanceof Activity))
            return;
        final Activity activity = (Activity) context;
        activity.runOnUiThread(() -> {
            Window window = activity.getWindow();
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
                WindowInsetsController c = window.getInsetsController();
                if (c == null)
                    return;
                int bars = WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS
                        | WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
                c.setSystemBarsAppearance(light ? bars : 0, bars);
            } else {
                View decor = window.getDecorView();
                int flags = View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR | View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR;
                int now = decor.getSystemUiVisibility();
                decor.setSystemUiVisibility(light ? now | flags : now & ~flags);
            }
        });
    }

    /** "Pixel 9", as the PC lists the phone. */
    public static String deviceName() {
        String model = Build.MODEL == null ? "" : Build.MODEL.trim();
        String maker = Build.MANUFACTURER == null ? "" : Build.MANUFACTURER.trim();
        if (model.isEmpty())
            return "Android";
        if (maker.isEmpty() || model.toLowerCase().startsWith(maker.toLowerCase()))
            return model;
        return Character.toUpperCase(maker.charAt(0)) + maker.substring(1) + " " + model;
    }
}
