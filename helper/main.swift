// rcmd-helper watches the keyboard and moves other applications' windows.
//
// The NSGo app speaks JSON lines to it on stdin and stdout:
//
//   {"id":1,"action":"apps"}
//   {"id":1,"ok":true,"result":[...]}
//   {"event":"hold","on":true}
//
// It is the same split rcmd ships: a small privileged helper (rcmd used
// Hammerspoon) does the Accessibility work and the app draws the UI.

import AppKit
import ApplicationServices
import Carbon
import Foundation
import IOKit
import IOKit.hid
import os

// Unified logging keeps diagnostics separate from the JSON protocol on stdout.
let switchLog = Logger(subsystem: "dev.mark.rcmdnsgo", category: "switch-latency")

func unixMicroseconds() -> Int64 {
    Int64(Date().timeIntervalSince1970 * 1_000_000)
}

func elapsedMicroseconds(since start: DispatchTime) -> UInt64 {
    (DispatchTime.now().uptimeNanoseconds - start.uptimeNanoseconds) / 1_000
}

// MARK: - Output

let outLock = NSLock()

func emit(_ object: [String: Any]) {
    guard JSONSerialization.isValidJSONObject(object),
          let data = try? JSONSerialization.data(withJSONObject: object),
          let text = String(data: data, encoding: .utf8) else { return }
    outLock.lock()
    FileHandle.standardOutput.write((text + "\n").data(using: .utf8)!)
    outLock.unlock()
}

func sendEvent(_ name: String, _ extra: [String: Any] = [:]) {
    var object = extra
    object["event"] = name
    emit(object)
}

// MARK: - Permissions

func accessibilityTrusted() -> Bool { AXIsProcessTrusted() }

func inputMonitoringTrusted() -> Bool {
    if #available(macOS 10.15, *) { return CGPreflightListenEventAccess() }
    return true
}

func reportPermissions() {
    sendEvent("status", [
        "accessibility": accessibilityTrusted(),
        "inputMonitoring": inputMonitoringTrusted(),
    ])
}

func requestPermissions() {
    let options = [kAXTrustedCheckOptionPrompt.takeUnretainedValue() as String: true] as CFDictionary
    _ = AXIsProcessTrustedWithOptions(options)
    if #available(macOS 10.15, *) { _ = CGRequestListenEventAccess() }
    reportPermissions()
}

// MARK: - Keyboard

let keyboardDiagnostics = DispatchQueue(label: "dev.mark.rcmdnsgo.keyboard-diagnostics", qos: .userInitiated)

// macOS exposes whether Secure Input is enabled through Carbon. The console
// session's registry metadata may also report the owning PID, but the key
// is undocumented and can be absent even when Secure Input is enabled.
func secureInputOwnerPID() -> pid_t? {
    let root = IORegistryGetRootEntry(kIOMainPortDefault)
    guard root != IO_OBJECT_NULL else { return nil }
    defer { IOObjectRelease(root) }
    guard let sessions = IORegistryEntryCreateCFProperty(root, "IOConsoleUsers" as CFString, kCFAllocatorDefault, 0)?
        .takeRetainedValue() as? [[String: Any]] else { return nil }
    let session = sessions.first {
        $0["kCGSSessionOnConsoleKey"] as? Bool == true &&
            $0["kCGSSessionUserIDKey"] as? UInt32 == getuid()
    }
    guard let pid = session?["kCGSSessionSecureInputPID"] as? pid_t, pid > 0 else { return nil }
    return pid
}

func processName(_ pid: pid_t) -> String? {
    var buffer = [CChar](repeating: 0, count: Int(MAXPATHLEN))
    let length = proc_name(pid, &buffer, UInt32(buffer.count))
    guard length > 0 else { return nil }
    return String(validatingUTF8: buffer)
}

func logKeyboardContext(hold: UInt64, phase: String) {
    let requestedAt = DispatchTime.now()
    // Keep process and registry lookups off the event tap and stdout queues.
    keyboardDiagnostics.async {
        let delay = elapsedMicroseconds(since: requestedAt)
        let front = NSWorkspace.shared.frontmostApplication
        let frontBundle = front?.bundleIdentifier ?? "unknown"
        let frontName = front?.localizedName ?? "unknown"
        let secureBeforeLookup = IsSecureEventInputEnabled()
        let reportedPID = secureBeforeLookup ? secureInputOwnerPID() : nil
        let secureAfterLookup = IsSecureEventInputEnabled()
        let ownerPID = secureAfterLookup ? reportedPID : nil
        let owner = ownerPID.flatMap { NSRunningApplication(processIdentifier: $0) }
        let ownerBundle = owner?.bundleIdentifier ?? "unknown"
        let ownerName = owner?.localizedName ?? ownerPID.flatMap { processName($0) } ?? "unknown"
        switchLog.notice("keyboard_context hold=\(hold) phase=\(phase, privacy: .public) sampleDelayUs=\(delay) frontPID=\(front?.processIdentifier ?? 0) frontBundle=\(frontBundle, privacy: .public) frontName=\(frontName, privacy: .public) secureInputAtSample=\(secureAfterLookup) secureInputChangedDuringLookup=\(secureBeforeLookup != secureAfterLookup) ownerPID=\(ownerPID ?? 0) ownerBundle=\(ownerBundle, privacy: .public) ownerName=\(ownerName, privacy: .public)")
    }
}

