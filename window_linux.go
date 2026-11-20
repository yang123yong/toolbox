//go:build linux

package main

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>

// on_window_draw_clear: 在每次 GTK 顶层窗口绘制前，用 Cairo 把整张画布清为完全透明。
// 这是透明无边框窗口消除旧帧 GPU 残影叠加的核心机制。
static gboolean on_window_draw_clear(GtkWidget *widget, cairo_t *cr, gpointer user_data) {
    cairo_save(cr);
    cairo_set_source_rgba(cr, 0.0, 0.0, 0.0, 0.0);
    cairo_set_operator(cr, CAIRO_OPERATOR_SOURCE);
    cairo_paint(cr);
    cairo_restore(cr);
    return FALSE; // 返回 FALSE：允许子组件与 WebKit 继续在干净透明底板上绘制
}

// attach_draw_signal_once: 遍历所有顶层 GTK 窗口，对尚未挂载 draw 信号的窗口：
//   1. 开启 app-paintable（允许应用自行绘制，禁用 GTK 主题默认背景填充）
//   2. 连接 draw 信号回调以在每帧前清空画布
//   3. 触发一次队列重绘确保立即生效
// 若当前无顶层窗口（Wails 初始化早于 GTK 窗口创建），返回 TRUE 继续在下次 idle 重试。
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
        gtk_widget_queue_draw(win);
    }
    g_list_free(list);
    // 若本次没有找到任何顶层窗口（Wails 还未完成 GTK 初始化），
    // 返回 G_SOURCE_CONTINUE 让 GLib 在下一个 idle 周期再次重试，直到成功为止。
    return found ? G_SOURCE_REMOVE : G_SOURCE_CONTINUE;
}

// queue_draw_idle: 只触发重绘，不重复挂载信号（用于拖拽结束后强制刷新）
static gboolean queue_draw_idle(gpointer user_data) {
    GList *list = gtk_window_list_toplevels();
    for (GList *l = list; l != NULL; l = l->next) {
        GtkWidget *win = GTK_WIDGET(l->data);
        if (GTK_IS_WINDOW(win)) {
            gtk_widget_queue_draw(win);
        }
    }
    g_list_free(list);
    return G_SOURCE_REMOVE;
}

static inline void SetupLinuxPetTransparencyC(void) {
    // 使用带重试语义的 idle 回调：若窗口尚未就绪则自动重试，直到成功挂载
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
