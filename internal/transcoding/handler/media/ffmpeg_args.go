package media

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

func buildProxyArgs(input, output string, cfg ProxyProfile) []string {
	return []string{
		"-y",
		"-i", input,

		"-map", "0:v:0",
		"-map", "0:a:0?",
		"-sn",
		"-dn",

		"-c:v", "libx264",
		"-preset", cfg.Preset,
		"-profile:v", "high",
		"-pix_fmt", "yuv420p",
		"-movflags", "+faststart",
		"-crf", strconv.Itoa(cfg.CRF),
		"-b:v", strconv.FormatInt(cfg.VideoBitrate, 10),
		"-maxrate", strconv.FormatInt(cfg.MaxRate, 10),
		"-bufsize", strconv.FormatInt(cfg.BufSize, 10),

		"-vf", fmt.Sprintf("scale=w=%d:h=%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:black", cfg.Width, cfg.Height, cfg.Width, cfg.Height),

		"-c:a", "aac",
		"-b:a", cfg.AudioBitrate,
		"-ac", "2",
		"-ar", "48000",

		output,
	}
}

func buildHLSArgsBrowser(input, outDir string, cfg StreamingProfile) []string {
	masterName := filepath.Join(outDir, "master.m3u8")
	segPattern := filepath.Join(outDir, "v%v", "seg_%06d.m4s")
	initPattern := filepath.Join(outDir, "v%v", "init.mp4")
	mediaPattern := filepath.Join(outDir, "v%v", "index.m3u8")

	args := []string{
		"-y",
		"-i", input,
	}

	filterParts := make([]string, 0, len(cfg.Variants))
	varMapParts := make([]string, 0, len(cfg.Variants))

	fps := 25
	gop := fps * cfg.GOPSeconds

	for i, _ := range cfg.Variants {
		filterParts = append(filterParts,
			fmt.Sprintf("[0:v]split=%d%s", len(cfg.Variants), buildSplitTargets(len(cfg.Variants))))
		_ = i
		break
	}

	var scaleParts []string
	for i, v := range cfg.Variants {
		scaleParts = append(scaleParts,
			fmt.Sprintf("[v%d]scale=w=%d:h=%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:black[vout%d]",
				i, v.Width, v.Height, v.Width, v.Height, i))
		varMapParts = append(varMapParts, fmt.Sprintf("v:%d,a:%d,name:%s", i, i, v.Name))
	}

	filterComplex := buildHLSFilterComplex(len(cfg.Variants), scaleParts)

	args = append(args,
		"-filter_complex", filterComplex,
	)

	for i, v := range cfg.Variants {
		args = append(args,
			"-map", fmt.Sprintf("[vout%d]", i),
			"-map", "0:a:0?",
			fmt.Sprintf("-c:v:%d", i), cfg.VideoCodec,
			fmt.Sprintf("-preset:v:%d", i), cfg.Preset,
			fmt.Sprintf("-profile:v:%d", i), "high",
			fmt.Sprintf("-pix_fmt:v:%d", i), "yuv420p",
			fmt.Sprintf("-crf:v:%d", i), strconv.Itoa(cfg.CRF),
			fmt.Sprintf("-g:v:%d", i), strconv.Itoa(gop),
			fmt.Sprintf("-keyint_min:v:%d", i), strconv.Itoa(gop),
			fmt.Sprintf("-sc_threshold:v:%d", i), "0",
			fmt.Sprintf("-b:v:%d", i), v.VideoBitrate,
			fmt.Sprintf("-maxrate:v:%d", i), v.MaxRate,
			fmt.Sprintf("-bufsize:v:%d", i), v.BufSize,
			fmt.Sprintf("-c:a:%d", i), cfg.AudioCodec,
			fmt.Sprintf("-b:a:%d", i), v.AudioBitrate,
			fmt.Sprintf("-ac:a:%d", i), "2",
			fmt.Sprintf("-ar:a:%d", i), "48000",
		)
	}

	args = append(args,
		"-f", "hls",
		"-hls_time", strconv.Itoa(cfg.SegmentSeconds),
		"-hls_playlist_type", "vod",
		"-hls_flags", "independent_segments",
		"-hls_segment_type", "fmp4",
		"-hls_fmp4_init_filename", initPattern,
		"-hls_segment_filename", segPattern,
		"-master_pl_name", filepath.Base(masterName),
		"-var_stream_map", strings.Join(varMapParts, " "),
		mediaPattern,
	)

	return args
}

