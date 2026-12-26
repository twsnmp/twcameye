package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/media"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"

	"github.com/twsnmp/twcameye/internal/model"
	"github.com/twsnmp/twcameye/internal/store"
)

const (
	dockHostID        = "dock-host"
	workspaceID       = "workspace"
	playerVideoHostID = "player-video-host"
	videoPlayerID     = "video-player"

	panelSidebarID   = "panel-sidebar"
	panelPlayerID    = "panel-player"
	panelGalleryID   = "panel-gallery"
	panelInspectorID = "panel-inspector"

	searchInputID = "search-input"
)

// AppUI coordinates the FluidUI 5-area workspace, reactive state, and video player.
type AppUI struct {
	app   *application.App
	store *store.Store

	project model.Project

	// Reactive UI properties
	projectTitle   *fluidui.Property[string]
	searchQuery    *fluidui.Property[string]
	statusMessage  *fluidui.Property[string]
	aiModeLabel    *fluidui.Property[string]
	selectedVideo  *fluidui.Property[model.VideoFile]
	videos         *fluidui.Property[[]model.VideoFile]
	cameras        *fluidui.Property[[]model.CameraSource]
	showBBox       *fluidui.Property[bool]
	viewMode       *fluidui.Property[string]
	filterPerson   *fluidui.Property[bool]
	filterAnimal   *fluidui.Property[bool]
	filterVehicle  *fluidui.Property[bool]
	filterPlate    *fluidui.Property[bool]
	minConfidence  *fluidui.Property[float64]
	inspectorTitle *fluidui.Property[string]
	inspectorMeta  *fluidui.Property[string]
	inspectorMemo  *fluidui.Property[string]

	ui            *fluidui.UI
	workspace     *fluidui.DockWorkspace
	initialLayout []byte
	video         *fluidui.Video
}

// NewAppUI initializes UI state from the embedded bbolt store.
func NewAppUI(app *application.App, st *store.Store) (*AppUI, error) {
	if st == nil {
		return nil, errors.New("store is required")
	}
	proj, err := st.EnsureDefaultProject()
	if err != nil {
		return nil, fmt.Errorf("ensure default project: %w", err)
	}
	cams, err := st.ListCameras(proj.ID)
	if err != nil {
		return nil, fmt.Errorf("load cameras: %w", err)
	}
	vids, err := st.ListVideos(proj.ID)
	if err != nil {
		return nil, fmt.Errorf("load videos: %w", err)
	}

	u := &AppUI{
		app:            app,
		store:          st,
		project:        proj,
		projectTitle:   fluidui.NewProperty(proj.Name),
		searchQuery:    fluidui.NewProperty(""),
		statusMessage:  fluidui.NewProperty("準備完了 — 「動画を開く」からローカル MP4 / MOV を選択して再生確認できます"),
		aiModeLabel:    fluidui.NewProperty("Local AI (Offline)"),
		selectedVideo:  fluidui.NewProperty(model.VideoFile{}),
		videos:         fluidui.NewProperty(vids),
		cameras:        fluidui.NewProperty(cams),
		showBBox:       fluidui.NewProperty(true),
		viewMode:       fluidui.NewProperty("グリッド表示"),
		filterPerson:   fluidui.NewProperty(true),
		filterAnimal:   fluidui.NewProperty(true),
		filterVehicle:  fluidui.NewProperty(true),
		filterPlate:    fluidui.NewProperty(true),
		minConfidence:  fluidui.NewProperty(0.5),
		inspectorTitle: fluidui.NewProperty("未選択"),
		inspectorMeta:  fluidui.NewProperty("動画またはフレームを選択すると、撮影日時・カメラ種別・座標・SHA-256 を表示します。"),
		inspectorMemo:  fluidui.NewProperty(""),
	}
	return u, nil
}

// Content returns the Wails v3.2 FluidUI window content configured with Docking Panels and Video.
func (u *AppUI) Content() application.Content {
	return window.Content(u.buildRoot, window.WithView(func(v *window.View) {
		u.ui = v.UI
		if err := u.mountWorkspace(v.UI); err != nil {
			log.Printf("twcameye: mount workspace: %v", err)
		}
		if err := u.mountVideoPlayer(v.UI); err != nil {
			log.Printf("twcameye: video player unavailable: %v", err)
		}

		prevUpdate := v.Update
		v.Update = func() bool {
			changed := false
			if prevUpdate != nil && prevUpdate() {
				changed = true
			}
			if u.video != nil && u.video.Update() {
				changed = true
			}
			return changed
		}

		prevClose := v.Close
		v.Close = func() {
			if u.video != nil {
				if err := u.video.Close(); err != nil {
					log.Printf("twcameye: close video player: %v", err)
				}
			}
			if prevClose != nil {
				prevClose()
			}
		}
	}))
}

