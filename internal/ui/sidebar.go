package ui

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/twsnmp/twcameye/internal/model"
)

func (u *AppUI) buildSidebarPanel() fluidui.Element {
	cameraList := fluidui.List(u.cameras, func(c model.CameraSource) fluidui.Element {
		kindLabel := cameraKindLabel(c.Kind)
		return fluidui.FlexRow(
			fluidui.Text(c.Name).FontSize(13).Weight(500).Truncate().Grow(1),
			fluidui.NewBadge(kindLabel, fluidui.Outline),
		).Gap(6).Padding(4).Align(fluidui.AlignCenter)
	}).Key(func(c model.CameraSource) string { return c.ID }).Height(fluidui.Px(96))

	videoList := fluidui.List(u.videos, func(v model.VideoFile) fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text(v.FileName).FontSize(12).Weight(500).Truncate(),
			fluidui.Text(v.RecordedAt.Format("2006/01/02 15:04")).FontSize(11).Muted().Truncate(),
		).Gap(2).Padding(4)
	}).
		Key(func(v model.VideoFile) string { return v.ID }).
		Select(u.selectedVideo).
		OnRow(func(v model.VideoFile) error {
			u.selectVideo(v)
			return nil
		}).
		Grow(1)

	confText := fluidui.Computed(u.minConfidence, func(v float64) string {
		return fmt.Sprintf("最低信頼度: %.0f%%", v*100)
	})

	filterRow := func(label string, prop *fluidui.Property[bool]) fluidui.Element {
		return fluidui.FlexRow(
			fluidui.Checkbox().BindChecked(prop),
			fluidui.Text(label).FontSize(12).Truncate(),
		).Gap(6).Align(fluidui.AlignCenter)
	}

	return fluidui.FlexColumn(
		fluidui.Text("カメラソース").FontSize(12).Weight(600).Muted().NoShrink(),
		cameraList,
		fluidui.Text("読み込み済み動画").FontSize(12).Weight(600).Muted().NoShrink(),
		videoList,
		fluidui.Card(
			fluidui.FlexColumn(
				fluidui.Text("検出カテゴリフィルタ").FontSize(12).Weight(600).Muted(),
				fluidui.FlexRow(
					filterRow("人", u.filterPerson),
					filterRow("動物", u.filterAnimal),
				).Gap(12),
				fluidui.FlexRow(
					filterRow("車", u.filterVehicle),
					filterRow("ナンバー", u.filterPlate),
				).Gap(12),
				fluidui.Text("").BindText(confText).FontSize(11).Muted(),
				fluidui.NewSlider(fluidui.SliderProps{Min: 0.1, Max: 0.95, Step: 0.05}).BindNumber(u.minConfidence),
			).Gap(6),
		).Padding(10).NoShrink(),
	).ID("sidebar-body").WithFlex(fluidui.FlexStyle{
		Direction:  fluidui.Column,
		AlignItems: fluidui.AlignStretch,
		Gap:        8,
		Grow:       1,
		Width:      fluidui.Percent(100),
		Height:     fluidui.Percent(100),
	}).Padding(10)
}

func cameraKindLabel(kind model.CameraKind) string {
	switch kind {
	case model.CameraKindDashcamFront:
		return "ドラレコ前"
	case model.CameraKindDashcamRear:
		return "ドラレコ後"
	case model.CameraKindSecurityFixed:
		return "固定防犯"
	case model.CameraKindTrailCam:
		return "トレイル"
	default:
		return "その他"
	}
}
