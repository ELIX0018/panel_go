package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	psnet "github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

// ===== WIN32 API DECLARATIONS =====

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shcore   = syscall.NewLazyDLL("shcore.dll")
	gdiplus  = syscall.NewLazyDLL("gdiplus.dll")

	pRegisterClassExW     = user32.NewProc("RegisterClassExW")
	pCreateWindowExW      = user32.NewProc("CreateWindowExW")
	pDefWindowProcW       = user32.NewProc("DefWindowProcW")
	pGetMessageW          = user32.NewProc("GetMessageW")
	pTranslateMessage     = user32.NewProc("TranslateMessage")
	pDispatchMessageW     = user32.NewProc("DispatchMessageW")
	pPostQuitMessage      = user32.NewProc("PostQuitMessage")
	pShowWindow           = user32.NewProc("ShowWindow")
	pUpdateWindow         = user32.NewProc("UpdateWindow")
	pSetWindowPos         = user32.NewProc("SetWindowPos")
	pGetCursorPos         = user32.NewProc("GetCursorPos")
	pSetTimer             = user32.NewProc("SetTimer")
	pKillTimer            = user32.NewProc("KillTimer")
	pMoveWindow           = user32.NewProc("MoveWindow")
	pSetCapture           = user32.NewProc("SetCapture")
	pReleaseCapture       = user32.NewProc("ReleaseCapture")
	pLoadCursorW          = user32.NewProc("LoadCursorW")
	pGetSystemMetrics     = user32.NewProc("GetSystemMetrics")
	pSetForegroundWindow  = user32.NewProc("SetForegroundWindow")
	pDestroyWindow        = user32.NewProc("DestroyWindow")
	pGetKeyState          = user32.NewProc("GetKeyState")
	pOpenClipboard        = user32.NewProc("OpenClipboard")
	pCloseClipboard       = user32.NewProc("CloseClipboard")
	pGetClipboardData     = user32.NewProc("GetClipboardData")
	pEmptyClipboard       = user32.NewProc("EmptyClipboard")
	pSetClipboardData     = user32.NewProc("SetClipboardData")
	pUpdateLayeredWindow  = user32.NewProc("UpdateLayeredWindow")
	pIsWindowVisible      = user32.NewProc("IsWindowVisible")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pGetDC              = user32.NewProc("GetDC")
	pReleaseDC          = user32.NewProc("ReleaseDC")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	pGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	pGlobalSize       = kernel32.NewProc("GlobalSize")

	pSetProcessDpiAwareness = shcore.NewProc("SetProcessDpiAwareness")

	pGdiplusStartup              = gdiplus.NewProc("GdiplusStartup")
	pGdiplusShutdown             = gdiplus.NewProc("GdiplusShutdown")
	pGdipCreateFromHDC           = gdiplus.NewProc("GdipCreateFromHDC")
	pGdipDeleteGraphics          = gdiplus.NewProc("GdipDeleteGraphics")
	pGdipSetSmoothingMode        = gdiplus.NewProc("GdipSetSmoothingMode")
	pGdipSetTextRenderingHint    = gdiplus.NewProc("GdipSetTextRenderingHint")
	pGdipCreateFontFamilyFromName = gdiplus.NewProc("GdipCreateFontFamilyFromName")
	pGdipDeleteFontFamily        = gdiplus.NewProc("GdipDeleteFontFamily")
	pGdipCreateFont              = gdiplus.NewProc("GdipCreateFont")
	pGdipDeleteFont              = gdiplus.NewProc("GdipDeleteFont")
	pGdipCreateSolidFill         = gdiplus.NewProc("GdipCreateSolidFill")
	pGdipDeleteBrush             = gdiplus.NewProc("GdipDeleteBrush")
	pGdipSetSolidFillColor       = gdiplus.NewProc("GdipSetSolidFillColor")
	pGdipCreateStringFormat      = gdiplus.NewProc("GdipCreateStringFormat")
	pGdipDeleteStringFormat      = gdiplus.NewProc("GdipDeleteStringFormat")
	pGdipDrawString              = gdiplus.NewProc("GdipDrawString")
	pGdipMeasureString           = gdiplus.NewProc("GdipMeasureString")
	pGdipCreatePath              = gdiplus.NewProc("GdipCreatePath")
	pGdipDeletePath              = gdiplus.NewProc("GdipDeletePath")
	pGdipAddPathArc              = gdiplus.NewProc("GdipAddPathArc")
	pGdipClosePathFigure         = gdiplus.NewProc("GdipClosePathFigure")
	pGdipFillPath                = gdiplus.NewProc("GdipFillPath")
	pGdipFillRectangleI          = gdiplus.NewProc("GdipFillRectangleI")
	pGdipDrawLineI               = gdiplus.NewProc("GdipDrawLineI")
	pGdipCreatePen1              = gdiplus.NewProc("GdipCreatePen1")
	pGdipDeletePen               = gdiplus.NewProc("GdipDeletePen")
	pGdipAddPathLine             = gdiplus.NewProc("GdipAddPathLine")
	pGdipStartPathFigure        = gdiplus.NewProc("GdipStartPathFigure")
)

// ===== CONSTANTS =====

const (
	wsEXLayered    = 0x00080000
	wsEXToolWindow = 0x00000080
	wsEXTopmost    = 0x00000008
	wsPopup        = 0x80000000
	wsVisible      = 0x10000000
	swShow         = 5
	swHide         = 0
	wmDestroy      = 0x0002
	wmPaint        = 0x000F
	wmClose        = 0x0010
	wmTimer        = 0x0113
	wmLButtonDown  = 0x0201
	wmLButtonUp    = 0x0202
	wmMouseMove    = 0x0200
	wmLButtonDblClk = 0x0203
	wmRButtonDown  = 0x0204
	wmMButtonDown  = 0x0207
	wmChar         = 0x0102
	wmKeyDown      = 0x0100
	csDblClks      = 0x0008
	idcArrow       = 32512
	smCxScreen     = 0
	smCyScreen     = 1
	timerUpdate    = 1
	timerBlink     = 2

	vkBack   = 0x08
	vkReturn = 0x0D
	vkDelete = 0x2E
	vkLeft   = 0x25
	vkUp     = 0x26
	vkRight  = 0x27
	vkDown   = 0x28
	vkHome   = 0x24
	vkEnd    = 0x23
	vkA      = 0x41
	vkC      = 0x43
	vkV      = 0x56
	vkX      = 0x58

	cfUnicodeText = 13
	gmemMoveable  = 0x0002

	ulwAlpha   = 0x00000002
	acSrcOver  = 0x00
	acSrcAlpha = 0x01
	dibRgbColors = 0
)

// ===== TYPES =====

type point struct{ X, Y int32 }
type sizeW struct{ CX, CY int32 }

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type wndClassExW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type blendFunction struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type bitmapInfo struct {
	BmiHeader bitmapInfoHeader
	BmiColors [1]uint32
}

