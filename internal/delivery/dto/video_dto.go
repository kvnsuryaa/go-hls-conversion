package dto

type VideoResult struct {
	VideoName         string `json:"video_name"`
	PlayistPath       string `json:"playist_path"`
	OriginalVideoName string `json:"original_video_name"`
	VideoURL          string `json:"video_url"`
	HLSURL            string `json:"hls_url"`
}

type SegmentMetadata struct {
	Filename string `json:"filename"`
	Nonce    string `json:"nonce"` // hex encoded
	Index    int    `json:"index"`
}

type PlaylistMetadata struct {
	Segments      []SegmentMetadata `json:"segments"`
	TotalSegments int               `json:"total_segments"`
	KeyID         string            `json:"key_id"`
}
