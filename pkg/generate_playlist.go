package pkg

import (
	"bufio"
	"fmt"
	"hls_converter/internal/delivery/dto"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// GenerateEncryptedPlaylist creates an m3u8 playlist for encrypted segments
func GenerateEncryptedPlaylist(videoID string, originalPlaylistPath string, outputPath string, metadata *dto.PlaylistMetadata) error {
	// Read the original playlist to get segment durations
	originalFile, err := os.Open(originalPlaylistPath)
	if err != nil {
		return fmt.Errorf("failed to open original playlist: %w", err)
	}
	defer originalFile.Close()

	// Parse the original playlist
	var header []string
	segmentDurations := make(map[string]string)
	scanner := bufio.NewScanner(originalFile)
	var currentDuration string

	for scanner.Scan() {
		line := scanner.Text()

		// Keep header lines
		if strings.HasPrefix(line, "#EXTM3U") ||
			strings.HasPrefix(line, "#EXT-X-VERSION") ||
			strings.HasPrefix(line, "#EXT-X-TARGETDURATION") ||
			strings.HasPrefix(line, "#EXT-X-MEDIA-SEQUENCE") ||
			strings.HasPrefix(line, "#EXT-X-PLAYLIST-TYPE") {
			header = append(header, line)
		}

		// Capture duration for each segment
		if strings.HasPrefix(line, "#EXTINF:") {
			currentDuration = line
		} else if strings.HasSuffix(line, ".ts") && currentDuration != "" {
			segmentDurations[line] = currentDuration
			currentDuration = ""
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading playlist: %w", err)
	}

	// Create output directory
	playlistDir := filepath.Join(outputPath, videoID)
	if err := os.MkdirAll(playlistDir, 0755); err != nil {
		return fmt.Errorf("failed to create playlist directory: %w", err)
	}

	// Create the new playlist file
	playlistPath := filepath.Join(playlistDir, videoID+"_playlist.m3u8")
	outputFile, err := os.Create(playlistPath)
	if err != nil {
		return fmt.Errorf("failed to create playlist file: %w", err)
	}
	defer outputFile.Close()

	writer := bufio.NewWriter(outputFile)

	// Write header
	for _, line := range header {
		fmt.Fprintln(writer, line)
	}

	// Write segments in order
	for _, seg := range metadata.Segments {
		segmentName := filepath.Base(seg.Filename)

		// Get duration from original playlist
		duration, ok := segmentDurations[segmentName]
		if !ok {
			// If not found, try to extract segment number and match
			duration = findDurationByIndex(segmentDurations, seg.Index)
		}

		if duration != "" {
			fmt.Fprintln(writer, duration)
		} else {
			// Fallback duration
			fmt.Fprintln(writer, "#EXTINF:6.000000,")
		}

		// Write the segment URL (will be served by our decrypt endpoint)
		fmt.Fprintf(writer, "/encrypted-hls/%s/%s\n", videoID, segmentName)
	}

	// Write end marker
	fmt.Fprintln(writer, "#EXT-X-ENDLIST")

	return writer.Flush()
}

// findDurationByIndex tries to find duration by matching segment index
func findDurationByIndex(durations map[string]string, index int) string {
	// Try to find segment_XXXXX.ts pattern
	pattern := fmt.Sprintf("segment_%05d.ts", index)
	if duration, ok := durations[pattern]; ok {
		return duration
	}

	// Try alternative patterns
	re := regexp.MustCompile(`segment_0*` + strconv.Itoa(index) + `\.ts`)
	for segName, duration := range durations {
		if re.MatchString(segName) {
			return duration
		}
	}

	return ""
}
