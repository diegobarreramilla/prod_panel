package io.github.diegobarreramilla.prodpanel;

import android.app.Activity;
import android.content.Context;
import android.net.nsd.NsdManager;
import android.net.nsd.NsdServiceInfo;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.view.View;
import android.view.Window;
import android.view.WindowInsetsController;

import java.net.Inet4Address;
import java.net.InetAddress;
import java.nio.charset.StandardCharsets;
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;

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

    // Looking for the PC on the local network (internal/mdns), when the
    // phone cannot reach it where it was. What is found waits in `found`
    // until the app takes it; the core decides whether it is the paired PC.
    private static final String SERVICE = "_prodpanel._tcp";
    private static final long DISCOVERY_MS = 10_000;
    private static final List<String> found = new ArrayList<>();
    private static final ArrayDeque<NsdServiceInfo> toResolve = new ArrayDeque<>();
    private static NsdManager.DiscoveryListener discovery;
    private static boolean resolving;

    /** Looks for ten seconds; does nothing if already looking. */
    public static synchronized void discover(Context context) {
        if (discovery != null)
            return;
        final NsdManager nsd = (NsdManager) context.getSystemService(Context.NSD_SERVICE);
        if (nsd == null)
            return;
        final NsdManager.DiscoveryListener listener = new NsdManager.DiscoveryListener() {
            @Override public void onStartDiscoveryFailed(String type, int code) { stopped(this); }
            @Override public void onStopDiscoveryFailed(String type, int code) { stopped(this); }
            @Override public void onDiscoveryStarted(String type) {}
            @Override public void onDiscoveryStopped(String type) { stopped(this); }
            @Override public void onServiceLost(NsdServiceInfo info) {}
            @Override public void onServiceFound(NsdServiceInfo info) {
                synchronized (Native.class) {
                    toResolve.add(info);
                }
                resolveNext(nsd);
            }
        };
        discovery = listener;
        nsd.discoverServices(SERVICE, NsdManager.PROTOCOL_DNS_SD, listener);
        new Handler(Looper.getMainLooper()).postDelayed(() -> {
            try {
                nsd.stopServiceDiscovery(listener);
            } catch (IllegalArgumentException e) { // already stopped
                stopped(listener);
            }
        }, DISCOVERY_MS);
    }

    /** What was found since the last call: lines of "<fp> <host> <port>". */
    public static synchronized String takeFound() {
        String out = String.join("\n", found);
        found.clear();
        return out;
    }

    private static synchronized void stopped(NsdManager.DiscoveryListener listener) {
        if (discovery == listener)
            discovery = null;
    }

    // One resolution at a time: older Android versions refuse a second one.
    @SuppressWarnings("deprecation") // resolveService, the only way before Android 14
    private static void resolveNext(NsdManager nsd) {
        NsdServiceInfo next;
        synchronized (Native.class) {
            if (resolving || toResolve.isEmpty())
                return;
            resolving = true;
            next = toResolve.poll();
        }
        nsd.resolveService(next, new NsdManager.ResolveListener() {
            @Override public void onResolveFailed(NsdServiceInfo info, int code) { resolved(nsd); }
            @Override public void onServiceResolved(NsdServiceInfo info) {
                Map<String, byte[]> txt = info.getAttributes();
                byte[] fp = txt == null ? null : txt.get("fp");
                String host = address(info);
                if (fp != null && host != null) {
                    synchronized (Native.class) {
                        found.add(new String(fp, StandardCharsets.UTF_8) + " " + host + " " + info.getPort());
                    }
                }
                resolved(nsd);
            }
        });
    }

    private static void resolved(NsdManager nsd) {
        synchronized (Native.class) {
            resolving = false;
        }
        resolveNext(nsd);
    }

    /** The service's address, IPv4 if it has one. */
    @SuppressWarnings("deprecation") // getHost, before Android 14
    private static String address(NsdServiceInfo info) {
        List<InetAddress> all = new ArrayList<>();
        if (Build.VERSION.SDK_INT >= 34)
            all.addAll(info.getHostAddresses());
        else if (info.getHost() != null)
            all.add(info.getHost());
        for (InetAddress a : all)
            if (a instanceof Inet4Address)
                return a.getHostAddress();
        return all.isEmpty() ? null : all.get(0).getHostAddress();
    }
}
