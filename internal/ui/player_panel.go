package ui

import "github.com/wailsapp/wails/v3/pkg/fluidui"

func (u *AppUI) buildPlayerPanel() fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("動画再生（OS ネイティブデコーダ）").FontSize(12).Weight(600).Muted().Grow(1).Truncate(),
			fluidui.FlexRow(
				fluidui.Checkbox().BindChecked(u.showBBox),
				fluidui.Text("検知枠オーバーレイ").FontSize(12).Truncate(),
			).Gap(6).Align(fluidui.AlignCenter).NoShrink(),
		).Gap(8).Align(fluidui.AlignCenter).NoShrink(),
		fluidui.FlexColumn().ID(playerVideoHostID).WithFlex(fluidui.FlexStyle{
			Direction:  fluidui.Column,
			AlignItems: fluidui.AlignStretch,
			Grow:       1,
			Basis:      fluidui.Px(0),
			Width:      fluidui.Percent(100),
			MinWidth:   fluidui.Px(0),
			MinHeight:  fluidui.Px(180),
		}),
		fluidui.FlexRow(
			fluidui.Text("タイムライン凡例:").FontSize(11).Muted().NoShrink(),
			fluidui.NewBadge("人", fluidui.Secondary),
			fluidui.NewBadge("動物", fluidui.Secondary),
			fluidui.NewBadge("車", fluidui.Secondary),
			fluidui.NewBadge("ナンバー", fluidui.Secondary),
			fluidui.NewBadge("音声", fluidui.Secondary),
		).Gap(6).Align(fluidui.AlignCenter).NoShrink(),
	).ID("player-body").WithFlex(fluidui.FlexStyle{
		Direction:  fluidui.Column,
		AlignItems: fluidui.AlignStretch,
		Gap:        8,
		Grow:       1,
		Width:      fluidui.Percent(100),
		Height:     fluidui.Percent(100),
	}).Padding(10)
}
