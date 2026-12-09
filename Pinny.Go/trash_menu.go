//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

const (
	wmDrawItem         = 0x002B
	wmMeasureItem      = 0x002C
	mfOwnerDraw        = 0x0100
	odtMenu            = 1
	odsSelected        = 1
	smMenuHeight       = 15
	smMenuCheckWidth   = 71
	tmtMenuFont        = 803
	spiGetHighContrast = 0x0042
	highContrastOn     = 1
	colorMenu          = 4
	colorMenuText      = 7
	colorHighlight     = 13
	colorHighlightText = 14
	trashMenuIcon      = "🗑"
	trashMenuLabel     = "Move this note to Trash"
)

type measureItem struct {
	controlType, controlID, itemID, width, height uint32
	itemData                                      uintptr
}

type drawItem struct {
	controlType, controlID, itemID, action, state uint32
	window, dc                                    uintptr
	bounds                                        rect
	itemData                                      uintptr
}

type logFont struct {
	height, width, escapement, orientation, weight int32
	italic, underline, strikeOut, charSet          byte
	outPrecision, clipPrecision, quality, pitch    byte
	faceName                                       [32]uint16
}

type highContrast struct {
	size, flags   uint32
	defaultScheme uintptr
}

var (
	getThemeSysFont      = syscall.NewLazyDLL("uxtheme.dll").NewProc("GetThemeSysFont")
	createFontIndirect   = gdi32.NewProc("CreateFontIndirectW")
	systemParametersInfo = user32.NewProc("SystemParametersInfoW")
	getSysColor          = user32.NewProc("GetSysColor")
	getSysColorBrush     = user32.NewProc("GetSysColorBrush")
	getTextColor         = gdi32.NewProc("GetTextColor")

	// MSAAMENUINFO exposes the row's label to Windows accessibility clients.
	trashMenuAccessibility = struct {
		signature, length uint32
		text              *uint16
	}{0xAA0DF00D, uint32(len(trashMenuLabel)), syscall.StringToUTF16Ptr(trashMenuLabel)}
)

func appendTrashMenuItem(menu uintptr) {
	if call(appendMenu, menu, mfOwnerDraw, trashID, uintptr(unsafe.Pointer(&trashMenuAccessibility))) == 0 {
		call(appendMenu, menu, 0, trashID, uintptr(unsafe.Pointer(wide(trashMenuIcon+" "+trashMenuLabel))))
	}
}

func createMenuFont() uintptr {
	var fontSpec logFont
	if call(getThemeSysFont, 0, tmtMenuFont, uintptr(unsafe.Pointer(&fontSpec))) != 0 {
		return 0
	}
	return call(createFontIndirect, uintptr(unsafe.Pointer(&fontSpec)))
}

func measureTrashMenuItem(hwnd uintptr, item *measureItem) bool {
	if item.controlType != odtMenu || item.itemID != trashID {
		return false
	}
	item.height = uint32(call(getSystemMetrics, smMenuHeight))
	dc := call(getDC, hwnd)
	if dc == 0 {
		return true
	}
	defer call(releaseDC, hwnd, dc)
	menuFont := createMenuFont()
	if menuFont != 0 {
		defer call(deleteObject, menuFont)
		oldFont := call(selectObject, dc, menuFont)
		defer call(selectObject, dc, oldFont)
	}

	var bounds rect
	const dtCalcRect = 0x0400
	call(drawText, dc, uintptr(unsafe.Pointer(wide(trashMenuLabel))), ^uintptr(0),
		uintptr(unsafe.Pointer(&bounds)), dtSingleLine|dtCalcRect)
	checkWidth := uint32(call(getSystemMetrics, smMenuCheckWidth))
	item.width = uint32(bounds.right) + 2*checkWidth
	item.height = max(item.height, uint32(bounds.bottom)+checkWidth/2)
	return true
}

func drawTrashMenuItem(item *drawItem) bool {
	if item.controlType != odtMenu || item.itemID != trashID {
		return false
	}

	selected := item.state&odsSelected != 0
	contrast := highContrast{size: uint32(unsafe.Sizeof(highContrast{}))}
	call(systemParametersInfo, spiGetHighContrast, uintptr(contrast.size), uintptr(unsafe.Pointer(&contrast)), 0)
	var brush uintptr
	var ink uint32
	if contrast.flags&highContrastOn != 0 {
		background, foreground := uintptr(colorMenu), uintptr(colorMenuText)
		if selected {
			background, foreground = colorHighlight, colorHighlightText
		}
		brush = call(getSysColorBrush, background)
		ink = uint32(call(getSysColor, foreground))
	} else {
		background := rgb(252, 228, 231)
		if selected {
			background = rgb(246, 194, 202)
		}
		brush = call(createBrush, uintptr(background))
		defer call(deleteObject, brush)
		ink = rgb(99, 28, 40)
	}
	call(fillRect, item.dc, uintptr(unsafe.Pointer(&item.bounds)), brush)

	menuFont := createMenuFont()
	if menuFont != 0 {
		defer call(deleteObject, menuFont)
		oldFont := call(selectObject, item.dc, menuFont)
		defer call(selectObject, item.dc, oldFont)
	}
	oldMode := call(setBkMode, item.dc, 1) // TRANSPARENT
	defer call(setBkMode, item.dc, oldMode)
	oldInk := call(getTextColor, item.dc)
	defer call(setTextColor, item.dc, oldInk)
	checkWidth := int32(call(getSystemMetrics, smMenuCheckWidth))
	iconBounds, labelBounds := item.bounds, item.bounds
	labelBounds.left += checkWidth + checkWidth/4
	iconBounds.right = labelBounds.left
	text(item.dc, trashMenuIcon, iconBounds, dtSingleLine|dtVCenter|dtCenter, ink)
	text(item.dc, trashMenuLabel, labelBounds, dtSingleLine|dtVCenter, ink)
	return true
}