type gdiplusStartupInput struct {
	GdiplusVersion           uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

type rectF struct{ X, Y, W, H float32 }

// ===== COLORS (GDI+ ARGB format) =====

func argb(a, r, g, b byte) uint32 {
	return uint32(a)<<24 | uint32(r)<<16 | uint32(g)<<8 | uint32(b)
}

var (
	colTitle      = argb(255, 0, 200, 255)
	colLabel      = argb(255, 160, 170, 180)
	colValue      = argb(255, 240, 240, 240)
	colGood       = argb(255, 80, 230, 80)
	colWarn       = argb(255, 255, 200, 0)
	colBad        = argb(255, 255, 80, 80)
	colBorder     = argb(255, 0, 130, 180)
	colNoteText   = argb(255, 230, 230, 210)
	colLockIcon   = argb(255, 255, 100, 100)
	colUnlockIcon = argb(255, 80, 230, 80)
	colCursor     = argb(255, 0, 220, 255)
	colGear       = argb(255, 180, 180, 190)
	colBarBg      = argb(255, 40, 40, 50)
)

// ===== APPLICATION STATE =====

type panelSettings struct {
	BgR          byte `json:"bg_r"`
	BgG          byte `json:"bg_g"`
	BgB          byte `json:"bg_b"`
	BgAlpha      byte `json:"bg_alpha"`
	CornerRadius int  `json:"corner_radius"`
	ShowCPU      bool `json:"show_cpu"`
	ShowMemory   bool `json:"show_memory"`
	ShowGPU      bool `json:"show_gpu"`
	ShowNetwork  bool `json:"show_network"`
	ShowTopProcs bool `json:"show_top_procs"`
	ShowNotes    bool `json:"show_notes"`
}

func defaultSettings() panelSettings {
	return panelSettings{
		BgR: 20, BgG: 25, BgB: 35, BgAlpha: 210,
		CornerRadius: 12,
		ShowCPU: true, ShowMemory: true, ShowGPU: true,
		ShowNetwork: true, ShowTopProcs: true, ShowNotes: true,
	}
}

type procInfo struct {
	Name  string
	MemMB float64
}

type appState struct {
	mu       sync.RWMutex
	hwnd     uintptr
	locked   bool
	dragging bool
	dragPt   point
	winX     int32
	winY     int32
	winW     int32
	winH     int32

	cpuUsage     float64
	memUsage     float64
	memTotal     uint64
	memUsed      uint64
	gpuInfo      string
	netUpSpeed   string
	netDownSpeed string
	netIP        string
	topProcs     []procInfo

	notes      string
	noteActive bool
	cursorPos  int
	selectAll  bool
	cursorShow bool

	settings   panelSettings
	configPath string

	settingsHwnd    uintptr
	settingsVisible bool
	settingsDrag    bool
	settingsDragPt  point
	settingsX       int32
	settingsY       int32

	// slider dragging
	sliderActive  int // -1 = none, 0=R, 1=G, 2=B, 3=Alpha
	sliderDragging bool
}

type config struct {
	X        int32         `json:"x"`
	Y        int32         `json:"y"`
	Notes    string        `json:"notes"`
	Locked   bool          `json:"locked"`
	Settings panelSettings `json:"settings"`
}

var app = &appState{
	winW:         300,
	winH:         460,
	notes:        "在此输入便签内容...",
	cursorShow:   true,
	settings:     defaultSettings(),
	sliderActive: -1,
}

var (
	lastNetRecv uint64
	lastNetSent uint64
	lastNetTime time.Time
)

// GDI+ resources (created once, used every frame)
var (
	gdiplusToken    uintptr
	gpFontFamily    uintptr
	gpFontFamilyMono uintptr
	gpFontTitle     uintptr
	gpFontNormal    uintptr
	gpFontSmall     uintptr
	gpFontMono      uintptr
	gpStrFormat     uintptr
	hInstance       uintptr
)

// ===== MAIN =====

func main() {
	runtime.LockOSThread()
	pSetProcessDpiAwareness.Call(2)

	exe, _ := os.Executable()
	app.configPath = filepath.Join(filepath.Dir(exe), "panel_config.json")
	loadConfig()

	initGDIPlus()
	defer shutdownGDIPlus()

	hInstance, _, _ = pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, uintptr(idcArrow))

	className := syscall.StringToUTF16Ptr("DesktopPanelClass")
	wc := wndClassExW{
		Size:      uint32(unsafe.Sizeof(wndClassExW{})),
		Style:     csDblClks,
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  hInstance,
		Cursor:    cursor,
		ClassName: className,
	}
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	// Register settings window class
	settingsClassName := syscall.StringToUTF16Ptr("SettingsPanelClass")
	wc2 := wndClassExW{
		Size:      uint32(unsafe.Sizeof(wndClassExW{})),
		Style:     0,
		WndProc:   syscall.NewCallback(settingsWndProc),
		Instance:  hInstance,
		Cursor:    cursor,
		ClassName: settingsClassName,
	}
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc2)))

	screenW, _, _ := pGetSystemMetrics.Call(smCxScreen)
	screenH, _, _ := pGetSystemMetrics.Call(smCyScreen)

	if app.winX == 0 && app.winY == 0 {
		app.winX = int32(screenW) - app.winW - 30
		app.winY = int32(screenH)/2 - app.winH/2
	}

	app.winH = calculateWindowHeight(&app.settings)

	hwnd, _, _ := pCreateWindowExW.Call(
		wsEXLayered|wsEXToolWindow|wsEXTopmost,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("DesktopPanel"))),
		wsPopup|wsVisible,
		uintptr(app.winX), uintptr(app.winY),
		uintptr(app.winW), uintptr(app.winH),
		0, 0, hInstance, 0,
	)
	app.hwnd = hwnd

	pShowWindow.Call(hwnd, swShow)
	pUpdateWindow.Call(hwnd)
	pSetTimer.Call(hwnd, timerUpdate, 2000, 0)
	pSetTimer.Call(hwnd, timerBlink, 500, 0)

	go safeUpdateSystemInfo()
	renderFrame()

	var m msg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if r == 0 || r == ^uintptr(0) {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// ===== GDI+ INITIALIZATION =====

func initGDIPlus() {
	input := gdiplusStartupInput{GdiplusVersion: 1}
	pGdiplusStartup.Call(
		uintptr(unsafe.Pointer(&gdiplusToken)),
		uintptr(unsafe.Pointer(&input)),
		0,
	)

	yaHei := syscall.StringToUTF16Ptr("Microsoft YaHei UI")
	pGdipCreateFontFamilyFromName.Call(uintptr(unsafe.Pointer(yaHei)), 0, uintptr(unsafe.Pointer(&gpFontFamily)))

	consolas := syscall.StringToUTF16Ptr("Consolas")
	pGdipCreateFontFamilyFromName.Call(uintptr(unsafe.Pointer(consolas)), 0, uintptr(unsafe.Pointer(&gpFontFamilyMono)))

	pGdipCreateFont.Call(gpFontFamily, fb(16), 1, 2, uintptr(unsafe.Pointer(&gpFontTitle)))
	pGdipCreateFont.Call(gpFontFamily, fb(14), 0, 2, uintptr(unsafe.Pointer(&gpFontNormal)))
	pGdipCreateFont.Call(gpFontFamily, fb(13), 0, 2, uintptr(unsafe.Pointer(&gpFontSmall)))
	pGdipCreateFont.Call(gpFontFamilyMono, fb(13), 0, 2, uintptr(unsafe.Pointer(&gpFontMono)))

	pGdipCreateStringFormat.Call(0, 0, uintptr(unsafe.Pointer(&gpStrFormat)))
}

func shutdownGDIPlus() {
	pGdipDeleteStringFormat.Call(gpStrFormat)
	pGdipDeleteFont.Call(gpFontTitle)
	pGdipDeleteFont.Call(gpFontNormal)
	pGdipDeleteFont.Call(gpFontSmall)
	pGdipDeleteFont.Call(gpFontMono)
	pGdipDeleteFontFamily.Call(gpFontFamily)
	pGdipDeleteFontFamily.Call(gpFontFamilyMono)
	pGdiplusShutdown.Call(gdiplusToken)
}

func fb(f float32) uintptr {
	return uintptr(math.Float32bits(f))
}

// ===== BITMAP CREATION =====

func createARGBBitmap(w, h int32) (uintptr, uintptr) {
	screenDC, _, _ := pGetDC.Call(0)
	memDC, _, _ := pCreateCompatibleDC.Call(screenDC)
	pReleaseDC.Call(0, screenDC)

	bi := bitmapInfo{
		BmiHeader: bitmapInfoHeader{
			BiSize:     uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			BiWidth:    w,
			BiHeight:   -h,
			BiPlanes:   1,
			BiBitCount: 32,
		},
	}

	var bits uintptr
	hBitmap, _, _ := pCreateDIBSection.Call(
		memDC,
		uintptr(unsafe.Pointer(&bi)),
		dibRgbColors,
		uintptr(unsafe.Pointer(&bits)),
		0, 0,
	)
	pSelectObject.Call(memDC, hBitmap)
	return memDC, hBitmap
}

// ===== MAIN WINDOW RENDERING =====

func renderFrame() {
	app.mu.RLock()
	w := app.winW
	h := app.winH
	winX := app.winX
	winY := app.winY
	app.mu.RUnlock()

	memDC, hBitmap := createARGBBitmap(w, h)
	defer pDeleteDC.Call(memDC)
	defer pDeleteObject.Call(hBitmap)

	var graphics uintptr
	pGdipCreateFromHDC.Call(memDC, uintptr(unsafe.Pointer(&graphics)))
	defer pGdipDeleteGraphics.Call(graphics)

	pGdipSetSmoothingMode.Call(graphics, 4)
	pGdipSetTextRenderingHint.Call(graphics, 5)

	app.mu.RLock()
	settings := app.settings
	app.mu.RUnlock()

	bgColor := argb(settings.BgAlpha, settings.BgR, settings.BgG, settings.BgB)
	drawRoundedBackground(graphics, w, h, bgColor, settings.CornerRadius)
	drawMainContent(graphics, w, h)

	ptSrc := point{X: 0, Y: 0}
	ptWin := point{X: winX, Y: winY}
	sz := sizeW{CX: w, CY: h}
	bf := blendFunction{
		BlendOp:             acSrcOver,
		SourceConstantAlpha: 255,
		AlphaFormat:         acSrcAlpha,
	}

	pUpdateLayeredWindow.Call(
		app.hwnd, 0,
		uintptr(unsafe.Pointer(&ptWin)),
		uintptr(unsafe.Pointer(&sz)),
		memDC,
		uintptr(unsafe.Pointer(&ptSrc)),
		0,
		uintptr(unsafe.Pointer(&bf)),
		ulwAlpha,
	)
}

func drawRoundedBackground(graphics uintptr, w, h int32, color uint32, radius int) {
	var path uintptr
	pGdipCreatePath.Call(0, uintptr(unsafe.Pointer(&path)))
	defer pGdipDeletePath.Call(path)

	r := float32(radius)
	rw := float32(w)
	rh := float32(h)
	d := r * 2

	pGdipAddPathArc.Call(path, fb(0), fb(0), fb(d), fb(d), fb(180), fb(90))
	pGdipAddPathArc.Call(path, fb(rw-d), fb(0), fb(d), fb(d), fb(270), fb(90))
	pGdipAddPathArc.Call(path, fb(rw-d), fb(rh-d), fb(d), fb(d), fb(0), fb(90))
	pGdipAddPathArc.Call(path, fb(0), fb(rh-d), fb(d), fb(d), fb(90), fb(90))
	pGdipClosePathFigure.Call(path)

	var brush uintptr
	pGdipCreateSolidFill.Call(uintptr(color), uintptr(unsafe.Pointer(&brush)))
	defer pGdipDeleteBrush.Call(brush)

	pGdipFillPath.Call(graphics, brush, path)
}

func drawMainContent(graphics uintptr, w, h int32) {
	app.mu.RLock()
	locked := app.locked
	cpuUsage := app.cpuUsage
	memUsage := app.memUsage
	memTotal := app.memTotal
	memUsed := app.memUsed
	gpuInfo := app.gpuInfo
	netUp := app.netUpSpeed
	netDown := app.netDownSpeed
	netIP := app.netIP
	procs := make([]procInfo, len(app.topProcs))
	copy(procs, app.topProcs)
	notes := app.notes
	noteActive := app.noteActive
	cursorPos := app.cursorPos
	cursorShow := app.cursorShow
	selectAll := app.selectAll
	settings := app.settings
	app.mu.RUnlock()

	y := float32(12)
	x := float32(14)

	// Gear icon (top-right)
	drawGPStr(graphics, gpFontNormal, float32(w-30), 10, colGear, "⚙")

	// Lock status
	if locked {
		drawGPStr(graphics, gpFontTitle, x, y, colLockIcon, "● 已锁定 (双击解锁)")
	} else {
		drawGPStr(graphics, gpFontTitle, x, y, colUnlockIcon, "● 已解锁 (右键锁定)")
	}
	y += 26
	drawGPLine(graphics, x, y, float32(w)-x*2, colBorder)
	y += 12

	// System section header
	if settings.ShowCPU || settings.ShowMemory || settings.ShowGPU || settings.ShowNetwork {
		drawGPStr(graphics, gpFontTitle, x, y, colTitle, "▪ 系统状态")
		y += 24
	}

	if settings.ShowCPU {
		cc := usageColor(cpuUsage)
		drawGPStr(graphics, gpFontNormal, x, y, colLabel, "CPU")
		drawGPStr(graphics, gpFontNormal, x+48, y, cc, fmt.Sprintf("%.1f%%", cpuUsage))
		drawGPBar(graphics, x+110, y+4, 160, 12, cpuUsage, cc)
		y += 24
	}

	if settings.ShowMemory {
		mc := usageColor(memUsage)
		drawGPStr(graphics, gpFontNormal, x, y, colLabel, "内存")
		drawGPStr(graphics, gpFontNormal, x+48, y, mc, fmt.Sprintf("%.1f%%  %s/%s", memUsage, fmtBytes(memUsed), fmtBytes(memTotal)))
		y += 24
	}

	if settings.ShowGPU {
		drawGPStr(graphics, gpFontNormal, x, y, colLabel, "GPU")
		info := gpuInfo
		if info == "" {
			info = "..."
		}
		drawGPStr(graphics, gpFontNormal, x+48, y, colValue, info)
		y += 24
	}

	if settings.ShowNetwork {
		drawGPStr(graphics, gpFontNormal, x, y, colLabel, "网络")
		up := netUp
		down := netDown
		if up == "" {
			up = "0B/s"
		}
		if down == "" {
			down = "0B/s"
		}
		drawGPStr(graphics, gpFontNormal, x+48, y, colValue, fmt.Sprintf("↑%s  ↓%s", up, down))
		y += 24
		drawGPStr(graphics, gpFontNormal, x, y, colLabel, "IP")
		ip := netIP
		if ip == "" {
			ip = "..."
		}
		drawGPStr(graphics, gpFontNormal, x+48, y, colValue, ip)
		y += 28
	}

	if settings.ShowCPU || settings.ShowMemory || settings.ShowGPU || settings.ShowNetwork {
		drawGPLine(graphics, x, y, float32(w)-x*2, colBorder)
		y += 12
	}

	if settings.ShowTopProcs {
		drawGPStr(graphics, gpFontTitle, x, y, colTitle, "▪ 内存占用 TOP3")
		y += 24

		medals := []string{"①", "②", "③"}
		colors := []uint32{colBad, colWarn, colValue}
		for i := 0; i < 3; i++ {
			if i < len(procs) {
				name := procs[i].Name
				rn := []rune(name)
				if len(rn) > 15 {
					name = string(rn[:15]) + ".."
				}
				drawGPStr(graphics, gpFontMono, x, y, colors[i], fmt.Sprintf("%s %-17s %6.0fMB", medals[i], name, procs[i].MemMB))
			} else {
				drawGPStr(graphics, gpFontMono, x, y, colLabel, fmt.Sprintf("%s ---", medals[i]))
			}
			y += 20
		}
		y += 10
		drawGPLine(graphics, x, y, float32(w)-x*2, colBorder)
		y += 12
	}

	if settings.ShowNotes {
		drawGPStr(graphics, gpFontTitle, x, y, colTitle, "▪ 便签")
		if noteActive && !locked {
			drawGPStr(graphics, gpFontTitle, x+56, y, colBorder, "[编辑中]")
		}
		y += 24

		lines := strings.Split(notes, "\n")
		charIdx := 0

		for lineIdx, line := range lines {
			if y > float32(h)-12 {
				break
			}
			lineRunes := []rune(line)

			textColor := colNoteText
			if selectAll && noteActive {
				textColor = colTitle
			}

			displayLine := line
			if displayLine == "" {
				displayLine = " "
			}
			drawGPStr(graphics, gpFontSmall, x+4, y, textColor, displayLine)

			if noteActive && !locked && cursorShow && !selectAll {
				lineStartIdx := charIdx
				lineEndIdx := charIdx + len(lineRunes)
				if cursorPos >= lineStartIdx && cursorPos <= lineEndIdx {
					colInLine := cursorPos - lineStartIdx
					cursorX := x + 4 + measureGPStr(graphics, gpFontSmall, string(lineRunes[:colInLine]))
					drawGPLine(graphics, cursorX, y, 0, colCursor)
					drawGPLineV(graphics, cursorX, y, y+17, colCursor)
				}
			}

			charIdx += len(lineRunes)
			if lineIdx < len(lines)-1 {
				charIdx++
			}
			y += 19
		}
	}
}

// ===== GDI+ DRAWING HELPERS =====

func drawGPStr(graphics uintptr, font uintptr, x, y float32, color uint32, s string) {
	if s == "" {
		return
	}
	u := syscall.StringToUTF16(s)

	var brush uintptr
	pGdipCreateSolidFill.Call(uintptr(color), uintptr(unsafe.Pointer(&brush)))
	defer pGdipDeleteBrush.Call(brush)

	layout := rectF{X: x, Y: y, W: 1000, H: 100}
	pGdipDrawString.Call(
		graphics,
		uintptr(unsafe.Pointer(&u[0])),
		uintptr(len(u)-1),
		font,
		uintptr(unsafe.Pointer(&layout)),
		gpStrFormat,
		brush,
	)
}

func measureGPStr(graphics uintptr, font uintptr, s string) float32 {
	if s == "" {
		return 0
	}
	u := syscall.StringToUTF16(s)
	layout := rectF{X: 0, Y: 0, W: 10000, H: 1000}
	var bounding rectF
	pGdipMeasureString.Call(
		graphics,
		uintptr(unsafe.Pointer(&u[0])),
		uintptr(len(u)-1),
		font,
		uintptr(unsafe.Pointer(&layout)),
		gpStrFormat,
		uintptr(unsafe.Pointer(&bounding)),
		0, 0,
	)
	return bounding.W
}

func drawGPLine(graphics uintptr, x, y, width float32, color uint32) {
	var pen uintptr
	pGdipCreatePen1.Call(uintptr(color), fb(1.0), 2, uintptr(unsafe.Pointer(&pen)))
	defer pGdipDeletePen.Call(pen)
	pGdipDrawLineI.Call(graphics, pen, uintptr(int32(x)), uintptr(int32(y)), uintptr(int32(x+width)), uintptr(int32(y)))
}

func drawGPLineV(graphics uintptr, x, y1, y2 float32, color uint32) {
	var pen uintptr
	pGdipCreatePen1.Call(uintptr(color), fb(2.0), 2, uintptr(unsafe.Pointer(&pen)))
	defer pGdipDeletePen.Call(pen)
	pGdipDrawLineI.Call(graphics, pen, uintptr(int32(x)), uintptr(int32(y1)), uintptr(int32(x)), uintptr(int32(y2)))
}

func drawGPBar(graphics uintptr, x, y, w, h float32, pct float64, color uint32) {
	var bgBrush uintptr
	pGdipCreateSolidFill.Call(uintptr(colBarBg), uintptr(unsafe.Pointer(&bgBrush)))
	pGdipFillRectangleI.Call(graphics, bgBrush, uintptr(int32(x)), uintptr(int32(y)), uintptr(int32(w)), uintptr(int32(h)))
	pGdipDeleteBrush.Call(bgBrush)

	fw := int32(float64(w) * pct / 100.0)
	if fw > 0 {
		var fgBrush uintptr
		pGdipCreateSolidFill.Call(uintptr(color), uintptr(unsafe.Pointer(&fgBrush)))
		pGdipFillRectangleI.Call(graphics, fgBrush, uintptr(int32(x)), uintptr(int32(y)), uintptr(fw), uintptr(int32(h)))
		pGdipDeleteBrush.Call(fgBrush)
	}
}

// ===== SETTINGS WINDOW =====

const (
	settingsW = 260
	settingsH = 440
)

type presetColor struct {
	Name string
	R, G, B byte
}

var presetColors = []presetColor{
	{"深蓝黑", 20, 25, 35},
	{"纯黑", 10, 10, 12},
	{"深灰", 40, 42, 48},
	{"暗青", 15, 30, 32},
	{"暗紫", 28, 18, 38},
	{"暗红", 35, 15, 18},
	{"深绿", 15, 32, 22},
	{"藏青", 18, 22, 42},
}

// Layout constants for settings window (must match renderSettingsFrame)
const (
	sLayoutX          = 16
	sLayoutTitleH     = 40   // title area height
	sLayoutColorLabel = 22   // "背景颜色" label height
	sLayoutColorGridH = 80   // 2 rows * 36px + padding
	sLayoutAlphaLabel = 24   // "透明度" label
	sLayoutAlphaSliderH = 30 // slider + gap
	sLayoutSepH       = 16   // separator + gap
	sLayoutToggleLabel = 26  // "模块显示" label
	sLayoutToggleH    = 28   // each toggle row height
)

func settingsToggleStartY() int32 {
	return int32(sLayoutX + sLayoutTitleH + sLayoutColorLabel + sLayoutColorGridH +
		sLayoutAlphaLabel + sLayoutAlphaSliderH + sLayoutSepH + sLayoutToggleLabel)
}

func showSettingsWindow() {
	if app.settingsHwnd != 0 {
		if app.settingsVisible {
			pShowWindow.Call(app.settingsHwnd, swHide)
			app.settingsVisible = false
		} else {
			app.settingsX = app.winX - settingsW - 10
			app.settingsY = app.winY
			pShowWindow.Call(app.settingsHwnd, swShow)
			app.settingsVisible = true
			renderSettingsFrame()
		}
		return
	}

	app.settingsX = app.winX - settingsW - 10
	app.settingsY = app.winY

	settingsClassName := syscall.StringToUTF16Ptr("SettingsPanelClass")
	hwnd, _, _ := pCreateWindowExW.Call(
		wsEXLayered|wsEXToolWindow|wsEXTopmost,
		uintptr(unsafe.Pointer(settingsClassName)),
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("Settings"))),
		wsPopup|wsVisible,
		uintptr(app.settingsX), uintptr(app.settingsY),
		settingsW, settingsH,
		0, 0, hInstance, 0,
	)
	app.settingsHwnd = hwnd
	app.settingsVisible = true
	pShowWindow.Call(hwnd, swShow)
	renderSettingsFrame()
}

