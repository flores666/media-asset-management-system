package media

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

type Processor interface {
	Probe(ctx context.Context, input InputRef) (*ProbeExecutionResult, error)
	Proxy(ctx context.Context, input InputRef, profile string) ([]ProducedFile, error)
	HLS(ctx context.Context, input InputRef, profile string) ([]ProducedFile, error)
	DASH(ctx context.Context, input InputRef, profile string) ([]ProducedFile, error)
	Thumbnails(ctx context.Context, input InputRef, profile string) ([]ProducedFile, error)
}

type InputRef struct {
	Bucket    string
	ObjectKey string
}

type ProbeExecutionResult struct {
	ContainerName *string
	FormatName    *string
	DurationMs    *int64
	Bitrate       *int64
	SizeBytes     *int64
	VideoStreams  json.RawMessage
	AudioStreams  json.RawMessage
	RawOutput     json.RawMessage
}

type ProducedFile struct {
	OutputType string
	Bucket     string
	ObjectKey  string
	MimeType   *string
	SizeBytes  *int64
	Width      *int32
	Height     *int32
	Bitrate    *int64
	DurationMs *int64
	Checksum   *string
	Metadata   json.RawMessage
}

type FFmpegProcessor struct {
	ffmpegBin  string
	ffprobeBin string

	workspaceDir string
	outputRoot   string

	storage InputOutputStorage

	timeoutProbe      time.Duration
	timeoutProxy      time.Duration
	timeoutStreaming  time.Duration
	timeoutThumbnails time.Duration
}

func NewFFmpegProcessor(
	ffmpegBin string,
	ffprobeBin string,
	workspaceDir string,
	outputRoot string,
	storage InputOutputStorage,
) *FFmpegProcessor {
	if ffmpegBin == "" {
		ffmpegBin = "ffmpeg"
	}
	if ffprobeBin == "" {
		ffprobeBin = "ffprobe"
	}
	if workspaceDir == "" {
		workspaceDir = os.TempDir()
	}
	if outputRoot == "" {
		outputRoot = filepath.Join(workspaceDir, "transcode-output")
	}

	return &FFmpegProcessor{
		ffmpegBin:         ffmpegBin,
		ffprobeBin:        ffprobeBin,
		workspaceDir:      workspaceDir,
		outputRoot:        outputRoot,
		storage:           storage,
		timeoutProbe:      30 * time.Second,
		timeoutProxy:      30 * time.Minute,
		timeoutStreaming:  60 * time.Minute,
		timeoutThumbnails: 10 * time.Minute,
	}
}

func (p *FFmpegProcessor) Probe(ctx context.Context, input InputRef) (*ProbeExecutionResult, error) {
	localInput, cleanup, err := p.storage.PrepareInput(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("prepare input for probe: %w", err)
	}
	defer cleanup()

	probeCtx, cancel := context.WithTimeout(ctx, p.timeoutProbe)
	defer cancel()

	args := []string{
		"-v", "error",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		localInput,
	}

	stdout, stderr, err := p.runCommand(probeCtx, p.ffprobeBin, args...)
	if err != nil {
		return nil, fmt.Errorf("ffprobe failed: %w; stderr=%s", err, stderr)
	}

	var raw ffprobeOutput
	if err := json.Unmarshal(stdout, &raw); err != nil {
		return nil, fmt.Errorf("unmarshal ffprobe output: %w", err)
	}

	videoStreams := make([]map[string]any, 0)
	audioStreams := make([]map[string]any, 0)

	for _, s := range raw.Streams {
		item := map[string]any{
			"index":       s.Index,
			"codec_name":  s.CodecName,
			"codec_type":  s.CodecType,
			"bit_rate":    s.BitRate,
			"profile":     s.Profile,
			"pix_fmt":     s.PixFmt,
			"sample_rate": s.SampleRate,
			"channels":    s.Channels,
			"width":       s.Width,
			"height":      s.Height,
			"field_order": s.FieldOrder,
		}

		if s.CodecType == "video" {
			item["avg_frame_rate"] = s.AvgFrameRate
			item["r_frame_rate"] = s.RFrameRate
			videoStreams = append(videoStreams, item)
		}

		if s.CodecType == "audio" {
			audioStreams = append(audioStreams, item)
		}
	}

	videoJSON, _ := json.Marshal(videoStreams)
	audioJSON, _ := json.Marshal(audioStreams)
	rawJSON := stdout

	var durationMs *int64
	var bitrate *int64
	var sizeBytes *int64
	var containerName *string
	var formatName *string

	if raw.Format.Duration != "" {
		if sec, err := strconv.ParseFloat(raw.Format.Duration, 64); err == nil {
			val := int64(sec * 1000)
			durationMs = &val
		}
	}
	if raw.Format.BitRate != "" {
		if v, err := strconv.ParseInt(raw.Format.BitRate, 10, 64); err == nil {
			bitrate = &v
		}
	}
	if raw.Format.Size != "" {
		if v, err := strconv.ParseInt(raw.Format.Size, 10, 64); err == nil {
			sizeBytes = &v
		}
	}
	if raw.Format.FormatName != "" {
		formatName = ptr(raw.Format.FormatName)
	}
	if raw.Format.FormatLongName != "" {
		containerName = ptr(raw.Format.FormatLongName)
	}

	return &ProbeExecutionResult{
		ContainerName: containerName,
		FormatName:    formatName,
		DurationMs:    durationMs,
		Bitrate:       bitrate,
		SizeBytes:     sizeBytes,
		VideoStreams:  videoJSON,
		AudioStreams:  audioJSON,
		RawOutput:     rawJSON,
	}, nil
}

