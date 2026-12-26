package ui

import "github.com/wailsapp/wails/v3/pkg/fluidui"

func (u *AppUI) buildGalleryPanel() fluidui.Element {
	toggleView := func() {
		if u.viewMode.Get() == "グリッド表示" {
			u.viewMode.Set("テーブル表示")
		} else {
			u.viewMode.Set("グリッド表示")
		}
	}

	return fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("抽出フレーム・検索ヒット一覧").FontSize(12).Weight(600).Muted().Grow(1).Truncate(),
			fluidui.Button("表示切替").Variant(fluidui.Outline).OnClick(toggleView),
			fluidui.Text("").BindText(u.viewMode).FontSize(12).Muted().NoShrink(),
		).Gap(8).Align(fluidui.AlignCenter).NoShrink(),
		fluidui.Card(
			fluidui.FlexColumn(
				fluidui.Text("まだ抽出フレームはありません").FontSize(14).Weight(600),
				fluidui.Text("Phase 2 でフォルダ一括スキャン・動体検知・代表フレーム抽出を実装すると、ここにサムネイルおよび Data Grid が表示されます。").FontSize(12).Muted(),
			).Gap(6),
		).Padding(16).Grow(1),
	).ID("gallery-body").WithFlex(fluidui.FlexStyle{
		Direction:  fluidui.Column,
		AlignItems: fluidui.AlignStretch,
		Gap:        8,
		Grow:       1,
		Width:      fluidui.Percent(100),
		Height:     fluidui.Percent(100),
	}).Padding(10)
}
