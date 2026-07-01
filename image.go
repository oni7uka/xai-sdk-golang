package xai

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"go.opentelemetry.io/otel/codes"
)

type ImageFormat = xaipb.ImageFormat

const (
	ImageFormatBase64 = xaipb.ImageFormat_IMG_FORMAT_BASE64
	ImageFormatURL    = xaipb.ImageFormat_IMG_FORMAT_URL
)

type ImageAspectRatio = xaipb.ImageAspectRatio

const (
	ImageAspectRatio1x1    = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_1_1
	ImageAspectRatio3x4    = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_3_4
	ImageAspectRatio4x3    = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_4_3
	ImageAspectRatio9x16   = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_9_16
	ImageAspectRatio16x9   = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_16_9
	ImageAspectRatio2x3    = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_2_3
	ImageAspectRatio3x2    = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_3_2
	ImageAspectRatioAuto   = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_AUTO
	ImageAspectRatio9x19_5 = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_9_19_5
	ImageAspectRatio19_5x9 = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_19_5_9
	ImageAspectRatio9x20   = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_9_20
	ImageAspectRatio20x9   = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_20_9
	ImageAspectRatio1x2    = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_1_2
	ImageAspectRatio2x1    = xaipb.ImageAspectRatio_IMG_ASPECT_RATIO_2_1
)

type ImageResolution = xaipb.ImageResolution

const (
	ImageResolution1K = xaipb.ImageResolution_IMG_RESOLUTION_1K
	ImageResolution2K = xaipb.ImageResolution_IMG_RESOLUTION_2K
)

type ImageRequestOption interface {
	applyImageRequest(*imageRequestConfig) error
}

type imageRequestOptionFunc func(*imageRequestConfig) error

func (f imageRequestOptionFunc) applyImageRequest(cfg *imageRequestConfig) error {
	return f(cfg)
}

type imageRequestConfig struct {
	batchRequestID  string
	imageURL        string
	imageURLSet     bool
	imageFileID     string
	imageFileIDSet  bool
	imageURLs       []string
	imageURLsSet    bool
	imageFileIDs    []string
	imageFileIDsSet bool
	user            string
	format          ImageFormat
	formatSet       bool
	aspectRatio     ImageAspectRatio
	aspectRatioSet  bool
	resolution      ImageResolution
	resolutionSet   bool
	storageOptions  *xaipb.StorageOptions
}

func WithImageBatchRequestID(id string) ImageRequestOption {
	return imageRequestOptionFunc(func(cfg *imageRequestConfig) error {
		cfg.batchRequestID = id
		return nil
	})
}

func WithImageURL(url string) ImageRequestOption {
	return imageRequestOptionFunc(func(cfg *imageRequestConfig) error {
		cfg.imageURL = url
		cfg.imageURLSet = true
		return nil
	})
}

func WithImageFileID(id string) ImageRequestOption {
	return imageRequestOptionFunc(func(cfg *imageRequestConfig) error {
		cfg.imageFileID = id
		cfg.imageFileIDSet = true
		return nil
	})
}

func WithImageURLs(urls ...string) ImageRequestOption {
	return imageRequestOptionFunc(func(cfg *imageRequestConfig) error {
		cfg.imageURLs = append([]string(nil), urls...)
		cfg.imageURLsSet = true
		return nil
	})
}

func WithImageFileIDs(ids ...string) ImageRequestOption {
	return imageRequestOptionFunc(func(cfg *imageRequestConfig) error {
		cfg.imageFileIDs = append([]string(nil), ids...)
		cfg.imageFileIDsSet = true
		return nil
	})
}

func WithImageUser(user string) ImageRequestOption {
	return imageRequestOptionFunc(func(cfg *imageRequestConfig) error {
		cfg.user = user
		return nil
	})
}

func WithImageFormat(format ImageFormat) ImageRequestOption {
	return imageRequestOptionFunc(func(cfg *imageRequestConfig) error {
		cfg.format = format
		cfg.formatSet = true
		return nil
	})
}

func WithImageAspectRatio(aspectRatio ImageAspectRatio) ImageRequestOption {
	return imageRequestOptionFunc(func(cfg *imageRequestConfig) error {
		cfg.aspectRatio = aspectRatio
		cfg.aspectRatioSet = true
		return nil
	})
}

func WithImageResolution(resolution ImageResolution) ImageRequestOption {
	return imageRequestOptionFunc(func(cfg *imageRequestConfig) error {
		cfg.resolution = resolution
		cfg.resolutionSet = true
		return nil
	})
}

func WithImageStorageOptions(options *xaipb.StorageOptions) ImageRequestOption {
	return imageRequestOptionFunc(func(cfg *imageRequestConfig) error {
		cfg.storageOptions = options
		return nil
	})
}