func (p *FFmpegProcessor) Proxy(ctx context.Context, input InputRef, profile string) ([]ProducedFile, error) {
	localInput, cleanup, err := p.storage.PrepareInput(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("prepare input for proxy: %w", err)
	}
	defer cleanup()

	cfg := resolveProxyProfile(profile)

	jobDir, err := p.createJobDir("proxy")
	if err != nil {
		return nil, err
	}

	outputFile := filepath.Join(jobDir, "proxy.mp4")

	proxyCtx, cancel := context.WithTimeout(ctx, p.timeoutProxy)
	defer cancel()

	args := buildProxyArgs(localInput, outputFile, cfg)

	_, stderr, err := p.runCommand(proxyCtx, p.ffmpegBin, args...)
	if err != nil {
		return nil, fmt.Errorf("ffmpeg proxy failed: %w; stderr=%s", err, stderr)
	}

	uploaded, err := p.storage.PublishOutputFile(proxyCtx, PublishedFile{
		LocalPath:   outputFile,
		OutputType:  "proxy_mp4",
		BucketHint:  input.Bucket,
		ObjectKey:   buildDerivedObjectKey(input.ObjectKey, "proxy", "proxy.mp4"),
		ContentType: "video/mp4",
	})
	if err != nil {
		return nil, fmt.Errorf("publish proxy output: %w", err)
	}

	return []ProducedFile{
		{
			OutputType: "proxy_mp4",
			Bucket:     uploaded.Bucket,
			ObjectKey:  uploaded.ObjectKey,
			MimeType:   ptr("video/mp4"),
			SizeBytes:  uploaded.SizeBytes,
			Width:      ptr32(int32(cfg.Width)),
			Height:     ptr32(int32(cfg.Height)),
			Bitrate:    ptr64(cfg.VideoBitrate),
			Metadata: mustJSON(map[string]any{
				"profile":    cfg.Name,
				"container":  "mp4",
				"videoCodec": "h264",
				"audioCodec": "aac",
				"faststart":  true,
			}),
		},
	}, nil
}

func (p *FFmpegProcessor) HLS(ctx context.Context, input InputRef, profile string) ([]ProducedFile, error) {
	localInput, cleanup, err := p.storage.PrepareInput(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("prepare input for hls: %w", err)
	}
	defer cleanup()

	cfg := resolveStreamingProfile(profile)
	jobDir, err := p.createJobDir("hls")
	if err != nil {
		return nil, err
	}

	hlsCtx, cancel := context.WithTimeout(ctx, p.timeoutStreaming)
	defer cancel()

	var args []string
	switch cfg.Target {
	case StreamingTargetTV:
		args = buildHLSArgsTV(localInput, jobDir, cfg)
	default:
		args = buildHLSArgsBrowser(localInput, jobDir, cfg)
	}

	_, stderr, err := p.runCommand(hlsCtx, p.ffmpegBin, args...)
	if err != nil {
		return nil, fmt.Errorf("ffmpeg hls failed: %w; stderr=%s", err, stderr)
	}

	files, err := p.publishDirectoryOutputs(hlsCtx, input, jobDir, "hls", detectHLSContentType)
	if err != nil {
		return nil, err
	}
	return files, nil
}

