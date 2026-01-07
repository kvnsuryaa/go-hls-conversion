package pkg

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func ConvertToHLS(videoPath string, outputPath string) (string, error) {
	fileName := filepath.Base(videoPath)
	// create output directory with fileName without extension
	fileNameWithoutExt := strings.TrimSuffix(fileName, filepath.Ext(fileName))
	outputPath = filepath.Join(outputPath, fileNameWithoutExt)
	log.Println("Output path:", outputPath)
	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return "", err
	}

	// change filename to format: fileName_playlist.m3u8
	formatedFileName := fileNameWithoutExt + "_playlist.m3u8"

	log.Println("Start converting to HLS => ", videoPath, "to", outputPath)

	// Basic HLS conversion
	cmd := exec.Command("ffmpeg",
		"-i", videoPath,

		// Video codec settings
		"-c:v", "libx264", // H.264 codec (widely compatible)
		"-preset", "medium", // Encoding speed vs compression (slow/medium/fast)
		"-crf", "23", // Quality (18-28, lower = better quality)
		"-profile:v", "main", // Compatibility profile
		"-level", "4.0", // H.264 level
		"-pix_fmt", "yuv420p", // Color format (most compatible)

		// Audio codec settings
		"-c:a", "aac", // AAC audio
		"-b:a", "128k", // Audio bitrate
		"-ar", "48000", // Sample rate

		// HLS settings
		"-f", "hls",
		"-hls_time", "6", // 6-second segments (better than 10)
		"-hls_playlist_type", "vod", // Video on demand
		"-hls_segment_type", "mpegts", // Transport stream
		"-hls_segment_filename", filepath.Join(outputPath, "segment_%05d.ts"),
		"-start_number", "0",
		"-hls_list_size", "0", // Include all segments

		// Optimization
		"-movflags", "+faststart", // Enable fast start for MP4
		"-max_muxing_queue_size", "1024", // Prevent "Too many packets" error

		filepath.Join(outputPath, formatedFileName),
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("ffmpeg error: %v\n%s", err, output)
	}

	return filepath.Join(outputPath, formatedFileName), nil
}
