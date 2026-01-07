package pkg

import (
	"encoding/json"
	"hls_converter/internal/delivery/dto"
	"os"
)

func SaveMetadata(metadata *dto.PlaylistMetadata, path string) error {
	data, err := json.Marshal(metadata)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