func renderSettingsFrame() {
	if app.settingsHwnd == 0 {
		return
	}

	w := int32(settingsW)
	h := int32(settingsH)

	memDC, hBitmap := createARGBBitmap(w, h)
	defer pDeleteDC.Call(memDC)
	defer pDeleteObject.Call(hBitmap)

	var graphics uintptr
	pGdipCreateFromHDC.Call(memDC, uintptr(unsafe.Pointer(&graphics)))
	defer pGdipDeleteGraphics.Call(graphics)

	pGdipSetSmoothingMode.Call(graphics, 4)
	pGdipSetTextRenderingHint.Call(graphics, 5)

	bgColor := argb(240, 25, 28, 38)
	drawRoundedBackground(graphics, w, h, bgColor, 12)

	app.mu.RLock()
	settings := app.settings
	app.mu.RUnlock()

	x := float32(sLayoutX)
	y := float32(sLayoutX)

	// Title
	drawGPStr(graphics, gpFontTitle, x, y, colTitle, "⚙ 设置")
	y += float32(sLayoutTitleH)

	// Background color section
	drawGPStr(graphics, gpFontNormal, x, y, colLabel, "背景颜色")
	y += float32(sLayoutColorLabel)

	// Preset color grid: 4 columns x 2 rows
	blockSize := float32(28)
	gap := float32(8)
	for i, pc := range presetColors {
		col := i % 4
		row := i / 4
		bx := x + float32(col)*(blockSize+gap)
		by := y + float32(row)*(blockSize+gap)

		// Draw color block
		var brush uintptr
		pGdipCreateSolidFill.Call(uintptr(argb(255, pc.R, pc.G, pc.B)), uintptr(unsafe.Pointer(&brush)))
		pGdipFillRectangleI.Call(graphics, brush, uintptr(int32(bx)), uintptr(int32(by)), uintptr(int32(blockSize)), uintptr(int32(blockSize)))
		pGdipDeleteBrush.Call(brush)

		// Highlight selected
		if pc.R == settings.BgR && pc.G == settings.BgG && pc.B == settings.BgB {
			var pen uintptr
			pGdipCreatePen1.Call(uintptr(colTitle), fb(2.0), 2, uintptr(unsafe.Pointer(&pen)))
			// Draw border around selected
			pGdipDrawLineI.Call(graphics, pen, uintptr(int32(bx)), uintptr(int32(by)), uintptr(int32(bx+blockSize)), uintptr(int32(by)))
			pGdipDrawLineI.Call(graphics, pen, uintptr(int32(bx+blockSize)), uintptr(int32(by)), uintptr(int32(bx+blockSize)), uintptr(int32(by+blockSize)))
			pGdipDrawLineI.Call(graphics, pen, uintptr(int32(bx+blockSize)), uintptr(int32(by+blockSize)), uintptr(int32(bx)), uintptr(int32(by+blockSize)))
			pGdipDrawLineI.Call(graphics, pen, uintptr(int32(bx)), uintptr(int32(by+blockSize)), uintptr(int32(bx)), uintptr(int32(by)))
			pGdipDeletePen.Call(pen)
		}
	}
	y += float32(sLayoutColorGridH)

	// Transparency slider
	drawGPStr(graphics, gpFontNormal, x, y, colLabel, "透明度")
	y += float32(sLayoutAlphaLabel)
	sliderX := x
	sliderW := float32(180)
	drawSettingsSlider(graphics, sliderX, y, sliderW, settings.BgAlpha)
	drawGPStr(graphics, gpFontSmall, sliderX+sliderW+8, y-2, colValue, fmt.Sprintf("%d", settings.BgAlpha))
	y += float32(sLayoutAlphaSliderH)

	// Separator
	drawGPLine(graphics, x, y, float32(w)-x*2, colBorder)
	y += float32(sLayoutSepH)

	// Module toggles
	drawGPStr(graphics, gpFontNormal, x, y, colLabel, "模块显示")
	y += float32(sLayoutToggleLabel)

	type toggle struct {
		label string
		on    bool
	}
	toggles := []toggle{
		{"CPU", settings.ShowCPU},
		{"内存", settings.ShowMemory},
		{"GPU", settings.ShowGPU},
		{"网络", settings.ShowNetwork},
		{"进程 TOP3", settings.ShowTopProcs},
		{"便签", settings.ShowNotes},
	}

	for _, t := range toggles {
		checkColor := colLabel
		checkText := "□"
		if t.on {
			checkColor = colGood
			checkText = "■"
		}
		drawGPStr(graphics, gpFontNormal, x+2, y, checkColor, checkText)
		drawGPStr(graphics, gpFontNormal, x+24, y, colValue, t.label)
		y += float32(sLayoutToggleH)
	}

	ptSrc := point{X: 0, Y: 0}
	ptWin := point{X: app.settingsX, Y: app.settingsY}
	sz := sizeW{CX: w, CY: h}
	bf := blendFunction{
		BlendOp:             acSrcOver,
		SourceConstantAlpha: 255,
		AlphaFormat:         acSrcAlpha,
	}

	pUpdateLayeredWindow.Call(
		app.settingsHwnd, 0,
		uintptr(unsafe.Pointer(&ptWin)),
		uintptr(unsafe.Pointer(&sz)),
		memDC,
		uintptr(unsafe.Pointer(&ptSrc)),
		0,
		uintptr(unsafe.Pointer(&bf)),
		ulwAlpha,
	)
}