func (p *FFmpegProcessor) DASH(ctx context.Context, input InputRef, profile string) ([]ProducedFile, error) {
	localInput, cleanup, err := p.storage.PrepareInput(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("prepare input for dash: %w", err)
	}
	defer cleanup()

	cfg := resolveStreamingProfile(profile)
	jobDir, err := p.createJobDir("dash")
	if err != nil {
		return nil, err
	}

	dashCtx, cancel := context.WithTimeout(ctx, p.timeoutStreaming)
	defer cancel()

	args := buildDASHArgs(localInput, jobDir, cfg)

	_, stderr, err := p.runCommand(dashCtx, p.ffmpegBin, args...)
	if err != nil {
		return nil, fmt.Errorf("ffmpeg dash failed: %w; stderr=%s", err, stderr)
	}

	files, err := p.publishDirectoryOutputs(dashCtx, input, jobDir, "dash", detectDASHContentType)
	if err != nil {
		return nil, err
	}
	return files, nil
}

func (p *FFmpegProcessor) Thumbnails(ctx context.Context, input InputRef, profile string) ([]ProducedFile, error) {
	localInput, cleanup, err := p.storage.PrepareInput(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("prepare input for thumbnails: %w", err)
	}
	defer cleanup()

	cfg := resolveThumbnailProfile(profile)

	jobDir, err := p.createJobDir("thumbs")
	if err != nil {
		return nil, err
	}

	thumbCtx, cancel := context.WithTimeout(ctx, p.timeoutThumbnails)
	defer cancel()

	posterFile := filepath.Join(jobDir, "poster.jpg")
	thumbPattern := filepath.Join(jobDir, "thumb_%03d.jpg")

	posterArgs := buildPosterArgs(localInput, posterFile, cfg)
	if _, stderr, err := p.runCommand(thumbCtx, p.ffmpegBin, posterArgs...); err != nil {
		return nil, fmt.Errorf("ffmpeg poster failed: %w; stderr=%s", err, stderr)
	}

	thumbArgs := buildThumbnailArgs(localInput, thumbPattern, cfg)
	if _, stderr, err := p.runCommand(thumbCtx, p.ffmpegBin, thumbArgs...); err != nil {
		return nil, fmt.Errorf("ffmpeg thumbnails failed: %w; stderr=%s", err, stderr)
	}

	files, err := p.publishDirectoryOutputs(thumbCtx, input, jobDir, "thumbnails", func(name string) string {
		return "image/jpeg"
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

func (p *FFmpegProcessor) runCommand(ctx context.Context, bin string, args ...string) ([]byte, string, error) {
	cmd := exec.CommandContext(ctx, bin, args...)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return stdout.Bytes(), stderr.String(), ctx.Err()
		}
		return stdout.Bytes(), stderr.String(), err
	}

	return stdout.Bytes(), stderr.String(), nil
}

func (p *FFmpegProcessor) createJobDir(prefix string) (string, error) {
	base := filepath.Join(p.outputRoot, prefix)
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", fmt.Errorf("mkdir base output dir: %w", err)
	}
	dir, err := os.MkdirTemp(base, prefix+"_")
	if err != nil {
		return "", fmt.Errorf("mktemp output dir: %w", err)
	}
	return dir, nil
}

func (p *FFmpegProcessor) publishDirectoryOutputs(
	ctx context.Context,
	input InputRef,
	dir string,
	outputGroup string,
	contentTypeFn func(name string) string,
) ([]ProducedFile, error) {
	var result []ProducedFile

	err := filepath.Walk(dir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}

		contentType := contentTypeFn(rel)
		outputType := detectProducedOutputType(rel)

		pub, err := p.storage.PublishOutputFile(ctx, PublishedFile{
			LocalPath:   path,
			OutputType:  outputType,
			BucketHint:  input.Bucket,
			ObjectKey:   buildDerivedObjectKey(input.ObjectKey, outputGroup, filepath.ToSlash(rel)),
			ContentType: contentType,
		})
		if err != nil {
			return err
		}

		result = append(result, ProducedFile{
			OutputType: outputType,
			Bucket:     pub.Bucket,
			ObjectKey:  pub.ObjectKey,
			MimeType:   ptr(contentType),
			SizeBytes:  pub.SizeBytes,
			Metadata: mustJSON(map[string]any{
				"group": outputGroup,
				"name":  rel,
			}),
		})

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("publish directory outputs: %w", err)
	}

	return result, nil
}