var holding = false
var holdID: UInt64 = 0
var rightShift = false
var leftShift = false
var eventTap: CFMachPort?
var capturedKeys: Set<Int64> = []
var capturedKeyDowns = 0
var secureInputAtHoldBegin = false

// Keep keyboard events in order without making the tap wait for the Go
// process to drain stdout or for a large app-list response to finish writing.
let keyboardOutput = DispatchQueue(label: "dev.mark.rcmdnsgo.keyboard-output", qos: .userInitiated)

func sendKeyboardEvent(_ name: String, _ extra: [String: Any] = [:]) {
    keyboardOutput.async { sendEvent(name, extra) }
}

// The trigger key and the device-dependent bits that tell the two keys of
// a kind apart (NX_DEVICERCMDKEYMASK and the Shift pair).
let rightCommandKey: CGKeyCode = 54
let leftShiftKey: CGKeyCode = 56
let rightShiftKey: CGKeyCode = 60
let deviceRightCommand: UInt64 = 0x0000_0010
let deviceLeftShift: UInt64 = 0x0000_0002
let deviceRightShift: UInt64 = 0x0000_0004

func setHolding(_ down: Bool, source: String, eventTimestamp: UInt64? = nil) {
    if down && !holding {
        holding = true
        holdID += 1
        capturedKeyDowns = 0
        secureInputAtHoldBegin = IsSecureEventInputEnabled()
        switchLog.notice("hold_begin hold=\(holdID) source=\(source, privacy: .public)")
        if secureInputAtHoldBegin {
            logKeyboardContext(hold: holdID, phase: "begin")
        }
        sendKeyboardEvent("hold", ["on": true, "holdID": holdID])
    } else if !down && holding {
        let releasedAt = unixMicroseconds()
        let uptime = DispatchTime.now().uptimeNanoseconds
        let eventAge = eventTimestamp.flatMap { $0 > 0 && $0 <= uptime ? Int64((uptime - $0) / 1_000) : nil } ?? -1
        holding = false
        sendKeyboardEvent("hold", ["on": false, "holdID": holdID, "releasedAtUs": releasedAt])
        switchLog.notice("release hold=\(holdID) source=\(source, privacy: .public) eventAgeUs=\(eventAge) capturedKeyDowns=\(capturedKeyDowns)")
        if capturedKeyDowns == 0 {
            let tapEnabled = eventTap.map { CGEvent.tapIsEnabled(tap: $0) } ?? false
            let secureInputAtRelease = IsSecureEventInputEnabled()
            switchLog.notice("hold_no_key_down hold=\(holdID) secureInputAtBegin=\(secureInputAtHoldBegin) secureInputAtRelease=\(secureInputAtRelease) tapEnabled=\(tapEnabled)")
            logKeyboardContext(hold: holdID, phase: "release")
        }
    }
}

// rightCommandDown says whether right Command is down after this event.
//
// The Command flag alone cannot always say that: it stays set while the
// *left* Command is held, so letting go of the right one first leaves the
// flag up, the release reads as a press, and the panel stays on screen with
// both hands off the keyboard. So with a hold already on, ending it needs
// to know which Command key is still down: the event's own device bit, or
// the hardware key state. With no hold on there is nothing to end, and a
// set flag on right Command's own event is a press by definition.
func rightCommandDown(_ event: CGEvent, starting: Bool) -> Bool {
    guard event.flags.contains(.maskCommand) else { return false }
    if starting { return true }
    if event.flags.rawValue & deviceRightCommand != 0 { return true }
    return CGEventSource.keyState(.hidSystemState, key: rightCommandKey)
}

// shiftDown tells the left and the right Shift apart the same way.
func shiftDown(_ event: CGEvent, deviceBit: UInt64, key: CGKeyCode) -> Bool {
    if event.flags.rawValue & deviceBit != 0 { return true }
    guard event.flags.contains(.maskShift) else { return false }
    return CGEventSource.keyState(.hidSystemState, key: key)
}

// commandStillDown reads the hardware, for when an event cannot answer:
// the tap was just re-enabled after missing everything that happened while
// it was off.
func commandStillDown() -> Bool {
    CGEventSource.keyState(.hidSystemState, key: rightCommandKey)
}

func shortcutLetter(_ characters: String?) -> String? {
    guard let scalar = characters?.unicodeScalars.first else { return nil }
    switch scalar.value {
    case 48...57, 97...122: return String(scalar)
    case 65...90: return String(scalar).lowercased()
    default: return nil
    }
}