func drawSettingsSlider(graphics uintptr, x, y, w float32, value byte) {
	var bgBrush uintptr
	pGdipCreateSolidFill.Call(uintptr(argb(180, 50, 50, 60)), uintptr(unsafe.Pointer(&bgBrush)))
	pGdipFillRectangleI.Call(graphics, bgBrush, uintptr(int32(x)), uintptr(int32(y)), uintptr(int32(w)), 10)
	pGdipDeleteBrush.Call(bgBrush)

	fillW := int32(float32(value) / 255.0 * w)
	if fillW > 0 {
		var fillBrush uintptr
		pGdipCreateSolidFill.Call(uintptr(colTitle), uintptr(unsafe.Pointer(&fillBrush)))
		pGdipFillRectangleI.Call(graphics, fillBrush, uintptr(int32(x)), uintptr(int32(y)), uintptr(fillW), 10)
		pGdipDeleteBrush.Call(fillBrush)
	}

	thumbX := int32(x) + fillW - 5
	if thumbX < int32(x) {
		thumbX = int32(x)
	}
	var thumbBrush uintptr
	pGdipCreateSolidFill.Call(uintptr(argb(255, 255, 255, 255)), uintptr(unsafe.Pointer(&thumbBrush)))
	pGdipFillRectangleI.Call(graphics, thumbBrush, uintptr(thumbX), uintptr(int32(y)-2), 10, 14)
	pGdipDeleteBrush.Call(thumbBrush)
}

