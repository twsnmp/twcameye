package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	bolt "go.etcd.io/bbolt"

	"github.com/twsnmp/twcameye/internal/model"
)

var (
	bucketProjects  = []byte("projects")
	bucketCameras   = []byte("cameras")
	bucketVideos    = []byte("videos")
	bucketFrameHits = []byte("frame_hits")
	bucketEvidence  = []byte("evidence")
	bucketSettings  = []byte("settings")

	allBuckets = [][]byte{
		bucketProjects,
		bucketCameras,
		bucketVideos,
		bucketFrameHits,
		bucketEvidence,
		bucketSettings,
	}

	// ErrNotFound is returned when a requested record does not exist in bbolt.
	ErrNotFound = errors.New("record not found")
)

// Store wraps an embedded bbolt database for twCamEye persistence.
type Store struct {
	db   *bolt.DB
	path string
}

// DefaultDBPath returns the OS-specific default bbolt database file path,
// or TWCAMEYE_DB_PATH if set in the environment.
func DefaultDBPath() (string, error) {
	if custom := os.Getenv("TWCAMEYE_DB_PATH"); custom != "" {
		return custom, nil
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	return filepath.Join(configDir, "twcameye", "twcameye.db"), nil
}

// Open opens or initializes the bbolt database at path and ensures all buckets exist.
func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("database path is empty")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create database directory %q: %w", dir, err)
	}
	db, err := bolt.Open(path, 0o600, &bolt.Options{Timeout: 3 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("open bbolt database %q: %w", path, err)
	}
	if err := db.Update(func(tx *bolt.Tx) error {
		for _, b := range allBuckets {
			if _, err := tx.CreateBucketIfNotExists(b); err != nil {
				return fmt.Errorf("create bucket %q: %w", string(b), err)
			}
		}
		return nil
	}); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("initialize bbolt buckets: %w", err)
	}
	return &Store{db: db, path: path}, nil
}

// Path returns the filesystem path of the opened database.
func (s *Store) Path() string {
	return s.path
}

// Close closes the underlying bbolt database.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("close bbolt database: %w", err)
	}
	return nil
}

