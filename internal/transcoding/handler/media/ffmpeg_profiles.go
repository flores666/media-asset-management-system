package media

type StreamingTarget string

const (
	StreamingTargetBrowser StreamingTarget = "browser"
	StreamingTargetTV      StreamingTarget = "tv"
)

type ProxyProfile struct {
	Name         string
	Width        int
	Height       int
	VideoBitrate int64
	MaxRate      int64
	BufSize      int64
	AudioBitrate string
	CRF          int
	Preset       string
}

type VariantProfile struct {
	Name         string
	Width        int
	Height       int
	VideoBitrate string
	MaxRate      string
	BufSize      string
	AudioBitrate string
	Bandwidth    int
}

type StreamingProfile struct {
	Name           string
	Target         StreamingTarget
	SegmentSeconds int
	Variants       []VariantProfile
	AudioCodec     string
	VideoCodec     string
	Preset         string
	CRF            int
	GOPSeconds     int
}

type ThumbnailProfile struct {
	Name        string
	Width       int
	Height      int
	FrameStep   int
	MaxFrames   int
	JPEGQuality int
}

func resolveProxyProfile(profile string) ProxyProfile {
	switch profile {
	case "proxy_1080p":
		return ProxyProfile{
			Name:         "proxy_1080p",
			Width:        1920,
			Height:       1080,
			VideoBitrate: 5000000,
			MaxRate:      5350000,
			BufSize:      7500000,
			AudioBitrate: "192k",
			CRF:          21,
			Preset:       "medium",
		}
	case "proxy_540p":
		return ProxyProfile{
			Name:         "proxy_540p",
			Width:        960,
			Height:       540,
			VideoBitrate: 1400000,
			MaxRate:      1500000,
			BufSize:      2100000,
			AudioBitrate: "128k",
			CRF:          22,
			Preset:       "veryfast",
		}
	default:
		return ProxyProfile{
			Name:         "proxy_720p",
			Width:        1280,
			Height:       720,
			VideoBitrate: 2800000,
			MaxRate:      3000000,
			BufSize:      4200000,
			AudioBitrate: "128k",
			CRF:          22,
			Preset:       "veryfast",
		}
	}
}

func resolveStreamingProfile(profile string) StreamingProfile {
	switch profile {
	case "tv":
		return StreamingProfile{
			Name:           "tv",
			Target:         StreamingTargetTV,
			SegmentSeconds: 6,
			AudioCodec:     "aac",
			VideoCodec:     "libx264",
			Preset:         "medium",
			CRF:            21,
			GOPSeconds:     2,
			Variants: []VariantProfile{
				{Name: "360p", Width: 640, Height: 360, VideoBitrate: "800k", MaxRate: "856k", BufSize: "1200k", AudioBitrate: "96k", Bandwidth: 896000},
				{Name: "540p", Width: 960, Height: 540, VideoBitrate: "1600k", MaxRate: "1712k", BufSize: "2400k", AudioBitrate: "128k", Bandwidth: 1728000},
				{Name: "720p", Width: 1280, Height: 720, VideoBitrate: "3000k", MaxRate: "3210k", BufSize: "4500k", AudioBitrate: "128k", Bandwidth: 3128000},
				{Name: "1080p", Width: 1920, Height: 1080, VideoBitrate: "5500k", MaxRate: "5885k", BufSize: "8250k", AudioBitrate: "192k", Bandwidth: 5692000},
			},
		}
	case "browser_light":
		return StreamingProfile{
			Name:           "browser_light",
			Target:         StreamingTargetBrowser,
			SegmentSeconds: 4,
			AudioCodec:     "aac",
			VideoCodec:     "libx264",
			Preset:         "veryfast",
			CRF:            22,
			GOPSeconds:     2,
			Variants: []VariantProfile{
				{Name: "360p", Width: 640, Height: 360, VideoBitrate: "700k", MaxRate: "749k", BufSize: "1050k", AudioBitrate: "96k", Bandwidth: 796000},
				{Name: "540p", Width: 960, Height: 540, VideoBitrate: "1400k", MaxRate: "1498k", BufSize: "2100k", AudioBitrate: "128k", Bandwidth: 1528000},
				{Name: "720p", Width: 1280, Height: 720, VideoBitrate: "2500k", MaxRate: "2675k", BufSize: "3750k", AudioBitrate: "128k", Bandwidth: 2628000},
			},
		}
	default:
		return StreamingProfile{
			Name:           "browser",
			Target:         StreamingTargetBrowser,
			SegmentSeconds: 4,
			AudioCodec:     "aac",
			VideoCodec:     "libx264",
			Preset:         "medium",
			CRF:            21,
			GOPSeconds:     2,
			Variants: []VariantProfile{
				{Name: "360p", Width: 640, Height: 360, VideoBitrate: "800k", MaxRate: "856k", BufSize: "1200k", AudioBitrate: "96k", Bandwidth: 896000},
				{Name: "540p", Width: 960, Height: 540, VideoBitrate: "1600k", MaxRate: "1712k", BufSize: "2400k", AudioBitrate: "128k", Bandwidth: 1728000},
				{Name: "720p", Width: 1280, Height: 720, VideoBitrate: "3000k", MaxRate: "3210k", BufSize: "4500k", AudioBitrate: "128k", Bandwidth: 3128000},
				{Name: "1080p", Width: 1920, Height: 1080, VideoBitrate: "5000k", MaxRate: "5350k", BufSize: "7500k", AudioBitrate: "192k", Bandwidth: 5192000},
			},
		}
	}
}

func resolveThumbnailProfile(profile string) ThumbnailProfile {
	switch profile {
	case "dense":
		return ThumbnailProfile{
			Name:        "dense",
			Width:       320,
			Height:      180,
			FrameStep:   30,
			MaxFrames:   50,
			JPEGQuality: 3,
		}
	default:
		return ThumbnailProfile{
			Name:        "default",
			Width:       320,
			Height:      180,
			FrameStep:   90,
			MaxFrames:   20,
			JPEGQuality: 4,
		}
	}
}
