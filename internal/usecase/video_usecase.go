package usecase

import (
	"hls_converter/internal/delivery/dto"
	"mime/multipart"
)

type VideoUsecase interface {
	ConvertToHLS(file *multipart.FileHeader) (dto.VideoResult, error)
	ConvertToHLSEncrypted(file *multipart.FileHeader) (dto.VideoResult, error)
	EncyptVideoByID(videoID string) (dto.VideoResult, error)
}