func asciiLayoutLetter(keyCode: UInt16, keyboardType: UInt32) -> String? {
    guard let source = TISCopyCurrentASCIICapableKeyboardLayoutInputSource()?.takeRetainedValue(),
          let layoutProperty = TISGetInputSourceProperty(source, kTISPropertyUnicodeKeyLayoutData) else { return nil }
    defer { withExtendedLifetime(source) {} }
    let data = Unmanaged<CFData>.fromOpaque(layoutProperty).takeUnretainedValue()
    guard let bytes = CFDataGetBytePtr(data) else { return nil }
    let layout = UnsafeRawPointer(bytes).assumingMemoryBound(to: UCKeyboardLayout.self)
    var deadKeyState: UInt32 = 0
    var length = 0
    var characters = [UniChar](repeating: 0, count: 8)
    let result = UCKeyTranslate(layout, keyCode, UInt16(kUCKeyActionDown), 0, keyboardType,
        OptionBits(kUCKeyTranslateNoDeadKeysMask), &deadKeyState, characters.count, &length, &characters)
    guard result == noErr else { return nil }
    return shortcutLetter(String(decoding: characters.prefix(length), as: UTF16.self))
}

func resolveShortcut(_ event: CGEvent) -> (letter: String?, outcome: String) {
    let characters = NSEvent(cgEvent: event)?.charactersIgnoringModifiers
    if let letter = shortcutLetter(characters) { return (letter, "eventCharacters") }
    let keyCode = UInt16(clamping: event.getIntegerValueField(.keyboardEventKeycode))
    let keyboardType = UInt32(clamping: event.getIntegerValueField(.keyboardEventKeyboardType))
    if let letter = asciiLayoutLetter(keyCode: keyCode, keyboardType: keyboardType) {
        return (letter, "asciiLayoutFallback")
    }
    return (nil, characters?.isEmpty == false ? "unsupportedCharacters" : "missingCharacters")
}

func eventTapCallback(proxy: CGEventTapProxy, type: CGEventType, event: CGEvent, refcon: UnsafeMutableRawPointer?) -> Unmanaged<CGEvent>? {
    switch type {
    case .tapDisabledByTimeout, .tapDisabledByUserInput:
        switchLog.notice("event_tap_disabled type=\(type.rawValue)")
        if let tap = eventTap { CGEvent.tapEnable(tap: tap, enable: true) }
        // The key may have gone up while the tap was off, and that release
        // is not coming back: catch up from the hardware now.
        setHolding(commandStillDown(), source: "tapRecovery")
        return Unmanaged.passUnretained(event)

    case .flagsChanged:
        let code = event.getIntegerValueField(.keyboardEventKeycode)
        switch code {
        case 54, 55: // right Command, left Command
            // The right key is the trigger; either key can carry the
            // release that ends a hold.
            let starting = !holding
            if code == 54 || !starting {
                setHolding(rightCommandDown(event, starting: starting), source: "flagsChanged", eventTimestamp: event.timestamp)
            }
        case 60: // right Shift
            rightShift = shiftDown(event, deviceBit: deviceRightShift, key: rightShiftKey)
        case 56: // left Shift
            leftShift = shiftDown(event, deviceBit: deviceLeftShift, key: leftShiftKey)
        default:
            break
        }
        return Unmanaged.passUnretained(event)

    case .keyDown:
        let code = event.getIntegerValueField(.keyboardEventKeycode)
        let repeatKey = event.getIntegerValueField(.keyboardEventAutorepeat) != 0
        if repeatKey && capturedKeys.contains(code) { return nil }
        if !repeatKey { capturedKeys.remove(code) }

        // A key can reach the tap without its preceding modifier event.
        // Recover from right-side evidence carried by the chord itself.
        let rightCommand = event.flags.contains(.maskCommand) &&
            (event.flags.rawValue & deviceRightCommand != 0 || (!holding && commandStillDown()))
        guard holding || rightCommand else { return Unmanaged.passUnretained(event) }
        if code == 53 { // Escape
            guard holding else { return Unmanaged.passUnretained(event) }
            capturedKeys.insert(code)
            capturedKeyDowns += 1
            sendKeyboardEvent("esc")
            return nil
        }
        // The trigger owns the keyboard for the whole hold. Start it from
        // the chord when its modifier event was missed, so the rest of the
        // hold is consumed too.
        if !holding {
            setHolding(true, source: "keyDownRecovery")
        }
        // Consume every key, not only the ones that name an app: a key the
        // switcher does not use, such as Command+W or Command+R, must not
        // reach the app underneath and close a tab or reload a page.
        capturedKeys.insert(code)
        capturedKeyDowns += 1
        let shortcut = resolveShortcut(event)
        switchLog.notice("shortcut_key hold=\(holdID) outcome=\(shortcut.outcome, privacy: .public)")
        guard let ch = shortcut.letter else { return nil }
        var shift = ""
        if rightShift { shift = "right" } else if leftShift { shift = "left" }
        sendKeyboardEvent("letter", [
            "letter": ch,
            "holdID": holdID,
            "option": event.flags.contains(.maskAlternate),
            "shift": shift,
        ])
        return nil

    case .keyUp:
        let code = event.getIntegerValueField(.keyboardEventKeycode)
        if capturedKeys.remove(code) != nil { return nil }
        return Unmanaged.passUnretained(event)

    default:
        return Unmanaged.passUnretained(event)
    }
}

