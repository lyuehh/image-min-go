package main

import (
	"fmt"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	loc "github.com/lyuehh/image-min-go/locales"
)

func (a *imageApp) openSettings() {
	a.settingsOpen.Set(true)
}

// 尽力保存偏好，下一次修改时会再次尝试写入。
func (a *imageApp) persistSettings() {
	_ = saveSettings(a.settings)
}

func (a *imageApp) settingsDialog() {
	c := ui.Current()
	ui.Dialog(a.settingsOpen, func(ui.Element) {
		lossy := ui.NewSignal(a.settings.AllowLossy)
		quality := ui.NewSignal(float64(a.settings.LossyQuality))
		convert := ui.NewSignal(a.settings.ConvertFormat)
		target := ui.NewSignal(targetFormatIndex(a.settings.TargetFormat))

		ui.Column().Style(s.Width(360), s.Gap(18)).Children(func() {
			ui.Text(func() string { return loc.In(c.Locale()).SettingsTitle() }).Style(s.FontSize(17), s.FontWeight(700))

			ui.Column().Style(s.Gap(7)).Children(func() {
				ui.Text(func() string { return loc.In(c.Locale()).Language() }).
					Style(s.FontSize(12), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
				ui.DynamicOn(c.Locale, func(locale string) {
					l := loc.In(locale)
					lang := ui.NewSignal(languageIndex(locale))
					ui.Segmented(lang, l.LangChinese(), l.LangEnglish()).Label(l.Language()).
						OnChange(func() { mygo.App.SetLocale(languageCode(lang.Get())) })
				})
			})
			ui.Divider()

			ui.Column().Style(s.Gap(7)).Children(func() {
				ui.Row().Style(s.Gap(10)).Children(func() {
					ui.Text(func() string { return loc.In(c.Locale()).AllowLossy() }).
						Style(s.FontSize(13), s.FontWeight(600), s.Grow(1))
					ui.Switch(lossy, "").Label(func() string { return loc.In(c.Locale()).AllowLossy() }).
						OnChange(func() {
							a.settings.AllowLossy = lossy.Get()
							a.persistSettings()
						})
				})
				ui.Show(lossy, func() {
					ui.Text(func() string { return loc.In(c.Locale()).AllowLossyHint() }).
						Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					ui.Row().Style(s.Gap(10)).Children(func() {
						lossyQuality := func() string { return loc.In(c.Locale()).LossyQuality() }
						ui.Text(lossyQuality).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1))
						ui.StepSlider(quality, minLossyQuality, maxLossyQuality, 1).
							Style(s.Width(150)).Label(lossyQuality).OnChange(func() {
							a.settings.LossyQuality = int(quality.Get())
							a.persistSettings()
						})
						ui.Text(func() string { return fmt.Sprintf("%.0f", quality.Get()) }).
							Style(s.Width(28), s.FontSize(12), s.FontFeatures("tnum"))
					})
				}, func() {
					ui.Text(func() string { return loc.In(c.Locale()).LosslessHint() }).
						Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.Divider()

			ui.Column().Style(s.Gap(7)).Children(func() {
				ui.Row().Style(s.Gap(10)).Children(func() {
					ui.Text(func() string { return loc.In(c.Locale()).ConvertFormat() }).
						Style(s.FontSize(13), s.FontWeight(600), s.Grow(1))
					ui.Switch(convert, "").Label(func() string { return loc.In(c.Locale()).ConvertFormat() }).
						OnChange(func() {
							a.settings.ConvertFormat = convert.Get()
							a.persistSettings()
						})
				})
				ui.Show(convert, func() {
					ui.Text(func() string { return loc.In(c.Locale()).ConvertFormatHint() }).
						Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					ui.DynamicOn(c.Locale, func(locale string) {
						l := loc.In(locale)
						ui.Segmented(target, l.FormatAvif(), l.FormatJxl()).Label(l.TargetFormat()).
							OnChange(func() {
								a.settings.TargetFormat = targetFormatCode(target.Get())
								a.persistSettings()
							})
					})
				}, func() {
					ui.Text(func() string { return loc.In(c.Locale()).KeepFormatHint() }).
						Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
			})

			ui.Row().Children(func() {
				ui.Spacer()
				ui.PrimaryButton(func() string { return loc.In(c.Locale()).Done() }).
					OnClick(func() { a.settingsOpen.Set(false) })
			})
		})
	})
}

// languageIndex 把当前界面语言映射为 Segmented 的索引（0=中文、1=English）。
// 入参是 mygo.App.Locale() 解析出的 BCP 47 标签，如 "en" 或 "zh-Hans"。
func languageIndex(locale string) int {
	if locale == langEnglish {
		return 1
	}
	return 0
}

// languageCode 把 Segmented 的索引映射回语言标签，交给 mygo.App.SetLocale。
func languageCode(index int) string {
	if index == 1 {
		return langEnglish
	}
	return langChinese
}

// targetFormatIndex 把目标格式名映射为 Segmented 的索引（0=AVIF、1=JPEG XL）。
func targetFormatIndex(format string) int {
	if format == formatJXL {
		return 1
	}
	return 0
}

// targetFormatCode 把 Segmented 的索引映射回目标格式名。
func targetFormatCode(index int) string {
	if index == 1 {
		return formatJXL
	}
	return formatAVIF
}

// localizedMenu 按当前语言构建应用菜单。main.go 在启动时及语言变化时调用它。
func (a *imageApp) localizedMenu() *mygo.Menu {
	s := loc.In(mygo.App.Locale())
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: s.MenuFile(), Submenu: []*mygo.MenuItem{
			{Label: s.MenuAddImages(), Accelerator: "CmdOrCtrl+O", Click: func(*mygo.MenuItem, *mygo.Window) {
				if a.window != nil {
					a.window.Update(a.pickImages)
				}
			}},
			mygo.Separator(),
			{Role: mygo.RoleClose},
		}},
		{Role: mygo.RoleEditMenu},
		{Role: mygo.RoleViewMenu},
		{Role: mygo.RoleWindowMenu},
	})
}
