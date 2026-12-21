// Package i18n holds the words the app shows, in the languages it
// speaks: Chinese by default, English on request.
package i18n

import "fmt"

// Lang is a language the app shows.
type Lang string

const (
	// Chinese is what the app shows unless the user picks otherwise.
	Chinese Lang = "zh"
	// English is the second language.
	English Lang = "en"
)

// Default is the language a fresh install shows.
const Default = Chinese

// Normalize returns the language v names, Default for anything else.
func Normalize(v string) Lang {
	if Lang(v) == English {
		return English
	}
	return Chinese
}

// messages maps a key to its Chinese and English text, in that order.
// Keys name where the text shows, so a missing one is easy to trace.
var messages = map[string][2]string{
	"settings.subtitle": {
		"切换触发键：%s（空格右侧）。按住它，再按应用对应的字母，松开即可切换。",
		"Switch trigger: %s, to the right of the space bar. Hold it, press the app's letter, then release to switch.",
	},
	"settings.subtitleLinux": {
		"切换触发键：%s（空格右侧）。在 Xorg 会话中按住它，再按应用对应的字母，松开即可切换。",
		"Xorg switch trigger: %s, to the right of the space bar. Hold it, press the app's letter, then release to switch.",
	},
	"key.rightCommand": {"右 Command", "Right Command"},
	"key.rightAlt":     {"右 Alt（AltGr）", "Right Alt (AltGr)"},
	"key.leftAlt":      {"左 Alt", "Left Alt"},

	"permissions.title": {
		"权限",
		"Permissions",
	},
	"permissions.detail": {
		"helper 需要辅助功能来监听按键并移动窗口，macOS 10.15 及更高版本还需要输入监控。",
		"The helper needs Accessibility to watch keys and move windows, and Input Monitoring on macOS 10.15 and later.",
	},
	"permissions.accessibility": {
		"辅助功能",
		"Accessibility",
	},
	"permissions.inputMonitoring": {
		"输入监控",
		"Input Monitoring",
	},
	"permissions.granted": {
		"已授权",
		"Granted",
	},
	"permissions.needed": {
		"未授权",
		"Needed",
	},
	"permissions.request": {
		"请求授权",
		"Request Access",
	},
	"permissions.open": {
		"打开系统设置",
		"Open System Settings",
	},
	"permissions.recheck": {
		"重新检查",
		"Recheck",
	},
	"permissions.checkFailed": {
		"无法检查系统权限：%s",
		"Could not check system permissions: %s",
	},
	"permissions.stale": {
		"系统设置里可能已经勾选了 rcmd-nsgo，这里却仍显示未授权。这通常是因为那个开关属于更早的构建：macOS 把授权绑定到应用的代码签名，而用 ad-hoc 方式（codesign -s -）签名的构建每次都会换掉这个签名。改用项目固定的签名身份即可（make signing-identity，再 make build），或者在系统设置里把本应用关掉再重新打开一次。",
		"System Settings may show rcmd-nsgo switched on while this window still reads Needed. That happens when the switch belongs to an earlier build: macOS ties the grant to the app's code signature, and a build signed ad-hoc (codesign -s -) changes that signature every time. Sign with the project's fixed identity instead (make signing-identity, then make build), or switch the app off and back on in System Settings after each build.",
	},

	"settings.behaviour.title": {
		"行为",
		"Behaviour",
	},
	"behaviour.assignWithOption": {
		"快捷分配字母",
		"Quick letter assignment",
	},
	"behaviour.assignWithOptionDetail": {
		"按住 %s，再按 %s + 空闲字母，为尚未绑定的当前应用分配字母。已有绑定可在设置中修改。",
		"While holding %s, press %s + an unused letter to assign an unbound app. Edit existing bindings in Settings.",
	},
	"behaviour.cycleWindows": {
		"循环窗口",
		"Cycle windows",
	},
	"behaviour.cycleWindowsDetail": {
		"再次按下同一个字母，切换到该应用的下一个窗口。",
		"Pressing a letter a second time moves to the app's next window.",
	},
	"behaviour.hidePanel": {
		"不显示面板（盲操）",
		"Switch without the panel",
	},
	"behaviour.hidePanelDetail": {
		"按住触发键时不弹出面板，直接按字母切换。省掉图标与窗口枚举后切换更快，代价是看不到字母对应的应用。",
		"Hold the trigger and press a letter with no panel: icons and window counts are skipped, which makes switching quicker, at the cost of not seeing which letter belongs to which app.",
	},
	"behaviour.launchAtLogin": {
		"登录时启动",
		"Launch at login",
	},
	"behaviour.launchAtLoginDetail": {
		"登录后自动启动 rcmd-nsgo。macOS 只对打包好的应用生效。",
		"Start rcmd-nsgo when you log in. macOS only takes this for a built app.",
	},

	"settings.language.title": {
		"语言",
		"Language",
	},
	"settings.language.detail": {
		"界面语言，改动立即生效。",
		"The language of this window. A change applies at once.",
	},
	"settings.language.chinese": {
		"中文",
		"中文",
	},
	"settings.language.english": {
		"English",
		"English",
	},

	"nav.shortcuts":    {"快捷键", "Shortcuts"},
	"nav.general":      {"通用", "General"},
	"nav.keyboard":     {"键盘", "Keyboard"},
	"nav.permissions":  {"权限", "Permissions"},
	"page.shortcuts":   {"应用快捷键", "App shortcuts"},
	"page.general":     {"通用", "General"},
	"page.keyboard":    {"键盘", "Keyboard"},
	"page.permissions": {"权限", "Permissions"},

	"keymap.title": {
		"Windows 键盘 → Mac 键位",
		"Windows keyboard → Mac keys",
	},
	"keymap.detail": {
		"用 macOS 自带的 hidutil 重映射修饰键，让 Windows 键位的外接键盘按 Mac 的位置习惯使用。",
		"Remap modifiers with the hidutil tool macOS ships, so a Windows-layout keyboard sits where Mac fingers expect.",
	},
	"keymap.toggle": {
		"Windows 键盘映射",
		"Windows keyboard remap",
	},
	"keymap.toggleDetail": {
		"左 Alt → ⌘、左 Win → ⌥、右 Alt → ⌘。打开后立即生效。",
		"Left Alt → ⌘, left Win → ⌥, right Alt → ⌘. Takes effect at once.",
	},
	"keymap.mapping": {
		"映射明细：左 Alt → Command ⌘　·　左 Win (⊞) → Option ⌥　·　右 Alt (AltGr) → Command ⌘",
		"Mapping: Left Alt → Command ⌘ · Left Win (⊞) → Option ⌥ · Right Alt (AltGr) → Command ⌘",
	},
	"keymap.note": {
		"映射只作用于外接键盘（按设备匹配，内置键盘与虚拟键盘不受影响）；重启或键盘重新插拔后失效，应用启动时若开关为开会自动重新应用。",
		"hidutil's per-device matching applies the remap to external keyboards only; the built-in and virtual keyboards stay unchanged. It resets on reboot or replug, and the app re-applies it at launch while the switch is on.",
	},
	"keymap.applied": {
		"已对外接键盘应用键盘映射。",
		"Keyboard remap applied to the external keyboard.",
	},
	"keymap.noKeyboard": {
		"未找到外接键盘，映射未应用。请先连接外接键盘再打开开关。",
		"No external keyboard found; the remap was not applied. Connect one before turning the switch on.",
	},
	"keymap.cleared": {
		"已恢复默认修饰键。",
		"Default modifiers restored.",
	},
	"keymap.failed": {
		"键盘映射失败：%s",
		"Could not apply the keyboard remap: %s",
	},

	"capture.title": {
		"按键采集（实测键位）",
		"Key capture (measure the keyboard)",
	},
	"capture.detail": {
		"点「开始采集」，把外接键盘上的每个键按一遍（字母、数字、F 区、方向键、小键盘、修饰键都算），再点「停止」。下方会列出实际触发的 HID usage、数量，并据此推断键盘布局。",
		"Click Start, press every key on the keyboard (letters, numbers, function row, arrows, keypad, modifiers), then click Stop. The HID usages that fired, their count and an inferred layout appear below.",
	},
	"capture.start": {
		"开始采集",
		"Start capture",
	},
	"capture.stop": {
		"停止采集",
		"Stop capture",
	},
	"capture.clear": {
		"清空",
		"Clear",
	},
	"capture.idle": {
		"尚未开始采集。",
		"Not capturing yet.",
	},
	"capture.capturing": {
		"正在采集，请把键盘上的每个键都按一遍…",
		"Capturing — press every key on the keyboard…",
	},
	"capture.failed": {
		"无法开始采集：%s",
		"Could not start capture: %s",
	},
	"capture.noHelper": {
		"helper 未就绪，无法采集。",
		"The helper is not ready; cannot capture.",
	},
	"capture.count": {
		"已采集 %d 个按键",
		"%d keys captured",
	},
	"capture.inference": {
		"布局推断：%s · %s",
		"Inferred layout: %s · %s",
	},
	"capture.standard.ANSI": {"ANSI", "ANSI"},
	"capture.standard.ISO":  {"ISO（带额外 \\| 键）", "ISO (extra \\| key)"},
	"capture.standard.JIS":  {"JIS", "JIS"},
	"capture.standard.":     {"未知", "unknown"},
	"capture.form.full":     {"带数字小键盘（全尺寸或 98 键类）", "numeric keypad present (full-size or 98-key)"},
	"capture.form.tkl":      {"无小键盘、有独立方向/导航区（TKL 87 键类）", "no keypad, separate arrows/navigation (TKL-like)"},
	"capture.form.compact":  {"紧凑型（无独立方向/导航区）", "compact (no separate arrow/navigation block)"},
	"capture.form.":         {"未知", "unknown"},
	"capture.layout": {
		"键盘渲染：%d / %d 键已采集",
		"Keyboard: %d of %d keys captured",
	},
	"capture.missing": {
		"未采集到的键：%s",
		"Not captured: %s",
	},
	"capture.fnHint": {
		"提示：Fn 是键盘固件层的组合键修饰键，通常不经标准键盘用法页 (0x07) 上报，采集不到属于正常；图中灰掉的按键只是模板里没被触发的槽位，可以点击它手动标注。",
		"Note: Fn is a firmware-level chord modifier and normally does not report through the standard keyboard usage page (0x07), so it cannot be captured; a dimmed key is simply a template slot that never fired — click it to label it by hand.",
	},
	"capture.layoutAnnotated": {
		"键盘渲染：%d / %d 键（含 %d 个手动标注）",
		"Keyboard: %d of %d keys (%d labelled by hand)",
	},
	"capture.remapActive": {
		"映射生效中：左 Alt → ⌘、左 Win → ⌥、右 Alt → ⌘；键帽上排是实体键名，下排是映射后的输出。",
		"Remap active: Left Alt → ⌘, Left Win → ⌥, Right Alt → ⌘; the top line on a keycap is the physical key, the bottom line the remapped output.",
	},
	"capture.annotateHint": {
		"点击键盘图上的任意按键可手动标注名称（例如把未采集到的右 Win 槽位标成 Fn）。",
		"Click any key in the diagram to label it by hand (for example, mark the uncaptured right Win slot as Fn).",
	},
	"capture.annotateTarget": {
		"正在标注：%s",
		"Labelling: %s",
	},
	"capture.labelField": {
		"按键名称，如 Fn",
		"Key label, e.g. Fn",
	},
	"capture.applyLabel": {
		"应用标注",
		"Apply label",
	},
	"capture.clearLabel": {
		"清除标注",
		"Clear label",
	},
	"capture.noneMissing": {
		"布局中的键都已采集或标注。",
		"Every key in the layout was captured or labelled.",
	},
	"capture.note": {
		"只统计标准键盘用法页（0x07）的键；Fn、多媒体和厂商自定义键不会出现在这里。列表只包含实际按到过的键。",
		"Only keys on the standard keyboard usage page (0x07) are counted; Fn, media and vendor keys do not appear. The list holds only keys actually pressed.",
	},
	"board.all":              {"全部", "All"},
	"board.bound":            {"已绑定", "Assigned"},
	"board.running":          {"运行中", "Running"},
	"board.ignored":          {"已忽略", "Ignored"},
	"board.free":             {"空闲", "Available"},
	"board.search":           {"搜索应用或字母", "Search apps or keys"},
	"board.numbers":          {"显示数字键", "Show number keys"},
	"board.letters":          {"显示字母键", "Show letter keys"},
	"board.noApps":           {"没有符合条件的应用。", "No matching apps."},
	"board.choose":           {"选择要绑定到 %s 的应用", "Choose an app for %s"},
	"board.occupied":         {"%s 已绑定，请先移除原绑定。", "%s is in use. Remove its binding first."},
	"board.hint":             {"点选空闲字母进行分配，或点选已绑定的键查看详情。", "Select an empty key to assign it, or a bound key to see details."},
	"board.pressKey":         {"按下新的字母或数字", "Press a new letter or number"},
	"board.remove":           {"移除绑定", "Remove binding"},
	"board.restore":          {"取消忽略", "Stop ignoring"},
	"board.checkPermissions": {"检查切换权限", "Check switching permissions"},
	"assign.edit":            {"修改字母", "Change key"},
	"assign.title": {
		"字母分配",
		"Letter assignments",
	},
	"assign.empty": {
		"还没有分配字母。可以在下面挑一个运行中的应用。",
		"No letters assigned yet. Pick a running app below.",
	},
	"assign.help": {
		"点选应用后面的字母格，再按键即可指定。右侧的按钮会分配名字里下一个可用字母，已有字母时则移除。",
		"Select an app’s key slot and press a key to assign it. The button gives the app the next free letter of its name, or removes the key it already has.",
	},
	"assign.editKey": {
		"编辑 %s 的快捷键",
		"Edit shortcut for %s",
	},
	"assign.search": {
		"搜索运行中的应用…",
		"Search running apps…",
	},
	"assign.noMatch": {
		"没有匹配的运行中应用。请在上面授予辅助功能，或先启动要分配的应用。",
		"No running apps match. Grant Accessibility above, or start the app you want to assign.",
	},
	"assign.assign": {
		"分配",
		"assign",
	},
	"assign.removeHint": {
		"移除",
		"remove",
	},
	"assign.removed": {
		"已移除 %s（%s）",
		"removed %s from %s",
	},
	"assign.set": {
		"%s → %s",
		"%s → %s",
	},
	"assign.ignored": {
		"已忽略 %s",
		"ignored %s",
	},
	"assign.noKeysLeft": {
		"所有字母都被占用了，请先移除一个。",
		"every key is taken — remove one first",
	},

	"ignored.bundleID": {
		"要忽略的应用标识符",
		"App identifier to ignore",
	},
	"ignored.title": {
		"忽略的应用",
		"Ignored apps",
	},
	"ignored.detail": {
		"被忽略的应用不会出现在切换面板里。",
		"Ignored apps never appear in the switcher.",
	},
	"ignored.empty": {
		"还没有忽略任何应用。",
		"No ignored apps.",
	},

	"common.remove": {
		"移除",
		"Remove",
	},
	"common.refresh": {
		"刷新",
		"Refresh",
	},
	"common.ignore": {
		"忽略",
		"Ignore",
	},

	"footer": {
		"%s · 用 NSGo 复刻的 rcmd。",
		"%s · a reverse-engineered rcmd, built with NSGo.",
	},

	"switcher.title": {
		"切换应用",
		"Switch to app",
	},
	"switcher.hint": {
		"松开 %s 切换 · Esc 取消",
		"Release %s to switch · Esc cancels",
	},
	"switcher.empty": {
		"没有可切换的应用。",
		"No apps to switch to.",
	},
	"switcher.optionHint": {
		"%s + 字母：把该字母分配给前台应用",
		"%s + letter assigns the app in front",
	},
	"switcher.shiftHint": {
		"右 Shift + 字母：在共用同一字母的应用间循环",
		"Right Shift + letter cycles apps that share a letter",
	},
	"switcher.notRunning": {
		"未运行",
		"not running",
	},
	"switcher.windows": {
		"%d 个窗口",
		"%d windows",
	},

	"status.helperNotBuilt": {
		"helper 未构建：%s",
		"helper not built: %s",
	},
	"status.helperFailed": {
		"helper 启动失败：%s",
		"helper failed to start: %s",
	},
	"status.couldNotOpen": {
		"无法打开 %s：%s",
		"could not open %s: %s",
	},
	"status.couldNotList": {
		"无法列出应用：%s",
		"could not list apps: %s",
	},
	"status.noAppInFront": {
		"前台没有可分配的应用",
		"no app in front to assign",
	},
	"status.assignmentProtected": {
		"请为未绑定的应用选择空闲字母。已有绑定可在设置中修改。",
		"Choose an unused letter for an unbound app. Edit existing bindings in Settings.",
	},

	"tray.tooltip": {
		"rcmd-nsgo — 按住右 Command 键",
		"rcmd-nsgo — hold the right Command key",
	},
	"tray.settings": {
		"设置…",
		"Settings…",
	},
	"tray.pause": {
		"暂停切换",
		"Pause switching",
	},
	"tray.accessibility": {
		"辅助功能设置…",
		"Accessibility settings…",
	},
	"tray.quit": {
		"退出 rcmd-nsgo",
		"Quit rcmd-nsgo",
	},
}

// T returns key's text in lang. A key with no text is returned as is, so
// a missing one shows up in the UI instead of hiding.
func T(lang Lang, key string) string {
	text, ok := messages[key]
	if !ok {
		return key
	}
	if Normalize(string(lang)) == English {
		return text[1]
	}
	return text[0]
}

// TF is T with fmt's verbs filled in.
func TF(lang Lang, key string, args ...any) string {
	return fmt.Sprintf(T(lang, key), args...)
}