func makeTap() -> CFMachPort? {
    let mask = (1 << CGEventType.keyDown.rawValue)
        | (1 << CGEventType.keyUp.rawValue)
        | (1 << CGEventType.flagsChanged.rawValue)
        | (1 << CGEventType.tapDisabledByTimeout.rawValue)
        | (1 << CGEventType.tapDisabledByUserInput.rawValue)
    return CGEvent.tapCreate(
        tap: .cgSessionEventTap,
        place: .headInsertEventTap,
        options: .defaultTap,
        eventsOfInterest: CGEventMask(mask),
        callback: eventTapCallback,
        userInfo: nil
    )
}

// startTapThread installs the tap on a run loop of its own.
//
// Not the main one: the app's requests run there, and listing apps calls
// into other processes over Accessibility — a busy or hung app can hold
// that for seconds. A tap that waits behind them gets disabled by the
// system for not answering in time, and a release that arrives in the gap
// is lost for good, which left the panel up long after the key was let go.
func startTapThread(completion: @escaping (Bool) -> Void) {
    let thread = Thread {
        guard let tap = makeTap() else {
            DispatchQueue.main.async { completion(false) }
            return
        }
        eventTap = tap
        let source = CFMachPortCreateRunLoopSource(kCFAllocatorDefault, tap, 0)
        CFRunLoopAddSource(CFRunLoopGetCurrent(), source, .commonModes)

        // A watchdog, because something can always swallow the release:
        // the tap being off, secure input, or the other Command key masking
        // the flag. Whatever happens, the panel does not stay on screen
        // once no Command key is down.
        let watchdog = CFRunLoopTimerCreateWithHandler(
            kCFAllocatorDefault,
            CFAbsoluteTimeGetCurrent() + 0.2, 0.2, 0, 0
        ) { _ in
            if holding && !CGEventSource.flagsState(.hidSystemState).contains(.maskCommand) {
                setHolding(false, source: "watchdog")
            }
        }
        if let watchdog {
            CFRunLoopAddTimer(CFRunLoopGetCurrent(), watchdog, .commonModes)
        }

        CGEvent.tapEnable(tap: tap, enable: true)
        DispatchQueue.main.async { completion(true) }
        CFRunLoopRun()
    }
    thread.name = "rcmd keyboard"
    thread.start()
}

func keepTryingTap() {
    startTapThread { installed in
        reportPermissions()
        if !installed {
            DispatchQueue.main.asyncAfter(deadline: .now() + 2) { keepTryingTap() }
        }
    }
}

// MARK: - Key capture

// Key capture reads HID input values directly instead of translating
// through CGEvent keycodes, so the app gets the same usage codes hidutil
// and the remap payload speak: 0x04..0xE7 on the keyboard page (0x07).
var captureManager: IOHIDManager?
var captureDown: Set<Int> = []

func keyCaptureValueCallback(context: UnsafeMutableRawPointer?, result: IOReturn, sender: UnsafeMutableRawPointer?, value: IOHIDValue) {
    let element = IOHIDValueGetElement(value)
    let usagePage = Int(IOHIDElementGetUsagePage(element))
    let usage = Int(IOHIDElementGetUsage(element))
    guard usagePage == Int(kHIDPage_KeyboardOrKeypad), usage >= 0x04, usage <= 0xE7 else { return }
    let down = IOHIDValueGetIntegerValue(value) != 0
    if down {
        // Only count the transition to down: typematic repeat delivers the
        // same value again while the key stays held.
        if !captureDown.contains(usage) {
            captureDown.insert(usage)
            sendEvent("keyCapture", ["usagePage": usagePage, "usage": usage])
        }
    } else {
        captureDown.remove(usage)
    }
}

func startKeyCapture() -> Bool {
    stopKeyCapture()
    let manager = IOHIDManagerCreate(kCFAllocatorDefault, IOOptionBits(kIOHIDOptionsTypeNone))
    let matches: [[String: Any]] = [
        [kIOHIDDeviceUsagePageKey as String: Int(kHIDPage_GenericDesktop),
         kIOHIDDeviceUsageKey as String: Int(kHIDUsage_GD_Keyboard)],
        [kIOHIDDeviceUsagePageKey as String: Int(kHIDPage_GenericDesktop),
         kIOHIDDeviceUsageKey as String: Int(kHIDUsage_GD_Keypad)],
    ]
    IOHIDManagerSetDeviceMatchingMultiple(manager, matches as CFArray)
    IOHIDManagerRegisterInputValueCallback(manager, keyCaptureValueCallback, nil)
    IOHIDManagerScheduleWithRunLoop(manager, CFRunLoopGetMain(), CFRunLoopMode.commonModes.rawValue)
    let status = IOHIDManagerOpen(manager, IOOptionBits(kIOHIDOptionsTypeNone))
    guard status == kIOReturnSuccess else {
        IOHIDManagerUnscheduleFromRunLoop(manager, CFRunLoopGetMain(), CFRunLoopMode.commonModes.rawValue)
        return false
    }
    captureManager = manager
    captureDown.removeAll()
    return true
}