type StorageOption interface {
	applyStorage(*xaipb.StorageOptions)
}

type storageOptionFunc func(*xaipb.StorageOptions)

func (f storageOptionFunc) applyStorage(options *xaipb.StorageOptions) {
	f(options)
}

func ImageStorage(filename string, options ...StorageOption) *xaipb.StorageOptions {
	storage := &xaipb.StorageOptions{Filename: filename}
	for _, option := range options {
		if option != nil {
			option.applyStorage(storage)
		}
	}
	return storage
}

func WithStorageExpiresAfter(seconds int64) StorageOption {
	return storageOptionFunc(func(options *xaipb.StorageOptions) {
		options.ExpiresAfter = int64Ptr(seconds)
	})
}

func WithPublicURL(expiresAfter ...int64) StorageOption {
	return storageOptionFunc(func(options *xaipb.StorageOptions) {
		options.PublicUrl = &xaipb.PublicUrlOptions{}
		if len(expiresAfter) > 0 {
			options.PublicUrl.ExpiresAfter = int64Ptr(expiresAfter[0])
		}
	})
}

func (s *ImageService) Prepare(prompt, model string, options ...ImageRequestOption) (*xaipb.BatchRequest, error) {
	req, cfg, err := makeGenerateImageRequest(prompt, model, 1, options...)
	if err != nil {
		return nil, err
	}
	return &xaipb.BatchRequest{
		BatchRequestId: stringPtr(cfg.batchRequestID),
		Request:        &xaipb.BatchRequest_ImageRequest{ImageRequest: req},
	}, nil
}