// ===== SETTINGS WINDOW PROC =====

func settingsWndProc(hwnd uintptr, umsg uint32, wParam, lParam uintptr) uintptr {
	switch umsg {
	case wmLButtonDown:
		x := int32(lParam & 0xFFFF)
		y := int32((lParam >> 16) & 0xFFFF)
		handleSettingsClick(x, y)
		return 0

	case wmMouseMove:
		if app.sliderDragging {
			x := int32(lParam & 0xFFFF)
			handleSettingsSliderDrag(x)
			return 0
		}
		if app.settingsDrag {
			var pt point
			pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
			dx := pt.X - app.settingsDragPt.X
			dy := pt.Y - app.settingsDragPt.Y
			app.settingsX += dx
			app.settingsY += dy
			app.settingsDragPt = pt
			renderSettingsFrame()
			return 0
		}
		return 0

	case wmLButtonUp:
		if app.sliderDragging {
			app.sliderDragging = false
			app.sliderActive = -1
			pReleaseCapture.Call()
			saveConfig()
			return 0
		}
		if app.settingsDrag {
			app.settingsDrag = false
			pReleaseCapture.Call()
			return 0
		}
		return 0

	case wmClose:
		pShowWindow.Call(hwnd, swHide)
		app.settingsVisible = false
		return 0
	}

	ret, _, _ := pDefWindowProcW.Call(hwnd, uintptr(umsg), wParam, lParam)
	return ret
}