func stopKeyCapture() {
    if let manager = captureManager {
        IOHIDManagerUnscheduleFromRunLoop(manager, CFRunLoopGetMain(), CFRunLoopMode.commonModes.rawValue)
        IOHIDManagerClose(manager, IOOptionBits(kIOHIDOptionsTypeNone))
        captureManager = nil
    }
    captureDown.removeAll()
}

// MARK: - Applications and windows

// Refreshes the timeout before each AX call so the whole lookup shares a budget.
func canQueryAX(_ element: AXUIElement, before deadline: DispatchTime?) -> Bool {
    guard let deadline else { return true }
    let now = DispatchTime.now().uptimeNanoseconds
    guard now < deadline.uptimeNanoseconds else { return false }
    let remaining = Float(deadline.uptimeNanoseconds - now) / 1_000_000_000
    return AXUIElementSetMessagingTimeout(element, remaining) == .success
}

func windows(of pid: pid_t, requestID: UInt64?, deadline: DispatchTime?) -> [AXUIElement]? {
    let app = AXUIElementCreateApplication(pid)
    var value: CFTypeRef?
    let start = DispatchTime.now()
    guard canQueryAX(app, before: deadline) else { return nil }
    let status = AXUIElementCopyAttributeValue(app, kAXWindowsAttribute as CFString, &value)
    let windows = value as? [AXUIElement] ?? []
    if let requestID {
        switchLog.notice("ax_windows req=\(requestID) pid=\(pid) count=\(windows.count) axStatus=\(status.rawValue) durationUs=\(elapsedMicroseconds(since: start))")
    }
    return status == .success ? windows : nil
}

func windowTitle(_ window: AXUIElement) -> String {
    var value: CFTypeRef?
    guard AXUIElementCopyAttributeValue(window, kAXTitleAttribute as CFString, &value) == .success else { return "" }
    return value as? String ?? ""
}

func runningApp(bundle: String) -> NSRunningApplication? {
    NSRunningApplication.runningApplications(withBundleIdentifier: bundle).first
}

// realWindows are the app's ordinary windows, leaving out the tiny
// helper dialogs many apps keep around (a 36x22 AXSystemDialog and the
// like): those are not windows the user would want to switch to, and
// counting them made an app report two windows when it had one.
func realWindows(of pid: pid_t, requestID: UInt64? = nil, deadline: DispatchTime? = nil, firstOnly: Bool = false) -> [AXUIElement]? {
    guard let windows = windows(of: pid, requestID: requestID, deadline: deadline) else { return nil }
    let start = DispatchTime.now()
    var filtered: [AXUIElement] = []
    var complete = true
    for window in windows {
        let (subroleValue, subroleStatus) = attribute(window, kAXSubroleAttribute, deadline: deadline)
        if deadline != nil && subroleStatus == .cannotComplete {
            complete = false
            break
        }
        let subrole = subroleValue as? String ?? ""
        if subrole == "AXDialog" || subrole == "AXSystemDialog" { continue }
        let (sizeValue, sizeStatus) = attribute(window, kAXSizeAttribute, deadline: deadline)
        if deadline != nil && sizeStatus == .cannotComplete {
            complete = false
            break
        }
        let size = windowSize(sizeValue)
        if size.width >= 200 && size.height >= 120 {
            filtered.append(window)
            if firstOnly { break }
        }
    }
    if let requestID {
        switchLog.notice("ax_filter req=\(requestID) count=\(filtered.count) complete=\(complete) durationUs=\(elapsedMicroseconds(since: start))")
    }
    return complete ? filtered : nil
}

func attribute(_ element: AXUIElement, _ name: String, deadline: DispatchTime?) -> (CFTypeRef?, AXError) {
    guard canQueryAX(element, before: deadline) else { return (nil, .cannotComplete) }
    var value: CFTypeRef?
    let status = AXUIElementCopyAttributeValue(element, name as CFString, &value)
    return (status == .success ? value : nil, status)
}

func windowSize(_ value: CFTypeRef?) -> CGSize {
    guard let value, CFGetTypeID(value) == AXValueGetTypeID() else {
        return .zero
    }
    var size = CGSize.zero
    AXValueGetValue(value as! AXValue, .cgSize, &size)
    return size
}

