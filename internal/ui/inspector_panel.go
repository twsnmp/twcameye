package ui

import "github.com/wailsapp/wails/v3/pkg/fluidui"

func (u *AppUI) buildInspectorPanel() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Card(
			fluidui.FlexColumn(
				fluidui.Text("選択アイテム詳細").FontSize(12).Weight(600).Muted(),
				fluidui.Text("").BindText(u.inspectorTitle).FontSize(14).Weight(600).Truncate(),
				fluidui.Text("").BindText(u.inspectorMeta).FontSize(12).Muted(),
			).Gap(6),
		).Padding(12).NoShrink(),
		fluidui.Card(
			fluidui.FlexColumn(
				fluidui.Text("撮影地点マップ（GPS / 固定座標）").FontSize(12).Weight(600).Muted(),
				fluidui.Text("GPS トラックまたは固定カメラ座標が登録されると、ここに地図ピンを表示します。").FontSize(12).Muted(),
			).Gap(6),
		).Padding(12).NoShrink(),
		fluidui.FlexColumn(
			fluidui.Text("調査メモ").FontSize(12).Weight(600).Muted().NoShrink(),
			fluidui.Textarea().
				ID("inspector-memo").
				Placeholder("この場面に関する調査メモを入力...").
				BindValue(u.inspectorMemo).
				Fluid().
				Grow(1),
		).Gap(6).Grow(1),
	).ID("inspector-body").WithFlex(fluidui.FlexStyle{
		Direction:  fluidui.Column,
		AlignItems: fluidui.AlignStretch,
		Gap:        8,
		Grow:       1,
		Width:      fluidui.Percent(100),
		Height:     fluidui.Percent(100),
	}).Padding(10)
}
