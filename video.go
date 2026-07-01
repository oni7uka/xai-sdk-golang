package xai

import (
	"context"
	"fmt"
	"time"

	xaipb "github.com/xai-org/xai-sdk-golang/proto/xai_api"
	"go.opentelemetry.io/otel/codes"
)

type VideoAspectRatio = xaipb.VideoAspectRatio

const (
	VideoAspectRatio1x1  = xaipb.VideoAspectRatio_VIDEO_ASPECT_RATIO_1_1
	VideoAspectRatio16x9 = xaipb.VideoAspectRatio_VIDEO_ASPECT_RATIO_16_9
	VideoAspectRatio9x16 = xaipb.VideoAspectRatio_VIDEO_ASPECT_RATIO_9_16
	VideoAspectRatio4x3  = xaipb.VideoAspectRatio_VIDEO_ASPECT_RATIO_4_3
	VideoAspectRatio3x4  = xaipb.VideoAspectRatio_VIDEO_ASPECT_RATIO_3_4
	VideoAspectRatio3x2  = xaipb.VideoAspectRatio_VIDEO_ASPECT_RATIO_3_2
	VideoAspectRatio2x3  = xaipb.VideoAspectRatio_VIDEO_ASPECT_RATIO_2_3
)

type VideoResolution = xaipb.VideoResolution

const (
	VideoResolution480P = xaipb.VideoResolution_VIDEO_RESOLUTION_480P
	VideoResolution720P = xaipb.VideoResolution_VIDEO_RESOLUTION_720P
)

type VideoOption interface {
	applyVideo(*videoConfig) error
}

type videoOptionFunc func(*videoConfig) error

func (f videoOptionFunc) applyVideo(cfg *videoConfig) error {
	return f(cfg)
}

type videoConfig struct {
	batchRequestID        string
	imageURL              string
	imageURLSet           bool
	imageFileID           string
	imageFileIDSet        bool
	videoURL              string
	videoURLSet           bool
	videoFileID           string
	videoFileIDSet        bool
	duration              int32
	durationSet           bool
	aspectRatio           VideoAspectRatio
	aspectRatioSet        bool
	resolution            VideoResolution
	resolutionSet         bool
	referenceImageURLs    []string
	referenceImageURLsSet bool
	referenceImageFileIDs []string
	referenceFileIDsSet   bool
	storageOptions        *xaipb.StorageOptions
	pollTimeout           time.Duration
	pollTimeoutSet        bool
	pollInterval          time.Duration
	pollIntervalSet       bool
}

func WithVideoBatchRequestID(id string) VideoOption {
	return videoOptionFunc(func(cfg *videoConfig) error {
		cfg.batchRequestID = id
		return nil
	})
}

func WithVideoImageURL(url string) VideoOption {
	return videoOptionFunc(func(cfg *videoConfig) error {
		cfg.imageURL = url
		cfg.imageURLSet = true
		return nil
	})
}

func WithVideoImageFileID(id string) VideoOption {
	return videoOptionFunc(func(cfg *videoConfig) error {
		cfg.imageFileID = id
		cfg.imageFileIDSet = true
		return nil
	})
}

func WithVideoURL(url string) VideoOption {
	return videoOptionFunc(func(cfg *videoConfig) error {
		cfg.videoURL = url
		cfg.videoURLSet = true
		return nil
	})
}

func WithVideoFileID(id string) VideoOption {
	return videoOptionFunc(func(cfg *videoConfig) error {
		cfg.videoFileID = id
		cfg.videoFileIDSet = true
		return nil
	})
}

func WithVideoDuration(seconds int) VideoOption {
	return videoOptionFunc(func(cfg *videoConfig) error {
		cfg.duration = int32(seconds)
		cfg.durationSet = true
		return nil
	})
}

func WithVideoAspectRatio(aspectRatio VideoAspectRatio) VideoOption {
	return videoOptionFunc(func(cfg *videoConfig) error {
		cfg.aspectRatio = aspectRatio
		cfg.aspectRatioSet = true
		return nil
	})
}

func WithVideoResolution(resolution VideoResolution) VideoOption {
	return videoOptionFunc(func(cfg *videoConfig) error {
		cfg.resolution = resolution
		cfg.resolutionSet = true
		return nil
	})
}

func WithVideoReferenceImageURLs(urls ...string) VideoOption {
	return videoOptionFunc(func(cfg *videoConfig) error {
		cfg.referenceImageURLs = append([]string(nil), urls...)
		cfg.referenceImageURLsSet = true
		return nil
	})
}