// EnsureDefaultProject returns an existing project or creates a default one on first launch.
func (s *Store) EnsureDefaultProject() (model.Project, error) {
	projects, err := s.ListProjects()
	if err != nil {
		return model.Project{}, err
	}
	if len(projects) > 0 {
		return projects[0], nil
	}
	now := time.Now()
	p := model.Project{
		ID:          "default",
		Name:        "デフォルト調査プロジェクト",
		Description: "ドラレコ・防犯カメラ映像のローカル AI 調査ワークスペース",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.SaveProject(p); err != nil {
		return model.Project{}, err
	}
	defaultCameras := []model.CameraSource{
		{
			ID:           "cam-front",
			ProjectID:    p.ID,
			Name:         "フロント（ドラレコ）",
			Kind:         model.CameraKindDashcamFront,
			LocationMode: model.LocationModeDynamicGPS,
			MotionMode:   model.MotionModeMobile,
			CreatedAt:    now,
		},
		{
			ID:            "cam-entrance",
			ProjectID:     p.ID,
			Name:          "玄関前（固定カメラ）",
			Kind:          model.CameraKindSecurityFixed,
			LocationMode:  model.LocationModeFixed,
			MotionMode:    model.MotionModeFixedBG,
			LocationLabel: "玄関エントランス",
			CreatedAt:     now,
		},
	}
	for _, cam := range defaultCameras {
		if err := s.SaveCamera(cam); err != nil {
			return model.Project{}, err
		}
	}
	return p, nil
}

// SaveProject creates or updates a Project record.
func (s *Store) SaveProject(p model.Project) error {
	if p.ID == "" {
		return errors.New("project ID is required")
	}
	return s.putJSON(bucketProjects, p.ID, p)
}

// GetProject retrieves a Project by ID.
func (s *Store) GetProject(id string) (model.Project, error) {
	var p model.Project
	if err := s.getJSON(bucketProjects, id, &p); err != nil {
		return model.Project{}, err
	}
	return p, nil
}

// ListProjects returns all stored projects sorted by creation time ascending.
func (s *Store) ListProjects() ([]model.Project, error) {
	var items []model.Project
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketProjects)
		return b.ForEach(func(_, v []byte) error {
			var p model.Project
			if err := json.Unmarshal(v, &p); err != nil {
				return fmt.Errorf("unmarshal project: %w", err)
			}
			items = append(items, p)
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
	return items, nil
}

// SaveCamera creates or updates a CameraSource record.
func (s *Store) SaveCamera(c model.CameraSource) error {
	if c.ID == "" {
		return errors.New("camera ID is required")
	}
	return s.putJSON(bucketCameras, c.ID, c)
}

// ListCameras returns all cameras belonging to projectID (or all if projectID is empty).
func (s *Store) ListCameras(projectID string) ([]model.CameraSource, error) {
	var items []model.CameraSource
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketCameras)
		return b.ForEach(func(_, v []byte) error {
			var c model.CameraSource
			if err := json.Unmarshal(v, &c); err != nil {
				return fmt.Errorf("unmarshal camera: %w", err)
			}
			if projectID == "" || c.ProjectID == projectID {
				items = append(items, c)
			}
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list cameras: %w", err)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
	return items, nil
}

// SaveVideo creates or updates a VideoFile record.
func (s *Store) SaveVideo(v model.VideoFile) error {
	if v.ID == "" {
		return errors.New("video ID is required")
	}
	return s.putJSON(bucketVideos, v.ID, v)
}

// ListVideos returns videos belonging to projectID sorted by RecordedAt ascending.
func (s *Store) ListVideos(projectID string) ([]model.VideoFile, error) {
	var items []model.VideoFile
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketVideos)
		return b.ForEach(func(_, v []byte) error {
			var vf model.VideoFile
			if err := json.Unmarshal(v, &vf); err != nil {
				return fmt.Errorf("unmarshal video: %w", err)
			}
			if projectID == "" || vf.ProjectID == projectID {
				items = append(items, vf)
			}
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list videos: %w", err)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].RecordedAt.Before(items[j].RecordedAt)
	})
	return items, nil
}

// SaveSetting stores an arbitrary UTF-8 value (e.g., dock layout JSON) under key.
func (s *Store) SaveSetting(key, value string) error {
	if key == "" {
		return errors.New("setting key is required")
	}
	return s.db.Update(func(tx *bolt.Tx) error {
		if err := tx.Bucket(bucketSettings).Put([]byte(key), []byte(value)); err != nil {
			return fmt.Errorf("save setting %q: %w", key, err)
		}
		return nil
	})
}

// GetSetting retrieves a stored setting value by key.
func (s *Store) GetSetting(key string) (string, error) {
	var val string
	err := s.db.View(func(tx *bolt.Tx) error {
		raw := tx.Bucket(bucketSettings).Get([]byte(key))
		if raw == nil {
			return ErrNotFound
		}
		val = string(raw)
		return nil
	})
	if err != nil {
		return "", err
	}
	return val, nil
}

func (s *Store) putJSON(bucket []byte, key string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal %s/%s: %w", string(bucket), key, err)
	}
	return s.db.Update(func(tx *bolt.Tx) error {
		if err := tx.Bucket(bucket).Put([]byte(key), raw); err != nil {
			return fmt.Errorf("put %s/%s: %w", string(bucket), key, err)
		}
		return nil
	})
}

func (s *Store) getJSON(bucket []byte, key string, out any) error {
	return s.db.View(func(tx *bolt.Tx) error {
		raw := tx.Bucket(bucket).Get([]byte(key))
		if raw == nil {
			return ErrNotFound
		}
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("unmarshal %s/%s: %w", string(bucket), key, err)
		}
		return nil
	})
}
