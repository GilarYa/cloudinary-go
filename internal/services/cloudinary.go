package services

import (
	"context"
	"fmt"
	"mime/multipart"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/admin"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

type CloudinaryService struct {
	cld *cloudinary.Cloudinary
}

type UploadResult struct {
	PublicID     string `json:"public_id"`
	URL          string `json:"url"`
	SecureURL    string `json:"secure_url"`
	Format       string `json:"format"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	Bytes        int    `json:"bytes"`
	ResourceType string `json:"resource_type"`
}

type TransformOptions struct {
	Width   int    `json:"width,omitempty"`
	Height  int    `json:"height,omitempty"`
	Crop    string `json:"crop,omitempty"`
	Quality string `json:"quality,omitempty"`
	Format  string `json:"format,omitempty"`
	Effect  string `json:"effect,omitempty"`
}

func NewCloudinaryService(cloudName, apiKey, apiSecret string) *CloudinaryService {
	cld, _ := cloudinary.NewFromParams(cloudName, apiKey, apiSecret)
	return &CloudinaryService{cld: cld}
}

func (s *CloudinaryService) UploadImage(ctx context.Context, file multipart.File, filename string, folder string) (*UploadResult, error) {
	uploadParams := uploader.UploadParams{
		PublicID: filename,
		Folder:   folder,
	}

	result, err := s.cld.Upload.Upload(ctx, file, uploadParams)
	if err != nil {
		return nil, err
	}

	return &UploadResult{
		PublicID:     result.PublicID,
		URL:          result.URL,
		SecureURL:    result.SecureURL,
		Format:       result.Format,
		Width:        result.Width,
		Height:       result.Height,
		Bytes:        result.Bytes,
		ResourceType: result.ResourceType,
	}, nil
}

func (s *CloudinaryService) UploadVideo(ctx context.Context, file multipart.File, filename string, folder string) (*UploadResult, error) {
	uploadParams := uploader.UploadParams{
		PublicID:     filename,
		Folder:       folder,
		ResourceType: "video",
	}

	result, err := s.cld.Upload.Upload(ctx, file, uploadParams)
	if err != nil {
		return nil, err
	}

	return &UploadResult{
		PublicID:     result.PublicID,
		URL:          result.URL,
		SecureURL:    result.SecureURL,
		Format:       result.Format,
		Width:        result.Width,
		Height:       result.Height,
		Bytes:        result.Bytes,
		ResourceType: result.ResourceType,
	}, nil
}

func (s *CloudinaryService) GetTransformedURL(publicID string, options TransformOptions) (string, error) {
	// Build transformation parameters
	var transformations []string

	if options.Width > 0 {
		transformations = append(transformations, fmt.Sprintf("w_%d", options.Width))
	}
	if options.Height > 0 {
		transformations = append(transformations, fmt.Sprintf("h_%d", options.Height))
	}
	if options.Crop != "" {
		transformations = append(transformations, fmt.Sprintf("c_%s", options.Crop))
	}
	if options.Quality != "" {
		transformations = append(transformations, fmt.Sprintf("q_%s", options.Quality))
	}
	if options.Format != "" {
		transformations = append(transformations, fmt.Sprintf("f_%s", options.Format))
	}
	if options.Effect != "" {
		transformations = append(transformations, fmt.Sprintf("e_%s", options.Effect))
	}

	// Build URL manually
	baseURL := fmt.Sprintf("https://res.cloudinary.com/%s/image/upload", s.cld.Config.Cloud.CloudName)
	if len(transformations) > 0 {
		transformStr := ""
		for i, t := range transformations {
			if i > 0 {
				transformStr += ","
			}
			transformStr += t
		}
		return fmt.Sprintf("%s/%s/%s", baseURL, transformStr, publicID), nil
	}

	return fmt.Sprintf("%s/%s", baseURL, publicID), nil
}

func (s *CloudinaryService) DeleteAsset(ctx context.Context, publicID string, resourceType string) error {
	destroyParams := uploader.DestroyParams{
		PublicID:     publicID,
		ResourceType: resourceType,
	}

	_, err := s.cld.Upload.Destroy(ctx, destroyParams)
	return err
}

func (s *CloudinaryService) ListAssets(ctx context.Context, resourceType string, maxResults int) (interface{}, error) {
	listParams := admin.AssetsParams{
		MaxResults: maxResults,
	}

	result, err := s.cld.Admin.Assets(ctx, listParams)
	if err != nil {
		return nil, err
	}

	return result.Assets, nil
}

func (s *CloudinaryService) GetAssetInfo(ctx context.Context, publicID string, resourceType string) (*admin.AssetResult, error) {
	assetParams := admin.AssetParams{
		PublicID: publicID,
	}

	result, err := s.cld.Admin.Asset(ctx, assetParams)
	if err != nil {
		return nil, err
	}

	return result, nil
}
