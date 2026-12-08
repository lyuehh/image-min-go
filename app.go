package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	loc "github.com/lyuehh/image-min-go/locales"
)

// SVG 在包加载时解析一次，之后复用。MustParseSVG 在数据写错时会 panic，
// 适合这种由开发者写死、启动前就应该保证正确的资源；用户文件不能用 Must... 处理。
var (
	imageIcon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><rect x="3" y="4" width="18" height="16" rx="3" fill="none" stroke="currentColor" stroke-width="1.7"/><circle cx="16" cy="9" r="1.6" fill="currentColor"/><path d="m6 17 4-4 3 2.8 2.2-2.2L18 17" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	appIcon   = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><rect x="2" y="2" width="20" height="20" rx="6" fill="currentColor"/><path d="m6.5 16.5 3.8-4 2.8 2.6 2.1-2.2 2.8 3.6" fill="none" stroke="white" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/><circle cx="16" cy="8.5" r="1.5" fill="white"/></svg>`))
)

type imageItem struct {
	ImageInfo
	status *ui.Signal[imageStatus]
}

type imageStatus struct {
	result     *CompressionResult
	processing bool
}

type batchProgress struct {
	done, total int
}

type imageApp struct {
	items        *ui.Signal[[]*imageItem]
	loading      *ui.Signal[int]
	dialogOpen   *ui.Signal[bool]
	settingsOpen *ui.Signal[bool]
	progress     *ui.Signal[batchProgress]
	settings     Settings
	window       *mygo.Window
}

func newImageApp() *imageApp {
	return &imageApp{
		items:        ui.NewSignalFunc([]*imageItem(nil), slices.Equal),
		loading:      ui.NewSignal(0),
		dialogOpen:   ui.NewSignal(false),
		settingsOpen: ui.NewSignal(false),
		progress:     ui.NewSignal(batchProgress{}),
		settings:     loadSettings(),
	}
}

func (a *imageApp) busy() bool { return a.progress.Get().total > 0 }

func (a *imageApp) view() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		a.titleBar()
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(18, 22, 22), s.Gap(14)).Children(func() {
			a.dropZone()
			a.workspace()
		})
	})
	a.settingsDialog()
}

func (a *imageApp) titleBar() {
	bar := ui.Current().TitleBar()
	ui.Row().Style(s.NoShrink(true), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		s.Dynamic(func() s.Attr {
			insets := bar.Get()
			return s.Of(s.Height(max(insets.Height, 56)), s.Padding(0, max(insets.Right, 16), 0, max(insets.Left, 16)))
		}),
	).DragWindow().Children(func() {
		ui.Spacer()
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Icon(appIcon).Style(s.Width(24), s.Height(24), s.TextColor(s.Palette.Accent))
			ui.Text("Image Min").Style(s.FontSize(15), s.FontWeight(650))
		})
		ui.Spacer()
	})
}

func (a *imageApp) dropZone() {
	c := ui.Current()
	over := ui.NewSignal(false)
	ui.Column().Style(s.Height(150), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Gap(7), s.Radius(16), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.When(over, s.Background(s.Palette.Accent.Alpha(0.08)), s.BorderWidth(2), s.BorderColor(s.Palette.Accent)),
	).OnFileDragOver(over.Set).OnFileDrop(a.addPaths).Children(func() {
		ui.Box().Style(s.Width(42), s.Height(42), s.Radius(12), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent)).Children(func() {
			ui.Icon(imageIcon).Style(s.Width(23), s.Height(23))
		})
		ui.Text(func() string { return loc.In(c.Locale()).DropHere() }).Style(s.FontSize(17), s.FontWeight(650))
		ui.Text(func() string { return loc.In(c.Locale()).DropHint() }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Button(func() string { return loc.In(c.Locale()).ChooseImages() }).
			Disabled(func() bool { return a.busy() || a.dialogOpen.Get() }).OnClick(a.pickImages)
	})
}

func (a *imageApp) workspace() {
	c := ui.Current()
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Radius(14), s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
		ui.Row().Style(s.Height(54), s.NoShrink(true), s.PaddingX(14), s.Gap(10)).Children(func() {
			ui.Show(func() bool { return a.loading.Get() > 0 }, func() {
				ui.Spinner().Label(func() string { return loc.In(c.Locale()).LoadingImages() })
			})
			ui.Text(func() string {
				l := loc.In(c.Locale())
				if count := len(a.items.Get()); count > 0 {
					return l.ImageCount(count)
				}
				return l.NoImages()
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1))
			ui.Button(func() string { return loc.In(c.Locale()).Settings() }).OnClick(a.openSettings)
			ui.Button(func() string { return loc.In(c.Locale()).Clear() }).
				Disabled(func() bool { return len(a.items.Get()) == 0 || a.busy() }).
				OnClick(func() { a.items.Set(nil) })
		})
		ui.Divider()
		a.fileList()
		ui.Divider()
		a.footer()
	})
}

func (a *imageApp) fileList() {
	c := ui.Current()
	ui.Show(func() bool { return len(a.items.Get()) == 0 }, func() {
		ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(func() string { return loc.In(c.Locale()).EmptyHint() }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	}, func() {
		ui.List(a.items, func(item *imageItem) string { return item.Path }, func(item *imageItem, row ui.ListRow) {
			row.Element().Children(func() {
				ui.Box().Style(s.Width(34), s.Height(34), s.NoShrink(true), s.Radius(9), s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.Palette.Accent.Alpha(0.1)), s.TextColor(s.Palette.Accent)).Children(func() {
					ui.Icon(imageIcon).Style(s.Width(18), s.Height(18))
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(90), s.Gap(2)).Children(func() {
					ui.Text(item.Name).Style(s.FontSize(13), s.FontWeight(600), s.SingleLine(true))
					ui.Text(filepath.Dir(item.Path)).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				})
				ui.Text(formatSize(item.Size)).Style(s.Width(82), s.TextAlign(s.End), s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"))
				a.itemStatus(item)
				ui.Show(func() bool {
					result := item.status.Get().result
					return result != nil && result.Error == ""
				}, func() {
					ui.Button(func() string { return loc.In(c.Locale()).Show() }).OnClick(func() {
						mygo.Shell.ShowItemInFolder(item.status.Get().result.OutputPath)
					})
				}, func() {
					ui.Button(func() string { return loc.In(c.Locale()).Remove() }).Disabled(a.busy).OnClick(func() {
						a.items.Set(slices.DeleteFunc(slices.Clone(a.items.Get()), func(other *imageItem) bool { return other == item }))
					})
				})
			})
		}).RowStyle(s.Of(s.MinHeight(64), s.Padding(9, 13), s.Gap(11))).
			RowLabel(func(item *imageItem) string { return item.Name }).Style(s.Grow(1), s.MinHeight(0))
	})
}

func (a *imageApp) itemStatus(item *imageItem) {
	c := ui.Current()
	ui.Row().Style(s.Width(130), s.NoShrink(true), s.Justify(s.End), s.Gap(5)).Children(func() {
		ui.Dynamic(func() {
			status := item.status.Get()
			l := loc.In(c.Locale())
			switch {
			case item.Error != "":
				ui.Text(item.Error).Style(s.FontSize(11), s.TextColor(s.Palette.Danger), s.SingleLine(true)).Tooltip(item.Error)
			case status.processing:
				ui.Spinner().Label(l.Processing())
				ui.Text(l.Processing()).Style(s.FontSize(11), s.TextColor(s.Palette.Accent))
			case status.result == nil:
				ui.Text(l.Waiting()).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			case status.result.Error != "":
				message := status.result.Error
				ui.Text(message).Style(s.FontSize(11), s.TextColor(s.Palette.Danger), s.SingleLine(true)).Tooltip(message)
			default:
				saved := item.Size - status.result.OutputSize
				if saved <= 0 {
					ui.Text(l.AlreadyOptimal()).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					return
				}
				percent := float64(saved) / float64(item.Size) * 100
				ui.Text(l.SavedItem(formatSize(saved), fmt.Sprintf("%.0f", percent))).
					Style(s.FontSize(11), s.FontWeight(650), s.TextColor(s.Palette.Success), s.FontFeatures("tnum"))
			}
		})
	})
}

type compressionSummary struct {
	finished        int
	original, saved int64
}

func (a *imageApp) summary() compressionSummary {
	var summary compressionSummary
	for _, item := range a.items.Get() {
		if result := item.status.Get().result; result != nil && result.Error == "" {
			summary.finished++
			summary.original += item.Size
			summary.saved += max(0, item.Size-result.OutputSize)
		}
	}
	return summary
}

func (a *imageApp) footer() {
	c := ui.Current()
	summary := ui.NewMemo(a.summary)
	ui.Row().Style(s.Height(52), s.NoShrink(true), s.PaddingX(14), s.Gap(12)).Children(func() {
		ui.Text(func() string {
			l := loc.In(c.Locale())
			total := summary.Get()
			if total.finished == 0 {
				return l.OutputHint()
			}
			if total.original > 0 {
				percent := float64(total.saved) / float64(total.original) * 100
				return l.DoneWithPercent(total.finished, formatSize(total.saved), fmt.Sprintf("%.0f", percent))
			}
			return l.DoneSummary(total.finished, formatSize(total.saved))
		}).Style(s.FontSize(12), s.Grow(1), s.TextColor(s.Palette.TextMuted),
			s.When(func() bool { return summary.Get().finished > 0 }, s.TextColor(s.Palette.Success)))
		ui.Show(a.busy, func() {
			ui.Text(func() string {
				progress := a.progress.Get()
				return fmt.Sprintf("%d/%d", progress.done, progress.total)
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"))
			ui.Spinner().Label(func() string { return loc.In(c.Locale()).ProgressSpinner() })
		})
		ui.PrimaryButton(func() string {
			l := loc.In(c.Locale())
			if a.busy() {
				return l.Compressing()
			}
			return l.Compress()
		}).Disabled(func() bool { return !a.canCompress() }).OnClick(a.compress)
	})
}

func (a *imageApp) addPaths(paths []string) {
	if len(paths) == 0 || a.busy() || a.window == nil {
		return
	}
	a.loading.Set(a.loading.Get() + 1)
	go func() {
		items := inspectPaths(paths)
		a.update(func() {
			a.loading.Set(a.loading.Get() - 1)
			a.merge(items)
		})
	}()
}

// update 在主线程上选择当前窗口，再让它把后台结果作为一批写回信号。
func (a *imageApp) update(fn func()) {
	mygo.RunOnMain(func() { a.window.Update(fn) })
}

func (a *imageApp) merge(infos []ImageInfo) {
	current := a.items.Get()
	items := slices.Clone(current)
	seen := make(map[string]bool, len(current)+len(infos))
	for _, item := range current {
		seen[item.Path] = true
	}
	for _, info := range infos {
		if !seen[info.Path] {
			items = append(items, &imageItem{ImageInfo: info, status: ui.NewSignal(imageStatus{})})
			seen[info.Path] = true
		}
	}
	a.items.Set(items)
}

func (a *imageApp) pickImages() {
	if a.dialogOpen.Get() || a.busy() || a.window == nil {
		return
	}
	a.dialogOpen.Set(true)
	window := a.window
	l := loc.In(mygo.App.Locale())
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   window,
			Title:    l.PickDialogTitle(),
			Filters:  []mygo.FileFilter{{Name: l.ImagesFilter(), Extensions: []string{"png", "jpg", "jpeg", "gif", "webp", "tif", "tiff", "svg"}}},
			Multiple: true,
		})
		a.update(func() {
			a.dialogOpen.Set(false)
			if err == nil {
				a.addPaths(paths)
			}
		})
	}()
}

func (a *imageApp) compress() {
	if !a.canCompress() || a.window == nil {
		return
	}
	options := CompressionOptions{
		JPEGQuality:  a.settings.jpegQuality(),
		TargetFormat: a.settings.targetFormat(),
		Lossless:     !a.settings.AllowLossy,
	}
	var work []*imageItem
	for _, item := range a.items.Get() {
		if item.Error == "" {
			item.status.Set(imageStatus{processing: true})
			work = append(work, item)
		}
	}
	progress := batchProgress{total: len(work)}
	a.progress.Set(progress)
	go func() {
		for index, item := range work {
			result := compressImage(item.Path, options)
			next := batchProgress{done: index + 1, total: len(work)}
			if next.done == next.total {
				next = batchProgress{}
			}
			a.update(func() {
				item.status.Set(imageStatus{result: &result})
				a.progress.Set(next)
			})
		}
	}()
}

func (a *imageApp) canCompress() bool {
	if a.busy() || a.loading.Get() > 0 {
		return false
	}
	for _, item := range a.items.Get() {
		if item.Error == "" {
			return true
		}
	}
	return false
}

// formatSize 把字节数格式化为易读文本，例如 1536 -> "1.5 KB"。
func formatSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	value := float64(bytes) / 1024
	// []string{...} 是切片字面量；range 每轮给出索引和值，这里用 _ 忽略索引。
	for _, unit := range []string{"KB", "MB", "GB"} {
		if value < 1024 || unit == "GB" {
			decimals := 2
			if value >= 10 {
				decimals = 1
			}
			return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.*f", decimals, value), "0"), ".") + " " + unit
		}
		value /= 1024
	}
	return ""
}