func iconBase64(_ image: NSImage) -> String? {
    let side = 64
    guard let rep = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: side, pixelsHigh: side,
                                     bitsPerSample: 8, samplesPerPixel: 4, hasAlpha: true, isPlanar: false,
                                     colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0) else { return nil }
    NSGraphicsContext.saveGraphicsState()
    NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: rep)
    image.draw(in: NSRect(x: 0, y: 0, width: side, height: side))
    NSGraphicsContext.restoreGraphicsState()
    guard let data = rep.representation(using: .png, properties: [:]) else { return nil }
    return data.base64EncodedString()
}

// iconCache keeps an app's encoded icon by bundle id: encoding a 64 pt
// PNG per app per listing cost more than everything else in it, and an
// app's icon does not change while it runs.
var iconCache: [String: String] = [:]

struct RunningAppSnapshot: Sendable {
    let bundle: String
    let pid: pid_t
    let name: String
    let active: Bool
    let icon: String?

    func response(windows: Int? = nil) -> [String: Any] {
        var entry: [String: Any] = ["bundleID": bundle, "pid": pid, "name": name, "active": active]
        entry["icon"] = icon
        entry["windows"] = windows
        if windows != nil { entry["windowsKnown"] = true }
        return entry
    }
}

// AppKit metadata and the icon cache are accessed on the main queue.
func listApps(icons: Bool) -> [RunningAppSnapshot] {
    var result: [RunningAppSnapshot] = []
    for app in NSWorkspace.shared.runningApplications {
        guard app.activationPolicy == .regular, let bundle = app.bundleIdentifier else { continue }
        var encodedIcon: String?
        if icons {
            if let cached = iconCache[bundle] {
                encodedIcon = cached
            } else if let icon = app.icon, let encoded = iconBase64(icon) {
                iconCache[bundle] = encoded
                encodedIcon = encoded
            }
        }
        result.append(RunningAppSnapshot(bundle: bundle, pid: app.processIdentifier,
            name: app.localizedName ?? bundle, active: app.isActive, icon: encodedIcon))
    }
    return result
}

let windowCountQueue = DispatchQueue(label: "dev.mark.rcmdnsgo.window-counts", qos: .utility)

func replyWithWindowCounts(_ apps: [RunningAppSnapshot], requestID: UInt64, holdID: UInt64) {
    let enqueuedAt = DispatchTime.now()
    windowCountQueue.async {
        let start = DispatchTime.now()
        switchLog.notice("counts_begin req=\(requestID) hold=\(holdID) countQueueUs=\(elapsedMicroseconds(since: enqueuedAt))")
        let result = apps.map { app in
            let startedApp = DispatchTime.now()
            let deadline = startedApp + .milliseconds(200)
            let count = realWindows(of: app.pid, deadline: deadline)?.count
            let elapsed = elapsedMicroseconds(since: startedApp)
            if elapsed >= 50_000 {
                switchLog.notice("apps_slow_ax req=\(requestID) bundle=\(app.bundle, privacy: .public) pid=\(app.pid) durationUs=\(elapsed)")
            }
            // A partially scanned result must not replace a complete count.
            return app.response(windows: count)
        }
        switchLog.notice("counts_done req=\(requestID) hold=\(holdID) count=\(result.count) durationUs=\(elapsedMicroseconds(since: start))")
        if requestID != 0 { emit(["id": requestID, "ok": true, "result": result]) }
    }
}

// activate brings bundle to the front.
//
// NSRunningApplication.activate(options:) no longer does that on recent
// macOS: it returns true while the front app stays where it was. Going
// through LaunchServices does raise the app, and opening an app that
// already runs activates it rather than starting a second instance.
struct ActivationTrace {
    let requestID: UInt64
    let holdID: UInt64
    let bundle: String
    let releasedAt: Int64
    let startedAt: DispatchTime

    func logFrontmost(_ outcome: String) {
        let releaseToFront = releasedAt == 0 ? -1 : unixMicroseconds() - releasedAt
        switchLog.notice("frontmost req=\(requestID) hold=\(holdID) bundle=\(bundle, privacy: .public) outcome=\(outcome, privacy: .public) sinceHandlerUs=\(elapsedMicroseconds(since: startedAt)) releaseToObservedUs=\(releaseToFront)")
    }
}

// AppKit can deliver the open callback before the process becomes frontmost.
// Keep one observation for the latest activation so rapid switches stay bounded.
var pendingFrontmost: ActivationTrace?

func observeFrontmost(_ trace: ActivationTrace, wasFrontmost: Bool) {
    pendingFrontmost?.logFrontmost("superseded")
    pendingFrontmost = nil
    if NSWorkspace.shared.frontmostApplication?.bundleIdentifier == trace.bundle {
        trace.logFrontmost(wasFrontmost ? "alreadyFrontmost" : "frontmostBeforeOpen")
        return
    }
    pendingFrontmost = trace
    DispatchQueue.main.asyncAfter(deadline: .now() + 10) {
        guard pendingFrontmost?.requestID == trace.requestID else { return }
        pendingFrontmost = nil
        trace.logFrontmost("timeout")
    }
}