func WithVideoReferenceImageFileIDs(ids ...string) VideoOption {
	return videoOptionFunc(func(cfg *videoConfig) error {
		cfg.referenceImageFileIDs = append([]string(nil), ids...)
		cfg.referenceFileIDsSet = true
		return nil
	})
}

func WithVideoStorageOptions(options *xaipb.StorageOptions) VideoOption {
	return videoOptionFunc(func(cfg *videoConfig) error {
		cfg.storageOptions = options
		return nil
	})
}

func WithVideoPollTimeout(timeout time.Duration) VideoOption {
	return videoOptionFunc(func(cfg *videoConfig) error {
		cfg.pollTimeout = timeout
		cfg.pollTimeoutSet = true
		return nil
	})
}

func WithVideoPollInterval(interval time.Duration) VideoOption {
	return videoOptionFunc(func(cfg *videoConfig) error {
		cfg.pollInterval = interval
		cfg.pollIntervalSet = true
		return nil
	})
}

type VideoGenerationError struct {
	Code    string
	Message string
}

func (e *VideoGenerationError) Error() string {
	if e == nil {
		return ErrVideoGenerationFailed.Error()
	}
	return fmt.Sprintf("%s [%s]: %s", ErrVideoGenerationFailed, e.Code, e.Message)
}

func (e *VideoGenerationError) Is(target error) bool {
	return target == ErrVideoGenerationFailed
}

func (s *VideoService) Prepare(prompt, model string, options ...VideoOption) (*xaipb.BatchRequest, error) {
	req, cfg, err := makeGenerateVideoRequest(prompt, model, options...)
	if err != nil {
		return nil, err
	}
	return &xaipb.BatchRequest{
		BatchRequestId: stringPtr(cfg.batchRequestID),
		Request:        &xaipb.BatchRequest_VideoRequest{VideoRequest: req},
	}, nil
}

func (s *VideoService) PrepareExtension(prompt, model string, options ...VideoOption) (*xaipb.BatchRequest, error) {
	req, cfg, err := makeExtendVideoRequest(prompt, model, options...)
	if err != nil {
		return nil, err
	}
	return &xaipb.BatchRequest{
		BatchRequestId: stringPtr(cfg.batchRequestID),
		Request:        &xaipb.BatchRequest_VideoExtensionRequest{VideoExtensionRequest: req},
	}, nil
}

