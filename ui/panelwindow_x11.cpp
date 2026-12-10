#include "panelwindow.h"
#include <QGuiApplication>
#include <cstdlib>
#include <cstring>
#include <xcb/xcb.h>

// X11 desktops (XFCE, Cinnamon, MATE, i3...) and XWayland: a normal window that
// the window manager keeps below the rest, on every workspace and out of the
// taskbar. Conky does the same, and it is what works in most of them.

static xcb_atom_t atom(xcb_connection_t *c, const char *name)
{
    auto *reply = xcb_intern_atom_reply(c, xcb_intern_atom(c, 0, strlen(name), name), nullptr);
    const xcb_atom_t a = reply ? reply->atom : XCB_ATOM_NONE;
    free(reply);
    return a;
}

void PanelWindow::pinOnX11()
{
    auto *x11 = qGuiApp->nativeInterface<QNativeInterface::QX11Application>();
    if (!x11 || !isVisible())
        return;
    xcb_connection_t *c = x11->connection();
    const auto w = static_cast<xcb_window_t>(winId());
    const xcb_window_t root = xcb_setup_roots_iterator(xcb_get_setup(c)).data->root;
    const xcb_atom_t state = atom(c, "_NET_WM_STATE");
    for (const char *name : {"_NET_WM_STATE_BELOW", "_NET_WM_STATE_STICKY", "_NET_WM_STATE_SKIP_TASKBAR", "_NET_WM_STATE_SKIP_PAGER"}) {
        // For a mapped window, the request goes to the window manager.
        xcb_client_message_event_t e{};
        e.response_type = XCB_CLIENT_MESSAGE;
        e.format = 32;
        e.window = w;
        e.type = state;
        e.data.data32[0] = 1; // add
        e.data.data32[1] = atom(c, name);
        e.data.data32[3] = 1; // from an application
        xcb_send_event(c, 0, root, XCB_EVENT_MASK_SUBSTRUCTURE_REDIRECT | XCB_EVENT_MASK_SUBSTRUCTURE_NOTIFY, reinterpret_cast<const char *>(&e));
    }
    // On every workspace, also for window managers that ignore STICKY.
    const uint32_t all = 0xFFFFFFFF;
    xcb_change_property(c, XCB_PROP_MODE_REPLACE, w, atom(c, "_NET_WM_DESKTOP"), XCB_ATOM_CARDINAL, 32, 1, &all);
    xcb_flush(c);
}