func buildHLSArgsTV(input, outDir string, cfg StreamingProfile) []string {
	masterName := filepath.Join(outDir, "master.m3u8")
	segPattern := filepath.Join(outDir, "v%v", "seg_%06d.ts")
	mediaPattern := filepath.Join(outDir, "v%v", "index.m3u8")

	args := []string{
		"-y",
		"-i", input,
	}

	filterComplex := buildHLSFilterComplexFromVariants(cfg.Variants)

	args = append(args, "-filter_complex", filterComplex)

	fps := 25
	gop := fps * cfg.GOPSeconds
	varMapParts := make([]string, 0, len(cfg.Variants))

	for i, v := range cfg.Variants {
		args = append(args,
			"-map", fmt.Sprintf("[vout%d]", i),
			"-map", "0:a:0?",
			fmt.Sprintf("-c:v:%d", i), cfg.VideoCodec,
			fmt.Sprintf("-preset:v:%d", i), cfg.Preset,
			fmt.Sprintf("-profile:v:%d", i), "high",
			fmt.Sprintf("-pix_fmt:v:%d", i), "yuv420p",
			fmt.Sprintf("-crf:v:%d", i), strconv.Itoa(cfg.CRF),
			fmt.Sprintf("-g:v:%d", i), strconv.Itoa(gop),
			fmt.Sprintf("-keyint_min:v:%d", i), strconv.Itoa(gop),
			fmt.Sprintf("-sc_threshold:v:%d", i), "0",
			fmt.Sprintf("-b:v:%d", i), v.VideoBitrate,
			fmt.Sprintf("-maxrate:v:%d", i), v.MaxRate,
			fmt.Sprintf("-bufsize:v:%d", i), v.BufSize,
			fmt.Sprintf("-c:a:%d", i), cfg.AudioCodec,
			fmt.Sprintf("-b:a:%d", i), v.AudioBitrate,
			fmt.Sprintf("-ac:a:%d", i), "2",
			fmt.Sprintf("-ar:a:%d", i), "48000",
		)
		varMapParts = append(varMapParts, fmt.Sprintf("v:%d,a:%d,name:%s", i, i, v.Name))
	}

	args = append(args,
		"-f", "hls",
		"-hls_time", strconv.Itoa(cfg.SegmentSeconds),
		"-hls_playlist_type", "vod",
		"-hls_flags", "independent_segments",
		"-hls_segment_type", "mpegts",
		"-hls_segment_filename", segPattern,
		"-master_pl_name", filepath.Base(masterName),
		"-var_stream_map", strings.Join(varMapParts, " "),
		mediaPattern,
	)

	return args
}

func buildDASHArgs(input, outDir string, cfg StreamingProfile) []string {
	mpdPath := filepath.Join(outDir, "manifest.mpd")
	args := []string{
		"-y",
		"-i", input,
		"-filter_complex", buildHLSFilterComplexFromVariants(cfg.Variants),
	}

	fps := 25
	gop := fps * cfg.GOPSeconds

	for i, v := range cfg.Variants {
		args = append(args,
			"-map", fmt.Sprintf("[vout%d]", i),
			"-map", "0:a:0?",
			fmt.Sprintf("-c:v:%d", i), cfg.VideoCodec,
			fmt.Sprintf("-preset:v:%d", i), cfg.Preset,
			fmt.Sprintf("-profile:v:%d", i), "high",
			fmt.Sprintf("-pix_fmt:v:%d", i), "yuv420p",
			fmt.Sprintf("-crf:v:%d", i), strconv.Itoa(cfg.CRF),
			fmt.Sprintf("-g:v:%d", i), strconv.Itoa(gop),
			fmt.Sprintf("-keyint_min:v:%d", i), strconv.Itoa(gop),
			fmt.Sprintf("-sc_threshold:v:%d", i), "0",
			fmt.Sprintf("-b:v:%d", i), v.VideoBitrate,
			fmt.Sprintf("-maxrate:v:%d", i), v.MaxRate,
			fmt.Sprintf("-bufsize:v:%d", i), v.BufSize,
			fmt.Sprintf("-c:a:%d", i), cfg.AudioCodec,
			fmt.Sprintf("-b:a:%d", i), v.AudioBitrate,
			fmt.Sprintf("-ac:a:%d", i), "2",
			fmt.Sprintf("-ar:a:%d", i), "48000",
		)
	}

	args = append(args,
		"-f", "dash",
		"-seg_duration", strconv.Itoa(cfg.SegmentSeconds),
		"-use_timeline", "1",
		"-use_template", "1",
		"-adaptation_sets", "id=0,streams=v id=1,streams=a",
		mpdPath,
	)

	return args
}

func buildPosterArgs(input, output string, cfg ThumbnailProfile) []string {
	return []string{
		"-y",
		"-ss", "00:00:03",
		"-i", input,
		"-frames:v", "1",
		"-vf", fmt.Sprintf("scale=w=%d:h=%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:black", cfg.Width, cfg.Height, cfg.Width, cfg.Height),
		"-q:v", strconv.Itoa(cfg.JPEGQuality),
		output,
	}
}

func buildThumbnailArgs(input, outputPattern string, cfg ThumbnailProfile) []string {
	return []string{
		"-y",
		"-i", input,
		"-vf", fmt.Sprintf("select='not(mod(n\\,%d))',scale=w=%d:h=%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:black", cfg.FrameStep, cfg.Width, cfg.Height, cfg.Width, cfg.Height),
		"-vsync", "vfr",
		"-frames:v", strconv.Itoa(cfg.MaxFrames),
		"-q:v", strconv.Itoa(cfg.JPEGQuality),
		outputPattern,
	}
}

func buildHLSFilterComplexFromVariants(variants []VariantProfile) string {
	splits := make([]string, 0, len(variants))
	for i := range variants {
		splits = append(splits, fmt.Sprintf("[v%d]", i))
	}
	var b strings.Builder
	b.WriteString("[0:v]split=")
	b.WriteString(strconv.Itoa(len(variants)))
	b.WriteString(strings.Join(splits, ""))
	b.WriteString(";")

	for i, v := range variants {
		b.WriteString(fmt.Sprintf("[v%d]scale=w=%d:h=%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:black[vout%d]",
			i, v.Width, v.Height, v.Width, v.Height, i))
		if i < len(variants)-1 {
			b.WriteString(";")
		}
	}

	return b.String()
}

func buildHLSFilterComplex(_ int, scaleParts []string) string {
	return buildHLSFilterComplexFromVariants([]VariantProfile{
		{Name: "unused"},
	})
}

func buildSplitTargets(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString(fmt.Sprintf("[v%d]", i))
	}
	return b.String()
}