func (u *AppUI) buildRoot() fluidui.Element {
	return fluidui.FlexColumn(
		u.buildToolbar(),
		fluidui.FlexColumn().ID(dockHostID).Grow(1).WithFlex(fluidui.FlexStyle{
			Direction: fluidui.Column,
			Grow:      1,
			MinWidth:  fluidui.Px(0),
			MinHeight: fluidui.Px(0),
		}),
		u.buildStatusBar(),
	).ID("app-root").Padding(8).Gap(8)
}

func (u *AppUI) buildToolbar() fluidui.Element {
	preset := func(label, query string) fluidui.Element {
		return fluidui.Button(label).Variant(fluidui.Outline).OnClick(func() {
			u.searchQuery.Set(query)
			u.statusMessage.Set(fmt.Sprintf("検索クエリ設定: 「%s」（自然言語検索エンジンは Phase 3 で接続）", query))
		})
	}

	return fluidui.Card(
		fluidui.FlexRow(
			fluidui.FlexRow(
				fluidui.Text("twCamEye").FontSize(16).Weight(700).Truncate(),
				fluidui.NewBadge("Local AI", fluidui.Secondary),
			).Gap(8).Align(fluidui.AlignCenter).NoShrink(),
			fluidui.Button("動画を開く").ID("open-video-btn").Do(u.openVideoFile),
			fluidui.Input().
				ID(searchInputID).
				Placeholder("自然言語で検索（例: クマが写っている場面、夜間の人物、ナンバー 12-34）").
				BindValue(u.searchQuery).
				Fluid().
				Grow(1),
			fluidui.FlexRow(
				preset("クマ・動物", "クマが写っている場面"),
				preset("人", "人物が写っている場面"),
				preset("車", "車両が横切った場面"),
				preset("ナンバー", "ナンバープレートが読める車"),
			).Gap(4).NoShrink(),
			fluidui.Button("レイアウト初期化").Variant(fluidui.Ghost).OnClick(func() {
				if err := u.resetLayout(); err != nil {
					u.statusMessage.Set("レイアウト初期化に失敗: " + err.Error())
				} else {
					u.statusMessage.Set("ワークスペースレイアウトを初期状態に戻しました")
				}
			}),
		).Gap(10).Align(fluidui.AlignCenter),
	).ID("top-toolbar").Padding(10).NoShrink()
}

func (u *AppUI) buildStatusBar() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Text("").BindText(u.projectTitle).FontSize(12).Weight(600).Truncate(),
		fluidui.Text("|").FontSize(12).Muted(),
		fluidui.Text("").BindText(u.statusMessage).FontSize(12).Muted().Truncate().Grow(1),
		fluidui.Text("").BindText(u.aiModeLabel).FontSize(12).Muted().NoShrink(),
	).ID("status-bar").Gap(8).Padding(4).Align(fluidui.AlignCenter).NoShrink()
}

// buildDockLayout defines the 5-area workspace (toolbar + 4 dockable panels).
func buildDockLayout() fluidui.DockLayout {
	left := fluidui.TabGroup("dock-left", panelSidebarID, panelSidebarID)
	player := fluidui.TabGroup("dock-player", panelPlayerID, panelPlayerID)
	gallery := fluidui.TabGroup("dock-gallery", panelGalleryID, panelGalleryID)
	inspector := fluidui.TabGroup("dock-right", panelInspectorID, panelInspectorID)

	center := fluidui.VerticalSplit("dock-center-split", 0.62, player, gallery)
	mainAndRight := fluidui.HorizontalSplit("dock-main-right-split", 0.74, center, inspector)
	mainAndRight.SecondSize = 300

	root := fluidui.HorizontalSplit("dock-root-split", 0.22, left, mainAndRight)
	root.FirstSize = 270

	return fluidui.DockLayout{
		Version: 1,
		Root:    root,
	}
}

func (u *AppUI) mountWorkspace(target *fluidui.UI) error {
	panels := []fluidui.DockPanel{
		{
			ID:         panelSidebarID,
			Title:      "カメラ・フィルタ",
			Unclosable: true,
			MinWidth:   220,
			Content:    u.buildSidebarPanel(),
		},
		{
			ID:         panelPlayerID,
			Title:      "動画プレイヤー",
			Unclosable: true,
			MinWidth:   420,
			Content:    u.buildPlayerPanel(),
		},
		{
			ID:         panelGalleryID,
			Title:      "静止画リスト",
			Unclosable: true,
			MinWidth:   420,
			Content:    u.buildGalleryPanel(),
		},
		{
			ID:         panelInspectorID,
			Title:      "インスペクタ",
			Unclosable: true,
			MinWidth:   240,
			Content:    u.buildInspectorPanel(),
		},
	}

	ws, err := fluidui.NewDockWorkspace(panels, buildDockLayout())
	if err != nil {
		return fmt.Errorf("create dock workspace: %w", err)
	}
	initial, err := ws.SaveJSON()
	if err != nil {
		return fmt.Errorf("save initial dock layout: %w", err)
	}
	u.initialLayout = initial

	if err := ws.Mount(target, fluidui.DockMountOptions{
		ID:     workspaceID,
		Parent: dockHostID,
		Flex: fluidui.FlexStyle{
			Grow:      1,
			MinWidth:  fluidui.Px(0),
			MinHeight: fluidui.Px(0),
		},
	}); err != nil {
		return fmt.Errorf("mount dock workspace: %w", err)
	}
	u.workspace = ws
	return nil
}