func handleSettingsClick(x, y int32) {
	// Title bar drag area (top 40px)
	if y < int32(sLayoutX+sLayoutTitleH) {
		app.settingsDrag = true
		pGetCursorPos.Call(uintptr(unsafe.Pointer(&app.settingsDragPt)))
		pSetCapture.Call(app.settingsHwnd)
		return
	}

	baseX := int32(sLayoutX)

	// Color grid hit test: starts at y = sLayoutX + sLayoutTitleH + sLayoutColorLabel
	colorGridY := int32(sLayoutX + sLayoutTitleH + sLayoutColorLabel)
	colorGridEndY := colorGridY + int32(sLayoutColorGridH)
	blockSize := int32(28)
	gap := int32(8)

	if y >= colorGridY && y < colorGridEndY && x >= baseX {
		col := int(x-baseX) / int(blockSize+gap)
		row := int(y-colorGridY) / int(blockSize+gap)
		idx := row*4 + col
		if col < 4 && idx >= 0 && idx < len(presetColors) {
			// Verify click is within the block (not in the gap)
			colOffset := int(x-baseX) % int(blockSize+gap)
			rowOffset := int(y-colorGridY) % int(blockSize+gap)
			if colOffset <= int(blockSize) && rowOffset <= int(blockSize) {
				app.mu.Lock()
				app.settings.BgR = presetColors[idx].R
				app.settings.BgG = presetColors[idx].G
				app.settings.BgB = presetColors[idx].B
				app.mu.Unlock()
				saveConfig()
				renderSettingsFrame()
				renderFrame()
				return
			}
		}
	}

	// Alpha slider hit test
	alphaSliderY := int32(sLayoutX + sLayoutTitleH + sLayoutColorLabel + sLayoutColorGridH + sLayoutAlphaLabel)
	sliderW := int32(180)
	if y >= alphaSliderY-2 && y <= alphaSliderY+14 && x >= baseX && x <= baseX+sliderW {
		app.sliderActive = 0
		app.sliderDragging = true
		pSetCapture.Call(app.settingsHwnd)
		val := byte(clampInt(int(float32(x-baseX)/float32(sliderW)*255), 0, 255))
		app.mu.Lock()
		app.settings.BgAlpha = val
		app.mu.Unlock()
		renderSettingsFrame()
		renderFrame()
		return
	}

	// Toggle checkboxes
	toggleStartY := settingsToggleStartY()
	toggleEndY := toggleStartY + int32(6*sLayoutToggleH)
	if y >= toggleStartY && y < toggleEndY && x >= baseX && x <= baseX+200 {
		idx := int(y-toggleStartY) / sLayoutToggleH
		if idx >= 0 && idx < 6 {
			app.mu.Lock()
			switch idx {
			case 0:
				app.settings.ShowCPU = !app.settings.ShowCPU
			case 1:
				app.settings.ShowMemory = !app.settings.ShowMemory
			case 2:
				app.settings.ShowGPU = !app.settings.ShowGPU
			case 3:
				app.settings.ShowNetwork = !app.settings.ShowNetwork
			case 4:
				app.settings.ShowTopProcs = !app.settings.ShowTopProcs
			case 5:
				app.settings.ShowNotes = !app.settings.ShowNotes
			}
			recalcHeight()
			app.mu.Unlock()
			saveConfig()
			renderSettingsFrame()
			renderFrame()
			pMoveWindow.Call(app.hwnd, uintptr(app.winX), uintptr(app.winY), uintptr(app.winW), uintptr(app.winH), 1)
		}
	}
}

func handleSettingsSliderDrag(x int32) {
	sliderXStart := int32(sLayoutX)
	sliderW := int32(180)

	relX := x - sliderXStart
	val := byte(clampInt(int(float32(relX)/float32(sliderW)*255), 0, 255))

	app.mu.Lock()
	app.settings.BgAlpha = val
	app.mu.Unlock()

	renderSettingsFrame()
	renderFrame()
}

func clampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// ===== MAIN WINDOW PROC =====