func (s *VideoService) Start(ctx context.Context, prompt, model string, options ...VideoOption) (*xaipb.StartDeferredResponse, error) {
	req, _, err := makeGenerateVideoRequest(prompt, model, options...)
	if err != nil {
		return nil, err
	}
	ctx, span := startVideoSpan(ctx, "start", req)
	defer span.End()

	start, err := s.videoClient().GenerateVideo(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	return start, nil
}

func (s *VideoService) Get(ctx context.Context, requestID string) (*xaipb.GetDeferredVideoResponse, error) {
	return s.videoClient().GetDeferredVideo(ctx, &xaipb.GetDeferredVideoRequest{RequestId: requestID})
}

func (s *VideoService) Generate(ctx context.Context, prompt, model string, options ...VideoOption) (*VideoResponse, error) {
	req, cfg, err := makeGenerateVideoRequest(prompt, model, options...)
	if err != nil {
		return nil, err
	}
	ctx, span := startVideoSpan(ctx, "generate", req)
	defer span.End()

	start, err := s.videoClient().GenerateVideo(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	response, err := s.pollVideo(ctx, start.GetRequestId(), pollConfigFromVideoConfig(cfg), "Video generation failed with no error details.")
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	span.SetAttributes(videoSpanResponseAttributes(req, response)...)
	return response, nil
}

func (s *VideoService) ExtendStart(ctx context.Context, prompt, model string, options ...VideoOption) (*xaipb.StartDeferredResponse, error) {
	req, _, err := makeExtendVideoRequest(prompt, model, options...)
	if err != nil {
		return nil, err
	}
	ctx, span := startVideoExtendSpan(ctx, "extend_start", req)
	defer span.End()

	start, err := s.videoClient().ExtendVideo(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	return start, nil
}

func (s *VideoService) Extend(ctx context.Context, prompt, model string, options ...VideoOption) (*VideoResponse, error) {
	req, cfg, err := makeExtendVideoRequest(prompt, model, options...)
	if err != nil {
		return nil, err
	}
	ctx, span := startVideoExtendSpan(ctx, "extend", req)
	defer span.End()

	start, err := s.videoClient().ExtendVideo(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	response, err := s.pollVideo(ctx, start.GetRequestId(), pollConfigFromVideoConfig(cfg), "Video extension failed with no error details.")
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	span.SetAttributes(videoExtendSpanResponseAttributes(req, response)...)
	return response, nil
}

func (s *VideoService) videoClient() xaipb.VideoClient {
	return xaipb.NewVideoClient(s.conn)
}

func (s *VideoService) pollVideo(ctx context.Context, requestID string, cfg pollConfig, failedFallback string) (*VideoResponse, error) {
	start := time.Now()
	for {
		result, err := s.videoClient().GetDeferredVideo(ctx, &xaipb.GetDeferredVideoRequest{RequestId: requestID})
		if err != nil {
			return nil, err
		}
		switch result.GetStatus() {
		case xaipb.DeferredStatus_DONE:
			if result.GetResponse() == nil {
				return nil, fmt.Errorf("%w: deferred request completed but no response was returned", ErrInvalidOption)
			}
			return newVideoResponse(result.GetResponse()), nil
		case xaipb.DeferredStatus_EXPIRED:
			return nil, fmt.Errorf("%w: deferred video request expired", ErrPollingExpired)
		case xaipb.DeferredStatus_FAILED:
			return nil, videoGenerationError(result.GetResponse(), failedFallback)
		case xaipb.DeferredStatus_PENDING:
			// Keep polling below.
		default:
			// Python warns on unknown statuses and keeps polling until timeout.
		}
		sleep, err := nextPollSleep(start, cfg)
		if err != nil {
			return nil, err
		}
		timer := time.NewTimer(sleep)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

func videoGenerationError(response *xaipb.VideoResponse, fallbackMessage string) error {
	if response != nil && response.GetError() != nil {
		return &VideoGenerationError{
			Code:    response.GetError().GetCode(),
			Message: response.GetError().GetMessage(),
		}
	}
	return &VideoGenerationError{Code: "UNKNOWN", Message: fallbackMessage}
}

func makeGenerateVideoRequest(prompt, model string, options ...VideoOption) (*xaipb.GenerateVideoRequest, videoConfig, error) {
	cfg, err := newVideoConfig(options...)
	if err != nil {
		return nil, cfg, err
	}
	if err := validateVideoInputs(cfg); err != nil {
		return nil, cfg, err
	}
	req := &xaipb.GenerateVideoRequest{
		Prompt: prompt,
		Model:  model,
	}
	if cfg.imageURLSet {
		req.Image = imageURLContent(cfg.imageURL)
	} else if cfg.imageFileIDSet {
		req.Image = imageFileIDContent(cfg.imageFileID)
	}
	if cfg.videoURLSet {
		req.Video = videoURLContent(cfg.videoURL)
	} else if cfg.videoFileIDSet {
		req.Video = videoFileIDContent(cfg.videoFileID)
	}
	if cfg.durationSet {
		req.Duration = videoInt32Ptr(cfg.duration)
	}
	if cfg.aspectRatioSet {
		req.AspectRatio = videoAspectRatioPtr(cfg.aspectRatio)
	}
	if cfg.resolutionSet {
		req.Resolution = videoResolutionPtr(cfg.resolution)
	}
	for _, id := range cfg.referenceImageFileIDs {
		req.ReferenceImages = append(req.ReferenceImages, imageFileIDContent(id))
	}
	for _, url := range cfg.referenceImageURLs {
		req.ReferenceImages = append(req.ReferenceImages, imageURLContent(url))
	}
	if cfg.storageOptions != nil {
		req.StorageOptions = cfg.storageOptions
	}
	return req, cfg, nil
}

func makeExtendVideoRequest(prompt, model string, options ...VideoOption) (*xaipb.ExtendVideoRequest, videoConfig, error) {
	cfg, err := newVideoConfig(options...)
	if err != nil {
		return nil, cfg, err
	}
	if err := validateVideoInputs(cfg); err != nil {
		return nil, cfg, err
	}
	if cfg.imageURLSet || cfg.imageFileIDSet || cfg.aspectRatioSet || cfg.resolutionSet || cfg.referenceImageURLsSet || cfg.referenceFileIDsSet {
		return nil, cfg, fmt.Errorf("%w: video extension only accepts video input, duration, storage, and polling options", ErrInvalidOption)
	}
	if !cfg.videoURLSet && !cfg.videoFileIDSet {
		return nil, cfg, fmt.Errorf("%w: one of video URL or video file ID must be set", ErrInvalidOption)
	}
	req := &xaipb.ExtendVideoRequest{
		Prompt: prompt,
		Model:  model,
	}
	if cfg.videoURLSet {
		req.Video = videoURLContent(cfg.videoURL)
	} else {
		req.Video = videoFileIDContent(cfg.videoFileID)
	}
	if cfg.durationSet {
		req.Duration = videoInt32Ptr(cfg.duration)
	}
	if cfg.storageOptions != nil {
		req.StorageOptions = cfg.storageOptions
	}
	return req, cfg, nil
}

func newVideoConfig(options ...VideoOption) (videoConfig, error) {
	cfg := videoConfig{}
	for _, option := range options {
		if option == nil {
			continue
		}
		if err := option.applyVideo(&cfg); err != nil {
			return videoConfig{}, err
		}
	}
	return cfg, nil
}

func validateVideoInputs(cfg videoConfig) error {
	if cfg.imageURLSet && cfg.imageFileIDSet {
		return fmt.Errorf("%w: only one of image URL or image file ID can be set", ErrInvalidOption)
	}
	if cfg.videoURLSet && cfg.videoFileIDSet {
		return fmt.Errorf("%w: only one of video URL or video file ID can be set", ErrInvalidOption)
	}
	return nil
}

func pollConfigFromVideoConfig(cfg videoConfig) pollConfig {
	poll := pollConfig{
		timeout:  defaultPollTimeout,
		interval: defaultPollInterval,
	}
	if cfg.pollTimeoutSet {
		poll.timeout = cfg.pollTimeout
	}
	if cfg.pollIntervalSet {
		poll.interval = cfg.pollInterval
	}
	return poll
}

func videoURLContent(url string) *xaipb.VideoUrlContent {
	return &xaipb.VideoUrlContent{
		Source: &xaipb.VideoUrlContent_Url{Url: url},
	}
}

func videoFileIDContent(id string) *xaipb.VideoUrlContent {
	return &xaipb.VideoUrlContent{
		Source: &xaipb.VideoUrlContent_FileId{FileId: id},
	}
}

type VideoResponse struct {
	raw *xaipb.VideoResponse
}

func newVideoResponse(raw *xaipb.VideoResponse) *VideoResponse {
	return &VideoResponse{raw: raw}
}

func (r *VideoResponse) Raw() *xaipb.VideoResponse {
	if r == nil {
		return nil
	}
	return r.raw
}

func (r *VideoResponse) Model() string {
	if r == nil || r.raw == nil {
		return ""
	}
	return r.raw.GetModel()
}

func (r *VideoResponse) Usage() *xaipb.SamplingUsage {
	if r == nil || r.raw == nil {
		return nil
	}
	return r.raw.GetUsage()
}

func (r *VideoResponse) CostUSD() *float64 {
	return CostUSDFromUsage(r.Usage())
}

func (r *VideoResponse) RespectModeration() bool {
	video := r.video()
	if video == nil {
		return true
	}
	return video.GetRespectModeration()
}

func (r *VideoResponse) URL() (string, error) {
	video := r.video()
	url := video.GetUrl()
	if url == "" {
		if !r.RespectModeration() {
			return "", fmt.Errorf("video did not respect moderation rules; URL is not available")
		}
		return "", fmt.Errorf("video URL missing from response")
	}
	return url, nil
}

func (r *VideoResponse) Duration() int32 {
	return r.video().GetDuration()
}

func (r *VideoResponse) FileOutput() *xaipb.FileOutput {
	return r.video().GetFileOutput()
}

func (r *VideoResponse) StorageError() string {
	return r.video().GetStorageError()
}

func (r *VideoResponse) PublicURL() string {
	return r.FileOutput().GetPublicUrl()
}

func (r *VideoResponse) PublicURLError() string {
	return r.FileOutput().GetPublicUrlError()
}

func (r *VideoResponse) video() *xaipb.GeneratedVideo {
	if r == nil || r.raw == nil || r.raw.GetVideo() == nil {
		return nil
	}
	return r.raw.GetVideo()
}

func videoInt32Ptr(value int32) *int32 {
	return &value
}

func videoAspectRatioPtr(value VideoAspectRatio) *VideoAspectRatio {
	return &value
}

func videoResolutionPtr(value VideoResolution) *VideoResolution {
	return &value
}