func (u *AppUI) mountVideoPlayer(target *fluidui.UI) error {
	player, err := media.NewPlayer()
	if err != nil {
		return fmt.Errorf("create native media player: %w", err)
	}
	video, err := fluidui.NewVideo(player, fluidui.VideoOptions{
		Controls: fluidui.VideoDefaultControls,
		Fit:      fluidui.ImageContain,
		Radius:   8,
		OnError: func(playErr error) {
			u.statusMessage.Set("動画再生エラー: " + playErr.Error())
		},
	})
	if err != nil {
		_ = player.Close()
		return fmt.Errorf("create fluidui video widget: %w", err)
	}
	root := &fluidui.Widget{
		ID:     videoPlayerID,
		Parent: playerVideoHostID,
		Kind:   fluidui.FlexKind,
		Flex: &fluidui.FlexStyle{
			Direction:  fluidui.Column,
			AlignItems: fluidui.AlignStretch,
			Grow:       1,
			Basis:      fluidui.Px(0),
			Width:      fluidui.Percent(100),
			Height:     fluidui.Percent(100),
			MinWidth:   fluidui.Px(0),
			MinHeight:  fluidui.Px(180),
		},
	}
	if err := video.Mount(target, root); err != nil {
		_ = video.Close()
		return fmt.Errorf("mount video widget: %w", err)
	}
	u.video = video
	return nil
}

func (u *AppUI) resetLayout() error {
	if u.workspace == nil || len(u.initialLayout) == 0 {
		return nil
	}
	return u.workspace.RestoreJSON(u.initialLayout)
}

func (u *AppUI) openVideoFile() error {
	if u.app == nil {
		return errors.New("application instance is not initialized")
	}
	dialog := u.app.Dialog.OpenFile().
		SetTitle("動画ファイルを選択（MP4 / MOV）").
		AddFilter("動画ファイル (*.mp4, *.mov, *.m4v)", "*.mp4;*.mov;*.m4v")
	if win := u.app.Window.Current(); win != nil {
		dialog.AttachToWindow(win)
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		return fmt.Errorf("動画選択ダイアログのエラー: %w", err)
	}
	if strings.TrimSpace(path) == "" {
		return nil
	}
	return u.loadVideoPath(path)
}

func (u *AppUI) loadVideoPath(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("動画ファイルを参照できません (%s): %w", filepath.Base(path), err)
	}

	hash, err := fileSHA256(path)
	if err != nil {
		return fmt.Errorf("SHA-256 計算に失敗: %w", err)
	}

	cameraID := ""
	if cams := u.cameras.Get(); len(cams) > 0 {
		cameraID = cams[0].ID
	}

	vf := model.VideoFile{
		ID:         fmt.Sprintf("vid-%d", time.Now().UnixNano()),
		ProjectID:  u.project.ID,
		CameraID:   cameraID,
		FilePath:   path,
		FileName:   filepath.Base(path),
		SHA256:     hash,
		RecordedAt: info.ModTime(),
		FileSize:   info.Size(),
		Status:     "loaded",
		CreatedAt:  time.Now(),
	}
	if err := u.store.SaveVideo(vf); err != nil {
		return fmt.Errorf("動画情報の保存に失敗: %w", err)
	}

	all, err := u.store.ListVideos(u.project.ID)
	if err != nil {
		return fmt.Errorf("動画一覧の更新に失敗: %w", err)
	}
	u.videos.Set(all)
	u.selectVideo(vf)
	return nil
}

func (u *AppUI) selectVideo(vf model.VideoFile) {
	u.selectedVideo.Set(vf)
	u.inspectorTitle.Set(vf.FileName)
	u.inspectorMeta.Set(fmt.Sprintf(
		"ファイル: %s\n日時: %s\nサイズ: %.2f MB\nSHA-256: %s",
		vf.FileName,
		vf.RecordedAt.Format("2006-01-02 15:04:05 MST"),
		float64(vf.FileSize)/(1024*1024),
		shortHash(vf.SHA256),
	))

	if u.ui != nil && u.video != nil {
		u.ui.Post(func() {
			if err := u.video.Load(vf.FilePath); err != nil {
				u.statusMessage.Set("動画の読み込みに失敗: " + err.Error())
				return
			}
			u.statusMessage.Set("読み込み完了: " + vf.FileName + "（再生ボタンで再生できます）")
		})
	} else {
		u.statusMessage.Set("選択中: " + vf.FileName)
	}
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func shortHash(h string) string {
	if len(h) <= 16 {
		return h
	}
	return h[:16] + "..."
}