func wndProc(hwnd uintptr, umsg uint32, wParam, lParam uintptr) uintptr {
	switch umsg {
	case wmTimer:
		switch wParam {
		case timerUpdate:
			go safeUpdateSystemInfo()
			renderFrame()
		case timerBlink:
			app.mu.Lock()
			if app.noteActive {
				app.cursorShow = !app.cursorShow
			}
			app.mu.Unlock()
			renderFrame()
		}
		return 0

	case wmLButtonDown:
		x := int32(lParam & 0xFFFF)
		y := int32((lParam >> 16) & 0xFFFF)

		// Gear icon hit area (top-right corner)
		if x >= app.winW-35 && x <= app.winW-5 && y >= 5 && y <= 30 {
			showSettingsWindow()
			return 0
		}

		app.mu.RLock()
		locked := app.locked
		app.mu.RUnlock()
		if locked {
			return 0
		}

		// Notes area click
		notesStartY := calculateNotesStartY()
		if app.settings.ShowNotes && y > notesStartY && y < app.winH-5 {
			app.mu.Lock()
			app.noteActive = true
			app.cursorPos = len([]rune(app.notes))
			app.cursorShow = true
			app.selectAll = false
			app.mu.Unlock()
			pSetForegroundWindow.Call(hwnd)
			renderFrame()
			return 0
		}

		app.mu.Lock()
		app.noteActive = false
		app.dragging = true
		app.mu.Unlock()

		var pt point
		pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
		app.dragPt = pt
		pSetCapture.Call(hwnd)
		return 0

	case wmMouseMove:
		if app.dragging {
			var pt point
			pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
			dx := pt.X - app.dragPt.X
			dy := pt.Y - app.dragPt.Y
			app.winX += dx
			app.winY += dy
			app.dragPt = pt
			pMoveWindow.Call(hwnd, uintptr(app.winX), uintptr(app.winY), uintptr(app.winW), uintptr(app.winH), 1)
			renderFrame()
		}
		return 0

	case wmLButtonUp:
		if app.dragging {
			app.dragging = false
			pReleaseCapture.Call()
			saveConfig()
		}
		return 0

	case wmLButtonDblClk:
		app.mu.Lock()
		if app.locked {
			app.locked = false
		}
		app.mu.Unlock()
		saveConfig()
		renderFrame()
		return 0

	case wmRButtonDown:
		app.mu.Lock()
		if !app.locked {
			app.locked = true
			app.noteActive = false
		}
		app.mu.Unlock()
		saveConfig()
		renderFrame()
		return 0

	case wmKeyDown:
		app.mu.RLock()
		active := app.noteActive && !app.locked
		app.mu.RUnlock()
		if !active {
			return 0
		}

		app.mu.Lock()
		runes := []rune(app.notes)
		ctrl := ctrlDown()

		switch wParam {
		case vkBack:
			if app.selectAll {
				app.notes = ""
				app.cursorPos = 0
				app.selectAll = false
			} else if app.cursorPos > 0 {
				runes = append(runes[:app.cursorPos-1], runes[app.cursorPos:]...)
				app.cursorPos--
				app.notes = string(runes)
			}
		case vkDelete:
			if app.selectAll {
				app.notes = ""
				app.cursorPos = 0
				app.selectAll = false
			} else if app.cursorPos < len(runes) {
				runes = append(runes[:app.cursorPos], runes[app.cursorPos+1:]...)
				app.notes = string(runes)
			}
		case vkReturn:
			if app.selectAll {
				app.notes = "\n"
				app.cursorPos = 1
				app.selectAll = false
			} else {
				runes = append(runes[:app.cursorPos], append([]rune{'\n'}, runes[app.cursorPos:]...)...)
				app.cursorPos++
				app.notes = string(runes)
			}
		case vkLeft:
			app.selectAll = false
			if ctrl {
				app.cursorPos = wordLeft(runes, app.cursorPos)
			} else if app.cursorPos > 0 {
				app.cursorPos--
			}
		case vkRight:
			app.selectAll = false
			if ctrl {
				app.cursorPos = wordRight(runes, app.cursorPos)
			} else if app.cursorPos < len(runes) {
				app.cursorPos++
			}
		case vkUp:
			app.selectAll = false
			app.cursorPos = lineUp(runes, app.cursorPos)
		case vkDown:
			app.selectAll = false
			app.cursorPos = lineDown(runes, app.cursorPos)
		case vkHome:
			app.selectAll = false
			if ctrl {
				app.cursorPos = 0
			} else {
				app.cursorPos = lineStart(runes, app.cursorPos)
			}
		case vkEnd:
			app.selectAll = false
			if ctrl {
				app.cursorPos = len(runes)
			} else {
				app.cursorPos = lineEnd(runes, app.cursorPos)
			}
		case vkA:
			if ctrl {
				app.selectAll = true
			}
		case vkC:
			if ctrl {
				text := app.notes
				app.mu.Unlock()
				clipboardSet(text)
				renderFrame()
				return 0
			}
		case vkX:
			if ctrl {
				text := app.notes
				app.notes = ""
				app.cursorPos = 0
				app.selectAll = false
				app.mu.Unlock()
				clipboardSet(text)
				saveConfig()
				renderFrame()
				return 0
			}
		case vkV:
			if ctrl {
				paste := clipboardGet()
				if paste != "" {
					if app.selectAll {
						app.notes = paste
						app.cursorPos = len([]rune(paste))
						app.selectAll = false
					} else {
						pr := []rune(paste)
						runes = append(runes[:app.cursorPos], append(pr, runes[app.cursorPos:]...)...)
						app.cursorPos += len(pr)
						app.notes = string(runes)
					}
				}
			}
		}
		app.cursorShow = true
		app.mu.Unlock()
		saveConfig()
		renderFrame()
		return 0

	case wmChar:
		app.mu.RLock()
		active := app.noteActive && !app.locked
		app.mu.RUnlock()
		if !active {
			return 0
		}

		ch := rune(wParam)
		if ch < 32 && ch != '\t' {
			return 0
		}
		if ctrlDown() {
			return 0
		}

		app.mu.Lock()
		if app.selectAll {
			app.notes = string([]rune{ch})
			app.cursorPos = 1
			app.selectAll = false
		} else {
			runes := []rune(app.notes)
			runes = append(runes[:app.cursorPos], append([]rune{ch}, runes[app.cursorPos:]...)...)
			app.cursorPos++
			app.notes = string(runes)
		}
		app.cursorShow = true
		app.mu.Unlock()
		saveConfig()
		renderFrame()
		return 0

	case wmClose:
		saveConfig()
		pKillTimer.Call(hwnd, timerUpdate)
		pKillTimer.Call(hwnd, timerBlink)
		if app.settingsHwnd != 0 {
			pDestroyWindow.Call(app.settingsHwnd)
		}
		pDestroyWindow.Call(hwnd)
		return 0

	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := pDefWindowProcW.Call(hwnd, uintptr(umsg), wParam, lParam)
	return ret
}

func ctrlDown() bool {
	r, _, _ := pGetKeyState.Call(0x11)
	return int16(r) < 0
}

// ===== DYNAMIC LAYOUT =====

func calculateWindowHeight(cfg *panelSettings) int32 {
	h := int32(12) // top padding
	h += 26 + 12   // lock status + separator

	hasSys := cfg.ShowCPU || cfg.ShowMemory || cfg.ShowGPU || cfg.ShowNetwork
	if hasSys {
		h += 24 // section header
	}
	if cfg.ShowCPU {
		h += 24
	}
	if cfg.ShowMemory {
		h += 24
	}
	if cfg.ShowGPU {
		h += 24
	}
	if cfg.ShowNetwork {
		h += 52 // two lines + extra spacing
	}
	if hasSys {
		h += 12 // separator
	}

	if cfg.ShowTopProcs {
		h += 24 + 3*20 + 10 + 12
	}

	if cfg.ShowNotes {
		h += 24 + 120
	}

	h += 12 // bottom padding
	return h
}

func calculateNotesStartY() int32 {
	cfg := &app.settings
	h := int32(12 + 26 + 12)

	hasSys := cfg.ShowCPU || cfg.ShowMemory || cfg.ShowGPU || cfg.ShowNetwork
	if hasSys {
		h += 24
	}
	if cfg.ShowCPU {
		h += 24
	}
	if cfg.ShowMemory {
		h += 24
	}
	if cfg.ShowGPU {
		h += 24
	}
	if cfg.ShowNetwork {
		h += 52
	}
	if hasSys {
		h += 12
	}
	if cfg.ShowTopProcs {
		h += 24 + 3*20 + 10 + 12
	}
	return h
}

func recalcHeight() {
	app.winH = calculateWindowHeight(&app.settings)
}

// ===== SYSTEM INFORMATION =====

func safeUpdateSystemInfo() {
	defer func() {
		recover()
	}()
	updateSystemInfo()
}

func updateSystemInfo() {
	cpuPct, err := cpu.Percent(time.Second, false)
	cpuVal := 0.0
	if err == nil && len(cpuPct) > 0 {
		cpuVal = cpuPct[0]
	}

	memInfo, _ := mem.VirtualMemory()
	var memPct float64
	var memTot, memUsd uint64
	if memInfo != nil {
		memPct = memInfo.UsedPercent
		memTot = memInfo.Total
		memUsd = memInfo.Used
	}

	gpuStr := getGPUInfo()
	netUp, netDown := getNetSpeed()
	ip := getLocalIP()
	procs := getTopMemProcs(3)

	app.mu.Lock()
	app.cpuUsage = cpuVal
	app.memUsage = memPct
	app.memTotal = memTot
	app.memUsed = memUsd
	app.gpuInfo = gpuStr
	app.netUpSpeed = netUp
	app.netDownSpeed = netDown
	app.netIP = ip
	app.topProcs = procs
	app.mu.Unlock()
}

func getGPUInfo() string {
	out, err := execCmd("nvidia-smi", "--query-gpu=utilization.gpu,name", "--format=csv,noheader,nounits")
	if err == nil {
		s := strings.TrimSpace(out)
		if s != "" {
			parts := strings.SplitN(s, ",", 2)
			if len(parts) == 2 {
				usage := strings.TrimSpace(parts[0])
				name := strings.TrimSpace(parts[1])
				rn := []rune(name)
				if len(rn) > 20 {
					name = string(rn[:20])
				}
				return fmt.Sprintf("%s%% %s", usage, name)
			}
		}
	}

	out, err = execCmd("wmic", "path", "win32_VideoController", "get", "name", "/value")
	if err == nil {
		for _, line := range strings.Split(out, "\n") {
			t := strings.TrimSpace(line)
			if strings.HasPrefix(t, "Name=") {
				name := strings.TrimPrefix(t, "Name=")
				name = strings.TrimSpace(name)
				rn := []rune(name)
				if len(rn) > 24 {
					name = string(rn[:24])
				}
				if name != "" {
					return name
				}
			}
		}
	}
	return "N/A"
}

func getNetSpeed() (string, string) {
	counters, err := psnet.IOCounters(false)
	if err != nil || len(counters) == 0 {
		return "0B/s", "0B/s"
	}

	now := time.Now()
	recv := counters[0].BytesRecv
	sent := counters[0].BytesSent

	if lastNetTime.IsZero() {
		lastNetRecv = recv
		lastNetSent = sent
		lastNetTime = now
		return "0B/s", "0B/s"
	}

	elapsed := now.Sub(lastNetTime).Seconds()
	if elapsed <= 0 {
		return "0B/s", "0B/s"
	}

	up := float64(sent-lastNetSent) / elapsed
	down := float64(recv-lastNetRecv) / elapsed
	lastNetRecv = recv
	lastNetSent = sent
	lastNetTime = now
	return fmtSpeed(up), fmtSpeed(down)
}

func getLocalIP() string {
	ifaces, err := psnet.Interfaces()
	if err != nil || len(ifaces) == 0 {
		return "N/A"
	}
	for _, iface := range ifaces {
		if len(iface.Addrs) == 0 {
			continue
		}
		nameLow := strings.ToLower(iface.Name)
		if strings.Contains(nameLow, "loopback") || strings.Contains(nameLow, "pseudo") {
			continue
		}
		for _, addr := range iface.Addrs {
			a := addr.Addr
			if strings.Contains(a, ":") || strings.HasPrefix(a, "127.") || strings.HasPrefix(a, "169.254.") {
				continue
			}
			ip := strings.Split(a, "/")[0]
			if ip != "" {
				return ip
			}
		}
	}
	return "N/A"
}

func getTopMemProcs(n int) []procInfo {
	plist, err := process.Processes()
	if err != nil {
		return nil
	}

	seen := make(map[string]float64)
	for _, p := range plist {
		mi, err := p.MemoryInfo()
		if err != nil || mi == nil {
			continue
		}
		name, err := p.Name()
		if err != nil || name == "" {
			continue
		}
		seen[name] += float64(mi.RSS) / (1024 * 1024)
	}

	type kv struct {
		k string
		v float64
	}
	items := make([]kv, 0, len(seen))
	for k, v := range seen {
		items = append(items, kv{k, v})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].v > items[j].v })

	result := make([]procInfo, 0, n)
	for i := 0; i < n && i < len(items); i++ {
		result = append(result, procInfo{Name: items[i].k, MemMB: items[i].v})
	}
	return result
}

