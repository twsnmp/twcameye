package model

import "time"

// CameraKind represents the category of a camera source.
type CameraKind string

const (
	CameraKindDashcamFront  CameraKind = "dashcam_front"
	CameraKindDashcamRear   CameraKind = "dashcam_rear"
	CameraKindSecurityFixed CameraKind = "security_fixed"
	CameraKindTrailCam      CameraKind = "trail_cam"
	CameraKindOther         CameraKind = "other"
)

// LocationMode defines whether coordinates come from video GPS tracks or a fixed point.
type LocationMode string

const (
	LocationModeDynamicGPS LocationMode = "dynamic_gps"
	LocationModeFixed      LocationMode = "fixed"
)

// MotionMode defines the motion detection strategy for a camera source.
type MotionMode string

const (
	MotionModeMobile  MotionMode = "mobile"
	MotionModeFixedBG MotionMode = "fixed_bg"
)

// Project groups camera sources, videos, analysis results, and evidence lists.
type Project struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CameraSource abstracts both mobile dashcams and fixed security/trail cameras.
type CameraSource struct {
	ID            string       `json:"id"`
	ProjectID     string       `json:"project_id"`
	Name          string       `json:"name"`
	Kind          CameraKind   `json:"kind"`
	LocationMode  LocationMode `json:"location_mode"`
	MotionMode    MotionMode   `json:"motion_mode"`
	FixedLat      float64      `json:"fixed_lat,omitempty"`
	FixedLon      float64      `json:"fixed_lon,omitempty"`
	LocationLabel string       `json:"location_label,omitempty"`
	CreatedAt     time.Time    `json:"created_at"`
}

// VideoFile represents an imported local video recording.
type VideoFile struct {
	ID          string    `json:"id"`
	ProjectID   string    `json:"project_id"`
	CameraID    string    `json:"camera_id"`
	FilePath    string    `json:"file_path"`
	FileName    string    `json:"file_name"`
	SHA256      string    `json:"sha256,omitempty"`
	RecordedAt  time.Time `json:"recorded_at"`
	DurationSec float64   `json:"duration_sec"`
	FileSize    int64     `json:"file_size"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// BoundingBox stores normalized coordinates [0..1] for an object or license plate.
type BoundingBox struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// DetectedObject describes a detected person, animal, vehicle, or other object.
type DetectedObject struct {
	Category   string      `json:"category"`
	Label      string      `json:"label"`
	Color      string      `json:"color,omitempty"`
	BBox       BoundingBox `json:"bbox"`
	Confidence float64     `json:"confidence"`
}

// PlateDetection holds a detected license plate string and its confidence.
type PlateDetection struct {
	Text       string      `json:"text"`
	Confidence float64     `json:"confidence"`
	BBox       BoundingBox `json:"bbox"`
}

// AudioEvent represents a detected sound or speech event in a video track.
type AudioEvent struct {
	OffsetSec  float64 `json:"offset_sec"`
	Label      string  `json:"label"`
	Transcript string  `json:"transcript,omitempty"`
	Confidence float64 `json:"confidence"`
}

// FrameHit stores an extracted and analyzed video frame.
type FrameHit struct {
	ID          string           `json:"id"`
	ProjectID   string           `json:"project_id"`
	VideoID     string           `json:"video_id"`
	CameraID    string           `json:"camera_id"`
	Timestamp   time.Time        `json:"timestamp"`
	OffsetSec   float64          `json:"offset_sec"`
	Lat         float64          `json:"lat,omitempty"`
	Lon         float64          `json:"lon,omitempty"`
	Summary     string           `json:"summary,omitempty"`
	Objects     []DetectedObject `json:"objects,omitempty"`
	Plates      []PlateDetection `json:"plates,omitempty"`
	AudioEvents []AudioEvent     `json:"audio_events,omitempty"`
	Embedding   []float32        `json:"embedding,omitempty"`
	ImageHash   string           `json:"image_hash,omitempty"`
	ImagePath   string           `json:"image_path,omitempty"`
	Bookmarked  bool             `json:"bookmarked,omitempty"`
	Memo        string           `json:"memo,omitempty"`
}

// EvidenceItem represents a frame bookmarked for investigation reports.
type EvidenceItem struct {
	ID         string    `json:"id"`
	ProjectID  string    `json:"project_id"`
	FrameHitID string    `json:"frame_hit_id"`
	Memo       string    `json:"memo,omitempty"`
	AddedAt    time.Time `json:"added_at"`
}

// SearchQuery defines natural language and structured filter criteria.
type SearchQuery struct {
	Text          string     `json:"text,omitempty"`
	CameraID      string     `json:"camera_id,omitempty"`
	Categories    []string   `json:"categories,omitempty"`
	PlateQuery    string     `json:"plate_query,omitempty"`
	From          *time.Time `json:"from,omitempty"`
	To            *time.Time `json:"to,omitempty"`
	MinConfidence float64    `json:"min_confidence,omitempty"`
}
