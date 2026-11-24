//go:build linux

package main

/*
#cgo pkg-config: gtk+-3.0 webkit2gtk-4.0
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>

// 递归查找 WebKitWebView 并强制将其背景色设为纯透明
static void ensure_webview_transparent(GtkWidget *widget) {
    if (widget == NULL) return;
    if (WEBKIT_IS_WEB_VIEW(widget)) {
        GdkRGBA transparent = {0.0, 0.0, 0.0, 0.0};
        webkit_web_view_set_background_color(WEBKIT_WEB_VIEW(widget), &transparent);
        return;
    }
    if (GTK_IS_CONTAINER(widget)) {
        GList *children = gtk_container_get_children(GTK_CONTAINER(widget));
        for (GList *l = children; l != NULL; l = l->next) {
            ensure_webview_transparent(GTK_WIDGET(l->data));
        }
        g_list_free(children);
    }
}

// on_window_draw_clear: 在每次 GTK 顶层窗口绘制前，用 Cairo 把整张画布清为完全透明。
// 这是透明无边框窗口消除旧帧残影叠加的核心机制。
static gboolean on_window_draw_clear(GtkWidget *widget, cairo_t *cr, gpointer user_data) {
    cairo_save(cr);
    cairo_set_source_rgba(cr, 0.0, 0.0, 0.0, 0.0);
    cairo_set_operator(cr, CAIRO_OPERATOR_SOURCE);
    cairo_paint(cr);
    cairo_restore(cr);
    return FALSE; // 返回 FALSE：允许 WebKit 继续在干净透明底板上绘制自身内容
}

// attach_draw_signal_once: 遍历所有顶层 GTK 窗口：
//   1. 开启 app-paintable（允许应用自行绘制，禁用 GTK 主题默认背景填充）
//   2. 连接 draw 信号回调以在每帧前清空画布
//   3. 确保内嵌的 WebKitWebView 自身背景为纯透明
//   4. 触发整窗重绘
static gboolean attach_draw_signal_once(gpointer user_data) {
    GList *list = gtk_window_list_toplevels();
    gboolean found = FALSE;
    for (GList *l = list; l != NULL; l = l->next) {
        GtkWidget *win = GTK_WIDGET(l->data);
        if (!GTK_IS_WINDOW(win)) continue;
        found = TRUE;
        if (!g_object_get_data(G_OBJECT(win), "pet_draw_hooked")) {
            g_object_set_data(G_OBJECT(win), "pet_draw_hooked", GINT_TO_POINTER(1));
            gtk_widget_set_app_paintable(win, TRUE);
            g_signal_connect(G_OBJECT(win), "draw", G_CALLBACK(on_window_draw_clear), NULL);
        }
        ensure_webview_transparent(win);
        GdkWindow *gdk_win = gtk_widget_get_window(win);
        if (gdk_win != NULL) {
            gdk_window_invalidate_rect(gdk_win, NULL, TRUE);
        }
        gtk_widget_queue_draw(win);
    }
    g_list_free(list);
    return found ? G_SOURCE_REMOVE : G_SOURCE_CONTINUE;
}

// queue_draw_idle: 强制整窗（含所有子控件与 WebKitWebView）失效并重绘，避免局部脏矩形残留
static gboolean queue_draw_idle(gpointer user_data) {
    GList *list = gtk_window_list_toplevels();
    for (GList *l = list; l != NULL; l = l->next) {
        GtkWidget *win = GTK_WIDGET(l->data);
        if (!GTK_IS_WINDOW(win)) continue;
        ensure_webview_transparent(win);
        GdkWindow *gdk_win = gtk_widget_get_window(win);
        if (gdk_win != NULL) {
            gdk_window_invalidate_rect(gdk_win, NULL, TRUE);
        }
        gtk_widget_queue_draw(win);
    }
    g_list_free(list);
    return G_SOURCE_REMOVE;
}

static inline void SetupLinuxPetTransparencyC(void) {
    g_idle_add(attach_draw_signal_once, NULL);
}

static inline void RequestLinuxWindowRedrawC(void) {
    g_idle_add(queue_draw_idle, NULL);
}
*/
import "C"

func setupLinuxPetTransparency() {
	C.SetupLinuxPetTransparencyC()
}

// ForceRedrawPetWindow 强制刷新 Linux GTK 桌宠窗口画布，触发底板清空
func (a *App) ForceRedrawPetWindow() bool {
	C.RequestLinuxWindowRedrawC()
	return true
}