// ===== HELPERS =====

func usageColor(v float64) uint32 {
	if v < 60 {
		return colGood
	}
	if v < 85 {
		return colWarn
	}
	return colBad
}

func fmtBytes(b uint64) string {
	const gb = 1024 * 1024 * 1024
	const mb = 1024 * 1024
	if b >= gb {
		return fmt.Sprintf("%.1fGB", float64(b)/float64(gb))
	}
	if b >= mb {
		return fmt.Sprintf("%.0fMB", float64(b)/float64(mb))
	}
	return fmt.Sprintf("%.0fKB", float64(b)/1024)
}

func fmtSpeed(bps float64) string {
	if bps >= 1024*1024 {
		return fmt.Sprintf("%.1fMB/s", bps/(1024*1024))
	}
	if bps >= 1024 {
		return fmt.Sprintf("%.1fKB/s", bps/1024)
	}
	return fmt.Sprintf("%.0fB/s", bps)
}

func execCmd(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// ===== CURSOR NAVIGATION =====

func lineStart(runes []rune, pos int) int {
	for i := pos - 1; i >= 0; i-- {
		if runes[i] == '\n' {
			return i + 1
		}
	}
	return 0
}

func lineEnd(runes []rune, pos int) int {
	for i := pos; i < len(runes); i++ {
		if runes[i] == '\n' {
			return i
		}
	}
	return len(runes)
}

func lineUp(runes []rune, pos int) int {
	ls := lineStart(runes, pos)
	col := pos - ls
	if ls == 0 {
		return 0
	}
	prevLineEnd := ls - 1
	prevLineStart := lineStart(runes, prevLineEnd)
	prevLen := prevLineEnd - prevLineStart
	if col > prevLen {
		col = prevLen
	}
	return prevLineStart + col
}

func lineDown(runes []rune, pos int) int {
	ls := lineStart(runes, pos)
	col := pos - ls
	le := lineEnd(runes, pos)
	if le >= len(runes) {
		return len(runes)
	}
	nextLineStart := le + 1
	nextLineEnd := lineEnd(runes, nextLineStart)
	nextLen := nextLineEnd - nextLineStart
	if col > nextLen {
		col = nextLen
	}
	return nextLineStart + col
}

func wordLeft(runes []rune, pos int) int {
	if pos <= 0 {
		return 0
	}
	i := pos - 1
	for i > 0 && (runes[i] == ' ' || runes[i] == '\n' || runes[i] == '\t') {
		i--
	}
	for i > 0 && runes[i-1] != ' ' && runes[i-1] != '\n' && runes[i-1] != '\t' {
		i--
	}
	return i
}

func wordRight(runes []rune, pos int) int {
	n := len(runes)
	if pos >= n {
		return n
	}
	i := pos
	for i < n && runes[i] != ' ' && runes[i] != '\n' && runes[i] != '\t' {
		i++
	}
	for i < n && (runes[i] == ' ' || runes[i] == '\n' || runes[i] == '\t') {
		i++
	}
	return i
}

// ===== CLIPBOARD =====

func clipboardGet() string {
	r, _, _ := pOpenClipboard.Call(0)
	if r == 0 {
		return ""
	}
	defer pCloseClipboard.Call()

	h, _, _ := pGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return ""
	}
	ptr, _, _ := pGlobalLock.Call(h)
	if ptr == 0 {
		return ""
	}
	defer pGlobalUnlock.Call(h)

	sz, _, _ := pGlobalSize.Call(h)
	if sz == 0 {
		return ""
	}

	n := int(sz) / 2
	buf := make([]uint16, n)
	for i := 0; i < n; i++ {
		ch := *(*uint16)(unsafe.Pointer(ptr + uintptr(i*2)))
		if ch == 0 {
			buf = buf[:i]
			break
		}
		buf[i] = ch
	}
	return syscall.UTF16ToString(buf)
}

func clipboardSet(s string) {
	r, _, _ := pOpenClipboard.Call(0)
	if r == 0 {
		return
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()

	u := syscall.StringToUTF16(s)
	size := len(u) * 2
	hMem, _, _ := pGlobalAlloc.Call(gmemMoveable, uintptr(size))
	if hMem == 0 {
		return
	}
	ptr, _, _ := pGlobalLock.Call(hMem)
	if ptr == 0 {
		return
	}
	for i, ch := range u {
		*(*uint16)(unsafe.Pointer(ptr + uintptr(i*2))) = ch
	}
	pGlobalUnlock.Call(hMem)
	pSetClipboardData.Call(cfUnicodeText, hMem)
}

// ===== CONFIG =====

func loadConfig() {
	data, err := os.ReadFile(app.configPath)
	if err != nil {
		return
	}
	var c config
	if json.Unmarshal(data, &c) == nil {
		if c.X != 0 || c.Y != 0 {
			app.winX = c.X
			app.winY = c.Y
		}
		if c.Notes != "" {
			app.notes = c.Notes
		}
		app.locked = c.Locked
		if c.Settings.BgAlpha > 0 || c.Settings.ShowCPU || c.Settings.ShowMemory {
			app.settings = c.Settings
		}
	}
}

func saveConfig() {
	app.mu.RLock()
	c := config{
		X:        app.winX,
		Y:        app.winY,
		Notes:    app.notes,
		Locked:   app.locked,
		Settings: app.settings,
	}
	app.mu.RUnlock()
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return
	}
	os.WriteFile(app.configPath, data, 0644)
}
