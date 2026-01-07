package handlers

import (
	"hls_converter/internal/usecase"
	"hls_converter/pkg"
	"log"

	"github.com/gofiber/fiber/v2"
)

type VideoHandler struct {
	videoUsecase usecase.VideoUsecase
}

func NewVideoHandler(videoUsecase usecase.VideoUsecase) *VideoHandler {
	return &VideoHandler{videoUsecase: videoUsecase}
}

func (h *VideoHandler) ConvertToHLS(c *fiber.Ctx) error {
	videoFile, err := c.FormFile("video")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to get video file",
		})
	}

	log.Println("Video file:", videoFile.Filename)
	results, err := h.videoUsecase.ConvertToHLS(videoFile)
	if err != nil {
		return pkg.SendResponse(c, fiber.StatusInternalServerError, "Failed to convert video to HLS", nil, err.Error())
	}

	return pkg.SendResponse(c, fiber.StatusOK, "Video converted to HLS", results, "")

}

func (h *VideoHandler) ConvertToHLSEncrypted(c *fiber.Ctx) error {
	videoFile, err := c.FormFile("video")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to get video file",
		})
	}
	log.Println("Video file:", videoFile.Filename)
	results, err := h.videoUsecase.ConvertToHLSEncrypted(videoFile)
	if err != nil {
		return pkg.SendResponse(c, fiber.StatusInternalServerError, "Failed to convert video to HLS", nil, err.Error())
	}

	return pkg.SendResponse(c, fiber.StatusOK, "Video converted to HLS", results, "")
}

func (h *VideoHandler) EncyptVideoById(c *fiber.Ctx) error {
	videoID := c.Params("video_id")
	if videoID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Video ID is required",
		})
	}
	results, err := h.videoUsecase.EncyptVideoByID(videoID)
	if err != nil {
		return pkg.SendResponse(c, fiber.StatusInternalServerError, "Failed to encrypt video", nil, err.Error())
	}
	return pkg.SendResponse(c, fiber.StatusOK, "Video encrypted", results, "")
}
