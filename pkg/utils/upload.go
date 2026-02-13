package utils

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type UploadService struct {
	cld    *cloudinary.Cloudinary
	config *Config
}

type UploadResult struct {
	URL      string `json:"url"`
	PublicID string `json:"public_id"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Format   string `json:"format"`
	Size     int64  `json:"size"`
}

func NewUploadService(config *Config) (*UploadService, error) {
	if config.CDN.CloudName == "" || config.CDN.APIKey == "" || config.CDN.APISecret == "" {
		return nil, errors.New("CDN configuration is incomplete")
	}

	cld, err := cloudinary.NewFromParams(
		config.CDN.CloudName,
		config.CDN.APIKey,
		config.CDN.APISecret,
	)
	if err != nil {
		return nil, err
	}

	return &UploadService{
		cld:    cld,
		config: config,
	}, nil
}

func (s *UploadService) UploadImage(ctx context.Context, file multipart.File, filename, folder string) (*UploadResult, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	allowedExts := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
		".gif":  true,
	}

	if !allowedExts[ext] {
		return nil, errors.New("invalid file format, allowed: jpg, jpeg, png, webp, gif")
	}

	publicID := fmt.Sprintf("%s/%s-%s", folder, time.Now().Format("20060102"), uuid.New().String()[:8])

	uploadResult, err := s.cld.Upload.Upload(ctx, file, uploader.UploadParams{
		PublicID:     publicID,
		Folder:       folder,
		ResourceType: "image",
		Overwrite:    Bool(false),
	})

	if err != nil {
		Error("Failed to upload image to CDN", zap.Error(err))
		return nil, errors.New("failed to upload image to CDN")
	}

	return &UploadResult{
		URL:      uploadResult.SecureURL,
		PublicID: uploadResult.PublicID,
		Width:    uploadResult.Width,
		Height:   uploadResult.Height,
		Format:   uploadResult.Format,
		Size:     int64(uploadResult.Bytes),
	}, nil
}

func Bool(b bool) *bool {
	return &b
}

func ValidateImageFile(file multipart.File, header *multipart.FileHeader) error {
	maxSize := int64(5 * 1024 * 1024)
	if header.Size > maxSize {
		return errors.New("file size exceeds 5MB limit")
	}

	buffer := make([]byte, 512)
	_, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return errors.New("failed to read file")
	}

	file.Seek(0, 0)

	return nil
}
