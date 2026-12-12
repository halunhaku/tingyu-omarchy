package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/halunhaku/tingyu/client/internal/ui/model"
	"github.com/halunhaku/tingyu/client/internal/ui/tokens"
)

// MatchDialog is the manual-match sheet (plan §6 M5 item 2): the sources'
// candidates, the fields the write-back will use, and the apply button.
func MatchDialog(d Design, s *model.State) {
	d.Overlay(s.MatchOpenSignal(), s.CloseMatch, func() {
		match := s.Match()
		panel := ui.Column().Style(
			style.Width(620),
			style.MaxHeight(600),
			style.Radius(d.Radius(tokens.RadiusXL)),
			style.BorderWidth(1),
			style.BorderColor(d.P.Border),
			style.Padding(tokens.Space20),
			style.Gap(tokens.Space12),
		).Material(d.RegularGlass())

		panel.Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(tokens.Space8)).Children(func() {
				ui.Column().Style(style.Grow(1), style.Gap(2)).Children(func() {
					d.Text(tokens.H3, "匹配元数据").Style(style.TextColor(d.P.TextPrimary))
					ui.Text(func() string {
						_ = s.OverlayVersion()
						return "原值：" + match.Track.Title
					}).Style(style.FontSize(13), style.TextColor(d.P.TextTertiary), style.SingleLine(true))
				})
				d.Button("关闭").OnClick(s.CloseMatch)
			})

			ui.Row().Style(style.Gap(tokens.Space8)).Children(func() {
				matchField(d, "标题", "title", &match.Title, s.OverlayVersion)
				matchField(d, "艺术家", "artist", &match.Artist, s.OverlayVersion)
				matchField(d, "专辑", "album", &match.Album, s.OverlayVersion)
			})
			ui.Row().Style(style.Align(style.Center), style.Gap(tokens.Space8)).Children(func() {
				d.Text(tokens.Small, "修改歌名、艺术家或专辑后，可重新搜索候选。").Style(style.TextColor(d.P.TextTertiary))
				ui.Spacer()
				d.Button("搜索歌词").Disabled(func() bool {
					_ = s.OverlayVersion()
					return match.Busy
				}).OnClick(func() { s.OpenLyricSearch(match.Track) })
				d.Button("AI 识别").Disabled(func() bool {
					_ = s.OverlayVersion()
					return match.Loading || match.Busy || match.AIWorking
				}).OnClick(s.RecognizeMatchAI)
				d.Button("重新搜索").Disabled(func() bool {
					_ = s.OverlayVersion()
					return match.Loading || match.Busy || match.AIWorking
				}).OnClick(s.SearchMatch)
			})

			ui.Dynamic(func() {
				_ = s.OverlayVersion()
				if suggestion := match.AISuggestion; suggestion != nil {
					ui.Column().Style(style.Gap(4)).Children(func() {
						d.Text(tokens.Small, "AI 建议（尚未写入）："+suggestion.Title+" / "+suggestion.Artist+" / "+suggestion.Album).Style(style.TextColor(d.P.TextSecondary))
						d.Button("采用建议并搜索").Disabled(match.Loading || match.Busy || match.AIWorking).OnClick(s.UseAIRecognition)
					})
				}

				ui.Column().Style(style.Gap(tokens.Space6)).Children(func() {
					ui.Row().Style(style.Align(style.Center)).Children(func() {
						d.Text(tokens.Overline, "候选").Style(style.TextColor(d.P.TextTertiary))
						ui.Spacer()
						if match.Loading {
							ui.Spinner()
							d.Text(tokens.Overline, "正在搜索…").Style(style.TextColor(d.P.TextTertiary))
						} else if match.Error != "" {
							d.Text(tokens.Overline, match.Error).Style(style.TextColor(d.P.Danger), style.SingleLine(true))
						} else {
							d.Textf(tokens.Overline, "%d 条", len(match.Candidates)).Style(style.TextColor(d.P.TextTertiary))
						}
					})
					if len(match.Candidates) > 0 {
						ui.ScrollView().Style(style.Height(240)).Children(func() {
							ui.Column().Style(style.Gap(2)).Children(func() {
								for i, candidate := range match.Candidates {
									i, candidate := i, candidate
									rowBg := style.Hover(style.Background(d.P.Hover))
									if i == match.Selected {
										rowBg = style.Background(d.P.Selected)
									}
									row := ui.Row().Style(
										style.Width(style.Fill),
										style.Padding(tokens.Space8, tokens.Space6),
										style.Radius(d.Radius(tokens.RadiusSM)),
										style.Align(style.Center),
										style.Gap(tokens.Space8),
										rowBg,
									)
									row.OnClick(func() { s.UseMatchCandidate(i) })
									row.Children(func() {
										d.Tag(providerLabel(candidate.Provider))
										ui.Column().Style(style.Grow(1), style.Gap(1)).Children(func() {
											d.Text(tokens.Body, candidate.Title).Style(style.TextColor(d.P.TextPrimary), style.SingleLine(true))
											detail := candidate.Artist
											if candidate.Album != "" {
												detail += " · " + candidate.Album
											}
											if candidate.Duration > 0 {
												detail += " · " + model.FormatDuration(candidate.Duration)
											}
											d.Text(tokens.Small, detail).Style(style.TextColor(d.P.TextSecondary), style.SingleLine(true))
										})
										if candidate.CoverURL != "" {
											d.Text(tokens.Overline, "有封面").Style(style.TextColor(d.P.Success))
										}
										d.Button("采用").OnClick(func() { s.UseMatchCandidate(i) })
									})
								}
							})
						})
					}
				})

				if match.Message != "" {
					d.Text(tokens.Small, match.Message).Style(style.TextColor(d.P.TextSecondary))
				}
			})

			ui.Row().Style(style.Align(style.Center), style.Gap(tokens.Space8)).Children(func() {
				d.Text(tokens.Overline, "识别和搜索不会写入；点击「应用并写回」后才保存到曲库。").
					Style(style.TextColor(d.P.TextTertiary))
				ui.Spacer()
				ui.Show(func() bool {
					_ = s.OverlayVersion()
					return match.Busy
				}, func() {
					ui.Spinner()
				})
				d.PrimaryButton("应用并写回").Disabled(func() bool {
					_ = s.OverlayVersion()
					return match.Busy || match.Loading || match.AIWorking
				}).OnClick(s.ApplyMatch)
				d.Button("取消").OnClick(s.CloseMatch)
			})
		})
	})
}

func matchField(d Design, label, placeholder string, value *string, sync func() uint64) {
	sig := BindString(value, sync)
	ui.Column().Style(style.Grow(1), style.Gap(4)).Children(func() {
		d.Text(tokens.Overline, label).Style(style.TextColor(d.P.TextTertiary))
		ui.TextInput(sig).Placeholder(placeholder).OnChange(func() {
			*value = sig.Peek()
		}).Label(label).Style(style.Width(style.Fill))
	})
}

// providerLabel is the source's Chinese name for the tag.
func providerLabel(provider string) string {
	switch provider {
	case "qqmusic":
		return "QQ 音乐"
	case "netease":
		return "网易云"
	case "itunes":
		return "iTunes"
	case "lrclib":
		return "LRCLIB"
	case "ai":
		return "AI"
	default:
		return provider
	}
}

// ProviderLabel is the exported form for the settings page.
func ProviderLabel(provider string) string { return providerLabel(provider) }
