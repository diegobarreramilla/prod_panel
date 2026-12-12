#include "panelwindow.h"
#include <QTimer>
#include <qt_windows.h>

// Windows has no layer for desktop widgets. The panel is a normal window kept
// below the others, except while "Show desktop" (Win+D) is on: that raises the
// desktop itself, so the panel must rise too. This stays with documented calls;
// living behind the icons, as animated wallpapers do, is not one of them.
//
// "Below the others" means just above the desktop's own windows, not at
// HWND_BOTTOM: Windows at times adds a full-screen WorkerW that paints the
// wallpaper (after changing it, with a slideshow), and a window at the very
// bottom ends up behind it, running but unseen.

static PanelWindow *instance = nullptr;

static QString className(HWND w)
{
    wchar_t name[64];
    return QString::fromWCharArray(name, GetClassNameW(w, name, 64));
}

static bool isDesktop(HWND w)
{
    const QString c = className(w);
    return c == u"WorkerW" || c == u"Progman";
}

// The window to go just below, so as to sit right above the desktop's own
// windows; HWND_BOTTOM when there are none, or nothing fit to go below.
static HWND aboveDesktop(HWND self)
{
    // From the bottom up: the desktop's windows, and hidden ones among them.
    HWND desktop = nullptr;
    for (HWND w = GetWindow(self, GW_HWNDLAST); w; w = GetWindow(w, GW_HWNDPREV)) {
        if (w == self)
            continue;
        if (isDesktop(w))
            desktop = w;
        else if (IsWindowVisible(w))
            break;
    }
    if (!desktop)
        return HWND_BOTTOM;
    const HWND next = GetWindow(desktop, GW_HWNDPREV);
    // Going below a topmost window would make the panel topmost.
    if (next && (GetWindowLongPtrW(next, GWL_EXSTYLE) & WS_EX_TOPMOST))
        return HWND_BOTTOM;
    return next ? next : HWND_TOP;
}

static void CALLBACK foregroundChanged(HWINEVENTHOOK, DWORD, HWND, LONG, LONG, DWORD, DWORD)
{
    // The new order of the windows is not settled yet.
    if (instance)
        QTimer::singleShot(60, instance, &PanelWindow::followDesktop);
}

void PanelWindow::pinToDesktop()
{
    instance = this;
    const auto w = reinterpret_cast<HWND>(winId());
    SetWindowLongPtrW(w, GWL_EXSTYLE, GetWindowLongPtrW(w, GWL_EXSTYLE) | WS_EX_NOACTIVATE | WS_EX_TOOLWINDOW);
    SetWinEventHook(EVENT_SYSTEM_FOREGROUND, EVENT_SYSTEM_FOREGROUND, nullptr, foregroundChanged, 0, 0, WINEVENT_OUTOFCONTEXT);
}

void PanelWindow::followDesktop()
{
    const auto w = reinterpret_cast<HWND>(winId());
    const HWND front = GetForegroundWindow();
    if (!front || className(front) == u"Shell_TrayWnd")
        return;
    bool raise = false;
    if (isDesktop(front)) {
        // Clicking on the desktop also brings it to the foreground, but leaves
        // it at the bottom. Only "Show desktop" puts it above the panel.
        raise = m_raised;
        for (HWND up = w; !raise && (up = GetWindow(up, GW_HWNDPREV));)
            raise = IsWindowVisible(up) && isDesktop(up);
    }
    if (raise == m_raised)
        return;
    m_raised = raise;
    const UINT flags = SWP_NOMOVE | SWP_NOSIZE | SWP_NOACTIVATE;
    if (raise) {
        SetWindowPos(w, HWND_TOPMOST, 0, 0, 0, 0, flags);
    } else {
        SetWindowPos(w, HWND_NOTOPMOST, 0, 0, 0, 0, flags);
        if (const HWND after = aboveDesktop(w); after != w)
            SetWindowPos(w, after, 0, 0, 0, 0, flags);
    }
}

bool PanelWindow::nativeEvent(const QByteArray &type, void *message, qintptr *result)
{
    const auto *m = static_cast<MSG *>(message);
    if (m->message == WM_WINDOWPOSCHANGING && !m_raised) {
        auto *p = reinterpret_cast<WINDOWPOS *>(m->lParam);
        // Leaving "topmost" takes a step of its own.
        if (p->hwndInsertAfter != HWND_NOTOPMOST || (p->flags & SWP_NOZORDER)) {
            const HWND after = aboveDesktop(p->hwnd);
            if (after == p->hwnd) {
                p->flags |= SWP_NOZORDER; // already there
            } else {
                p->hwndInsertAfter = after;
                p->flags &= ~SWP_NOZORDER;
            }
        }
    } else if (m->message == WM_MOUSEACTIVATE) {
        *result = MA_NOACTIVATE;
        return true;
    }
    return QQuickView::nativeEvent(type, message, result);
}
