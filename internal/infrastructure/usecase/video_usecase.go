package infrastructure

import (
	"hls_converter/internal/config"
	"hls_converter/internal/delivery/dto"
	"hls_converter/internal/usecase"
	"hls_converter/pkg"
	"log"
	"mime/multipart"
	"path/filepath"

	"github.com/google/uuid"
)

type VideoUsecase struct {
	config *config.Config
}

func NewVideoUsecase(config *config.Config) usecase.VideoUsecase {
	return &VideoUsecase{config: config}
}

// ConvertToHLS implements usecase.VideoUsecase.
func (v *VideoUsecase) ConvertToHLS(file *multipart.FileHeader) (dto.VideoResult, error) {
	// change video name to uuid
	originalFileName := file.Filename
	uuid := uuid.New().String()
	newFileName := uuid + filepath.Ext(file.Filename)
	file.Filename = newFileName

	videoPath := filepath.Join(v.config.VideoPath, newFileName)
	log.Println("Saving File into path:", videoPath)
	fullPath, err := pkg.SaveFile(file, videoPath)
	if err != nil {
		return dto.VideoResult{}, err
	}

	// start converting to HLS
	hlsPath, err := pkg.ConvertToHLS(fullPath, v.config.HLSPath)
	if err != nil {
		return dto.VideoResult{}, err
	}

	return dto.VideoResult{
		VideoName:         file.Filename,
		PlayistPath:       hlsPath,
		OriginalVideoName: originalFileName,
		VideoURL:          fullPath,
		HLSURL:            hlsPath,
	}, nil
}

// convertToHLSEncrypted implements usecase.VideoUsecase.
func (v *VideoUsecase) ConvertToHLSEncrypted(file *multipart.FileHeader) (dto.VideoResult, error) {
	// change video name to uuid
	originalFileName := file.Filename
	uniqueName := uuid.New().String()
	newFileName := uniqueName + filepath.Ext(file.Filename)
	file.Filename = newFileName

	videoPath := filepath.Join(v.config.VideoPath, newFileName)
	log.Println("Saving File into path:", videoPath)
	fullPath, err := pkg.SaveFile(file, videoPath)
	if err != nil {
		return dto.VideoResult{}, err
	}

	// start converting to HLS
	originalPlaylistPath, err := pkg.ConvertToHLS(fullPath, v.config.HLSPath)
	if err != nil {
		return dto.VideoResult{}, err
	}

	// encrypt each segment of HLS
	hlsSegmentPath := filepath.Join(v.config.HLSPath, uniqueName)
	log.Println("Start encrypting each segments of HLS")
	log.Println("HLS segment path:", hlsSegmentPath)
	encryptedMetaData, err := pkg.EncryptHLSSegments(uniqueName, hlsSegmentPath, v.config.EncryptedHlsPath, v.config.EncryptionKey)
	if err != nil {
		return dto.VideoResult{}, err
	}

	// saving metadata
	metadataPath := filepath.Join(v.config.EncryptedHlsPath, uniqueName+"_metadata.json")
	err = pkg.SaveMetadata(encryptedMetaData, metadataPath)
	if err != nil {
		return dto.VideoResult{}, err
	}

	// generate playlist for encrypted segments
	log.Println("Generating playlist for encrypted HLS")
	err = pkg.GenerateEncryptedPlaylist(uniqueName, originalPlaylistPath, v.config.EncryptedHlsPath, encryptedMetaData)
	if err != nil {
		return dto.VideoResult{}, err
	}

	playlistPath := filepath.Join("/encrypted-hls", uniqueName, uniqueName+"_playlist.m3u8")

	return dto.VideoResult{
		VideoName:         file.Filename,
		PlayistPath:       playlistPath,
		OriginalVideoName: originalFileName,
		VideoURL:          fullPath,
		HLSURL:            playlistPath,
	}, nil
}

func (v *VideoUsecase) EncyptVideoByID(videoID string) (dto.VideoResult, error) {

	hlsSegmentPath := filepath.Join(v.config.HLSPath, videoID)
	originalPlaylistPath := filepath.Join(hlsSegmentPath, videoID+"_playlist.m3u8")

	// start encrypt each segments of HLS
	log.Println("Start encrypting each segments of HLS")
	log.Println("HLS path:", hlsSegmentPath)
	encryptedMetaData, err := pkg.EncryptHLSSegments(videoID, hlsSegmentPath, v.config.EncryptedHlsPath, v.config.EncryptionKey)
	if err != nil {
		return dto.VideoResult{}, err
	}

	// saving metadata
	metadataPath := filepath.Join(v.config.EncryptedHlsPath, videoID+"_metadata.json")
	err = pkg.SaveMetadata(encryptedMetaData, metadataPath)
	if err != nil {
		return dto.VideoResult{}, err
	}

	// generate playlist for encrypted segments
	log.Println("Generating playlist for encrypted HLS")
	err = pkg.GenerateEncryptedPlaylist(videoID, originalPlaylistPath, v.config.EncryptedHlsPath, encryptedMetaData)
	if err != nil {
		return dto.VideoResult{}, err
	}

	playlistPath := filepath.Join("/encrypted-hls", videoID, videoID+"_playlist.m3u8")

	return dto.VideoResult{
		VideoName:   videoID,
		PlayistPath: playlistPath,
		HLSURL:      playlistPath,
	}, nil
}
