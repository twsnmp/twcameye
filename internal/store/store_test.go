package store

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/twsnmp/twcameye/internal/model"
)

func TestStoreOpenAndCRUDWithJapanesePathAndJST(t *testing.T) {
	jst := time.FixedZone("Asia/Tokyo", 9*60*60)
	dbPath := filepath.Join(t.TempDir(), "ドラレコ調査", "2026年12月_記録", "twcameye.db")

	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer func() {
		if err := st.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()

	proj, err := st.EnsureDefaultProject()
	if err != nil {
		t.Fatalf("EnsureDefaultProject failed: %v", err)
	}
	if proj.ID != "default" {
		t.Fatalf("expected default project ID, got %q", proj.ID)
	}

	// EnsureDefaultProject is idempotent.
	proj2, err := st.EnsureDefaultProject()
	if err != nil {
		t.Fatalf("second EnsureDefaultProject failed: %v", err)
	}
	if proj2.ID != proj.ID || proj2.Name != proj.Name {
		t.Fatalf("unexpected second project: %+v", proj2)
	}

	cameras, err := st.ListCameras(proj.ID)
	if err != nil {
		t.Fatalf("ListCameras failed: %v", err)
	}
	if len(cameras) != 2 {
		t.Fatalf("expected 2 default cameras, got %d", len(cameras))
	}

	recordedAt := time.Date(2026, 12, 27, 5, 30, 0, 0, jst)
	video := model.VideoFile{
		ID:          "vid-001",
		ProjectID:   proj.ID,
		CameraID:    cameras[0].ID,
		FilePath:    "/Volumes/ドラレコ/フロント/20261227_053000_山道.mp4",
		FileName:    "20261227_053000_山道.mp4",
		SHA256:      "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		RecordedAt:  recordedAt,
		DurationSec: 60.5,
		FileSize:    1024 * 1024 * 42,
		Status:      "ready",
		CreatedAt:   recordedAt,
	}
	if err := st.SaveVideo(video); err != nil {
		t.Fatalf("SaveVideo failed: %v", err)
	}

	videos, err := st.ListVideos(proj.ID)
	if err != nil {
		t.Fatalf("ListVideos failed: %v", err)
	}
	if len(videos) != 1 {
		t.Fatalf("expected 1 video, got %d", len(videos))
	}
	if videos[0].FileName != video.FileName {
		t.Errorf("expected FileName %q, got %q", video.FileName, videos[0].FileName)
	}
	if !videos[0].RecordedAt.Equal(recordedAt) {
		t.Errorf("expected RecordedAt %v, got %v", recordedAt, videos[0].RecordedAt)
	}

	if err := st.SaveSetting("dock_layout", `{"version":1}`); err != nil {
		t.Fatalf("SaveSetting failed: %v", err)
	}
	gotSetting, err := st.GetSetting("dock_layout")
	if err != nil {
		t.Fatalf("GetSetting failed: %v", err)
	}
	if gotSetting != `{"version":1}` {
		t.Errorf("unexpected setting: %q", gotSetting)
	}

	if _, err := st.GetSetting("missing_key"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