func activate(_ trace: ActivationTrace) {
    let bundle = trace.bundle
    let wasFrontmost = NSWorkspace.shared.frontmostApplication?.bundleIdentifier == bundle
    if let app = runningApp(bundle: bundle), let url = app.bundleURL {
        switchLog.notice("activation_target req=\(trace.requestID) pid=\(app.processIdentifier) running=true")
        raiseStandardWindow(of: app, requestID: trace.requestID)
        openWithTrace(at: url, trace: trace, wasFrontmost: wasFrontmost)
        return
    }
    guard let url = NSWorkspace.shared.urlForApplication(withBundleIdentifier: bundle) else {
        switchLog.error("activation_target_missing req=\(trace.requestID) bundle=\(bundle, privacy: .public)")
        return
    }
    switchLog.notice("activation_target req=\(trace.requestID) running=false")
    openWithTrace(at: url, trace: trace, wasFrontmost: wasFrontmost)
}

func openWithTrace(at url: URL, trace: ActivationTrace, wasFrontmost: Bool) {
    observeFrontmost(trace, wasFrontmost: wasFrontmost)
    let submittedAt = DispatchTime.now()
    switchLog.notice("open_submit req=\(trace.requestID) sinceHandlerUs=\(elapsedMicroseconds(since: trace.startedAt))")
    openApp(at: url) { app, error in
        let elapsed = elapsedMicroseconds(since: submittedAt)
        if let failure = error as NSError? {
            switchLog.error("open_complete req=\(trace.requestID) durationUs=\(elapsed) errorDomain=\(failure.domain, privacy: .public) errorCode=\(failure.code)")
        } else {
            switchLog.notice("open_complete req=\(trace.requestID) durationUs=\(elapsed) pid=\(app?.processIdentifier ?? 0)")
        }
    }
}

func openApp(at url: URL, completion: (@Sendable (NSRunningApplication?, Error?) -> Void)? = nil) {
    let configuration = NSWorkspace.OpenConfiguration()
    configuration.activates = true
    configuration.createsNewApplicationInstance = false
    NSWorkspace.shared.openApplication(at: url, configuration: configuration, completionHandler: completion)
}

func raiseStandardWindow(of app: NSRunningApplication, requestID: UInt64) {
    let deadline = DispatchTime.now() + .milliseconds(75)
    guard let window = realWindows(of: app.processIdentifier, requestID: requestID, deadline: deadline, firstOnly: true)?.first,
          canQueryAX(window, before: deadline) else {
        switchLog.notice("ax_raise_skipped req=\(requestID) budgetExhausted=\(DispatchTime.now() >= deadline)")
        return
    }
    let start = DispatchTime.now()
    let status = AXUIElementPerformAction(window, kAXRaiseAction as CFString)
    switchLog.notice("ax_raise req=\(requestID) axStatus=\(status.rawValue) durationUs=\(elapsedMicroseconds(since: start))")
}

func focusWindow(bundle: String, index: Int) {
    guard let app = runningApp(bundle: bundle) else { return }
    guard let list = realWindows(of: app.processIdentifier), !list.isEmpty else { return }
    let window = list[min(max(index, 0), list.count - 1)]
    AXUIElementPerformAction(window, kAXRaiseAction as CFString)
    openApp(at: app.bundleURL ?? URL(fileURLWithPath: "/"))
}

func setMinimized(_ window: AXUIElement, _ value: Bool) {
    AXUIElementSetAttributeValue(window, kAXMinimizedAttribute as CFString, value as CFBoolean)
}

func minimize(bundle: String, all: Bool) {
    guard let app = runningApp(bundle: bundle) else { return }
    guard let list = realWindows(of: app.processIdentifier) else { return }
    for (i, window) in list.enumerated() {
        if !all && i == 0 { continue }
        setMinimized(window, true)
    }
}

func hide(bundle: String) {
    runningApp(bundle: bundle)?.hide()
}

func hideOthers() {
    let front = NSWorkspace.shared.frontmostApplication?.processIdentifier
    for app in NSWorkspace.shared.runningApplications where app.activationPolicy == .regular {
        if app.processIdentifier != front { app.hide() }
    }
}

func frontmost() -> [String: Any] {
    guard let app = NSWorkspace.shared.frontmostApplication else { return [:] }
    return [
        "bundleID": app.bundleIdentifier ?? "",
        "name": app.localizedName ?? "",
        "pid": Int(app.processIdentifier),
        "active": true,
    ]
}

// MARK: - Requests

