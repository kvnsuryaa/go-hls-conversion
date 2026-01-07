package pkg

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"hls_converter/internal/delivery/dto"
	"io"
	"os"
	"path/filepath"
)

func EncryptSegment(segmentPath string, outputPath string, key []byte) ([]byte, error) {
	plaintext, err := os.ReadFile(segmentPath)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// Encrypt (nonce is prepended to ciphertext)
	encrypted := gcm.Seal(nonce, nonce, plaintext, nil)

	// Base64 encode the entire encrypted blob for easier WASM handling
	base64Encoded := base64.StdEncoding.EncodeToString(encrypted)

	// Write as text file
	if err := os.WriteFile(outputPath, []byte(base64Encoded), 0644); err != nil {
		return nil, err
	}

	return nonce, nil
}

func EncryptHLSSegments(fileName string, segmentPath string, outputPath string, key string) (*dto.PlaylistMetadata, error) {
	files, err := filepath.Glob(filepath.Join(segmentPath, "*.ts"))
	if err != nil {
		return nil, err
	}

	encryptedPath := filepath.Join(outputPath, fileName)
	if err := os.MkdirAll(encryptedPath, 0755); err != nil {
		return nil, err
	}

	metadata := dto.PlaylistMetadata{
		Segments:      make([]dto.SegmentMetadata, 0),
		TotalSegments: len(files),
		KeyID:         "default-key",
	}

	for i, file := range files {

		baseName := filepath.Base(file)
		outputFileName := filepath.Join(encryptedPath, baseName)

		byteKey := []byte(key)
		nonce, err := EncryptSegment(file, outputFileName, byteKey)
		if err != nil {
			return nil, err
		}

		metadata.Segments = append(metadata.Segments, dto.SegmentMetadata{
			Filename: fmt.Sprintf("/encrypted-hls/%s/%s", fileName, baseName),
			Nonce:    fmt.Sprintf("%x", nonce),
			Index:    i,
		})
	}

	metadata.TotalSegments = len(files)

	return &metadata, nil
}
