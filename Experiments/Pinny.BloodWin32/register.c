#define WIN32_LEAN_AND_MEAN
#include <windows.h>

// Use the SDK's WNDCLASSEXW layout and callback type. Blood owns the
// callback, window creation, controls and message loop.
ATOM pinny_register_note_class(HINSTANCE instance, const WCHAR *name, WNDPROC proc)
{
    WNDCLASSEXW window_class = {
        .cbSize = sizeof(window_class),
        .lpfnWndProc = proc,
        .cbClsExtra = sizeof(LONG_PTR),
        .hInstance = instance,
        .hCursor = LoadCursorW(NULL, MAKEINTRESOURCEW(32512)),
        .hbrBackground = (HBRUSH)(COLOR_WINDOW + 1),
        .lpszClassName = name,
    };
    return RegisterClassExW(&window_class);
}