func handle(_ request: [String: Any], receivedAt: DispatchTime) {
    let id = request["id"]
    let requestID = id as? UInt64 ?? 0
    let action = request["action"] as? String ?? ""
    let payload = request["payload"] as? [String: Any] ?? [:]
    let bundle = payload["bundle"] as? String ?? ""
    let holdID = payload["holdID"] as? UInt64 ?? 0

    var result: Any = NSNull()
    var ok = true
    var failure = ""

    switch action {
    case "savedAppIcons":
        var icons: [String: String] = [:]
        for bundle in payload["bundles"] as? [String] ?? [] {
            if let cached = iconCache[bundle] {
                icons[bundle] = cached
            } else if let url = NSWorkspace.shared.urlForApplication(withBundleIdentifier: bundle),
                      let encoded = iconBase64(NSWorkspace.shared.icon(forFile: url.path)) {
                iconCache[bundle] = encoded
                icons[bundle] = encoded
            }
        }
        result = icons
    case "apps":
        let icons = payload["icons"] as? Bool ?? true
        let counts = payload["counts"] as? Bool ?? true
        let start = DispatchTime.now()
        switchLog.notice("apps_begin req=\(requestID) hold=\(holdID) icons=\(icons) counts=\(counts) helperQueueUs=\(elapsedMicroseconds(since: receivedAt))")
        let apps = listApps(icons: icons)
        switchLog.notice("apps_done req=\(requestID) hold=\(holdID) count=\(apps.count) durationUs=\(elapsedMicroseconds(since: start))")
        if counts {
            replyWithWindowCounts(apps, requestID: requestID, holdID: holdID)
            return
        }
        result = apps.map { $0.response() }
    case "activate":
        let trace = ActivationTrace(requestID: requestID, holdID: holdID, bundle: bundle,
            releasedAt: payload["releasedAtUs"] as? Int64 ?? 0, startedAt: .now())
        let elapsed = trace.releasedAt == 0 ? -1 : unixMicroseconds() - trace.releasedAt
        let releaseToGo = payload["releaseToGoUs"] as? Int64 ?? -1
        let goQueue = payload["goQueueUs"] as? Int64 ?? -1
        let goBeforeRequest = payload["goBeforeRequestUs"] as? Int64 ?? -1
        switchLog.notice("activate_begin req=\(requestID) hold=\(holdID) bundle=\(bundle, privacy: .public) releaseToHandlerUs=\(elapsed) releaseToGoUs=\(releaseToGo) goQueueUs=\(goQueue) goBeforeRequestUs=\(goBeforeRequest) helperQueueUs=\(elapsedMicroseconds(since: receivedAt))")
        activate(trace)
    case "focusWindow":
        focusWindow(bundle: bundle, index: payload["index"] as? Int ?? 0)
    case "minimizeOthers":
        minimize(bundle: bundle, all: false)
    case "minimizeAll":
        minimize(bundle: bundle, all: true)
    case "hide":
        hide(bundle: bundle)
    case "hideOthers":
        hideOthers()
    case "frontmost":
        result = frontmost()
    case "shortcutDiagnostic":
        let stage = payload["stage"] as? String ?? "unknown"
        let outcome = payload["outcome"] as? String ?? "unknown"
        switchLog.notice("shortcut_go hold=\(holdID) stage=\(stage, privacy: .public) outcome=\(outcome, privacy: .public)")
    case "permissions":
        result = ["accessibility": accessibilityTrusted(), "inputMonitoring": inputMonitoringTrusted()]
    case "requestPermissions":
        requestPermissions()
    case "keyCaptureStart":
        if startKeyCapture() {
            result = ["active": true]
        } else {
            ok = false
            failure = "could not open HID keyboard devices (Input Monitoring needed)"
        }
    case "keyCaptureStop":
        stopKeyCapture()
        result = ["active": false]
    default:
        ok = false
        failure = "unknown action \(action)"
    }

    if let id = id {
        emit(["id": id, "ok": ok, "error": failure, "result": result])
    }
}

// MARK: - Main

func readRequests() {
    DispatchQueue.global(qos: .userInitiated).async {
        while let line = readLine(strippingNewline: true) {
            let receivedAt = DispatchTime.now()
            guard !line.isEmpty,
                  let data = line.data(using: .utf8),
                  let object = try? JSONSerialization.jsonObject(with: data) as? [String: Any] else { continue }
            if object["action"] as? String == "activate", let requestID = object["id"] as? UInt64 {
                let payload = object["payload"] as? [String: Any]
                let holdID = payload?["holdID"] as? UInt64 ?? 0
                switchLog.notice("activate_queued req=\(requestID) hold=\(holdID)")
            }
            DispatchQueue.main.async { handle(object, receivedAt: receivedAt) }
        }
        exit(0)
    }
}

signal(SIGTERM) { _ in exit(0) }
signal(SIGINT) { _ in exit(0) }

let activationObserver = NSWorkspace.shared.notificationCenter.addObserver(
    forName: NSWorkspace.didActivateApplicationNotification, object: nil, queue: .main
) { notification in
    guard let trace = pendingFrontmost,
          let app = notification.userInfo?[NSWorkspace.applicationUserInfoKey] as? NSRunningApplication,
          app.bundleIdentifier == trace.bundle else { return }
    pendingFrontmost = nil
    trace.logFrontmost("activated")
}

readRequests()
keepTryingTap()
CFRunLoopRun()