func (s *ImageService) Sample(ctx context.Context, prompt, model string, options ...ImageRequestOption) (*ImageResponse, error) {
	req, _, err := makeGenerateImageRequest(prompt, model, 1, options...)
	if err != nil {
		return nil, err
	}
	ctx, span := startImageSpan(ctx, "sample", req)
	defer span.End()

	response, err := s.imageClient().GenerateImage(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	result := newImageResponse(response, 0)
	span.SetAttributes(imageSpanResponseAttributes(req, result)...)
	return result, nil
}

// Deprecated: use Sample.
func (s *ImageService) SampleBatch(ctx context.Context, prompt, model string, n int, options ...ImageRequestOption) ([]*ImageResponse, error) {
	req, _, err := makeGenerateImageRequest(prompt, model, n, options...)
	if err != nil {
		return nil, err
	}
	ctx, span := startImageSpan(ctx, "sample_batch", req)
	defer span.End()

	response, err := s.imageClient().GenerateImage(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	responses := make([]*ImageResponse, n)
	for i := range responses {
		responses[i] = newImageResponse(response, i)
	}
	span.SetAttributes(imageSpanResponseAttributes(req, responses...)...)
	return responses, nil
}

func (s *ImageService) imageClient() xaipb.ImageClient {
	return xaipb.NewImageClient(s.conn)
}

func makeGenerateImageRequest(prompt, model string, n int, options ...ImageRequestOption) (*xaipb.GenerateImageRequest, imageRequestConfig, error) {
	cfg := imageRequestConfig{}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyImageRequest(&cfg); err != nil {
			return nil, cfg, err
		}
	}
	if err := validateImageInputs(cfg); err != nil {
		return nil, cfg, err
	}
	if n < 1 {
		return nil, cfg, fmt.Errorf("%w: image count must be at least 1", ErrInvalidOption)
	}
	count := int32(n)
	format := ImageFormatURL
	if cfg.formatSet {
		format = cfg.format
	}
	req := &xaipb.GenerateImageRequest{
		Prompt: prompt,
		Model:  model,
		N:      &count,
		User:   cfg.user,
		Format: format,
	}
	if cfg.imageURLSet {
		req.Image = imageURLContent(cfg.imageURL)
	} else if cfg.imageFileIDSet {
		req.Image = imageFileIDContent(cfg.imageFileID)
	}
	if cfg.imageFileIDsSet {
		for _, id := range cfg.imageFileIDs {
			req.Images = append(req.Images, imageFileIDContent(id))
		}
	}
	if cfg.imageURLsSet {
		for _, url := range cfg.imageURLs {
			req.Images = append(req.Images, imageURLContent(url))
		}
	}
	if cfg.aspectRatioSet {
		req.AspectRatio = imageAspectRatioPtr(cfg.aspectRatio)
	}
	if cfg.resolutionSet {
		req.Resolution = imageResolutionPtr(cfg.resolution)
	}
	if cfg.storageOptions != nil {
		req.StorageOptions = cfg.storageOptions
	}
	return req, cfg, nil
}

func validateImageInputs(cfg imageRequestConfig) error {
	if cfg.imageURLSet && cfg.imageFileIDSet {
		return fmt.Errorf("%w: only one of image URL or image file ID can be set", ErrInvalidOption)
	}
	hasSingle := cfg.imageURLSet || cfg.imageFileIDSet
	hasMulti := cfg.imageURLsSet || cfg.imageFileIDsSet
	if hasSingle && hasMulti {
		return fmt.Errorf("%w: only one of single image input or multi image inputs can be set", ErrInvalidOption)
	}
	return nil
}

func imageURLContent(url string) *xaipb.ImageUrlContent {
	return &xaipb.ImageUrlContent{
		Detail: xaipb.ImageDetail_DETAIL_AUTO,
		Source: &xaipb.ImageUrlContent_ImageUrl{
			ImageUrl: url,
		},
	}
}

func imageFileIDContent(id string) *xaipb.ImageUrlContent {
	return &xaipb.ImageUrlContent{
		Detail: xaipb.ImageDetail_DETAIL_AUTO,
		Source: &xaipb.ImageUrlContent_FileId{
			FileId: id,
		},
	}
}

type ImageResponse struct {
	raw   *xaipb.ImageResponse
	index int
}

func newImageResponse(raw *xaipb.ImageResponse, index int) *ImageResponse {
	return &ImageResponse{raw: raw, index: index}
}

func (r *ImageResponse) Raw() *xaipb.ImageResponse {
	if r == nil {
		return nil
	}
	return r.raw
}

func (r *ImageResponse) Model() string {
	if r == nil || r.raw == nil {
		return ""
	}
	return r.raw.GetModel()
}

func (r *ImageResponse) Usage() *xaipb.SamplingUsage {
	if r == nil || r.raw == nil {
		return nil
	}
	return r.raw.GetUsage()
}

func (r *ImageResponse) CostUSD() *float64 {
	return CostUSDFromUsage(r.Usage())
}

// Deprecated: the Python SDK keeps this accessor but the server no longer populates it.
func (r *ImageResponse) Prompt() string {
	return ""
}

func (r *ImageResponse) RespectModeration() bool {
	return r.image().GetRespectModeration()
}

func (r *ImageResponse) URL() (string, error) {
	image := r.image()
	url := image.GetUrl()
	if url == "" {
		if !image.GetRespectModeration() {
			return "", fmt.Errorf("image did not respect moderation rules; URL is not available")
		}
		return "", fmt.Errorf("image was not returned via URL and cannot be fetched")
	}
	return url, nil
}

func (r *ImageResponse) Base64() (string, error) {
	image := r.image()
	value := image.GetBase64()
	if value == "" {
		if !image.GetRespectModeration() {
			return "", fmt.Errorf("image did not respect moderation rules; base64 is not available")
		}
		return "", fmt.Errorf("image was not returned via base64")
	}
	return value, nil
}

func (r *ImageResponse) FileOutput() *xaipb.FileOutput {
	return r.image().GetFileOutput()
}

func (r *ImageResponse) StorageError() string {
	return r.image().GetStorageError()
}

func (r *ImageResponse) PublicURL() string {
	return r.FileOutput().GetPublicUrl()
}

func (r *ImageResponse) PublicURLError() string {
	return r.FileOutput().GetPublicUrlError()
}

func (r *ImageResponse) Image(ctx context.Context) ([]byte, error) {
	image := r.image()
	if encoded := image.GetBase64(); encoded != "" {
		return decodeImageBase64(encoded)
	}
	if url := image.GetUrl(); url != "" {
		return fetchImage(ctx, url)
	}
	return nil, fmt.Errorf("image was not returned via URL or base64")
}

func (r *ImageResponse) image() *xaipb.GeneratedImage {
	if r == nil || r.raw == nil || r.index < 0 || r.index >= len(r.raw.GetImages()) {
		return nil
	}
	return r.raw.GetImages()[r.index]
}

func decodeImageBase64(encoded string) ([]byte, error) {
	_, payload, ok := strings.Cut(encoded, "base64,")
	if !ok {
		return nil, fmt.Errorf("image base64 data missing base64 prefix")
	}
	return base64.StdEncoding.DecodeString(payload)
}

func fetchImage(ctx context.Context, url string) ([]byte, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "XaiSdk/"+Version)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("image fetch failed: %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func stringPtr(value string) *string {
	return &value
}

func int64Ptr(value int64) *int64 {
	return &value
}

func imageAspectRatioPtr(value ImageAspectRatio) *ImageAspectRatio {
	return &value
}

func imageResolutionPtr(value ImageResolution) *ImageResolution {
	return &value
}
