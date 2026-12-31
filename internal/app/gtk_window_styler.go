package app

/*
#cgo pkg-config: gtk4
#include <stdlib.h>
#include <gtk/gtk.h>

// GTK cuts the webview itself, and not the page: that takes dialogs and what the graphics
// card draws with it, whatever WebKitGTK does with a radius.
static void style_window(GtkWindow *window, GtkCssProvider *provider, const char *class_name, const char *sheet) {
	GtkWidget *content = gtk_window_get_child(window);
	GdkDisplay *display = gtk_widget_get_display(GTK_WIDGET(window));
	if (content == NULL) return;
	// Without a compositor, what is cut off would be black.
	if (!gdk_display_is_composited(display)) gtk_widget_add_css_class(GTK_WIDGET(window), "uncomposited");
	gtk_css_provider_load_from_string(provider, sheet);
	// Again for the same provider, this changes nothing.
	gtk_style_context_add_provider_for_display(display, GTK_STYLE_PROVIDER(provider), GTK_STYLE_PROVIDER_PRIORITY_APPLICATION);
	gtk_widget_add_css_class(GTK_WIDGET(window), class_name);
	gtk_widget_set_overflow(content, GTK_OVERFLOW_HIDDEN);
}
*/
import "C"

import (
	"context"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// edgedWindowClass is on the window that has an edge of ours.
const edgedWindowClass = "pegasus-edged"

// gtkWindowStyler styles windows of GTK. The zero value is ready.
type gtkWindowStyler struct {
	// provider holds the sheet of the window. Only the main thread uses it.
	provider *C.GtkCssProvider
}

// Style replaces the sheet of the window that made the call.
func (s *gtkWindowStyler) Style(ctx context.Context, sheet string) {
	window, ok := ctx.Value(application.WindowKey).(application.Window)
	if !ok {
		return
	}
	application.InvokeSync(func() { s.styleNative(window.NativeWindow(), sheet) })
}

func (s *gtkWindowStyler) styleNative(window unsafe.Pointer, sheet string) {
	// Null once the window is closed.
	if window == nil {
		return
	}
	if s.provider == nil {
		s.provider = C.gtk_css_provider_new()
	}
	className, text := C.CString(edgedWindowClass), C.CString(sheet)
	defer C.free(unsafe.Pointer(className))
	defer C.free(unsafe.Pointer(text))
	C.style_window((*C.GtkWindow)(window), s.provider, className, text)
}
